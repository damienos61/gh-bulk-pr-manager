#  GitHub Bulk PR Manager (gh-bulk-pr)

**Manage hundreds of Pull Requests in seconds, not hours.**

`gh-bulk-pr` is a high-performance CLI tool written in **Go**, designed for maintainers and developers who need to manage large volumes of GitHub Pull Requests with precision, safety, and speed.

It is built for real-world repositories where the GitHub UI and standard CLI workflows simply do not scale.

---

## ✨ Key Features

* **⚡ High Performance** — Built in Go for near-instant execution and a low memory footprint.
* **📦 Bulk Operations** — Perform actions on dozens or hundreds of PRs at once (close, label, assign, merge).
* **🔍 Advanced Filtering** — Precisely target PRs using state, labels, authors, reviewers, approvals, and more.
* **🛡️ Safety First (Dry Run)** — Preview every destructive action before it hits the GitHub API.
* **📟 Interactive TUI** — A clean, responsive terminal interface for visual navigation and selection.
* **⚙️ Smart Repository Detection** — Automatically detects the current repository from the local `.git` context.

---

## 🛠️ Installation

### Prerequisites

* [Go](https://go.dev/doc/install) **1.20+**
* A GitHub Personal Access Token with `repo` scope

### Build from source

```bash
git clone https://github.com/yourusername/gh-bulk-pr-manager.git
cd gh-bulk-pr-manager
go mod tidy
go build -o gh-bulk-pr .
```

---

##  Usage

### 1. Authentication

Set your GitHub token as an environment variable to avoid entering it repeatedly.

**Windows (CMD)**

```cmd
set GH_BULK_TOKEN=your_token_here
```

**Linux / macOS**

```bash
export GH_BULK_TOKEN=your_token_here
```

---

### 2. Basic Commands

| Command       | Description                              | Example                                               |
| ------------- | ---------------------------------------- | ----------------------------------------------------- |
| `list`        | List Pull Requests with optional filters | `gh-bulk-pr list --repo cli/cli`                      |
| `view`        | Show detailed information for a PR       | `gh-bulk-pr view 12613 --repo cli/cli`                |
| `label`       | Add or remove labels in bulk             | `gh-bulk-pr label --add "bug" --filters "state:open"` |
| `close`       | Close multiple PRs at once               | `gh-bulk-pr close --filters "author:bot"`             |
| `merge`       | Merge multiple PRs safely                | `gh-bulk-pr merge --approved --limit 10`              |
| `interactive` | Launch the interactive TUI               | `gh-bulk-pr list -i`                                  |

---

##  Power Examples

### Filter by Labels and State

Find all open PRs with the `external` label in a specific repository:

```bash
gh-bulk-pr list --repo cli/cli --filters "label:external,state:open"
```

---

### The Safety Net (Dry Run)

Preview which PRs would be closed **without actually closing them**:

```bash
gh-bulk-pr close --repo my/repo --filters "author:bot-user" --dry-run
```

---

### Interactive Exploration

Navigate, select, and act on PRs visually using your keyboard:

```bash
gh-bulk-pr list -i
```

---

## Architecture

The project follows a clean, modular architecture for maintainability and extensibility:

```
/cmd            # CLI commands (Cobra + Viper)
/internal/api   # GitHub API wrapper (go-github)
/internal/ui    # Terminal UI (Bubble Tea + Lip Gloss)
/pkg/types      # Shared data structures
```

---

##  Contributing

Contributions are very welcome.

1. Fork the project
2. Create your feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m "Add amazing feature"`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

---

##  License

Distributed under the **MIT License**. See `LICENSE` for more information.
