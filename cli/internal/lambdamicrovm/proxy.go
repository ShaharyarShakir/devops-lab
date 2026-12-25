package lambdamicrovm

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"net/http/httputil"
	"strconv"
	"strings"
)

const (
	// endpointDomain is under localhost, which resolves to this machine.
	endpointDomain = "lambda-microvm.localhost"
	authHeader     = "X-aws-proxy-auth"
	portHeader     = "X-aws-proxy-port"
	subprotocol    = "lambda-microvms"
)

type targetKey struct{}

// target is where one request goes.
type target struct {
	machine Machine
	port    int
}

func (s *Service) newProxy() http.Handler {
	return &httputil.ReverseProxy{
		Rewrite: func(r *httputil.ProxyRequest) {
			t := r.In.Context().Value(targetKey{}).(target)
			r.Out.URL.Scheme = "http"
			r.Out.URL.Host = fmt.Sprintf("localhost:%d", t.port)
			for name := range r.Out.Header {
				if strings.HasPrefix(name, "X-Aws-Proxy-") {
					r.Out.Header.Del(name)
				}
			}
			setSubprotocols(r.Out.Header)
		},
		// No idle connections: they would not survive a suspend.
		Transport: &http.Transport{DisableKeepAlives: true, DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			t := ctx.Value(targetKey{}).(target)
			return t.machine.Dial(ctx, t.port)
		}},
		ErrorHandler: func(w http.ResponseWriter, r *http.Request, err error) {
			http.Error(w, "the application is not responding: "+err.Error(), http.StatusBadGateway)
		},
	}
}

// credentials reads the token and the port from the headers, or from the
// WebSocket subprotocols of a client that cannot set headers.
func credentials(h http.Header) (token string, port int, err error) {
	token, value := h.Get(authHeader), h.Get(portHeader)
	for _, p := range subprotocols(h) {
		if v, ok := strings.CutPrefix(p, subprotocol+".authentication."); ok && token == "" {
			token = v
		}
		if v, ok := strings.CutPrefix(p, subprotocol+".port."); ok && value == "" {
			value = v
		}
	}
	if value == "" {
		return token, defaultPort, nil
	}
	port, err = strconv.Atoi(value)
	if err != nil || port < 1 || port > 65535 {
		return "", 0, fmt.Errorf("%q is not a port", value)
	}
	return token, port, nil
}

func subprotocols(h http.Header) []string {
	var all []string
	for _, p := range strings.Split(strings.Join(h.Values("Sec-Websocket-Protocol"), ","), ",") {
		if p = strings.TrimSpace(p); p != "" {
			all = append(all, p)
		}
	}
	return all
}

// setSubprotocols leaves only the application's own.
func setSubprotocols(h http.Header) {
	var keep []string
	for _, p := range subprotocols(h) {
		if p != subprotocol && !strings.HasPrefix(p, subprotocol+".") {
			keep = append(keep, p)
		}
	}
	h.Del("Sec-Websocket-Protocol")
	if len(keep) > 0 {
		h.Set("Sec-Websocket-Protocol", strings.Join(keep, ", "))
	}
}

// Endpoints serves https://<id>.lambda-microvm.localhost.
func (s *Service) Endpoints() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host := r.Host
		if h, _, err := net.SplitHostPort(host); err == nil {
			host = h
		}
		id := strings.TrimSuffix(host, "."+endpointDomain)
		token, port, err := credentials(r.Header)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		// Before the lookup: an unknown microVM looks like a bad token.
		if err := s.tokens.open(token, id, port, now()); err != nil {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		v, m, err := s.enter(id)
		if err != nil {
			log.Printf("%s: %v", id, err)
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		defer s.leave(v)
		if m == nil {
			http.Error(w, "this microVM has the NO_INGRESS connector", http.StatusForbidden)
			return
		}
		s.proxy.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), targetKey{}, target{m, port})))
	})
}

// enter counts a request to a microVM, resuming it first when its policy
// allows. The machine is nil when the microVM takes no traffic.
func (s *Service) enter(id string) (*instance, Machine, error) {
	s.mu.Lock()
	v, err := s.find(id)
	if err != nil {
		s.mu.Unlock()
		return nil, nil, err
	}
	v.inflight++
	s.mu.Unlock()
	if v.noIngress {
		return v, nil, nil
	}
	m, err := s.awake(v)
	if err != nil {
		s.leave(v)
	}
	return v, m, err
}

func (s *Service) leave(v *instance) {
	s.mu.Lock()
	defer s.mu.Unlock()
	v.inflight--
	v.lastTraffic = now()
}

func (s *Service) awake(v *instance) (Machine, error) {
	// A suspend in progress must end before the resume.
	if s.state(v) == suspending {
		v.op.Lock()
		//lint:ignore SA2001 waiting is the point
		v.op.Unlock()
	}
	s.mu.Lock()
	state, m := v.view.State, v.machine
	s.mu.Unlock()
	if state == suspended && v.policy != nil && *v.policy.AutoResume {
		if err := s.resume(v); err != nil {
			return nil, fmt.Errorf("resuming the microVM failed: %w", err)
		}
		s.mu.Lock()
		state, m = v.view.State, v.machine
		s.mu.Unlock()
	}
	if state != running || m == nil {
		return nil, errors.New("the microVM is " + state)
	}
	return m, nil
}
