# 🦙 Llama Launcher - Internal Documentation Index

Welcome to the internal developer and LLM coding agent documentation directory for **Llama Launcher**.

The files in this directory are structured specifically to be highly legible to human maintainers while facilitating precise, rapid context retrieval for LLM coding agents performing semantic searches, analysis, or refactoring.

---

## 🗺️ Documentation Directory Map

For deep dives into specific areas of the launcher, refer to these guides:

| Document | Target Audience | Primary Focus |
| :--- | :--- | :--- |
| 🏗️ [Architecture & Lifecycle](file:///home/mechsoull/Projects/llama-launcher/docs/architecture.md) | Human & LLM | App control flow, state machine, Bubble Tea TUI rendering loops, and the multithreaded log streaming goroutine architecture. |
| 🧩 [Component & Package Catalog](file:///home/mechsoull/Projects/llama-launcher/docs/components.md) | Human & LLM | Full catalog of files, configurations, themes, structures (`Config`, `Model`, `Container`, `Theme`, `Styles`), and internal utility functions. |
| 🐳 [Docker Integration Handbook](file:///home/mechsoull/Projects/llama-launcher/docs/docker_integration.md) | Human & LLM | Detailed translation of TOML settings into exact Docker CLI args, detached execution lifecycles, and volume/GPU mappings. |

---

## 🗂️ Codebase Structure Quick Reference

```
llama-launcher/
├── cmd/
│   └── llama-launcher/
│       └── main.go         # Tiny entry point invoking cli.Execute()
├── internal/
│   ├── cli/                # Command-line interface definitions via Cobra
│   │   ├── models.go       # 'list' subcommand implementation
│   │   ├── root.go         # Core Cobra configuration & root execution
│   │   ├── run.go          # Direct model running without TUI ('run' subcommand)
│   │   └── tui.go          # Entry point triggering Bubble Tea TUI
│   ├── config/             # Config loader using Viper (TOML)
│   │   └── config.go       # Cascading configurations, types, and defaults
│   └── tui/                # Charmbracelet Bubble Tea & Lip Gloss TUI
│       ├── docker.go       # Docker command builders (Run, Logs) & path expansion
│       ├── stats.go        # Host metrics collection (top, free, nvidia-smi)
│       ├── theme.go        # Lip Gloss themes & styling tokens (Catppuccin)
│       └── tui.go          # Bubble Tea Model, Update, and View definitions
├── README.md               # User-facing project documentation
└── AGENTS.md               # Git branching rules & developer workflows for AI agents
```

---

## 📚 Key Architectural Concepts

Before modifying or investigating the codebase, familiarize yourself with these core concepts:

1. **Cascading Configuration**: Any configuration option can be defined globally at the top level of `config.toml`, but can be selectively overridden by individual entries in the `[[models]]` list.
2. **Detached Execution**: The TUI runs Docker containers in daemon mode (`-d`). When the user closes the TUI, these containers stay fully active. When the TUI starts, it scans for running containers via `docker ps` and automatically re-attaches log observers.
3. **Asynchronous Log Streaming**: Log viewing uses a shared `*tea.Program` pointer to stream lines asynchronously from `docker logs -f` stdout/stderr scanners using background Go channels/goroutines directly to the Bubble Tea main thread.
