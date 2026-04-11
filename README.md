# ClusterKit

ClusterKit is a Go-based CLI for defining, submitting, and inspecting cluster-oriented workloads through a backend-agnostic interface.

## Overview

ClusterKit v1 focuses on three core flows:

- Generate or normalize workload specs with `define`
- Submit workloads with `run`
- Inspect workload state with `status`

The initial implementation ships with a `mock` backend so command behavior, validation, and output contracts can be exercised before integrating a real cluster backend.

## Workload Spec

ClusterKit uses YAML as the primary durable interface for repeatable workloads.

```yaml
name: hello-cluster
backend: mock
profile: smoke
image: busybox:1.36
command:
  - echo
  - hello-from-clusterkit
env:
  MODE: demo
resources:
  cpu: 500m
  memory: 256Mi
```

An example spec is available at `examples/workload.yaml`.

## Getting Started

1. Clone the repository.
   ```bash
   git clone <repo-url>
   cd ClusterKit
   ```
2. Install Go 1.23 or newer.
3. Run the test suite.
   ```bash
   go test ./...
   ```
4. Try the CLI with a YAML spec.
   ```bash
   go run . define --from examples/workload.yaml
   go run . run --file examples/workload.yaml
   go run . status --id <run-id>
   ```
5. Or submit an ad hoc workload from flags.
   ```bash
   go run . run \
     --name hello-flags \
     --image busybox:1.36 \
     --arg echo \
     --arg hello-from-flags \
     --env MODE=demo
   ```

## Commands

`define`

- Creates a validated YAML workload spec from flags.
- Normalizes an existing YAML file when used with `--from`.
- Writes to stdout by default or to a file with `--output`.

`run`

- Accepts a YAML spec via `--file`, direct flags, or a mix of both.
- Normalizes all inputs into the same workload model before validation and submission.
- Supports `--output human` and `--output json`.

`status`

- Looks up a previously submitted run by `--id`.
- Supports `--output human` and `--output json`.

## Mock Backend

The mock backend persists run state to a local JSON file so `run` and `status` work across separate CLI invocations.

- Default state directory: `~/.clusterkit`
- Override for tests or local isolation: `CLUSTERKIT_STATE_DIR=/path/to/state`

## Contributing

Contributions are welcome. Please:

- Open an issue to discuss larger changes.
- Keep pull requests focused and easy to review.
- Update documentation as behavior evolves.

## License

Add your project license information here.
