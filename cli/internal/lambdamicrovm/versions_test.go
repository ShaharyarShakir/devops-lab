package lambdamicrovm

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func updateBody(extra string) string {
	return strings.Replace(createBody("app", extra), `"name":"app",`, "", 1)
}

func (f *fixture) update(extra, state string) string {
	f.Helper()
	status, out := f.do("PUT", "microvm-images/app", updateBody(extra))
	if status != 200 || out["state"] != "UPDATING" {
		f.Fatalf("update = %d %v", status, out)
	}
	f.waitFor("microvm-images/app", state)
	return out["imageVersion"].(string)
}

// runs starts a microVM, returns its version and terminates it.
func (f *fixture) runs(extra string) any {
	f.Helper()
	id := f.vm(extra)
	_, out := f.do("GET", "microvms/"+id, "")
	f.do("DELETE", "microvms/"+id, "")
	f.waitFor("microvms/"+id, "TERMINATED")
	return out["imageVersion"]
}

func TestUpdateMakesAVersion(t *testing.T) {
	f := setup(t)
	f.image(`,"environmentVariables":{"A":"1"}`)
	if v := f.update(`,"clientToken":"same"`, "UPDATED"); v != "2.0" {
		t.Errorf("version = %s, want 2.0", v)
	}
	if status, out := f.do("PUT", "microvm-images/app", updateBody(`,"clientToken":"same"`)); status != 200 || out["imageVersion"] != "2.0" || out["state"] != "UPDATED" {
		t.Errorf("a retry with the same clientToken = %d %v, want version 2.0", status, out)
	}
	if _, out := f.do("GET", "microvm-images/app/versions/2.0", ""); out["environmentVariables"] != nil {
		t.Errorf("the update kept %v; it must replace the configuration", out["environmentVariables"])
	}
	if got := f.runs(""); got != "2.0" {
		t.Errorf("default version = %v, want 2.0", got)
	}
	if got := f.runs(`,"imageVersion":"1.0"`); got != "1.0" {
		t.Errorf("asked for 1.0, got %v", got)
	}
	_, out := f.do("GET", "microvm-images/app/versions", "")
	if items := out["items"].([]any); len(items) != 2 || items[0].(map[string]any)["imageVersion"] != "2.0" {
		t.Errorf("versions = %v, want the newest first", out)
	}
}

func TestVersionStatus(t *testing.T) {
	f := setup(t)
	f.image("")
	f.update("", "UPDATED")
	set := func(version, status string, want int) {
		t.Helper()
		if got, out := f.do("PATCH", "microvm-images/app/versions/"+version, `{"status":"`+status+`"}`); got != want {
			t.Errorf("%s of %s = %d %v, want %d", status, version, got, out, want)
		}
	}
	set("2.0", "INACTIVE", 200)
	if got := f.runs(""); got != "1.0" {
		t.Errorf("default version = %v, want 1.0", got)
	}
	if status, _ := f.do("POST", "microvms", `{"imageIdentifier":"app","imageVersion":"2.0"}`); status != 404 {
		t.Errorf("running an inactive version = %d, want 404", status)
	}
	set("1.0", "INACTIVE", 200)
	if status, _ := f.do("POST", "microvms", `{"imageIdentifier":"app"}`); status != 404 {
		t.Errorf("running without an active version = %d, want 404", status)
	}
	set("2.0", "ACTIVE", 200)
	set("2.0", "BROKEN", 400)
	set("3.0", "ACTIVE", 404)
}

func TestFailedUpdate(t *testing.T) {
	f := setup(t)
	f.image("")
	f.backend.bootErr = errors.New("bad Dockerfile")
	f.update("", "UPDATE_FAILED")
	_, out := f.do("GET", "microvm-images/app", "")
	if out["latestActiveImageVersion"] != "1.0" || out["latestFailedImageVersion"] != "2.0" {
		t.Errorf("image = %v, want 1.0 active and 2.0 failed", out)
	}
	if _, out := f.do("GET", "microvm-images/app/versions/2.0", ""); !strings.Contains(fmt.Sprint(out["stateReason"]), "bad Dockerfile") {
		t.Errorf("version = %v, want the reason", out)
	}
	// AWS needs CREATED or UPDATED to run any version.
	if status, _ := f.do("POST", "microvms", `{"imageIdentifier":"app"}`); status != 404 {
		t.Errorf("run = %d, want 404", status)
	}
	if status, _ := f.do("PATCH", "microvm-images/app/versions/2.0", `{"status":"ACTIVE"}`); status != 409 {
		t.Errorf("activating a failed version = %d, want 409", status)
	}
	f.backend.bootErr = nil
	if v := f.update("", "UPDATED"); v != "3.0" {
		t.Errorf("version = %s, want 3.0", v)
	}
}

func TestDeleteVersion(t *testing.T) {
	f := setup(t)
	f.image("")
	f.update("", "UPDATED")
	id := f.vm("")
	for range 2 { // idempotent
		if status, out := f.do("DELETE", "microvm-images/app/versions/2.0", ""); status != 200 || out["state"] != "DELETED" {
			t.Errorf("delete = %d %v", status, out)
		}
	}
	f.waitFor("microvms/"+id, "RUNNING")
	if left, _ := os.ReadDir(f.s.path("images")); len(left) != 1 {
		t.Errorf("%d directories left, want 1", len(left))
	}
	if status, _ := f.do("DELETE", "microvm-images/app/versions/9.0", ""); status != 404 {
		t.Errorf("deleting a version that never existed = %d, want 404", status)
	}
	if v := f.update("", "UPDATED"); v != "3.0" {
		t.Errorf("version after a delete = %s; numbers must not be used again", v)
	}
	f.do("DELETE", "microvm-images/app", "")
	if left, _ := os.ReadDir(f.s.path("images")); len(left) != 0 {
		t.Errorf("deleting the image left %v", left)
	}
}

func TestImagesFromBeforeVersions(t *testing.T) {
	f := setup(t)
	old := `{"app":{"name":"app","imageArn":"arn:x:microvm-image:app","state":"CREATED","imageVersion":"1.0","versionState":"SUCCESSFUL","createdAt":1,"updatedAt":2,"clientToken":"t","dir":"d1","spec":{"resources":[{"minimumMemoryInMiB":512}]}}}`
	c := f.s.Config
	c.Dir = t.TempDir()
	if err := os.WriteFile(filepath.Join(c.Dir, "images.json"), []byte(old), 0o600); err != nil {
		t.Fatal(err)
	}
	for range 2 { // the second time from the new format
		s, err := New(c)
		if err != nil {
			t.Fatal(err)
		}
		s.Close()
		i := s.images["app"]
		if len(i.Versions) != 1 || i.Last != 1 || !i.Versions[0].usable() || i.Versions[0].Dir != "d1" || i.Versions[0].Spec.memory() != 512 {
			t.Errorf("image = %+v", i)
		}
	}
}
