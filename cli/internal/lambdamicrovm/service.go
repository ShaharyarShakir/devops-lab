package lambdamicrovm

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/atomicfile"
)

// Config sets up a Service.
type Config struct {
	Dir           string // images, machines and the certificate
	S3            string // endpoint that holds the code artifacts
	Region        string
	Arch          string // ARM_64 or X86_64
	EndpointPort  int    // where the microVM endpoints are served
	DefaultMemory int    // MiB, for images that do not set it
	MaxMemory     int    // MiB, for all microVMs together
	Backend       Backend
}

const (
	account      = "000000000000" // Floci's
	buildTimeout = 20 * time.Minute
	startTimeout = 2 * time.Minute
	stopTimeout  = 30 * time.Second
	defaultPort  = 8080
	settle       = 10 * time.Second // for an application without a ready hook
	retryEvery   = 200 * time.Millisecond
)

var now = time.Now

// Service holds the images and microVMs.
type Service struct {
	Config
	tokens  sealer
	proxy   http.Handler
	work    sync.WaitGroup // builds and machine operations
	ctx     context.Context
	cancel  context.CancelFunc
	builds  sync.Mutex // one build at a time
	mu      sync.Mutex // guards what follows and the fields of every machine
	closed  bool
	images  map[string]*image // by name
	started []*instance       // oldest first
}

// instance is one microVM.
type instance struct {
	view        microvmView
	image       *image
	version     *version
	policy      *idlePolicy
	clientToken string
	noIngress   bool

	// op serialises run, suspend, resume and terminate. Take it before mu.
	op      sync.Mutex
	machine Machine // nil when not running

	inflight    int
	lastTraffic time.Time
	startedAt   time.Time
	suspendedAt time.Time
}

// New loads the images in c.Dir. MicroVMs do not outlive the service.
func New(c Config) (*Service, error) {
	dir, err := filepath.Abs(c.Dir)
	if err != nil {
		return nil, fmt.Errorf("find the state directory: %w", err)
	}
	c.Dir = dir
	s := &Service{Config: c, tokens: newSealer(), images: map[string]*image{}}
	s.ctx, s.cancel = context.WithCancel(context.Background())
	s.proxy = s.newProxy()
	killStale(s.path("vms"))
	if err := os.RemoveAll(s.path("vms")); err != nil {
		return nil, fmt.Errorf("clear old microVMs: %w; check the state directory", err)
	}
	for _, d := range []string{"vms", "images"} {
		if err := os.MkdirAll(s.path(d), 0o700); err != nil { // memory files hold guest RAM
			return nil, fmt.Errorf("make the state directory: %w; choose another -state", err)
		}
	}
	data, err := os.ReadFile(s.path("images.json"))
	if errors.Is(err, os.ErrNotExist) {
		return s, nil
	}
	stored := map[string]*storedImage{}
	if err == nil {
		err = json.Unmarshal(data, &stored)
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w; delete the file to start without images", s.path("images.json"), err)
	}
	for name, o := range stored {
		i := o.current()
		s.images[name] = i
		switch i.State {
		case creating:
			i.State = createFailed
		case updating:
			i.State = updateFailed
		}
		for _, v := range i.Versions {
			if v.State == inProgress {
				v.State, v.StateReason = failed, "lab-compute stopped during the build; update the image to build it again"
				_ = os.RemoveAll(s.path("images", v.Dir))
			}
		}
	}
	return s, s.save()
}

func (s *Service) path(parts ...string) string {
	return filepath.Join(append([]string{s.Dir}, parts...)...)
}

// save writes the images. Call it with mu held.
func (s *Service) save() error {
	data, err := json.MarshalIndent(s.images, "", "  ")
	if err != nil {
		return err
	}
	if err := atomicfile.Write(s.path("images.json"), data, 0o600); err != nil {
		return fmt.Errorf("save the images: %w; check the state directory", err)
	}
	return nil
}

// spawn runs f in the background; Close waits for it. Call it with mu held.
func (s *Service) spawn(f func()) error {
	if s.closed {
		return &apiError{http.StatusInternalServerError, "InternalServerException", "lab-compute is stopping"}
	}
	s.work.Add(1)
	go func() {
		defer s.work.Done()
		f()
	}()
	return nil
}

// Close terminates every microVM.
func (s *Service) Close() {
	s.mu.Lock()
	s.closed = true
	all := slices.Clone(s.started)
	s.mu.Unlock()
	s.cancel()
	var wg sync.WaitGroup
	for _, v := range all {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s.terminate(v, "lab-compute stopped")
		}()
	}
	wg.Wait()
	s.work.Wait()
}

func newID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b) // never fails
	b[6], b[8] = b[6]&0x0f|0x40, b[8]&0x3f|0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[:4], b[4:6], b[6:8], b[8:10], b[10:])
}

// findImage takes a name or an ARN. Call it with mu held.
func (s *Service) findImage(id string) (*image, error) {
	name := id
	if i := strings.LastIndex(id, ":microvm-image:"); i >= 0 {
		name = id[i+len(":microvm-image:"):]
	}
	if i, ok := s.images[name]; ok && (id == name || id == i.Arn) {
		return i, nil
	}
	return nil, notFound("MicroVM image %s does not exist; see list-microvm-images", id)
}

type createRequest struct {
	spec
	Name        string            `json:"name"`
	Tags        map[string]string `json:"tags"`
	ClientToken string            `json:"clientToken"`
}

func (s *Service) createImage(r createRequest) (imageDetail, error) {
	if !imageName.MatchString(r.Name) {
		return imageDetail{}, invalid("name must be 1 to 64 letters, digits, - or _")
	}
	if err := r.spec.check(s.Arch, s.DefaultMemory); err != nil {
		return imageDetail{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if i, ok := s.images[r.Name]; ok {
		if v := i.requested(r.ClientToken); v != nil {
			return i.detail(v), nil
		}
		return imageDetail{}, conflict("MicroVM image %s already exists; update it or choose another name", r.Name)
	}
	i := &image{
		Name: r.Name, Arn: fmt.Sprintf("arn:aws:lambda:%s:%s:microvm-image:%s", s.Region, account, r.Name),
		State: creating, CreatedAt: stamp(now()), Tags: r.Tags,
	}
	v := i.add(r.spec, r.ClientToken)
	if err := s.spawn(func() { s.build(i, v) }); err != nil {
		return imageDetail{}, err
	}
	s.images[i.Name] = i
	return i.detail(v), s.save()
}

// requested returns the version that a request with this token made, so that a
// retry does not build again.
func (i *image) requested(clientToken string) *version {
	return i.latest(func(v *version) bool { return clientToken != "" && v.ClientToken == clientToken })
}

type updateRequest struct {
	spec
	ClientToken string `json:"clientToken"`
}

// updateImage builds a new version. The configuration replaces the old one:
// what the request leaves out gets its default.
func (s *Service) updateImage(id string, r updateRequest) (imageDetail, error) {
	if err := r.spec.check(s.Arch, s.DefaultMemory); err != nil {
		return imageDetail{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	i, err := s.findImage(id)
	if err != nil {
		return imageDetail{}, err
	}
	if v := i.requested(r.ClientToken); v != nil {
		return i.detail(v), nil
	}
	if i.building() {
		return imageDetail{}, conflict("MicroVM image %s is being built; wait for the build to end", i.Name)
	}
	before := *i
	v := i.add(r.spec, r.ClientToken)
	i.State = updating
	if err := s.spawn(func() { s.build(i, v) }); err != nil {
		*i = before
		return imageDetail{}, err
	}
	return i.detail(v), s.save()
}

func (i *image) building() bool { return i.State == creating || i.State == updating }

// build makes the snapshot of a version. Only build writes to v until it ends.
func (s *Service) build(i *image, v *version) {
	s.builds.Lock()
	defer s.builds.Unlock()
	dir := s.path("images", v.Dir)
	err := s.buildIn(dir, v)
	s.mu.Lock()
	defer s.mu.Unlock()
	done, broken := created, createFailed
	if i.State == updating {
		done, broken = updated, updateFailed
	}
	v.UpdatedAt = stamp(now())
	i.UpdatedAt = v.UpdatedAt
	if err != nil {
		log.Printf("image %s, version %s: %v", i.Name, v.Version, err)
		_ = os.RemoveAll(dir) // large, and of no use
		i.State, v.State, v.StateReason = broken, failed, tail(err.Error(), 1000)
	} else {
		i.State, v.State, v.Status = done, successful, active
	}
	if err := s.save(); err != nil {
		log.Print(err)
	}
}

func tail(s string, n int) string {
	if len(s) > n {
		return "..." + strings.ToValidUTF8(s[len(s)-n:], "")
	}
	return s
}

func (s *Service) buildIn(dir string, v *version) error {
	ctx, cancel := context.WithTimeout(s.ctx, buildTimeout)
	defer cancel()
	source := filepath.Join(dir, "source")
	if err := os.MkdirAll(source, 0o700); err != nil {
		return fmt.Errorf("make the image directory: %w; check the state directory", err)
	}
	defer os.RemoveAll(source)
	if err := fetchArtifact(ctx, s.S3, v.Spec.CodeArtifact.URI, source); err != nil {
		return err
	}
	tag := "localhost/lab-compute/" + v.Dir
	m, err := s.Backend.Boot(ctx, source, dir, tag, v.Spec.EnvironmentVariables, v.Spec.memory())
	if err != nil {
		return err
	}
	defer m.Stop()
	if h, on := v.Spec.Hooks.get("ready"); on {
		err = callUntilReady(ctx, m, h)
	} else {
		err = waitForPort(ctx, m)
	}
	if err != nil {
		return fmt.Errorf("%w\n%s", err, s.console(dir))
	}
	if err := m.Snapshot(ctx); err != nil {
		return fmt.Errorf("snapshot the image: %w", err)
	}
	m.Stop()
	if h, on := v.Spec.Hooks.get("validate"); on {
		return s.validate(ctx, dir, h)
	}
	return nil
}

func (s *Service) validate(ctx context.Context, image string, h hook) error {
	dir := s.path("vms", "validate-"+filepath.Base(image))
	if err := os.Mkdir(dir, 0o700); err != nil {
		return fmt.Errorf("make the microVM directory: %w; check the state directory", err)
	}
	defer os.RemoveAll(dir)
	m, err := s.Backend.Clone(ctx, image, dir)
	if err != nil {
		return err
	}
	defer m.Stop()
	if err := callUntilReady(ctx, m, h); err != nil {
		return fmt.Errorf("%w\n%s", err, s.console(dir))
	}
	return nil
}

// machineLine is output of the machine around the application: Firecracker's
// log and the kernel's.
var machineLine = regexp.MustCompile(`(?m)^(\S+ \[anonymous-instance:|\[ *\d+\.\d+\] ).*\n?`)

// console is the end of the application's output, which has its errors.
func (s *Service) console(dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, consoleFile))
	if err != nil {
		return ""
	}
	return tail(strings.TrimSpace(string(machineLine.ReplaceAll(data, nil))), 600)
}

// waitForPort gives an application without a ready hook time to listen. It may
// not listen at all, so running out of time is not an error.
func waitForPort(ctx context.Context, m Machine) error {
	deadline := time.After(settle)
	for {
		dial, cancel := context.WithTimeout(ctx, settle)
		c, err := m.Dial(dial, defaultPort)
		cancel()
		if err == nil {
			return c.Close()
		}
		select {
		case <-m.Done():
			return errors.New("the application stopped during the build; it must keep running")
		case <-ctx.Done():
			return ctx.Err()
		case <-deadline:
			return nil
		case <-time.After(retryEvery):
		}
	}
}

// call sends one lifecycle hook and returns the HTTP status.
func call(ctx context.Context, m Machine, h hook, body any) (int, error) {
	data := []byte("{}")
	if body != nil {
		var err error
		if data, err = json.Marshal(body); err != nil {
			return 0, err
		}
	}
	url := fmt.Sprintf("http://localhost:%d/aws/lambda-microvms/runtime/v1/%s", h.port, h.name)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(data))
	if err != nil {
		return 0, err
	}
	req.Header.Set("Content-Type", "application/json")
	t := &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return m.Dial(ctx, h.port)
	}}
	res, err := t.RoundTrip(req)
	if err != nil {
		return 0, err
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 1<<20))
	return res.StatusCode, nil
}

// callOnce runs a hook that must answer 200. A disabled hook succeeds.
func callOnce(ctx context.Context, m Machine, hooks *hooks, name string, body any) error {
	h, on := hooks.get(name)
	if !on {
		return nil
	}
	ctx, cancel := context.WithTimeout(ctx, h.timeout)
	defer cancel()
	status, err := call(ctx, m, h, body)
	if err != nil {
		return fmt.Errorf("the /%s hook on port %d failed: %w", name, h.port, err)
	}
	if status != http.StatusOK {
		return fmt.Errorf("the /%s hook on port %d answered %d; it must answer 200", name, h.port, status)
	}
	return nil
}

// callUntilReady repeats a build hook until it answers 200. 503, or nothing
// listening yet, means try again.
func callUntilReady(ctx context.Context, m Machine, h hook) error {
	ctx, cancel := context.WithTimeout(ctx, h.timeout)
	defer cancel()
	last := "nothing"
	for {
		status, err := call(ctx, m, h, nil)
		switch {
		case err != nil:
			last = err.Error()
		case status == http.StatusOK:
			return nil
		case status != http.StatusServiceUnavailable:
			return fmt.Errorf("the /%s hook answered %d; it must answer 200, or 503 while it needs more time", h.name, status)
		default:
			last = "503"
		}
		select {
		case <-m.Done():
			return fmt.Errorf("the application stopped before the /%s hook succeeded", h.name)
		case <-ctx.Done():
			return fmt.Errorf("the /%s hook on port %d did not answer 200 within %s; last answer: %s", h.name, h.port, h.timeout, last)
		case <-time.After(retryEvery):
		}
	}
}

func (s *Service) deleteImage(id string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i, err := s.findImage(id)
	if err != nil {
		return "", err
	}
	if i.building() {
		return "", conflict("MicroVM image %s is being built; wait for the build to end", i.Name)
	}
	for _, v := range s.started {
		if v.image == i && v.view.State == pending {
			return "", conflict("a MicroVM is starting from %s; try again", i.Name)
		}
	}
	// Running microVMs keep the memory file open and own their disk.
	delete(s.images, i.Name)
	if err := s.save(); err != nil {
		s.images[i.Name] = i
		return "", err
	}
	for _, v := range i.Versions {
		if err := os.RemoveAll(s.path("images", v.Dir)); err != nil {
			log.Printf("delete image %s, version %s: %v", i.Name, v.Version, err)
		}
	}
	return i.Arn, nil
}

// deleteVersion returns the image's ARN. Deleting a version again succeeds.
func (s *Service) deleteVersion(id, name string) (string, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	i, err := s.findImage(id)
	if err != nil {
		return "", err
	}
	v, err := i.version(name)
	if err != nil {
		for n := 1; n <= i.Last; n++ {
			if name == fmt.Sprintf("%d.0", n) {
				return i.Arn, nil
			}
		}
		return "", err
	}
	if v.State == inProgress {
		return "", conflict("version %s of MicroVM image %s is being built; wait for the build to end", name, i.Name)
	}
	for _, m := range s.started {
		if m.version == v && m.view.State == pending {
			return "", conflict("a MicroVM is starting from version %s of %s; try again", name, i.Name)
		}
	}
	// As in deleteImage: running microVMs do not need the files.
	before := i.Versions
	i.Versions = slices.DeleteFunc(slices.Clone(before), func(o *version) bool { return o == v })
	if err := s.save(); err != nil {
		i.Versions = before
		return "", err
	}
	if err := os.RemoveAll(s.path("images", v.Dir)); err != nil {
		log.Printf("delete image %s, version %s: %v", i.Name, name, err)
	}
	return i.Arn, nil
}

// setStatus allows or blocks new microVMs from a version.
func (s *Service) setStatus(id, name, status string) (versionDetail, error) {
	if status != active && status != inactive {
		return versionDetail{}, invalid("status must be ACTIVE or INACTIVE")
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	i, err := s.findImage(id)
	if err != nil {
		return versionDetail{}, err
	}
	v, err := i.version(name)
	if err != nil {
		return versionDetail{}, err
	}
	if v.State != successful {
		return versionDetail{}, conflict("version %s of MicroVM image %s is %s; only a SUCCESSFUL one has a status to change", name, i.Name, v.State)
	}
	v.Status, v.UpdatedAt = status, stamp(now())
	return i.versionDetail(v), s.save()
}

func (s *Service) run(r runRequest) (microvmView, error) {
	if err := r.check(); err != nil {
		return microvmView{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	used := 0
	for _, v := range s.started {
		if r.ClientToken != "" && v.clientToken == r.ClientToken {
			return v.view, nil
		}
		if v.view.State != terminated {
			used += v.version.Spec.memory()
		}
	}
	i, err := s.findImage(r.ImageIdentifier)
	if err != nil {
		return microvmView{}, err
	}
	if i.State != created && i.State != updated {
		return microvmView{}, notFound("MicroVM image %s is %s; it must be CREATED or UPDATED; see list-microvm-image-versions for the reason", i.Name, i.State)
	}
	from := i.latest((*version).usable)
	if r.ImageVersion != "" {
		if from, err = i.version(r.ImageVersion); err != nil {
			return microvmView{}, err
		}
		if !from.usable() {
			return microvmView{}, notFound("version %s of MicroVM image %s is %s and %s; it must be SUCCESSFUL and ACTIVE", from.Version, i.Name, from.State, from.Status)
		}
	}
	if from == nil {
		return microvmView{}, notFound("MicroVM image %s has no active version; activate one with update-microvm-image-version, or update the image", i.Name)
	}
	if total := used + from.Spec.memory(); total > s.MaxMemory {
		return microvmView{}, overQuota("the microVMs would use %d MiB of the %d MiB allowed; terminate some, or raise -max-memory", total, s.MaxMemory)
	}
	id := "mvm-" + newID()
	t := now()
	v := &instance{
		image: i, version: from, policy: r.IdlePolicy, clientToken: r.ClientToken, startedAt: t, lastTraffic: t,
		view: microvmView{
			ID: id, State: pending, Endpoint: fmt.Sprintf("%s.%s:%d", id, endpointDomain, s.EndpointPort),
			ImageArn: i.Arn, ImageVersion: from.Version, ExecutionRoleArn: r.ExecutionRoleArn,
			IdlePolicy: r.IdlePolicy, MaximumDuration: *r.MaximumDuration, StartedAt: stamp(t), Ingress: r.Ingress,
		},
	}
	for _, c := range r.Ingress {
		v.noIngress = v.noIngress || strings.HasSuffix(c, ":NO_INGRESS")
	}
	if err := s.spawn(func() { s.start(v, r.RunHookPayload) }); err != nil {
		return microvmView{}, err
	}
	s.started = append(s.started, v)
	return v.view, nil
}

func (s *Service) start(v *instance, payload string) {
	v.op.Lock()
	defer v.op.Unlock()
	if s.state(v) != pending {
		return // terminated first
	}
	ctx, cancel := context.WithTimeout(s.ctx, startTimeout)
	defer cancel()
	dir := s.path("vms", v.view.ID)
	err := os.Mkdir(dir, 0o700)
	var m Machine
	if err == nil {
		m, err = s.Backend.Clone(ctx, s.path("images", v.version.Dir), dir)
	}
	if err == nil {
		err = callOnce(ctx, m, v.version.Spec.Hooks, "run", map[string]string{"microvmId": v.view.ID, "runHookPayload": payload})
	}
	if err != nil {
		if m != nil {
			m.Stop()
		}
		s.finish(v, err.Error())
		return
	}
	s.up(v, m)
}

func (s *Service) state(v *instance) string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return v.view.State
}

// up marks a machine as running and watches for it to stop by itself.
func (s *Service) up(v *instance, m Machine) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v.machine, v.view.State, v.lastTraffic = m, running, now()
	go func() {
		<-m.Done()
		v.op.Lock()
		defer v.op.Unlock()
		s.mu.Lock()
		mine := v.machine == m
		s.mu.Unlock()
		if mine {
			m.Stop()
			s.finish(v, "the application stopped; see the console log of lab-compute")
		}
	}()
}

// finish removes a microVM that no longer runs. Call it with op held.
func (s *Service) finish(v *instance, reason string) {
	dir := s.path("vms", v.view.ID)
	if log := s.console(dir); log != "" && reason != "" {
		reason += "\n" + log
	}
	_ = os.RemoveAll(dir)
	s.mu.Lock()
	defer s.mu.Unlock()
	v.machine = nil
	v.view.State, v.view.TerminatedAt, v.view.StateReason = terminated, stamp(now()), reason
}

// terminate stops a microVM in any state. It is safe to call twice.
func (s *Service) terminate(v *instance, reason string) {
	v.op.Lock()
	defer v.op.Unlock()
	s.mu.Lock()
	if v.view.State == terminated {
		s.mu.Unlock()
		return
	}
	v.view.State = terminating
	m := v.machine
	v.machine = nil
	s.mu.Unlock()
	if m != nil {
		// Not s.ctx: the hook also runs when lab-compute stops.
		ctx, cancel := context.WithTimeout(context.Background(), stopTimeout)
		defer cancel()
		if err := callOnce(ctx, m, v.version.Spec.Hooks, "terminate", nil); err != nil {
			log.Printf("%s: %v", v.view.ID, err)
		}
		m.Stop()
	}
	_ = os.RemoveAll(s.path("vms", v.view.ID))
	s.finish(v, reason)
}

// find returns a microVM. Call it with mu held.
func (s *Service) find(id string) (*instance, error) {
	for _, v := range s.started {
		if v.view.ID == id {
			return v, nil
		}
	}
	return nil, notFound("MicroVM %s does not exist; see list-microvms", id)
}

func (s *Service) terminateByID(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, err := s.find(id)
	if err != nil {
		return err
	}
	return s.spawn(func() { s.terminate(v, "") })
}

func (s *Service) suspendByID(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, err := s.find(id)
	if err != nil {
		return err
	}
	if v.view.State != running {
		return conflict("MicroVM %s is %s; only a RUNNING one can be suspended", id, v.view.State)
	}
	return s.startSuspend(v)
}

// startSuspend is called with mu held, for a running microVM.
func (s *Service) startSuspend(v *instance) error {
	if err := s.spawn(func() { s.suspend(v) }); err != nil {
		return err
	}
	v.view.State = suspending
	return nil
}

func (s *Service) suspend(v *instance) {
	v.op.Lock()
	defer v.op.Unlock()
	s.mu.Lock()
	m := v.machine
	if v.view.State != suspending || m == nil {
		s.mu.Unlock()
		return
	}
	v.machine = nil
	s.mu.Unlock()
	ctx, cancel := context.WithTimeout(s.ctx, startTimeout)
	defer cancel()
	if err := callOnce(ctx, m, v.version.Spec.Hooks, "suspend", nil); err != nil {
		log.Printf("%s: %v", v.view.ID, err)
	}
	err := m.Snapshot(ctx)
	m.Stop()
	if err != nil {
		s.finish(v, fmt.Sprintf("suspending failed: %v", err))
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	v.view.State, v.suspendedAt = suspended, now()
}

func (s *Service) resumeByID(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	v, err := s.find(id)
	if err != nil {
		return err
	}
	if v.view.State != suspended {
		return conflict("MicroVM %s is %s; only a SUSPENDED one can be resumed", id, v.view.State)
	}
	return s.spawn(func() { _ = s.resume(v) })
}

// resume starts a suspended microVM. It does nothing in another state.
func (s *Service) resume(v *instance) error {
	v.op.Lock()
	defer v.op.Unlock()
	if s.state(v) != suspended {
		return nil
	}
	ctx, cancel := context.WithTimeout(s.ctx, startTimeout)
	defer cancel()
	m, err := s.Backend.Resume(ctx, s.path("vms", v.view.ID))
	if err != nil {
		// The snapshot is unharmed: the client can try again.
		log.Printf("%s: resume: %v", v.view.ID, err)
		return err
	}
	if err := callOnce(ctx, m, v.version.Spec.Hooks, "resume", nil); err != nil {
		m.Stop()
		log.Printf("%s: %v", v.view.ID, err)
		return err
	}
	s.up(v, m)
	return nil
}

// Watch applies the idle policies and maximum durations until ctx ends.
func (s *Service) Watch(ctx context.Context) {
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tick.C:
			s.expire(now())
		}
	}
}

func (s *Service) expire(t time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	past := func(since time.Time, seconds int) bool {
		return t.Sub(since) >= time.Duration(seconds)*time.Second
	}
	for _, v := range s.started {
		p := v.policy
		switch state := v.view.State; {
		case state != running && state != suspended:
		case past(v.startedAt, v.view.MaximumDuration):
			_ = s.spawn(func() { s.terminate(v, "the maximum duration has passed") })
		case p == nil:
		case state == suspended && past(v.suspendedAt, *p.Suspended):
			_ = s.spawn(func() { s.terminate(v, "suspendedDurationSeconds has passed") })
		case state == running && v.inflight == 0 && past(v.lastTraffic, *p.MaxIdle):
			_ = s.startSuspend(v)
		}
	}
}
