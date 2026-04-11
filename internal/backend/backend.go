package backend

import (
	"context"
	"fmt"

	"github.com/yongjusong/ClusterKit/internal/model"
)

type Backend interface {
	Submit(ctx context.Context, workload model.Workload) (model.RunRecord, error)
	Status(ctx context.Context, id string) (model.RunRecord, error)
}

type Registry struct {
	backends map[string]Backend
}

func NewRegistry() *Registry {
	return &Registry{backends: map[string]Backend{}}
}

func (r *Registry) Register(name string, backend Backend) {
	r.backends[name] = backend
}

func (r *Registry) Resolve(name string) (Backend, error) {
	backend, ok := r.backends[name]
	if !ok {
		return nil, fmt.Errorf("unknown backend %q", name)
	}
	return backend, nil
}
