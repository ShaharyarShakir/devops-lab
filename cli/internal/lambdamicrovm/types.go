// Package lambdamicrovm serves the AWS Lambda MicroVMs API (2025-09-09) with
// real microVMs. Shapes come from the AWS service model; behaviour from the
// AWS Lambda developer guide.
package lambdamicrovm

import (
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"
)

// States of images, image versions and microVMs.
const (
	creating     = "CREATING"
	created      = "CREATED"
	createFailed = "CREATE_FAILED"
	updating     = "UPDATING"
	updated      = "UPDATED"
	updateFailed = "UPDATE_FAILED"
	deleting     = "DELETING"

	inProgress = "IN_PROGRESS"
	successful = "SUCCESSFUL"
	failed     = "FAILED"
	deleted    = "DELETED"

	active   = "ACTIVE"
	inactive = "INACTIVE"

	pending     = "PENDING"
	running     = "RUNNING"
	suspending  = "SUSPENDING"
	suspended   = "SUSPENDED"
	terminating = "TERMINATING"
	terminated  = "TERMINATED"
)

// timestamp is seconds since the epoch, as rest-json wants.
type timestamp float64

func stamp(t time.Time) timestamp {
	return timestamp(math.Round(float64(t.UnixMilli())) / 1000)
}

// apiError is an error the client sees.
type apiError struct {
	status  int
	kind    string
	message string
}

func (e *apiError) Error() string { return e.message }

func invalid(format string, a ...any) error {
	return &apiError{http.StatusBadRequest, "ValidationException", fmt.Sprintf(format, a...)}
}

func notFound(format string, a ...any) error {
	return &apiError{http.StatusNotFound, "ResourceNotFoundException", fmt.Sprintf(format, a...)}
}

func conflict(format string, a ...any) error {
	return &apiError{http.StatusConflict, "ConflictException", fmt.Sprintf(format, a...)}
}

func overQuota(format string, a ...any) error {
	return &apiError{http.StatusPaymentRequired, "ServiceQuotaExceededException", fmt.Sprintf(format, a...)}
}

// hooks says which lifecycle hooks the application serves.
type hooks struct {
	Port         int `json:"port,omitempty"`
	MicrovmHooks struct {
		Run              string `json:"run,omitempty"`
		RunTimeout       int    `json:"runTimeoutInSeconds,omitempty"`
		Resume           string `json:"resume,omitempty"`
		ResumeTimeout    int    `json:"resumeTimeoutInSeconds,omitempty"`
		Suspend          string `json:"suspend,omitempty"`
		SuspendTimeout   int    `json:"suspendTimeoutInSeconds,omitempty"`
		Terminate        string `json:"terminate,omitempty"`
		TerminateTimeout int    `json:"terminateTimeoutInSeconds,omitempty"`
	} `json:"microvmHooks,omitzero"`
	MicrovmImageHooks struct {
		Ready           string `json:"ready,omitempty"`
		ReadyTimeout    int    `json:"readyTimeoutInSeconds,omitempty"`
		Validate        string `json:"validate,omitempty"`
		ValidateTimeout int    `json:"validateTimeoutInSeconds,omitempty"`
	} `json:"microvmImageHooks,omitzero"`
}

// hook is one enabled hook. AWS does not document the default timeouts.
type hook struct {
	name    string
	port    int
	timeout time.Duration
}

func (h *hooks) get(name string) (hook, bool) {
	if h == nil {
		return hook{}, false
	}
	m, i := h.MicrovmHooks, h.MicrovmImageHooks
	state, seconds, fallback := "", 0, 30
	switch name {
	case "run":
		state, seconds = m.Run, m.RunTimeout
	case "resume":
		state, seconds = m.Resume, m.ResumeTimeout
	case "suspend":
		state, seconds = m.Suspend, m.SuspendTimeout
	case "terminate":
		state, seconds = m.Terminate, m.TerminateTimeout
	case "ready":
		state, seconds, fallback = i.Ready, i.ReadyTimeout, 60
	case "validate":
		state, seconds, fallback = i.Validate, i.ValidateTimeout, 60
	}
	if seconds == 0 {
		seconds = fallback
	}
	return hook{name, h.Port, time.Duration(seconds) * time.Second}, state == "ENABLED"
}

var (
	runtimeHooks = []string{"run", "resume", "suspend", "terminate"}
	buildHooks   = []string{"ready", "validate"}
)

func (h *hooks) check() error {
	if h == nil {
		return nil
	}
	limit := func(names []string, max time.Duration) error {
		for _, n := range names {
			k, on := h.get(n)
			if on && (h.Port < 1 || h.Port > 65535) {
				return invalid("hooks.port is required when a hook is ENABLED; set the port your application serves hooks on")
			}
			if k.timeout < time.Second || k.timeout > max {
				return invalid("the timeout of the %s hook must be between 1 and %.0f seconds", n, max.Seconds())
			}
		}
		return nil
	}
	if err := limit(runtimeHooks, time.Minute); err != nil {
		return err
	}
	return limit(buildHooks, time.Hour)
}

// spec is the build configuration of an image.
type spec struct {
	BaseImageArn     string `json:"baseImageArn"`
	BaseImageVersion string `json:"baseImageVersion,omitempty"`
	BuildRoleArn     string `json:"buildRoleArn"`
	Description      string `json:"description,omitempty"`
	CodeArtifact     struct {
		URI string `json:"uri"`
	} `json:"codeArtifact"`
	Logging           json.RawMessage `json:"logging,omitempty"`
	CPUConfigurations []cpu           `json:"cpuConfigurations,omitempty"`
	Resources         []struct {
		MinimumMemoryInMiB int `json:"minimumMemoryInMiB"`
	} `json:"resources,omitempty"`
	AdditionalOsCapabilities []string          `json:"additionalOsCapabilities,omitempty"`
	Hooks                    *hooks            `json:"hooks,omitempty"`
	EnvironmentVariables     map[string]string `json:"environmentVariables,omitempty"`
	KmsKeyIdentifier         string            `json:"kmsKeyIdentifier,omitempty"`
}

type cpu struct {
	Architecture string `json:"architecture"`
}

var (
	imageName   = regexp.MustCompile(`^[a-zA-Z0-9_-]{1,64}$`)
	roleArn     = regexp.MustCompile(`^arn:aws[a-z-]*:iam::[0-9]{12}:role/?[a-zA-Z0-9_+=,.@/-]+$`)
	artifactURI = regexp.MustCompile(`^s3://([^/\s]+)/(\S+)$`)
)

// managedImage is the only base image; AWS builds on it by name. Here the
// machine runs the lab's guest kernel and lab-guest instead.
const managedImage = ":aws:microvm-image:al2023-1"

// check validates the build configuration and fills in defaults. arch is what
// the host can run.
func (s *spec) check(arch string, defaultMemory int) error {
	if s.BaseImageArn == "" || s.BuildRoleArn == "" || s.CodeArtifact.URI == "" {
		return invalid("baseImageArn, buildRoleArn and codeArtifact.uri are required")
	}
	if !strings.HasSuffix(s.BaseImageArn, managedImage) {
		return notFound("base image %s does not exist; see list-managed-microvm-images", s.BaseImageArn)
	}
	if !roleArn.MatchString(s.BuildRoleArn) {
		return invalid("buildRoleArn is not an IAM role ARN; any well-formed one works, such as arn:aws:iam::000000000000:role/build")
	}
	if !artifactURI.MatchString(s.CodeArtifact.URI) {
		return invalid("codeArtifact.uri must look like s3://bucket/key.zip")
	}
	if len(s.CPUConfigurations) == 0 {
		s.CPUConfigurations = []cpu{{arch}}
	}
	if len(s.CPUConfigurations) != 1 || s.CPUConfigurations[0].Architecture != arch {
		return invalid("this machine only runs %s microVMs; set cpuConfigurations to architecture=%s or leave it out", arch, arch)
	}
	if len(s.Resources) == 0 {
		s.Resources = append(s.Resources, struct {
			MinimumMemoryInMiB int `json:"minimumMemoryInMiB"`
		}{defaultMemory})
	}
	switch s.Resources[0].MinimumMemoryInMiB {
	case 512, 1024, 2048, 4096, 8192:
	default:
		return invalid("resources.minimumMemoryInMiB must be 512, 1024, 2048, 4096 or 8192")
	}
	if len(s.EnvironmentVariables) > 50 {
		return invalid("environmentVariables has more than 50 entries")
	}
	for k := range s.EnvironmentVariables {
		if k == "" || strings.ContainsAny(k, "= \t\r\n\x00") {
			return invalid("environment variable name %q is not valid", k)
		}
	}
	return s.Hooks.check()
}

func (s *spec) memory() int { return s.Resources[0].MinimumMemoryInMiB }

// image is a microVM image. An update adds a version.
type image struct {
	Name      string            `json:"name"`
	Arn       string            `json:"imageArn"`
	State     string            `json:"state"`
	CreatedAt timestamp         `json:"createdAt"`
	UpdatedAt timestamp         `json:"updatedAt"`
	Tags      map[string]string `json:"tags,omitempty"`
	Last      int               `json:"last"`     // number of the newest version ever made
	Versions  []*version        `json:"versions"` // oldest first
}

// version is one build of an image. Its configuration never changes.
type version struct {
	Version     string    `json:"imageVersion"`
	State       string    `json:"state"`
	Status      string    `json:"status"` // whether new microVMs may use it
	StateReason string    `json:"stateReason,omitempty"`
	CreatedAt   timestamp `json:"createdAt"`
	UpdatedAt   timestamp `json:"updatedAt"`
	ClientToken string    `json:"clientToken,omitempty"`
	Dir         string    `json:"dir"` // under images/
	Spec        spec      `json:"spec"`
}

// storedImage also reads images.json from before images had versions.
type storedImage struct {
	image
	OldVersion string `json:"imageVersion"`
	OldState   string `json:"versionState"`
	OldReason  string `json:"stateReason"`
	OldToken   string `json:"clientToken"`
	OldDir     string `json:"dir"`
	OldSpec    spec   `json:"spec"`
}

func (o *storedImage) current() *image {
	i := o.image
	if len(i.Versions) == 0 && o.OldDir != "" {
		v := &version{Version: o.OldVersion, State: o.OldState, Status: inactive, StateReason: o.OldReason,
			CreatedAt: i.CreatedAt, UpdatedAt: i.UpdatedAt, ClientToken: o.OldToken, Dir: o.OldDir, Spec: o.OldSpec}
		if v.State == successful {
			v.Status = active
		}
		i.Last, i.Versions = 1, []*version{v}
	}
	return &i
}

// add starts a new version. AWS does not document how it numbers them.
func (i *image) add(s spec, clientToken string) *version {
	i.Last++
	t := stamp(now())
	v := &version{Version: fmt.Sprintf("%d.0", i.Last), State: inProgress, Status: inactive, CreatedAt: t, UpdatedAt: t,
		ClientToken: clientToken, Dir: newID(), Spec: s}
	i.Versions, i.UpdatedAt = append(i.Versions, v), t
	return v
}

func (i *image) version(name string) (*version, error) {
	for _, v := range i.Versions {
		if v.Version == name {
			return v, nil
		}
	}
	return nil, notFound("version %s of MicroVM image %s does not exist; see list-microvm-image-versions", name, i.Name)
}

// latest returns the newest version that ok accepts, or nil.
func (i *image) latest(ok func(*version) bool) *version {
	for _, v := range slices.Backward(i.Versions) {
		if ok(v) {
			return v
		}
	}
	return nil
}

func (v *version) usable() bool { return v.State == successful && v.Status == active }

// imageSummary is what GetMicrovmImage and ListMicrovmImages return.
type imageSummary struct {
	Arn          string            `json:"imageArn"`
	Name         string            `json:"name"`
	State        string            `json:"state"`
	LatestActive string            `json:"latestActiveImageVersion,omitempty"`
	LatestFailed string            `json:"latestFailedImageVersion,omitempty"`
	CreatedAt    timestamp         `json:"createdAt"`
	UpdatedAt    timestamp         `json:"updatedAt"`
	Tags         map[string]string `json:"tags,omitempty"`
}

func (i *image) summary() imageSummary {
	s := imageSummary{Arn: i.Arn, Name: i.Name, State: i.State, CreatedAt: i.CreatedAt, UpdatedAt: i.UpdatedAt, Tags: i.Tags}
	if v := i.latest((*version).usable); v != nil {
		s.LatestActive = v.Version
	}
	if v := i.latest(func(v *version) bool { return v.State == failed }); v != nil {
		s.LatestFailed = v.Version
	}
	return s
}

// imageDetail is what CreateMicrovmImage and UpdateMicrovmImage return.
type imageDetail struct {
	imageSummary
	spec
	Version string `json:"imageVersion"`
}

func (i *image) detail(v *version) imageDetail {
	return imageDetail{i.summary(), v.Spec, v.Version}
}

// versionDetail is what the operations on image versions return.
type versionDetail struct {
	spec
	Arn         string            `json:"imageArn"`
	Version     string            `json:"imageVersion"`
	State       string            `json:"state"`
	Status      string            `json:"status"`
	StateReason string            `json:"stateReason,omitempty"`
	CreatedAt   timestamp         `json:"createdAt"`
	UpdatedAt   timestamp         `json:"updatedAt"`
	Tags        map[string]string `json:"tags,omitempty"`
}

func (i *image) versionDetail(v *version) versionDetail {
	return versionDetail{v.Spec, i.Arn, v.Version, v.State, v.Status, v.StateReason, v.CreatedAt, v.UpdatedAt, i.Tags}
}

type idlePolicy struct {
	MaxIdle    *int  `json:"maxIdleDurationSeconds"`
	Suspended  *int  `json:"suspendedDurationSeconds"`
	AutoResume *bool `json:"autoResumeEnabled"`
}

type runRequest struct {
	ImageIdentifier  string      `json:"imageIdentifier"`
	ImageVersion     string      `json:"imageVersion"`
	ExecutionRoleArn string      `json:"executionRoleArn"`
	IdlePolicy       *idlePolicy `json:"idlePolicy"`
	RunHookPayload   string      `json:"runHookPayload"`
	MaximumDuration  *int        `json:"maximumDurationInSeconds"`
	Ingress          []string    `json:"ingressNetworkConnectors"`
	Egress           []string    `json:"egressNetworkConnectors"`
	ClientToken      string      `json:"clientToken"`
}

const maxDuration = 28800

func (r *runRequest) check() error {
	if r.ImageIdentifier == "" {
		return invalid("imageIdentifier is required")
	}
	if len(r.RunHookPayload) > 4096 {
		return invalid("runHookPayload is longer than 4096 characters")
	}
	if r.MaximumDuration == nil {
		n := maxDuration
		r.MaximumDuration = &n
	}
	if *r.MaximumDuration < 1 || *r.MaximumDuration > maxDuration {
		return invalid("maximumDurationInSeconds must be between 1 and %d", maxDuration)
	}
	if p := r.IdlePolicy; p != nil {
		if p.MaxIdle == nil || p.Suspended == nil || p.AutoResume == nil {
			return invalid("idlePolicy needs maxIdleDurationSeconds, suspendedDurationSeconds and autoResumeEnabled")
		}
		if *p.MaxIdle < 60 || *p.MaxIdle > maxDuration || *p.Suspended < 0 {
			return invalid("idlePolicy.maxIdleDurationSeconds must be between 60 and %d, and suspendedDurationSeconds at least 0", maxDuration)
		}
	}
	for _, c := range r.Ingress {
		if !strings.HasSuffix(c, ":HTTP_INGRESS") && !strings.HasSuffix(c, ":NO_INGRESS") {
			return invalid("ingress connector %s is not supported by lab-compute; use HTTP_INGRESS or NO_INGRESS", c)
		}
	}
	for _, c := range r.Egress {
		if !strings.HasSuffix(c, ":INTERNET_EGRESS") {
			return invalid("egress connector %s is not supported by lab-compute", c)
		}
	}
	return nil
}

// microvmView is what the microVM operations return. It names no egress
// connector: the guest has no way out.
type microvmView struct {
	ID               string      `json:"microvmId"`
	State            string      `json:"state"`
	Endpoint         string      `json:"endpoint,omitempty"`
	ImageArn         string      `json:"imageArn"`
	ImageVersion     string      `json:"imageVersion"`
	ExecutionRoleArn string      `json:"executionRoleArn,omitempty"`
	IdlePolicy       *idlePolicy `json:"idlePolicy,omitempty"`
	MaximumDuration  int         `json:"maximumDurationInSeconds,omitempty"`
	StartedAt        timestamp   `json:"startedAt"`
	TerminatedAt     timestamp   `json:"terminatedAt,omitempty"`
	StateReason      string      `json:"stateReason,omitempty"`
	Ingress          []string    `json:"ingressNetworkConnectors,omitempty"`
}
