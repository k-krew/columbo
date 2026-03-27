# columbo

![Claude Assisted](https://img.shields.io/badge/Made%20with-Claude-8A2BE2?logo=anthropic)
![CI](https://github.com/k-krew/columbo/actions/workflows/release.yml/badge.svg)
![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)
![License](https://img.shields.io/badge/license-Apache%202.0-blue)

**columbo** is a read-only Kubernetes CLI that finds pods that are likely forgotten or abandoned. Instead of guessing, it calculates a **suspicion score** - the higher the score, the more likely the pod is unused, manually created, or left behind.

## Example

```bash
$ columbo

NAMESPACE     POD                         SCORE   AGE
default       nginx-debug                 125     12d
kube-system   nsenter-75l64h              75      419d
default       network-multitool           70      483d
```

```bash
$ columbo --explain

NAMESPACE     POD                         SCORE   AGE
default       nginx-debug                 125     12d

default/nginx-debug   score: 125
  - no ownerReferences (+50)
  - no Service match (+10)
  - no labels (+10)
  - namespace=default (+5)
  - debug-like name ("debug") (+15)
  - serviceAccountName=default (+5)
  - phase=Failed (+20)
  - no CPU/memory requests or limits (+10)
----------------------------------------
```

## Features

- **Suspicion scoring** — each pod is scored against 9 independent signals; only pods meeting the threshold are shown
- **Explainable results** — `--explain` shows exactly which signals fired and why
- **Pre-scoring filters** — DaemonSet and StatefulSet pods are always skipped; pods younger than `--age-threshold` and pods with an ignore annotation are excluded before scoring
- **Read-only** — columbo never modifies or deletes anything in the cluster
- **CI-friendly** — exits `0` (clean), `1` (suspicious pods found), or `2` (error); use `--quiet` for exit-code-only mode
- **Multiple output formats** — `text` (tabular) and `json`

## Installation

### Homebrew (macOS / Linux)

```bash
brew tap k-krew/tap
brew install columbo
```

### From source

```bash
git clone https://github.com/k-krew/columbo.git && cd columbo
go build -o columbo .
```

### Binary download

Grab the latest binary from [GitHub Releases](https://github.com/k-krew/columbo/releases) and place it in your `$PATH`.

## Quick Start

```bash
# Scan all namespaces with defaults (threshold 70, age > 7d)
columbo

# Limit to one namespace
columbo -n default

# Lower the threshold to catch more pods
columbo --threshold 30

# See why each pod scored the way it did
columbo --explain

# Machine-readable output
columbo -o json

# JSON with scoring breakdown
columbo -o json --explain

# CI mode — no output, exit code only
columbo -q
echo $?   # 0 = clean, 1 = suspicious pods found, 2 = error
```

## Flags

| Flag | Short | Default | Description |
|---|---|---|---|
| `--kubeconfig` | | `~/.kube/config` | Path to kubeconfig file |
| `--context` | | current context | Kubernetes context to use |
| `--namespace` | `-n` | all namespaces | Namespace to scan |
| `--threshold` | `-t` | `70` | Minimum score to report a pod |
| `--age-threshold` | `-a` | `7d` | Minimum age of pod to consider (e.g. 24h, 7d) |
| `--explain` | `-e` | `false` | Show scoring breakdown |
| `--output` | `-o` | `text` | Output format (text, json) |
| `--quiet` | `-q` | `false` | Silent mode; use exit code only |

## Contributing

Contributions are welcome! To add a new scoring signal, suggest a filter, or report a bug, please open an issue or submit a Pull Request. For major changes, please open an issue first to discuss what you would like to change.

## License

[Apache License 2.0](LICENSE)