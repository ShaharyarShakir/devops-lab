package guest

import (
	"errors"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

func TestConnect(t *testing.T) {
	host, agent := net.Pipe()
	app, appEnd := net.Pipe()
	go (&Handler{Dial: func(port int) (net.Conn, error) {
		if port != 8080 {
			return nil, errors.New("refused")
		}
		return app, nil
	}}).Serve(agent)
	if err := Connect(host, 8080); err != nil {
		t.Fatal(err)
	}
	go func() { _, _ = appEnd.Write([]byte("hello")) }()
	got := make([]byte, 5)
	if _, err := io.ReadFull(host, got); err != nil || string(got) != "hello" {
		t.Errorf("read %q, %v; want the application's bytes", got, err)
	}
}

func TestErrorsReachTheHost(t *testing.T) {
	h := &Handler{
		Dial:     func(int) (net.Conn, error) { return nil, errors.New("refused") },
		SetClock: func(time.Time) error { return errors.New("not permitted") },
	}
	for want, ask := range map[string]func(net.Conn) error{
		"nothing listens on port 9": func(c net.Conn) error { return Connect(c, 9) },
		"not permitted":             func(c net.Conn) error { return SetClock(c, time.Now()) },
		"unknown command":           func(c net.Conn) error { return request(c, "HELLO") },
	} {
		host, agent := net.Pipe()
		go h.Serve(agent)
		if err := ask(host); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("error = %v, want %q", err, want)
		}
	}
}

func TestSetClock(t *testing.T) {
	host, agent := net.Pipe()
	var got time.Time
	go (&Handler{SetClock: func(t time.Time) error { got = t; return nil }}).Serve(agent)
	want := time.Unix(1800000000, 5)
	if err := SetClock(host, want); err != nil || !got.Equal(want) {
		t.Errorf("clock = %v, %v; want %v", got, err, want)
	}
}

func TestSetClockWaitsForHeldConnections(t *testing.T) {
	h := &Handler{SetClock: func(time.Time) error { return nil }}
	held, agent := net.Pipe()
	go h.Serve(agent)
	if err := Hold(held); err != nil {
		t.Fatal(err)
	}
	host, agent := net.Pipe()
	go h.Serve(agent)
	done := make(chan error, 1)
	go func() { done <- SetClock(host, time.Now()) }()
	select {
	case err := <-done:
		t.Fatalf("SetClock = %v while a connection is held; want it to wait", err)
	case <-time.After(50 * time.Millisecond):
	}
	held.Close()
	if err := <-done; err != nil {
		t.Error(err)
	}
}
