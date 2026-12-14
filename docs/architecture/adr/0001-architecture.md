# Progressive service boundaries

Status: Accepted · 2026-12-13

Split gateway, catalog, orchestrator, worker and search/index along ownership boundaries.

A monolith lowers operational overhead. Starting with every planned service increases deployment and contract churn.

Split remaining responsibilities when load or isolation data justifies it.
