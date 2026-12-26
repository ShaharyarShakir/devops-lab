// Package guest is the contract between the host and lab-guest, the first
// process in a microVM. The host reaches it over vsock, so the guest needs no
// network device and the host needs no root.
package guest

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"strings"
	"sync/atomic"
	"time"
)

const (
	// Port is the vsock port lab-guest listens on.
	Port = 1024
	// InitPath and ConfigPath are where the image build puts the agent.
	InitPath   = "/.lab-guest/init"
	ConfigPath = "/.lab-guest/config.json"
)

// holdTimeout is how long a restored guest may take to drop its connections.
const holdTimeout = 5 * time.Second

// Config is how lab-guest starts the application: the image's own settings.
type Config struct {
	Args []string `json:"args"`
	Env  []string `json:"env"`
	Dir  string   `json:"dir"`
	User string   `json:"user"`
}

// ReadLine reads up to a newline without taking bytes that follow it: the rest
// of the connection belongs to the application.
func ReadLine(r io.Reader) (string, error) {
	var line []byte
	one := make([]byte, 1)
	for len(line) < 256 {
		if _, err := io.ReadFull(r, one); err != nil {
			return "", err
		}
		if one[0] == '\n' {
			return string(line), nil
		}
		line = append(line, one[0])
	}
	return "", fmt.Errorf("line longer than %d bytes", len(line))
}

// Refused is lab-guest's answer to a command it could not carry out. Any other
// error means that the connection failed.
type Refused string

func (r Refused) Error() string { return "guest: " + string(r) }

// request sends one command and expects OK.
func request(c net.Conn, format string, args ...any) error {
	if _, err := fmt.Fprintf(c, format+"\n", args...); err != nil {
		return err
	}
	reply, err := ReadLine(c)
	if err != nil {
		return err
	}
	if reply != "OK" {
		return Refused(strings.TrimPrefix(reply, "ERR "))
	}
	return nil
}

// Connect turns a connection to lab-guest into one to a TCP port in the guest.
func Connect(c net.Conn, port int) error { return request(c, "PORT %d", port) }

// Hold marks c as a connection to keep open across a snapshot. A restored guest
// drops the connections it had, a moment after it starts to run, and new ones
// made before that are lost too, without a word to the host. The end of c tells
// the guest that this is over.
func Hold(c net.Conn) error { return request(c, "HOLD") }

// SetClock sets the guest clock. A restored guest still has the time of its
// snapshot. It answers once the held connections are gone, so after it succeeds
// new connections are safe. It can itself be lost: set a deadline and try again.
func SetClock(c net.Conn, now time.Time) error { return request(c, "CLOCK %d", now.UnixNano()) }

// Handler serves the commands on one connection.
type Handler struct {
	Dial     func(port int) (net.Conn, error)
	SetClock func(time.Time) error

	held atomic.Int32 // connections from Hold that are still open
}

// Serve answers one connection and closes it.
func (h *Handler) Serve(c net.Conn) {
	defer c.Close()
	line, err := ReadLine(c)
	if err != nil {
		return
	}
	if line == "HOLD" {
		h.held.Add(1)
		defer h.held.Add(-1)
		fmt.Fprintln(c, "OK")
		_, _ = io.Copy(io.Discard, c)
		return
	}
	var port int
	var nanos int64
	if _, err := fmt.Sscanf(line, "CLOCK %d", &nanos); err == nil {
		for start := time.Now(); h.held.Load() > 0; time.Sleep(time.Millisecond) {
			if time.Since(start) > holdTimeout {
				fmt.Fprintln(c, "ERR the connections from before the snapshot are still open")
				return
			}
		}
		if err := h.SetClock(time.Unix(0, nanos)); err != nil {
			fmt.Fprintf(c, "ERR set the clock: %v\n", err)
			return
		}
		fmt.Fprintln(c, "OK")
		return
	}
	if _, err := fmt.Sscanf(line, "PORT %d", &port); err != nil {
		fmt.Fprintln(c, "ERR unknown command")
		return
	}
	app, err := h.Dial(port)
	if err != nil {
		fmt.Fprintf(c, "ERR nothing listens on port %d\n", port)
		return
	}
	defer app.Close()
	fmt.Fprintln(c, "OK")
	Pipe(c, app)
}

type halfCloser interface{ CloseWrite() error }

// Pipe copies both ways until both sides have finished.
func Pipe(a, b net.Conn) {
	done := make(chan struct{}, 2)
	copyTo := func(dst, src net.Conn) {
		_, _ = io.Copy(dst, bufio.NewReader(src))
		if h, ok := dst.(halfCloser); ok {
			_ = h.CloseWrite()
		} else {
			_ = dst.Close()
		}
		done <- struct{}{}
	}
	go copyTo(a, b)
	go copyTo(b, a)
	<-done
	<-done
}
