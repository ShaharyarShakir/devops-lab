package microvm

import (
	"context"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestTicks(t *testing.T) {
	got := ticks([]byte("[    0.1] boot tick 9\r\ntick 1\r\ntick 2\ntick x\ntick 3"))
	if want := []int{1, 2, 3}; !slices.Equal(got, want) {
		t.Errorf("ticks = %v, want %v", got, want)
	}
}

func TestSnapshotCalls(t *testing.T) {
	socket := filepath.Join(t.TempDir(), "s")
	l, err := net.Listen("unix", socket)
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	srv := &http.Server{Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		got = append(got, r.Method+" "+r.URL.Path+" "+string(body))
		if r.URL.Path == "/snapshot/create" {
			http.Error(w, "disk full", http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})}
	go func() { _ = srv.Serve(l) }()
	defer srv.Close()

	err = (&VM{api: newAPI(socket)}).Snapshot(context.Background(), "state", "memory")
	if err == nil || !strings.Contains(err.Error(), "disk full") {
		t.Errorf("Snapshot error = %v, want the Firecracker message", err)
	}
	want := []string{
		`PATCH /vm {"state":"Paused"}`,
		`PUT /snapshot/create {"mem_file_path":"memory","snapshot_path":"state","snapshot_type":"Full"}`,
	}
	if !slices.Equal(got, want) {
		t.Errorf("calls = %q, want %q", got, want)
	}
}

func TestGuestConfig(t *testing.T) {
	got, err := guestConfig([]byte(`{"Entrypoint":["node"],"Cmd":["app.js"],"Env":["A=image","B=image"],"WorkingDir":"/app","User":"node"}`),
		map[string]string{"A": "request", "C": "request"})
	want := `{"args":["node","app.js"],"env":["B=image","A=request","C=request"],"dir":"/app","user":"node"}`
	if err != nil || string(got) != want {
		t.Errorf("guestConfig = %s, %v; want %s", got, err, want)
	}
	if _, err := guestConfig([]byte(`{"Env":["A=1"]}`), nil); err == nil || !strings.Contains(err.Error(), "add CMD") {
		t.Errorf("error = %v, want one that says to add CMD", err)
	}
}
