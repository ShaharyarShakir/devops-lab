package lambdamicrovm

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"time"
)

// maxBody is above any valid request.
const maxBody = 1 << 20

// API serves the operations. GET /health needs no credentials.
func (s *Service) API() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		reply(w, http.StatusOK, map[string]string{"status": "ok"})
	})
	const root = "/2025-09-09/"
	route := func(pattern string, status int, f func(r *http.Request) (any, error)) {
		method, path, _ := strings.Cut(pattern, " ")
		mux.HandleFunc(method+" "+root+path, func(w http.ResponseWriter, r *http.Request) {
			// Any credentials work, but there must be some: a web page cannot
			// send this header to another origin without permission.
			if !strings.HasPrefix(r.Header.Get("Authorization"), "AWS4-") {
				replyError(w, &apiError{http.StatusForbidden, "AccessDeniedException", "the request is not signed; use an AWS SDK or the AWS CLI, with any credentials"})
				return
			}
			r.Body = http.MaxBytesReader(w, r.Body, maxBody)
			out, err := f(r)
			if err != nil {
				replyError(w, err)
				return
			}
			reply(w, status, out)
		})
	}

	route("POST microvm-images", http.StatusCreated, func(r *http.Request) (any, error) {
		var in createRequest
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return s.createImage(in)
	})
	route("GET microvm-images", http.StatusOK, func(r *http.Request) (any, error) {
		filter := r.URL.Query().Get("nameFilter")
		s.mu.Lock()
		defer s.mu.Unlock()
		items := []imageSummary{}
		for _, i := range s.images {
			if strings.Contains(i.Name, filter) {
				item := i.summary()
				item.Tags = nil // only GetMicrovmImage has them
				items = append(items, item)
			}
		}
		slices.SortFunc(items, func(a, b imageSummary) int { return strings.Compare(a.Name, b.Name) })
		return page(r, items)
	})
	route("GET microvm-images/{image}", http.StatusOK, func(r *http.Request) (any, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		i, err := s.findImage(r.PathValue("image"))
		if err != nil {
			return nil, err
		}
		return i.summary(), nil
	})
	route("PUT microvm-images/{image}", http.StatusOK, func(r *http.Request) (any, error) {
		var in updateRequest
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return s.updateImage(r.PathValue("image"), in)
	})
	route("DELETE microvm-images/{image}", http.StatusOK, func(r *http.Request) (any, error) {
		arn, err := s.deleteImage(r.PathValue("image"))
		return map[string]string{"imageIdentifier": arn, "state": deleting}, err
	})
	route("GET microvm-images/{image}/versions/{version}", http.StatusOK, func(r *http.Request) (any, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		i, err := s.findImage(r.PathValue("image"))
		if err != nil {
			return nil, err
		}
		v, err := i.version(r.PathValue("version"))
		if err != nil {
			return nil, err
		}
		return i.versionDetail(v), nil
	})
	route("GET microvm-images/{image}/versions", http.StatusOK, func(r *http.Request) (any, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		i, err := s.findImage(r.PathValue("image"))
		if err != nil {
			return nil, err
		}
		items := []versionDetail{}
		for _, v := range slices.Backward(i.Versions) {
			items = append(items, i.versionDetail(v))
		}
		return page(r, items)
	})
	route("PATCH microvm-images/{image}/versions/{version}", http.StatusOK, func(r *http.Request) (any, error) {
		var in struct {
			Status string `json:"status"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return s.setStatus(r.PathValue("image"), r.PathValue("version"), in.Status)
	})
	route("DELETE microvm-images/{image}/versions/{version}", http.StatusOK, func(r *http.Request) (any, error) {
		name := r.PathValue("version")
		arn, err := s.deleteVersion(r.PathValue("image"), name)
		return map[string]string{"imageIdentifier": arn, "imageVersion": name, "state": deleted}, err
	})
	route("GET managed-microvm-images", http.StatusOK, func(r *http.Request) (any, error) {
		return page(r, []map[string]any{{"imageArn": "arn:aws:lambda:" + s.Region + managedImage, "createdAt": 0}})
	})

	route("POST microvms", http.StatusOK, func(r *http.Request) (any, error) {
		var in runRequest
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return s.run(in)
	})
	route("GET microvms", http.StatusOK, func(r *http.Request) (any, error) {
		q := r.URL.Query()
		s.mu.Lock()
		defer s.mu.Unlock()
		arn := ""
		if id := q.Get("imageIdentifier"); id != "" {
			i, err := s.findImage(id)
			if err != nil {
				return nil, err
			}
			arn = i.Arn
		}
		items := []microvmView{}
		for _, v := range s.started {
			if (arn == "" || v.view.ImageArn == arn) && (q.Get("imageVersion") == "" || q.Get("imageVersion") == v.view.ImageVersion) {
				items = append(items, microvmView{ID: v.view.ID, State: v.view.State, ImageArn: v.view.ImageArn, ImageVersion: v.view.ImageVersion, StartedAt: v.view.StartedAt})
			}
		}
		return page(r, items)
	})
	route("GET microvms/{id}", http.StatusOK, func(r *http.Request) (any, error) {
		s.mu.Lock()
		defer s.mu.Unlock()
		v, err := s.find(r.PathValue("id"))
		if err != nil {
			return nil, err
		}
		return v.view, nil
	})
	empty := map[string]string{}
	route("DELETE microvms/{id}", http.StatusOK, func(r *http.Request) (any, error) {
		return empty, s.terminateByID(r.PathValue("id"))
	})
	route("POST microvms/{id}/suspend", http.StatusOK, func(r *http.Request) (any, error) {
		return empty, s.suspendByID(r.PathValue("id"))
	})
	route("POST microvms/{id}/resume", http.StatusOK, func(r *http.Request) (any, error) {
		return empty, s.resumeByID(r.PathValue("id"))
	})
	route("POST microvms/{id}/auth-token", http.StatusOK, func(r *http.Request) (any, error) {
		var in struct {
			Expiration int        `json:"expirationInMinutes"`
			Ports      []portSpec `json:"allowedPorts"`
		}
		if err := decode(r, &in); err != nil {
			return nil, err
		}
		return s.token(r.PathValue("id"), in.Expiration, in.Ports)
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		replyError(w, &apiError{http.StatusNotImplemented, "NotImplementedException",
			"lab-compute does not serve " + r.Method + " " + r.URL.Path + "; see modules/compute/README.md for the operations it has"})
	})
	return mux
}

func (s *Service) token(id string, minutes int, ports []portSpec) (any, error) {
	if minutes < 1 || minutes > 60 {
		return nil, invalid("expirationInMinutes must be between 1 and 60")
	}
	if len(ports) == 0 {
		return nil, invalid("allowedPorts is required")
	}
	for _, p := range ports {
		if err := p.check(); err != nil {
			return nil, err
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	v, err := s.find(id)
	if err != nil {
		return nil, err
	}
	if v.view.State == terminated || v.view.State == terminating {
		return nil, conflict("MicroVM %s is %s", id, v.view.State)
	}
	token, err := s.tokens.seal(claims{id, ports, now().Add(time.Duration(minutes) * time.Minute).Unix()})
	return map[string]any{"authToken": map[string]string{authHeader: token}}, err
}

func decode(r *http.Request, into any) error {
	err := json.NewDecoder(r.Body).Decode(into)
	if errors.Is(err, io.EOF) {
		return nil // no body: every member is missing
	}
	if err != nil {
		return invalid("the request body is not valid: %v", err)
	}
	return nil
}

// page applies maxResults and nextToken, which is the index of the next item.
func page[T any](r *http.Request, items []T) (any, error) {
	size, from := 50, 0
	q := r.URL.Query()
	var err error
	if v := q.Get("maxResults"); v != "" {
		if size, err = strconv.Atoi(v); err != nil || size < 1 || size > 50 {
			return nil, invalid("maxResults must be between 1 and 50")
		}
	}
	if v := q.Get("nextToken"); v != "" {
		if from, err = strconv.Atoi(v); err != nil || from < 0 {
			return nil, invalid("nextToken is not one that lab-compute returned")
		}
	}
	from = min(from, len(items))
	to := min(from+size, len(items))
	out := map[string]any{"items": items[from:to]}
	if to < len(items) {
		out["nextToken"] = strconv.Itoa(to)
	}
	return out, nil
}

func reply(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func replyError(w http.ResponseWriter, err error) {
	var e *apiError
	if !errors.As(err, &e) {
		log.Print(err)
		e = &apiError{http.StatusInternalServerError, "InternalServerException", err.Error()}
	}
	w.Header().Set("X-Amzn-Errortype", e.kind)
	reply(w, e.status, map[string]string{"message": e.message})
}
