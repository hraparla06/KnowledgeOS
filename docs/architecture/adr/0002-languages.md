# Language ownership

Status: Accepted · 2026-12-13

Use Go for control services, Python for media and ML, Rust for lexical retrieval.

A single runtime simplifies releases but gives up the selected implementation split.

Revisit individual libraries if build or platform compatibility fails.

[ADR 0012](0012-python-data-plane.md) expands the ownership rules and defines the migration.
