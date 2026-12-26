//go:build linux

// Command lab-guest is the first process in a lab-compute microVM. It starts
// the application of the image and connects the host to its TCP ports.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"golang.org/x/sys/unix"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/guest"
)

func main() {
	err := run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "lab-guest:", err)
	}
	// The console is slow; let the last lines out before the machine stops.
	time.Sleep(100 * time.Millisecond)
	unix.Sync()
	_ = unix.Reboot(unix.LINUX_REBOOT_CMD_RESTART)
}

func run() error {
	for _, m := range []struct {
		source, target, kind string
		flags                uintptr
		data                 string
	}{
		{"proc", "/proc", "proc", unix.MS_NOSUID | unix.MS_NODEV | unix.MS_NOEXEC, ""},
		{"sysfs", "/sys", "sysfs", unix.MS_NOSUID | unix.MS_NODEV | unix.MS_NOEXEC, ""},
		{"devtmpfs", "/dev", "devtmpfs", unix.MS_NOSUID, "mode=0755"},
		{"devpts", "/dev/pts", "devpts", unix.MS_NOSUID | unix.MS_NOEXEC, "mode=0620,ptmxmode=0666"},
		{"tmpfs", "/dev/shm", "tmpfs", unix.MS_NOSUID | unix.MS_NODEV, "mode=1777"},
	} {
		if err := os.MkdirAll(m.target, 0o755); err != nil {
			return err
		}
		// EBUSY: the kernel has mounted /dev already.
		if err := unix.Mount(m.source, m.target, m.kind, m.flags, m.data); err != nil && !errors.Is(err, unix.EBUSY) {
			return fmt.Errorf("mount %s: %w", m.target, err)
		}
	}
	if err := loopbackUp(); err != nil {
		return fmt.Errorf("bring up lo: %w", err)
	}
	if err := names(); err != nil {
		return fmt.Errorf("set the host name: %w", err)
	}
	data, err := os.ReadFile(guest.ConfigPath)
	if err != nil {
		return err
	}
	var c guest.Config
	if err := json.Unmarshal(data, &c); err != nil {
		return err
	}
	if err := listen(); err != nil {
		return fmt.Errorf("listen on vsock: %w", err)
	}
	pid, err := start(c)
	if err != nil {
		return fmt.Errorf("start %q: %w", c.Args, err)
	}
	// The first process also reaps orphans. The machine ends with the
	// application.
	for {
		var status unix.WaitStatus
		got, err := unix.Wait4(-1, &status, 0, nil)
		if errors.Is(err, unix.EINTR) {
			continue
		}
		if err != nil {
			return err
		}
		if got == pid && status.Signaled() {
			return fmt.Errorf("the application was killed by signal %d", status.Signal())
		}
		if got == pid && status.Exited() {
			return fmt.Errorf("the application exited with status %d", status.ExitStatus())
		}
	}
}

// names does what a container runtime does. An image does not list the
// machine's own name, and looking that up would wait for a DNS server that is
// not there.
func names() error {
	const host = "microvm"
	if err := unix.Sethostname([]byte(host)); err != nil {
		return err
	}
	if err := os.MkdirAll("/etc", 0o755); err != nil {
		return err
	}
	return os.WriteFile("/etc/hosts", []byte("127.0.0.1 localhost "+host+"\n::1 localhost\n"), 0o644)
}

func loopbackUp() error {
	fd, err := unix.Socket(unix.AF_INET, unix.SOCK_DGRAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return err
	}
	defer unix.Close(fd)
	req, err := unix.NewIfreq("lo")
	if err != nil {
		return err
	}
	req.SetUint16(unix.IFF_UP | unix.IFF_RUNNING)
	return unix.IoctlIfreq(fd, unix.SIOCSIFFLAGS, req)
}

// start runs the application as the image's user.
func start(c guest.Config) (int, error) {
	if len(c.Args) == 0 {
		return 0, errors.New("the image has no ENTRYPOINT or CMD; add one to the Dockerfile")
	}
	env, path, home := c.Env, "", ""
	for _, e := range env {
		if v, ok := strings.CutPrefix(e, "PATH="); ok {
			path = v
		}
		if v, ok := strings.CutPrefix(e, "HOME="); ok {
			home = v
		}
	}
	if path == "" {
		path = "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
		env = append(env, "PATH="+path)
	}
	cred, userHome, err := credential(c.User)
	if err != nil {
		return 0, err
	}
	if home == "" {
		env = append(env, "HOME="+userHome)
	}
	dir := c.Dir
	if dir == "" {
		dir = "/"
	}
	if err := os.Chdir(dir); err != nil {
		return 0, err
	}
	os.Setenv("PATH", path)
	program, err := exec.LookPath(c.Args[0])
	if errors.Is(err, exec.ErrDot) {
		err = nil
	}
	if err != nil {
		return 0, err
	}
	if program, err = filepath.Abs(program); err != nil {
		return 0, err
	}
	// The application opens its own output files, as in a container.
	_ = os.Chmod("/dev/console", 0o622)
	null, err := os.Open(os.DevNull)
	if err != nil {
		return 0, err
	}
	defer null.Close()
	p, err := os.StartProcess(program, c.Args, &os.ProcAttr{
		Dir: dir, Env: env, Files: []*os.File{null, os.Stdout, os.Stderr},
		Sys: &syscall.SysProcAttr{Setsid: true, Credential: cred},
	})
	if err != nil {
		return 0, err
	}
	return p.Pid, nil
}

// credential resolves a Dockerfile USER: name or number, with optional group.
func credential(spec string) (*syscall.Credential, string, error) {
	if spec == "" {
		return &syscall.Credential{}, "/root", nil
	}
	name, group, hasGroup := strings.Cut(spec, ":")
	home := "/"
	uid, gid := name, "0"
	u, err := user.Lookup(name)
	if err != nil {
		u, err = user.LookupId(name)
	}
	if err == nil {
		uid, gid, home = u.Uid, u.Gid, u.HomeDir
	}
	if hasGroup {
		gid = group
		if g, err := user.LookupGroup(group); err == nil {
			gid = g.Gid
		}
	}
	uidN, err1 := strconv.ParseUint(uid, 10, 32)
	gidN, err2 := strconv.ParseUint(gid, 10, 32)
	if err1 != nil || err2 != nil {
		return nil, "", fmt.Errorf("USER %s is not in the image", spec)
	}
	return &syscall.Credential{Uid: uint32(uidN), Gid: uint32(gidN)}, home, nil
}

// listen serves the host over vsock. The socket survives a snapshot.
func listen() error {
	fd, err := unix.Socket(unix.AF_VSOCK, unix.SOCK_STREAM|unix.SOCK_CLOEXEC, 0)
	if err != nil {
		return err
	}
	if err := unix.Bind(fd, &unix.SockaddrVM{CID: unix.VMADDR_CID_ANY, Port: guest.Port}); err != nil {
		return err
	}
	if err := unix.Listen(fd, 128); err != nil {
		return err
	}
	h := &guest.Handler{
		Dial: func(port int) (net.Conn, error) {
			c, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), 5*time.Second)
			if err != nil {
				c, err = net.DialTimeout("tcp", fmt.Sprintf("[::1]:%d", port), 5*time.Second)
			}
			return c, err
		},
		// The host sets the clock after each restore.
		SetClock: func(t time.Time) error {
			if err := restartConsole(); err != nil {
				return fmt.Errorf("restart the console: %w", err)
			}
			ts := unix.NsecToTimespec(t.UnixNano())
			return unix.ClockSettime(unix.CLOCK_REALTIME, &ts)
		},
	}
	go func() {
		for {
			c, _, err := unix.Accept4(fd, unix.SOCK_CLOEXEC|unix.SOCK_NONBLOCK)
			if err != nil {
				time.Sleep(10 * time.Millisecond)
				continue
			}
			go h.Serve(vsockConn{os.NewFile(uintptr(c), "vsock"), c})
		}
	}()
	return nil
}

// restartConsole stops and starts output on the serial console. A restore loses
// the interrupt that says the port can take more, and the kernel would wait for
// it: output stops, and then the application, once the buffer is full.
func restartConsole() error {
	fd := int(os.Stdout.Fd())
	if err := unix.IoctlSetInt(fd, unix.TCXONC, unix.TCOOFF); err != nil {
		return err
	}
	return unix.IoctlSetInt(fd, unix.TCXONC, unix.TCOON)
}

// vsockConn is a net.Conn over a vsock socket, which package net lacks.
type vsockConn struct {
	*os.File
	fd int
}

func (c vsockConn) LocalAddr() net.Addr  { return &net.UnixAddr{Name: "vsock"} }
func (c vsockConn) RemoteAddr() net.Addr { return &net.UnixAddr{Name: "vsock"} }
func (c vsockConn) CloseWrite() error    { return unix.Shutdown(c.fd, unix.SHUT_WR) }
