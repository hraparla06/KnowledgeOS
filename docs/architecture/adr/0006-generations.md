# Immutable index publication

Status: Proposed · 2026-12-13

Publish validated immutable manifests through a catalog compare-and-swap.

In-place mutation reduces copying but makes mixed-generation reads harder to prevent.

Revisit segment reuse after measuring write amplification.
