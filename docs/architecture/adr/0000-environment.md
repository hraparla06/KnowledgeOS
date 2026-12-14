# Phase 0 environment

Apple M4 MacBook Pro, 10 cores, 16 GB RAM, arm64, macOS 26.6.2, and 147 GiB free at inventory. Writable checkout on main at 87874b6, tracking origin/main.

Python 3.14.7, Go 1.27.4, Node 25.6.1, Docker 29.10.1 and Compose 5.8.1 are present. Docker socket access returned permission denied. Rust, Cargo, uv, Buf and FFmpeg were absent from PATH. kubectl has no current context. Ollama's client could not reach its service.

Use native toolchains for local smoke tests and test Linux arm64/amd64 separately before locking image choices. Start with a bounded CPU Compose profile. Probe native inference separately before enabling it.
