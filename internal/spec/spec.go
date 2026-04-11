package spec

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"

	"github.com/yongjusong/ClusterKit/internal/model"
)

func LoadFile(path string) (model.Workload, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return model.Workload{}, fmt.Errorf("read spec: %w", err)
	}
	return LoadYAML(data)
}

func LoadYAML(data []byte) (model.Workload, error) {
	workload, err := ParseYAML(data)
	if err != nil {
		return model.Workload{}, err
	}
	if err := workload.Validate(); err != nil {
		return model.Workload{}, fmt.Errorf("validate spec: %w", err)
	}
	return workload, nil
}

func ParseFile(path string) (model.Workload, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return model.Workload{}, fmt.Errorf("read spec: %w", err)
	}
	return ParseYAML(data)
}

func ParseYAML(data []byte) (model.Workload, error) {
	var workload model.Workload
	if err := yaml.Unmarshal(data, &workload); err != nil {
		return model.Workload{}, fmt.Errorf("parse spec: %w", err)
	}
	return workload.Normalized(), nil
}

func Marshal(workload model.Workload) ([]byte, error) {
	workload = workload.Normalized()
	if err := workload.Validate(); err != nil {
		return nil, fmt.Errorf("validate spec: %w", err)
	}
	data, err := yaml.Marshal(workload)
	if err != nil {
		return nil, fmt.Errorf("marshal spec: %w", err)
	}
	return data, nil
}
