package lambdamicrovm

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
)

// app is the application in every fake machine. It records the hooks.
type app struct {
	mu    sync.Mutex
	hooks []string
	fail  string // hook that answers 500
	srv   *httptest.Server
}

func newApp(t *testing.T) *app {
	a := &app{}
	a.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if name, ok := strings.CutPrefix(r.URL.Path, "/aws/lambda-microvms/runtime/v1/"); ok {
			body, _ := io.ReadAll(r.Body)
			a.mu.Lock()
			defer a.mu.Unlock()
			a.hooks = append(a.hooks, name+" "+string(body))
			if a.fail == name {
				w.WriteHeader(http.StatusInternalServerError)
			}
			return
		}
		for name := range r.Header {
			if strings.HasPrefix(name, "X-Aws-Proxy") {
				t.Errorf("the application received %s", name)
			}
		}
		fmt.Fprint(w, "app ", r.URL.Path)
	}))
	t.Cleanup(a.srv.Close)
	return a
}

func (a *app) called() []string {
	a.mu.Lock()
	defer a.mu.Unlock()
	return slices.Clone(a.hooks)
}

type fakeMachine struct {
	b    *fakeBackend
	done chan struct{}
	once sync.Once
}

func (m *fakeMachine) Dial(ctx context.Context, _ int) (net.Conn, error) {
	select {
	case <-m.done:
		return nil, errors.New("stopped")
	default:
	}
	var d net.Dialer
	return d.DialContext(ctx, "tcp", m.b.app.srv.Listener.Addr().String())
}
func (m *fakeMachine) Snapshot(context.Context) error { return nil }
func (m *fakeMachine) Stop()                          { m.once.Do(func() { close(m.done) }) }
func (m *fakeMachine) Done() <-chan struct{}          { return m.done }

type fakeBackend struct {
	app     *app
	bootErr error
	mu      sync.Mutex
	last    *fakeMachine
}

func (b *fakeBackend) machine() (Machine, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.last = &fakeMachine{b: b, done: make(chan struct{})}
	return b.last, nil
}
func (b *fakeBackend) Boot(context.Context, string, string, string, map[string]string, int) (Machine, error) {
	if b.bootErr != nil {
		return nil, b.bootErr
	}
	return b.machine()
}
func (b *fakeBackend) Clone(context.Context, string, string) (Machine, error) { return b.machine() }
func (b *fakeBackend) Resume(context.Context, string) (Machine, error)        { return b.machine() }

func zipped(t *testing.T, files ...string) []byte {
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for _, name := range files {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Fprint(w, name)
	}
	z.Close()
	return buf.Bytes()
}

type fixture struct {
	*testing.T
	s       *Service
	backend *fakeBackend
	api     http.Handler
}

func setup(t *testing.T) *fixture {
	artifact := zipped(t, "Dockerfile")
	s3 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/bucket/dir/app.zip" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write(artifact)
	}))
	t.Cleanup(s3.Close)
	b := &fakeBackend{app: newApp(t)}
	s, err := New(Config{Dir: t.TempDir(), S3: s3.URL, Region: "us-east-1", Arch: "X86_64", EndpointPort: 4569, DefaultMemory: 512, MaxMemory: 1024, Backend: b})
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(s.Close)
	return &fixture{t, s, b, s.API()}
}

// do calls the API and returns the status and the decoded body.
func (f *fixture) do(method, path, body string) (int, map[string]any) {
	f.Helper()
	r := httptest.NewRequest(method, "/2025-09-09/"+path, strings.NewReader(body))
	r.Header.Set("Authorization", "AWS4-HMAC-SHA256 Credential=test")
	w := httptest.NewRecorder()
	f.api.ServeHTTP(w, r)
	var out map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &out); err != nil {
		f.Fatalf("%s %s answered %q", method, path, w.Body)
	}
	return w.Code, out
}

func (f *fixture) waitFor(path, state string) map[string]any {
	f.Helper()
	for range 500 {
		if _, out := f.do("GET", path, ""); out["state"] == state {
			return out
		}
		time.Sleep(10 * time.Millisecond)
	}
	_, out := f.do("GET", path, "")
	f.Fatalf("%s = %v, want state %s", path, out, state)
	return nil
}

const (
	allHooks = `,"hooks":{"port":9000,"microvmHooks":{"run":"ENABLED","resume":"ENABLED","suspend":"ENABLED","terminate":"ENABLED"},"microvmImageHooks":{"ready":"ENABLED","validate":"ENABLED"}}`
	policy   = `,"idlePolicy":{"maxIdleDurationSeconds":60,"suspendedDurationSeconds":100,"autoResumeEnabled":true}`
)

func createBody(name, extra string) string {
	return `{"name":"` + name + `","baseImageArn":"arn:aws:lambda:us-east-1:aws:microvm-image:al2023-1","buildRoleArn":"arn:aws:iam::000000000000:role/build","codeArtifact":{"uri":"s3://bucket/dir/app.zip"}` + extra + `}`
}

func (f *fixture) image(extra string) {
	f.Helper()
	if status, out := f.do("POST", "microvm-images", createBody("app", extra)); status != 201 || out["state"] != "CREATING" {
		f.Fatalf("create = %d %v", status, out)
	}
	f.waitFor("microvm-images/app", "CREATED")
}

func (f *fixture) vm(extra string) string {
	f.Helper()
	status, out := f.do("POST", "microvms", `{"imageIdentifier":"app"`+extra+`}`)
	if status != 200 || out["state"] != "PENDING" {
		f.Fatalf("run = %d %v", status, out)
	}
	id := out["microvmId"].(string)
	f.waitFor("microvms/"+id, "RUNNING")
	return id
}

func (f *fixture) token(id, ports string) string {
	f.Helper()
	status, out := f.do("POST", "microvms/"+id+"/auth-token", `{"expirationInMinutes":5,"allowedPorts":[`+ports+`]}`)
	if status != 200 {
		f.Fatalf("auth-token = %d %v", status, out)
	}
	return out["authToken"].(map[string]any)["X-aws-proxy-auth"].(string)
}

func (f *fixture) get(id string, header ...string) (int, string) {
	r := httptest.NewRequest("GET", "https://"+id+".lambda-microvm.localhost:4569/path", nil)
	for i := 0; i < len(header); i += 2 {
		r.Header.Set(header[i], header[i+1])
	}
	w := httptest.NewRecorder()
	f.s.Endpoints().ServeHTTP(w, r)
	return w.Code, w.Body.String()
}

func TestLifecycle(t *testing.T) {
	f := setup(t)
	f.image(allHooks)
	id := f.vm(policy + `,"runHookPayload":"tenant"`)
	token := f.token(id, `{"allPorts":{}}`)
	if status, body := f.get(id, authHeader, token); status != 200 || body != "app /path" {
		t.Errorf("GET = %d %q", status, body)
	}
	if status, _ := f.do("POST", "microvms/"+id+"/suspend", ""); status != 200 {
		t.Errorf("suspend = %d", status)
	}
	f.waitFor("microvms/"+id, "SUSPENDED")
	if status, body := f.get(id, authHeader, token); status != 200 {
		t.Errorf("traffic did not resume the microVM: %d %q", status, body)
	}
	f.waitFor("microvms/"+id, "RUNNING")
	for range 2 { // idempotent
		if status, _ := f.do("DELETE", "microvms/"+id, ""); status != 200 {
			t.Errorf("terminate = %d", status)
		}
	}
	f.waitFor("microvms/"+id, "TERMINATED")
	want := []string{"ready {}", "validate {}", `run {"microvmId":"` + id + `","runHookPayload":"tenant"}`, "suspend {}", "resume {}", "terminate {}"}
	if got := f.backend.app.called(); !slices.Equal(got, want) {
		t.Errorf("hooks = %q, want %q", got, want)
	}
	if status, _ := f.do("POST", "microvms/"+id+"/resume", ""); status != 409 {
		t.Errorf("resume of a terminated microVM = %d, want 409", status)
	}
}

func TestEndpointAccess(t *testing.T) {
	f := setup(t)
	f.image("")
	id, other := f.vm(""), f.vm("")
	token := f.token(id, `{"port":8080},{"range":{"startPort":9000,"endPort":9001}}`)
	for name, c := range map[string]struct {
		id     string
		header []string
		want   int
	}{
		"allowed port":     {id, []string{authHeader, token}, 200},
		"allowed range":    {id, []string{authHeader, token, portHeader, "9001"}, 200},
		"other port":       {id, []string{authHeader, token, portHeader, "22"}, 403},
		"bad port":         {id, []string{authHeader, token, portHeader, "http"}, 400},
		"no token":         {id, nil, 403},
		"changed token":    {id, []string{authHeader, token[:len(token)-2] + "AA"}, 403},
		"other microVM":    {other, []string{authHeader, token}, 403},
		"unknown microVM":  {"mvm-x", []string{authHeader, token}, 403},
		"websocket client": {id, []string{"Sec-WebSocket-Protocol", "lambda-microvms, lambda-microvms.authentication." + token + ", lambda-microvms.port.9000"}, 200},
	} {
		if got, body := f.get(c.id, c.header...); got != c.want {
			t.Errorf("%s: %d %q, want %d", name, got, body, c.want)
		}
	}
	if err := f.s.tokens.open(token, id, 8080, time.Now().Add(6*time.Minute)); err == nil {
		t.Error("an expired token was accepted")
	}
}

func TestIdlePolicy(t *testing.T) {
	f := setup(t)
	f.image("")
	idle, plain := f.vm(policy), f.vm("")
	f.s.expire(time.Now().Add(30 * time.Second))
	f.waitFor("microvms/"+idle, "RUNNING")
	f.s.expire(time.Now().Add(61 * time.Second))
	f.waitFor("microvms/"+idle, "SUSPENDED")
	f.waitFor("microvms/"+plain, "RUNNING")
	f.s.expire(time.Now().Add(101 * time.Second))
	f.waitFor("microvms/"+idle, "TERMINATED")
	f.s.expire(time.Now().Add(maxDuration * time.Second))
	f.waitFor("microvms/"+plain, "TERMINATED")
}

func TestFailures(t *testing.T) {
	f := setup(t)
	f.backend.bootErr = errors.New("no such base image")
	f.do("POST", "microvm-images", createBody("broken", ""))
	f.waitFor("microvm-images/broken", "CREATE_FAILED")
	if _, out := f.do("GET", "microvm-images/broken/versions/1.0", ""); out["state"] != "FAILED" || !strings.Contains(fmt.Sprint(out["stateReason"]), "no such base image") {
		t.Errorf("version = %v, want the reason", out)
	}
	if left, _ := os.ReadDir(f.s.path("images")); len(left) != 0 {
		t.Errorf("the failed build left %v", left)
	}
	if status, _ := f.do("POST", "microvms", `{"imageIdentifier":"broken"}`); status != 404 {
		t.Errorf("running a failed image = %d, want 404", status)
	}
	f.backend.bootErr = nil

	f.image(allHooks)
	f.backend.app.mu.Lock()
	f.backend.app.fail = "run"
	f.backend.app.mu.Unlock()
	_, out := f.do("POST", "microvms", `{"imageIdentifier":"app"}`)
	out = f.waitFor("microvms/"+out["microvmId"].(string), "TERMINATED")
	if !strings.Contains(fmt.Sprint(out["stateReason"]), "/run hook") {
		t.Errorf("stateReason = %v, want the hook", out["stateReason"])
	}
}

func TestMachineStopsByItself(t *testing.T) {
	f := setup(t)
	f.image("")
	id := f.vm("")
	f.backend.mu.Lock()
	f.backend.last.Stop()
	f.backend.mu.Unlock()
	if out := f.waitFor("microvms/"+id, "TERMINATED"); !strings.Contains(fmt.Sprint(out["stateReason"]), "application stopped") {
		t.Errorf("stateReason = %v", out["stateReason"])
	}
}

func TestLimitsAndIdentifiers(t *testing.T) {
	f := setup(t)
	f.image("")
	arn := "arn:aws:lambda:us-east-1:000000000000:microvm-image:app"
	if status, _ := f.do("GET", "microvm-images/"+strings.ReplaceAll(arn, ":", "%3A"), ""); status != 200 {
		t.Errorf("get by ARN = %d", status)
	}
	f.vm(`,"clientToken":"same"`)
	if _, out := f.do("POST", "microvms", `{"imageIdentifier":"app","clientToken":"same"}`); out["state"] != "RUNNING" {
		t.Errorf("a retry with the same clientToken = %v, want the running microVM", out)
	}
	f.vm("")
	if status, out := f.do("POST", "microvms", `{"imageIdentifier":"app"}`); status != 402 {
		t.Errorf("third microVM = %d %v, want 402 at 1024 MiB", status, out)
	}
	_, out := f.do("GET", "microvms?maxResults=1", "")
	if len(out["items"].([]any)) != 1 || out["nextToken"] == nil {
		t.Errorf("first page = %v", out)
	}
	if _, out = f.do("GET", "microvms?maxResults=1&nextToken="+out["nextToken"].(string), ""); len(out["items"].([]any)) != 1 || out["nextToken"] != nil {
		t.Errorf("last page = %v", out)
	}
	if status, _ := f.do("DELETE", "microvm-images/app", ""); status != 200 {
		t.Errorf("delete = %d", status)
	}
	if status, _ := f.do("GET", "microvm-images/app", ""); status != 404 {
		t.Errorf("get after delete = %d, want 404", status)
	}
}

func TestValidation(t *testing.T) {
	f := setup(t)
	f.image("")
	for body, want := range map[string]int{
		createBody("app", ""): 409,
		createBody("a b", ""): 400,
		`{"name":"x"}`:        400,
		`not json`:            400,
		createBody("x", `,"cpuConfigurations":[{"architecture":"ARM_64"}]`): 400,
		createBody("x", `,"resources":[{"minimumMemoryInMiB":100}]`):        400,
		createBody("x", `,"hooks":{"microvmHooks":{"run":"ENABLED"}}`):      400,
		strings.Replace(createBody("x", ""), "al2023-1", "al1", 1):          404,
	} {
		if status, out := f.do("POST", "microvm-images", body); status != want {
			t.Errorf("create %s = %d %v, want %d", body, status, out, want)
		}
	}
	for _, extra := range []string{
		`,"maximumDurationInSeconds":0`,
		`,"idlePolicy":{"maxIdleDurationSeconds":60}`,
		`,"idlePolicy":{"maxIdleDurationSeconds":5,"suspendedDurationSeconds":1,"autoResumeEnabled":true}`,
		`,"ingressNetworkConnectors":["arn:x:SHELL_INGRESS"]`,
	} {
		if status, _ := f.do("POST", "microvms", `{"imageIdentifier":"app"`+extra+`}`); status != 400 {
			t.Errorf("run with %s = %d, want 400", extra, status)
		}
	}
	r := httptest.NewRequest("GET", "/2025-09-09/microvms", nil)
	w := httptest.NewRecorder()
	f.api.ServeHTTP(w, r)
	if w.Code != 403 {
		t.Errorf("an unsigned request = %d, want 403", w.Code)
	}
	if status, _ := f.do("GET", "microvm-images/app/versions/1.0/builds", ""); status != 501 {
		t.Errorf("an operation that is not served = %d, want 501", status)
	}
}

func TestImagesSurviveARestart(t *testing.T) {
	f := setup(t)
	f.image("")
	f.s.mu.Lock()
	f.s.images["half"] = &image{Name: "half", State: creating, Versions: []*version{{Version: "1.0", State: inProgress, Dir: "half"}}}
	f.s.images["again"] = &image{Name: "again", State: updating, Versions: []*version{{Version: "1.0", State: successful, Status: active, Dir: "again"}, {Version: "2.0", State: inProgress, Dir: "again2"}}}
	err := f.s.save()
	f.s.mu.Unlock()
	if err != nil {
		t.Fatal(err)
	}
	f.s.Close()
	again, err := New(f.s.Config)
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	if a, h := again.images["app"].State, again.images["half"].State; a != created || h != createFailed {
		t.Errorf("states = %s, %s; want CREATED, CREATE_FAILED", a, h)
	}
	if i := again.images["again"]; i.State != updateFailed || i.Versions[0].State != successful || i.Versions[1].State != failed {
		t.Errorf("an interrupted update = %s, %s, %s; want only the new version failed", i.State, i.Versions[0].State, i.Versions[1].State)
	}
}

func TestConsoleKeepsTheApplicationsOutput(t *testing.T) {
	dir := t.TempDir()
	log := "[    0.5] Run /init\r\nTraceback\r\n[1, 2] is bad\r\n[    1.1] reboot: machine restart\r\n2026-12-25T19:52:15.9 [anonymous-instance:main] Vmm is stopping.\n"
	if err := os.WriteFile(filepath.Join(dir, consoleFile), []byte(log), 0o600); err != nil {
		t.Fatal(err)
	}
	if got, want := (&Service{}).console(dir), "Traceback\r\n[1, 2] is bad"; got != want {
		t.Errorf("console = %q, want %q", got, want)
	}
}

func TestUnzip(t *testing.T) {
	for name, c := range map[string]struct {
		files []string
		want  string
	}{
		"good":          {[]string{"Dockerfile", "src/app.js"}, ""},
		"no Dockerfile": {[]string{"app/Dockerfile"}, "no Dockerfile"},
		"escapes":       {[]string{"Dockerfile", "../evil"}, "outside the archive"},
	} {
		dir := filepath.Join(t.TempDir(), "out")
		if err := os.Mkdir(dir, 0o700); err != nil {
			t.Fatal(err)
		}
		data := zipped(t, c.files...)
		err := unzip(bytes.NewReader(data), int64(len(data)), dir)
		if (err == nil) != (c.want == "") || err != nil && !strings.Contains(err.Error(), c.want) {
			t.Errorf("%s: error = %v, want %q", name, err, c.want)
		}
	}
}
