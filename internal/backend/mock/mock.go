package mock

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/yongjusong/ClusterKit/internal/model"
)

type Backend struct {
	statePath string
	now       func() time.Time
}

func New(stateDir string) *Backend {
	if stateDir == "" {
		stateDir = defaultStateDir()
	}
	return &Backend{
		statePath: filepath.Join(stateDir, "mock-runs.json"),
		now:       time.Now,
	}
}

func (b *Backend) Submit(_ context.Context, workload model.Workload) (model.RunRecord, error) {
	state, err := b.load()
	if err != nil {
		return model.RunRecord{}, err
	}

	id := fmt.Sprintf("mock-%d", b.now().UnixNano())
	record := model.RunRecord{
		ID:       id,
		State:    model.StatePending,
		Backend:  model.DefaultBackend,
		Message:  "accepted by mock backend",
		Workload: workload,
		Metadata: map[string]string{
			"submitted_at": b.now().UTC().Format(time.RFC3339),
		},
	}

	state[id] = record
	if err := b.save(state); err != nil {
		return model.RunRecord{}, err
	}
	return record, nil
}

func (b *Backend) Status(_ context.Context, id string) (model.RunRecord, error) {
	state, err := b.load()
	if err != nil {
		return model.RunRecord{}, err
	}
	record, ok := state[id]
	if !ok {
		return model.RunRecord{}, fmt.Errorf("run %q not found", id)
	}
	return record, nil
}

func (b *Backend) load() (map[string]model.RunRecord, error) {
	data, err := os.ReadFile(b.statePath)
	if errors.Is(err, os.ErrNotExist) {
		return map[string]model.RunRecord{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read backend state: %w", err)
	}

	var state map[string]model.RunRecord
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, fmt.Errorf("decode backend state: %w", err)
	}
	if state == nil {
		state = map[string]model.RunRecord{}
	}
	return state, nil
}

func (b *Backend) save(state map[string]model.RunRecord) error {
	if err := os.MkdirAll(filepath.Dir(b.statePath), 0o755); err != nil {
		return fmt.Errorf("create backend state dir: %w", err)
	}
	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return fmt.Errorf("encode backend state: %w", err)
	}
	if err := os.WriteFile(b.statePath, data, 0o644); err != nil {
		return fmt.Errorf("write backend state: %w", err)
	}
	return nil
}

func defaultStateDir() string {
	if dir := os.Getenv("CLUSTERKIT_STATE_DIR"); dir != "" {
		return dir
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ".clusterkit"
	}
	return filepath.Join(home, ".clusterkit")
}
