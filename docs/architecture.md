# 🏗️ Llama Launcher - Architecture & Lifecycle

This document explains the overarching system architecture, control flow, concurrency models, and state machine of Llama Launcher.

---

## 🗺️ System Overview

Llama Launcher bridges the gap between the command line and isolated Docker containers running local LLMs with `llama.cpp`. The application utilizes a layered design:

```
┌────────────────────────────────────────────────────────┐
│                      Cobra CLI                         │
│   (Parses arguments, validates config, executes sub)   │
└───────────┬────────────────────────────────────────────┘
            │
            ▼ (Subcommand: "tui")
┌────────────────────────────────────────────────────────┐
│                  Bubble Tea TUI                        │
│   (Controls the user interface, renders views, polls)  │
└───────────┬───────────────────┬────────────────────────┘
            │                   │
            │ (Orchestrates)    │ (Reads streams)
            ▼                   ▼
┌───────────────────────┐   ┌────────────────────────────┐
│    Docker Daemon      │   │ Log Scanner Goroutines     │
│   (Model Containers)  │   │ (Pipes to Bubble Tea loop) │
└───────────────────────┘   └────────────────────────────┘
```

---

## 🔄 Execution & Control Flow

### 1. Initialization Phase
- The executable starts in `cmd/llama-launcher/main.go` and immediately delegates to `cli.Execute()`.
- Cobra parses the command line, determines if a persistent `--config` file is requested, and resolves it (defaulting to `$XDG_CONFIG_HOME/llama-launcher/config.toml` or `./config.toml`).
- If `tui` is called, the CLI invokes `tui.Run(cfgFile)`.

### 2. TUI Bootstrapping Phase
1. `tui.Run` loads the configuration via `config.Load`.
2. It initializes the `viewport.Model` with default dimensions.
3. It instantiates the Bubble Tea program `tea.NewProgram` passing standard inputs and enabling `tea.WithAltScreen()` and `tea.WithMouseCellMotion()`.
4. It sets the package-level global pointer `program = p`. This pointer is critical for asynchronous log streaming.
5. In `Init()`, the model:
   - Sets up window dimension notifications.
   - Enters the alt screen.
   - Polls active containers on the machine via `docker ps --format "{{.Names}}"`.
   - If a configured model is already running in Docker, it sets `container.IsRunning = true` and fires off an async log scanner (attachment phase).
   - Starts periodic hardware metrics polling.

---

## ⚡ Concurrency Model: Asynchronous Log Streaming

Because Bubble Tea's main loop runs on a single thread and processes events synchronously, standard background streams cannot block the main thread. To circumvent this, Llama Launcher uses a **goroutine-to-program messaging channel**.

### Process Attachment & Logging Pipeline

When a container starts or is discovered to be running:
1. `attachLogs` runs in a new thread wrapper commanded by Bubble Tea (`tea.Cmd`).
2. It executes `docker logs -f [container-name]`.
3. It hooks up pipes to `stdout` and `stderr`.
4. It spawns **two concurrent goroutines** (one for `stdout`, one for `stderr`) that read line-by-line using `bufio.NewScanner`.
5. For every line read, the scanner invokes `program.Send(logMsg{modelName, line})`.
6. Bubble Tea receives `logMsg` in its standard synchronous `Update` event loop, appends it to `container.LogLines` (truncating at 5000 lines), and refreshes the viewport if the model is currently selected.

```mermaid
sequenceDiagram
    autonumber
    actor User
    participant T as Bubble Tea Loop (Update/View)
    participant C as attachLogs (tea.Cmd wrapper)
    participant D as Docker subprocess (logs -f)
    participant G as Log Reader Goroutines

    User->>T: Presses [Enter] on stopped model
    T->>T: Creates Container state (IsRunning = true)
    T->>C: Spawns attachLogs Cmd
    activate C
    C->>D: Starts 'docker logs -f <container_name>'
    C->>G: Spawns ReadPipe(stdout) & ReadPipe(stderr)
    deactivate C
    activate G
    D-->>G: Logs byte stream
    loop For each scanned line
        G->>T: program.Send(logMsg)
        T->>T: Append to container.LogLines
        T->>T: updateViewport()
        T-->>User: Rendered log output
    end
    deactivate G
```

---

## ⚙️ ViewState State Machine

The interface displays five distinct operational views governed by the `ViewState` enum in `internal/tui/tui.go`:

```mermaid
stateDiagram-v2
    [*] --> MainView
    MainView --> MenuView : Esc (Open Options)
    MenuView --> MainView : Esc (Close Options)
    
    MenuView --> SettingsView : Enter on 'Settings'
    SettingsView --> MenuView : Esc (Go Back)
    SettingsView --> MainView : Enter (Save & Close)
    
    MainView --> ConfirmView : Enter on Running Model
    ConfirmView --> MainView : Enter / Y (Stops container)
    ConfirmView --> MainView : Esc / N (Cancel stop)
    
    MainView --> AlertView : Container fails / exits with error
    AlertView --> MainView : Esc / Enter / Q (Acknowledge)
```

### View States Description

1. **`MainView`**: The primary operational dashboard. Left sidebar contains navigable model lists. Center area displays streaming logs for the highlighted model. Footer shows hardware statistics.
2. **`MenuView`**: An overlay popup menu triggered by `Escape`. Contains navigation to settings or a graceful exit button.
3. **`SettingsView`**: An overlay theme selector popup. Allows selecting active terminal stylesheets (Catppuccin variants and Default Dark).
4. **`AlertView`**: Triggered automatically when a model subprocess exits with an error status. Displays the exact exit code and the last logged line.
5. **`ConfirmView`**: A defensive overlay that forces confirmation before shutting down a running inference node container.
