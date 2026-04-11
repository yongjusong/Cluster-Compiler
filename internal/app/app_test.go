package app

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yongjusong/ClusterKit/internal/model"
	"gopkg.in/yaml.v3"
)

func TestRunCommandFromYAML(t *testing.T) {
	stateDir := t.TempDir()
	t.Setenv("CLUSTERKIT_STATE_DIR", stateDir)

	specPath := filepath.Join(t.TempDir(), "workload.yaml")
	specData := []byte("name: demo\nimage: busybox:1.36\ncommand:\n  - echo\n  - hello\nenv:\n  MODE: test\n")
	if err := os.WriteFile(specPath, specData, 0o644); err != nil {
		t.Fatalf("write spec: %v", err)
	}

	var stdout, stderr bytes.Buffer
	exitCode := Run(context.Background(), []string{"run", "--file", specPath}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected success, got %d stderr=%s", exitCode, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Submitted workload demo") {
		t.Fatalf("unexpected stdout: %s", stdout.String())
	}
}

func TestRunCommandFromFlagsMatchesDefineYAML(t *testing.T) {
	var stdout, stderr bytes.Buffer
	exitCode := Run(context.Background(), []string{
		"define",
		"--name", "demo",
		"--image", "busybox:1.36",
		"--arg", "echo",
		"--arg", "hello",
		"--env", "MODE=test",
		"--cpu", "500m",
	}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected success, got %d stderr=%s", exitCode, stderr.String())
	}

	var workload model.Workload
	if err := yaml.Unmarshal(stdout.Bytes(), &workload); err != nil {
		t.Fatalf("unmarshal workload: %v", err)
	}

	if workload.Name != "demo" || workload.Image != "busybox:1.36" {
		t.Fatalf("unexpected workload: %+v", workload)
	}
	if strings.Join(workload.Command, " ") != "echo hello" {
		t.Fatalf("unexpected command: %+v", workload.Command)
	}
	if workload.Env["MODE"] != "test" {
		t.Fatalf("unexpected env: %+v", workload.Env)
	}
	if workload.Resources.CPU != "500m" {
		t.Fatalf("unexpected resources: %+v", workload.Resources)
	}
}

func TestStatusJSONOutput(t *testing.T) {
	stateDir := t.TempDir()
	t.Setenv("CLUSTERKIT_STATE_DIR", stateDir)

	var runStdout, runStderr bytes.Buffer
	exitCode := Run(context.Background(), []string{
		"run",
		"--name", "demo",
		"--image", "busybox",
		"--arg", "echo",
		"--arg", "hi",
		"--output", "json",
	}, &runStdout, &runStderr)
	if exitCode != 0 {
		t.Fatalf("run failed: %s", runStderr.String())
	}

	var record model.RunRecord
	if err := json.Unmarshal(runStdout.Bytes(), &record); err != nil {
		t.Fatalf("decode run record: %v", err)
	}

	var statusStdout, statusStderr bytes.Buffer
	exitCode = Run(context.Background(), []string{
		"status",
		"--id", record.ID,
		"--output", "json",
	}, &statusStdout, &statusStderr)
	if exitCode != 0 {
		t.Fatalf("status failed: %s", statusStderr.String())
	}

	var status model.RunRecord
	if err := json.Unmarshal(statusStdout.Bytes(), &status); err != nil {
		t.Fatalf("decode status: %v", err)
	}
	if status.ID != record.ID || status.Workload.Name != "demo" {
		t.Fatalf("unexpected status: %+v", status)
	}
}

func TestRunCommandMergesPartialSpecWithFlags(t *testing.T) {
	stateDir := t.TempDir()
	t.Setenv("CLUSTERKIT_STATE_DIR", stateDir)

	specPath := filepath.Join(t.TempDir(), "partial.yaml")
	specData := []byte("name: merged-demo\nbackend: mock\n")
	if err := os.WriteFile(specPath, specData, 0o644); err != nil {
		t.Fatalf("write spec: %v", err)
	}

	var stdout, stderr bytes.Buffer
	exitCode := Run(context.Background(), []string{
		"run",
		"--file", specPath,
		"--image", "busybox",
		"--arg", "echo",
		"--arg", "merged",
	}, &stdout, &stderr)
	if exitCode != 0 {
		t.Fatalf("expected success, got %d stderr=%s", exitCode, stderr.String())
	}
	if !strings.Contains(stdout.String(), "merged-demo") {
		t.Fatalf("unexpected stdout: %s", stdout.String())
	}
}

func TestRunRejectsInvalidEnv(t *testing.T) {
	var stdout, stderr bytes.Buffer
	exitCode := Run(context.Background(), []string{
		"run",
		"--name", "demo",
		"--image", "busybox",
		"--arg", "echo",
		"--env", "BROKEN",
	}, &stdout, &stderr)
	if exitCode == 0 {
		t.Fatalf("expected failure")
	}
	if !strings.Contains(stderr.String(), "invalid env") {
		t.Fatalf("unexpected stderr: %s", stderr.String())
	}
}

func TestRunRejectsConflictingTargets(t *testing.T) {
	var stdout, stderr bytes.Buffer
	exitCode := Run(context.Background(), []string{
		"run",
		"--name", "demo",
		"--image", "busybox",
		"--exec", "/bin/echo",
		"--arg", "hello",
	}, &stdout, &stderr)
	if exitCode == 0 {
		t.Fatalf("expected failure")
	}
	if !strings.Contains(stderr.String(), "mutually exclusive") {
		t.Fatalf("unexpected stderr: %s", stderr.String())
	}
}
