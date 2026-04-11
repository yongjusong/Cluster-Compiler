package app

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/yongjusong/ClusterKit/internal/backend"
	"github.com/yongjusong/ClusterKit/internal/backend/mock"
	"github.com/yongjusong/ClusterKit/internal/model"
	"github.com/yongjusong/ClusterKit/internal/spec"
)

func Run(ctx context.Context, args []string, stdout, stderr io.Writer) int {
	registry := backend.NewRegistry()
	registry.Register(model.DefaultBackend, mock.New(os.Getenv("CLUSTERKIT_STATE_DIR")))

	if len(args) == 0 {
		writeUsage(stderr)
		return 1
	}

	switch args[0] {
	case "define":
		if err := runDefine(args[1:], stdout); err != nil {
			fmt.Fprintf(stderr, "define failed: %v\n", err)
			return 1
		}
		return 0
	case "run":
		if err := runRun(ctx, registry, args[1:], stdout); err != nil {
			fmt.Fprintf(stderr, "run failed: %v\n", err)
			return 1
		}
		return 0
	case "status":
		if err := runStatus(ctx, registry, args[1:], stdout); err != nil {
			fmt.Fprintf(stderr, "status failed: %v\n", err)
			return 1
		}
		return 0
	case "help", "-h", "--help":
		writeUsage(stdout)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command %q\n", args[0])
		writeUsage(stderr)
		return 1
	}
}

func runDefine(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("define", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	opts := newWorkloadOptions()
	var fromFile string
	var output string
	opts.bind(fs)
	fs.StringVar(&fromFile, "from", "", "Existing workload YAML to normalize")
	fs.StringVar(&output, "output", "", "Write YAML to a file instead of stdout")

	if err := fs.Parse(args); err != nil {
		return err
	}

	workload, err := workloadFromInputs(fromFile, opts)
	if err != nil {
		return err
	}

	data, err := spec.Marshal(workload)
	if err != nil {
		return err
	}

	if output != "" {
		return os.WriteFile(output, data, 0o644)
	}

	_, err = stdout.Write(data)
	return err
}

func runRun(ctx context.Context, registry *backend.Registry, args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("run", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	opts := newWorkloadOptions()
	var fromFile string
	var outputFormat string
	opts.bind(fs)
	fs.StringVar(&fromFile, "file", "", "Workload YAML spec")
	fs.StringVar(&outputFormat, "output", "human", "Output format: human or json")

	if err := fs.Parse(args); err != nil {
		return err
	}

	workload, err := workloadFromInputs(fromFile, opts)
	if err != nil {
		return err
	}

	backendClient, err := registry.Resolve(workload.Backend)
	if err != nil {
		return err
	}

	record, err := backendClient.Submit(ctx, workload)
	if err != nil {
		return err
	}

	return emit(stdout, outputFormat, record, func(w io.Writer) error {
		_, err := fmt.Fprintf(w, "Submitted workload %s to backend %s\nRun ID: %s\nState: %s\n", record.Workload.Name, record.Backend, record.ID, record.State)
		return err
	})
}

func runStatus(ctx context.Context, registry *backend.Registry, args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("status", flag.ContinueOnError)
	fs.SetOutput(io.Discard)

	var id string
	var backendName string
	var outputFormat string
	fs.StringVar(&id, "id", "", "Run identifier")
	fs.StringVar(&backendName, "backend", model.DefaultBackend, "Backend name")
	fs.StringVar(&outputFormat, "output", "human", "Output format: human or json")

	if err := fs.Parse(args); err != nil {
		return err
	}
	if strings.TrimSpace(id) == "" {
		return fmt.Errorf("id is required")
	}

	backendClient, err := registry.Resolve(strings.TrimSpace(backendName))
	if err != nil {
		return err
	}
	record, err := backendClient.Status(ctx, strings.TrimSpace(id))
	if err != nil {
		return err
	}

	return emit(stdout, outputFormat, record, func(w io.Writer) error {
		_, err := fmt.Fprintf(w, "Run ID: %s\nWorkload: %s\nBackend: %s\nState: %s\n", record.ID, record.Workload.Name, record.Backend, record.State)
		return err
	})
}

type workloadOptions struct {
	name       string
	backend    string
	profile    string
	image      string
	executable string
	cpu        string
	memory     string
	command    stringSlice
	env        stringSlice
}

func newWorkloadOptions() *workloadOptions {
	return &workloadOptions{}
}

func (o *workloadOptions) bind(fs *flag.FlagSet) {
	fs.StringVar(&o.name, "name", "", "Workload name")
	fs.StringVar(&o.backend, "backend", "", "Backend selector")
	fs.StringVar(&o.profile, "profile", "", "Execution profile")
	fs.StringVar(&o.image, "image", "", "Container image target")
	fs.StringVar(&o.executable, "exec", "", "Executable target")
	fs.StringVar(&o.cpu, "cpu", "", "CPU resource hint")
	fs.StringVar(&o.memory, "memory", "", "Memory resource hint")
	fs.Var(&o.command, "arg", "Command token, repeat to build the command")
	fs.Var(&o.env, "env", "Environment variable assignment, repeatable KEY=VALUE")
}

func workloadFromInputs(fromFile string, opts *workloadOptions) (model.Workload, error) {
	if err := opts.validate(); err != nil {
		return model.Workload{}, err
	}

	var workload model.Workload
	var err error
	if fromFile != "" {
		workload, err = spec.ParseFile(fromFile)
		if err != nil {
			return model.Workload{}, err
		}
	}

	override, err := opts.toWorkload()
	if err != nil {
		return model.Workload{}, err
	}

	workload = mergeWorkload(workload, override).Normalized()
	if err := workload.Validate(); err != nil {
		return model.Workload{}, err
	}
	return workload, nil
}

func (o *workloadOptions) validate() error {
	if strings.TrimSpace(o.image) != "" && strings.TrimSpace(o.executable) != "" {
		return fmt.Errorf("image and executable are mutually exclusive")
	}
	return nil
}

func (o *workloadOptions) toWorkload() (model.Workload, error) {
	envMap, err := parseEnv(o.env)
	if err != nil {
		return model.Workload{}, err
	}
	return model.Workload{
		Name:       o.name,
		Backend:    o.backend,
		Profile:    o.profile,
		Image:      o.image,
		Executable: o.executable,
		Command:    []string(o.command),
		Env:        envMap,
		Resources: model.ResourceHints{
			CPU:    o.cpu,
			Memory: o.memory,
		},
	}, nil
}

func mergeWorkload(base, override model.Workload) model.Workload {
	out := base
	if override.Name != "" {
		out.Name = override.Name
	}
	if override.Backend != "" {
		out.Backend = override.Backend
	}
	if override.Profile != "" {
		out.Profile = override.Profile
	}
	if override.Image != "" {
		out.Image = override.Image
		out.Executable = ""
	}
	if override.Executable != "" {
		out.Executable = override.Executable
		out.Image = ""
	}
	if len(override.Command) > 0 {
		out.Command = override.Command
	}
	if override.Env != nil {
		out.Env = override.Env
	}
	if override.Resources.CPU != "" {
		out.Resources.CPU = override.Resources.CPU
	}
	if override.Resources.Memory != "" {
		out.Resources.Memory = override.Resources.Memory
	}
	return out
}

func emit(stdout io.Writer, outputFormat string, payload any, human func(io.Writer) error) error {
	switch strings.ToLower(strings.TrimSpace(outputFormat)) {
	case "", "human":
		return human(stdout)
	case "json":
		encoder := json.NewEncoder(stdout)
		encoder.SetIndent("", "  ")
		return encoder.Encode(payload)
	default:
		return fmt.Errorf("unsupported output format %q", outputFormat)
	}
}

func parseEnv(values []string) (map[string]string, error) {
	if len(values) == 0 {
		return nil, nil
	}
	env := make(map[string]string, len(values))
	for _, value := range values {
		key, val, ok := strings.Cut(value, "=")
		if !ok || strings.TrimSpace(key) == "" {
			return nil, fmt.Errorf("invalid env assignment %q", value)
		}
		env[strings.TrimSpace(key)] = val
	}
	return env, nil
}

type stringSlice []string

func (s *stringSlice) String() string {
	return strings.Join(*s, ",")
}

func (s *stringSlice) Set(value string) error {
	*s = append(*s, value)
	return nil
}

func writeUsage(w io.Writer) {
	_, _ = fmt.Fprintln(w, "ClusterKit is a backend-agnostic cluster workload CLI.")
	_, _ = fmt.Fprintln(w, "")
	_, _ = fmt.Fprintln(w, "Usage:")
	_, _ = fmt.Fprintln(w, "  clusterkit define [--from spec.yaml] [workload flags]")
	_, _ = fmt.Fprintln(w, "  clusterkit run [--file spec.yaml] [workload flags]")
	_, _ = fmt.Fprintln(w, "  clusterkit status --id <run-id> [--backend mock]")
}
