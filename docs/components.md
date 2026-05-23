# 🧩 Llama Launcher - Component & Package Catalog

This document details the internal package layout, operational structures, command bindings, visual stylesheets, and host metrics gathering functions.

---

## 🛠️ Configuration Layer (`internal/config`)

The configuration layer uses `github.com/spf13/viper` to load TOML settings and marshal them into Go structs.

### Data Structures

#### `Config` Struct
The main configuration schema representing `config.toml` structure.
```go
type Config struct {
    ContainerImage  string  `mapstructure:"container_image"`
    Port            int     `mapstructure:"port"`
    ModelDir        string  `mapstructure:"model_dir"`
    NPredict        int     `mapstructure:"n_predict"`
    ChatTemplate    string  `mapstructure:"chat_template"`
    KVCacheQuantKey string  `mapstructure:"ctk"`
    KVCacheQuantVal string  `mapstructure:"ctv"`
    Jinja           *bool   `mapstructure:"jinja"`
    Models          []Model `mapstructure:"models"`
}
```

#### `Model` Struct
Defines an individual GGUF model container instance under `[[models]]`.
```go
type Model struct {
    Name            string   `mapstructure:"name"`
    ModelPath       string   `mapstructure:"model_path"`
    ModelFile       string   `mapstructure:"model_file"`
    ModelDir        string   `mapstructure:"model_dir"`
    ContainerName   string   `mapstructure:"container_name"`
    ContainerImage  string   `mapstructure:"container_image"`
    HostPort        int      `mapstructure:"host_port"`
    ContainerPort   int      `mapstructure:"container_port"`
    GPULayers       int      `mapstructure:"gpu_layers"`
    ContextSize     int      `mapstructure:"context_size"`
    Threads         int      `mapstructure:"threads"`
    BatchSize       int      `mapstructure:"batch_size"`
    NPredict        int      `mapstructure:"n_predict"`
    ChatTemplate    string   `mapstructure:"chat_template"`
    KVCacheQuantKey string   `mapstructure:"ctk"`
    KVCacheQuantVal string   `mapstructure:"ctv"`
    Jinja           *bool    `mapstructure:"jinja"`
    Annotations     []string `mapstructure:"annotations"`
}
```

### Core Functions
- **`Load(path string) (*Config, error)`**: Loads a config. If `path` is set, reads from that file; otherwise checks `$XDG_CONFIG_HOME/llama-launcher/config.toml` and fallback to `./config.toml` in the working directory.
- **`ConfigPath() string`**: Formats the default XDG path for the configuration file.
- **`EnsureConfig() error`**: Confirms that a configuration file actually exists.

---

## 💻 Command Line Interface (`internal/cli`)

Built on `github.com/spf13/cobra`, this layer parses inputs and executes appropriate backend subcommands.

### CLI Command Catalog

| Command | Usage | Source File | Description |
| :--- | :--- | :--- | :--- |
| `rootCmd` | `llama-launcher` | `root.go` | The base command. Prints a helper message if run without flags. |
| `listCmd` | `llama-launcher list` | `models.go` | Loads TOML, loops over model configurations, and lists name & file paths. |
| `runCmd` | `llama-launcher run [model-name]` | `run.go` | Starts a model container directly. Standard inputs/outputs are piped to terminal (blocks). |
| `tuiCmd` | `llama-launcher tui` | `tui.go` | Launches the interactive Bubble Tea dashboard. |

---

## 🖥️ Terminal User Interface (`internal/tui`)

Built on the **Bubble Tea** (MVC event loop) and **Lip Gloss** (styling stylesheet engine) libraries.

### 1. Styling & Themes (`theme.go`)
Themes define color tokens mapped into active stylesheets via `MakeStyles(Theme)`.

#### Available Themes
- **`CatppuccinMocha`**: (Dark Mode) Rich purples, blues, and dark slate.
- **`CatppuccinMacchiato`**: (Dark Mode) Warm pastel colors.
- **`CatppuccinFrappe`**: (Dark Mode) Muted desaturated pastels.
- **`CatppuccinLatte`**: (Light Mode) Sleek clean light-colored background.
- **`DefaultTheme`**: Standard terminal-esque dark layout.

#### Color Tokens Schema
```go
type Theme struct {
    Name        string          // Display Name
    Border      lipgloss.Color  // Panel borders
    Header      lipgloss.Color  // Sidebar/overlay titles
    Selected    lipgloss.Color  // Highlighted text color
    SelectedBg  lipgloss.Color  // Highlighted background color
    Dim         lipgloss.Color  // Secondary body text
    StatusBarBg lipgloss.Color  // Footer strip background
    Text        lipgloss.Color  // Primary text
    Background  lipgloss.Color  // General canvas color
    Success     lipgloss.Color  // Active items
    Error       lipgloss.Color  // Warning/Failure banners
}
```

---

### 2. Hardware Stats Polling (`stats.go`)

Metrics are updated every **2 seconds** by firing off a background Bubble Tea tick command that executes native Linux binaries.

#### Shell Polling Commands

- **CPU Utilization**:
  ```bash
  top -bn1 | grep 'Cpu(s)' | awk '{print $2 + $4}' | awk '{printf "%.1f%%", $1}'
  ```
  *Combines User Space ($2) and Kernel Space ($4) CPU time.*

- **RAM Memory**:
  ```bash
  free -h
  ```
  *Parses the second line (`Mem`) to format `Used / Total` strings.*

- **GPU Utilization & VRAM**:
  ```bash
  nvidia-smi --query-gpu=utilization.gpu,memory.used,memory.total --format=csv,noheader
  ```
  *Queries Nvidia graphics card stats. Splices values into `%` and `MiB / MiB` VRAM ratios.*

---

### 3. Dashboard Event Controller (`tui.go`)

Defines the MVC loop structures:

```go
type model struct {
    config          *config.Config
    theme           Theme
    styles          Styles
    state           ViewState
    width           int
    height          int
    selectedModel   int
    containers      map[string]*Container
    logsViewport    viewport.Model
    menuOptions     []string
    selectedMenuIdx int
    // ... operational parameters
}
```

- **`Init()`**: Scans local Docker containers using `docker ps` to determine which models are already running. If it finds one matching a preconfigured container name, it instantly invokes `attachLogs` to stream active logs.
- **`Update(Msg)`**: Listens for user inputs (navigating with `Up/Down/J/K`, toggling with `Enter`, accessing settings with `Esc`) or ticker events, processes the model mutation, and schedules rendering ticks.
- **`View()`**: Compiles the UI frame by stitching together the sidebar, log viewport, borders, overlays, and footer status bar into a single terminal string.
