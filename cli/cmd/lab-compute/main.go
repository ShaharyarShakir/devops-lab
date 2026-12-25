// Command lab-compute serves the AWS Lambda MicroVMs API with Firecracker
// microVMs. It needs /dev/kvm, rootless Podman and no root. See
// modules/compute/README.md.
package main

import (
	"context"
	"crypto/tls"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"syscall"
	"time"

	"github.com/ShaharyarShakir/devops-lab/cli/internal/lambdamicrovm"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "lab-compute:", err)
		os.Exit(1)
	}
}

func run() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	state := flag.String("state", ".lab/lambda-microvms", "directory for images, microVMs and the certificate")
	listen := flag.String("listen", "127.0.0.1:4568", "address of the API")
	endpoints := flag.String("endpoints", "127.0.0.1:4569", "address of the microVM endpoints")
	s3 := flag.String("s3", "http://127.0.0.1:4566", "S3 endpoint with the code artifacts")
	region := flag.String("region", "us-east-1", "region in ARNs")
	agent := flag.String("guest", filepath.Join(filepath.Dir(exe), "lab-guest"), "lab-guest binary, statically linked")
	memory := flag.Int("default-memory", 512, "MiB for images that do not set it; AWS uses 2048")
	maxMemory := flag.Int("max-memory", 4096, "MiB for all microVMs together")
	flag.Parse()

	kernel := os.Getenv("LAB_VMLINUX")
	if kernel == "" {
		return errors.New("LAB_VMLINUX is not set; run inside 'nix develop .#compute'")
	}
	kvm, err := os.OpenFile("/dev/kvm", os.O_RDWR, 0)
	if err != nil {
		return fmt.Errorf("open /dev/kvm: %w; enable virtualisation and add your user to the kvm group", err)
	}
	kvm.Close()
	if *agent, err = filepath.Abs(*agent); err == nil {
		_, err = os.Stat(*agent)
	}
	if err != nil {
		return fmt.Errorf("find lab-guest: %w; build it as modules/compute/README.md shows", err)
	}
	arch, ok := map[string]string{"amd64": "X86_64", "arm64": "ARM_64"}[runtime.GOARCH]
	if !ok {
		return fmt.Errorf("%s is not supported; use an x86_64 or aarch64 machine", runtime.GOARCH)
	}

	// Listen first: a second lab-compute must not touch the state of the first.
	api, err := net.Listen("tcp", *listen)
	if err != nil {
		return fmt.Errorf("%w; stop what uses the port or set -listen", err)
	}
	defer api.Close()
	ingress, err := net.Listen("tcp", *endpoints)
	if err != nil {
		return fmt.Errorf("%w; stop what uses the port or set -endpoints", err)
	}
	defer ingress.Close()

	service, err := lambdamicrovm.New(lambdamicrovm.Config{
		Dir: *state, S3: *s3, Region: *region, Arch: arch, DefaultMemory: *memory, MaxMemory: *maxMemory,
		EndpointPort: ingress.Addr().(*net.TCPAddr).Port,
		Backend:      lambdamicrovm.Firecracker{Kernel: kernel, Agent: *agent, CPUs: runtime.NumCPU()},
	})
	if err != nil {
		return err
	}
	certFile := filepath.Join(service.Dir, "endpoint.pem")
	cert, err := lambdamicrovm.Certificate(certFile, filepath.Join(service.Dir, "endpoint.key"))
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	go service.Watch(ctx)
	servers := []*http.Server{
		{Handler: service.API(), ReadHeaderTimeout: 10 * time.Second},
		{Handler: service.Endpoints(), ReadHeaderTimeout: 10 * time.Second, TLSConfig: &tls.Config{Certificates: []tls.Certificate{cert}}},
	}
	failed := make(chan error, 2)
	go func() { failed <- servers[0].Serve(api) }()
	go func() { failed <- servers[1].ServeTLS(ingress, "", "") }()
	log.Printf("Lambda MicroVMs API: http://%s", api.Addr())
	log.Printf("microVM endpoints: https://<id>.lambda-microvm.localhost:%d, certificate %s", ingress.Addr().(*net.TCPAddr).Port, certFile)

	select {
	case err = <-failed:
	case <-ctx.Done():
		log.Print("stopping: terminating the microVMs")
	}
	stop() // a second Ctrl-C kills
	for _, s := range servers {
		_ = s.Close()
	}
	service.Close()
	return err
}
