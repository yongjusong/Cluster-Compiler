package mock

import (
	"context"
	"testing"
	"time"

	"github.com/yongjusong/ClusterKit/internal/model"
)

func TestSubmitAndStatus(t *testing.T) {
	backend := New(t.TempDir())
	backend.now = func() time.Time {
		return time.Unix(1700000000, 42)
	}

	workload := model.Workload{
		Name:    "demo",
		Image:   "busybox",
		Command: []string{"echo", "hello"},
	}.Normalized()

	record, err := backend.Submit(context.Background(), workload)
	if err != nil {
		t.Fatalf("submit: %v", err)
	}
	if record.ID == "" {
		t.Fatalf("expected ID")
	}

	status, err := backend.Status(context.Background(), record.ID)
	if err != nil {
		t.Fatalf("status: %v", err)
	}
	if status.Workload.Name != "demo" || status.State != model.StatePending {
		t.Fatalf("unexpected status: %+v", status)
	}
}
