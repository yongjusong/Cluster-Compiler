package spec

import (
	"strings"
	"testing"
)

func TestLoadYAMLValidatesRequiredFields(t *testing.T) {
	_, err := LoadYAML([]byte("name: demo\ncommand: [echo, hello]\n"))
	if err == nil {
		t.Fatalf("expected validation error")
	}
	if !strings.Contains(err.Error(), "either image or executable is required") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestLoadYAMLAcceptsValidSpec(t *testing.T) {
	workload, err := LoadYAML([]byte("name: demo\nimage: busybox\ncommand: [echo, hello]\n"))
	if err != nil {
		t.Fatalf("load yaml: %v", err)
	}
	if workload.Backend != "mock" {
		t.Fatalf("expected default backend, got %q", workload.Backend)
	}
}
