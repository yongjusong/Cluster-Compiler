package model

import "strings"

const (
	DefaultBackend = "mock"
	StatePending   = "PENDING"
)

type Workload struct {
	Name       string            `json:"name" yaml:"name"`
	Backend    string            `json:"backend,omitempty" yaml:"backend,omitempty"`
	Profile    string            `json:"profile,omitempty" yaml:"profile,omitempty"`
	Image      string            `json:"image,omitempty" yaml:"image,omitempty"`
	Executable string            `json:"executable,omitempty" yaml:"executable,omitempty"`
	Command    []string          `json:"command,omitempty" yaml:"command,omitempty"`
	Env        map[string]string `json:"env,omitempty" yaml:"env,omitempty"`
	Resources  ResourceHints     `json:"resources,omitempty" yaml:"resources,omitempty"`
}

type ResourceHints struct {
	CPU    string `json:"cpu,omitempty" yaml:"cpu,omitempty"`
	Memory string `json:"memory,omitempty" yaml:"memory,omitempty"`
}

type RunRecord struct {
	ID       string            `json:"id"`
	State    string            `json:"state"`
	Backend  string            `json:"backend"`
	Message  string            `json:"message,omitempty"`
	Workload Workload          `json:"workload"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

func (w Workload) Normalized() Workload {
	out := w
	out.Name = strings.TrimSpace(out.Name)
	out.Backend = strings.TrimSpace(out.Backend)
	out.Profile = strings.TrimSpace(out.Profile)
	out.Image = strings.TrimSpace(out.Image)
	out.Executable = strings.TrimSpace(out.Executable)
	out.Command = cleanSlice(out.Command)

	if out.Backend == "" {
		out.Backend = DefaultBackend
	}

	if len(out.Env) == 0 {
		out.Env = nil
	}

	if out.Resources == (ResourceHints{}) {
		out.Resources = ResourceHints{}
	}

	return out
}

func (w Workload) Validate() error {
	if w.Name == "" {
		return ValidationError("name is required")
	}
	if w.Image == "" && w.Executable == "" {
		return ValidationError("either image or executable is required")
	}
	if w.Image != "" && w.Executable != "" {
		return ValidationError("image and executable are mutually exclusive")
	}
	if len(w.Command) == 0 {
		return ValidationError("at least one command token is required")
	}
	return nil
}

type ValidationError string

func (e ValidationError) Error() string {
	return string(e)
}

func cleanSlice(values []string) []string {
	if len(values) == 0 {
		return nil
	}

	out := make([]string, 0, len(values))
	for _, value := range values {
		value = strings.TrimSpace(value)
		if value == "" {
			continue
		}
		out = append(out, value)
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
