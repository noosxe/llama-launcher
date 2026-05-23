# 🐳 Llama Launcher - Docker Integration Handbook

This document outlines the technical details of the Docker integration, shell-level command translations, host path expansions, resource constraints, and container lifecycles within Llama Launcher.

---

## 🎨 Why Shell Execution?

Instead of relying on the heavy external Docker Go SDK library, Llama Launcher wraps the **standard `docker` command line interface** using the native Go `os/exec` package. This architectural decision:
1. **Reduces dependency overhead** and keeps binary sizes minimal.
2. Ensures **exact parity** with the docker CLI, utilizing the user's local configuration, credential helpers, daemon sockets, and shell environmental flags.
3. Automatically respects the system's alias systems, container network routing, and standard system paths.

---

## 🏗️ Docker Command Construction

When a model container is spun up via either the TUI or the direct CLI run command, `BuildDockerCmd` (defined in `internal/tui/docker.go`) translates configuration structures into exact command-line arguments.

### CLI Argument Map

| Config Option (`config.toml`) | Translated Docker / llama.cpp Flag | Argument Context | Description |
| :--- | :--- | :--- | :--- |
| `container_image` | `[image name]` | Positional | The Docker image target (e.g. `ghcr.io/ggerganov/llama.cpp:server`). |
| `container_name` | `--name [name]` | Docker run config | Unique name label for the container instance. |
| `model_dir` | `-v [host_dir]:/models:ro` | Volume bind-mount | Mounts host folder as **read-only** to `/models` inside the container. |
| `host_port` / `container_port` | `-p [host]:[container]` | Port forward mapping | Forwards host port to inner llama.cpp server. |
| `—` | `--gpus all` | Hardware | Grants full GPU access (requires NVIDIA Container Toolkit). |
| `—` | `--rm` | Clean-up | Deletes container instantly upon execution halt. |
| `—` | `--host 0.0.0.0` | Bind host | Instructs llama.cpp to listen on all interfaces inside the network namespace. |
| `model_file` / `model_path` | `-m /models/[file_name]` | Model target | Instructs llama.cpp server which model file to load. |
| `gpu_layers` | `--n-gpu-layers [int]` | Inference config | Number of model layers offloaded to graphics memory. |
| `context_size` | `-c [int]` | Inference config | Size of context window. |
| `threads` | `-t [int]` | System | Thread pool size assigned to CPU calculations. |
| `batch_size` | `-b [int]` | Inference config | Batch size for prompt evaluation. |
| `n_predict` | `-n [int]` | Generation | Total tokens to predict on prompt completions. |
| `chat_template` | `--chat-template [tmpl]` | Generation | Custom chat template mapping format. |
| `ctk` / `ctv` | `-ctk [key] / -ctv [val]` | System | Key/Value cache quantization settings. |
| `jinja` | `--jinja` | Template engine | Instructs parser to use Jinja formatting style (default: true). |

---

## 📦 Detached Execution Lifecycle

The core design principle of Llama Launcher is **detached execution**. Containers are fully decoupled from the lifespan of the launcher process itself.

### The Container Lifecycle Phases

```
  ┌────────────────────────────────────────────────────────┐
  │   1. SCAN (Discovers active containers via docker ps)  │
  └──────────────────────────┬─────────────────────────────┘
                             │
                             ▼
  ┌────────────────────────────────────────────────────────┐
  │   2. ATTACH (Streams logs with 'docker logs -f')       │
  └──────────────────────────┬─────────────────────────────┘
                             │
                             ▼
  ┌────────────────────────────────────────────────────────┐
  │   3. START (Triggers 'docker run -d')                  │
  └──────────────────────────┬─────────────────────────────┘
                             │
                             ▼
  ┌────────────────────────────────────────────────────────┐
  │   4. STOP (Gracefully terminates via 'docker rm -f')    │
  └────────────────────────────────────────────────────────┘
```

#### 1. Scan Phase
On TUI startup (`Init()`), the system queries the Docker daemon:
```bash
docker ps --format "{{.Names}}"
```
The output is split and loaded into an in-memory map. If any name matches a model's `container_name`, the launcher automatically transitions the model to a running state without triggering a new process.

#### 2. Attach Phase
For all discovered active containers, the launcher runs:
```bash
docker logs -f [container_name]
```
The standard output and error streams are captured, parsed, and piped asynchronously to the UI viewport logs window.

#### 3. Start Phase
When starting a stopped container, the launcher starts it in detached mode (`-d`) to ensure it stays in the background if the launcher process exits:
```bash
docker run -d --name <container_name> ...
```
After successfully running the container in the background, the attach command (`docker logs -f`) is invoked separately to bind the logs stream to the dashboard viewport.

#### 4. Stop Phase
When stopping a model, Llama Launcher stops and deletes the container immediately:
```bash
docker rm -f [container_name]
```
This forces a graceful kill on the inner server and removes the instance so the name namespace remains clean for subsequent boots.

---

## 📁 Path Expansion & Resolution

Paths in `config.toml` support home directory `~` expansion, matching typical shell utility expectations.

```go
func expandPath(pathStr string) string {
    if pathStr == "~" {
        if home, err := os.UserHomeDir(); err == nil {
            return home
        }
    } else if strings.HasPrefix(pathStr, "~/") {
        if home, err := os.UserHomeDir(); err == nil {
            return filepath.Join(home, pathStr[2:])
        }
    }
    return pathStr
}
```

Before the model directory is passed to the `-v` bind-mount flag, Llama Launcher:
1. Expands the `~` prefix using the user's resolved home folder path.
2. Converts the path to an absolute path via `filepath.Abs`.
This ensures that Docker can correctly map host folder structures to `/models` without returning runtime volume format exceptions.
