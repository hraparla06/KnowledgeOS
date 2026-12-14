.PHONY: check-env test test-go test-python test-rust test-contracts test-compose compose-config

check-env:
	./scripts/check-env.sh

test: test-go test-python test-rust test-contracts

test-go:
	cd services/gateway && GOTOOLCHAIN=local go test ./...
	cd services/orchestrator && GOTOOLCHAIN=local go test ./...

test-python:
	python3 -B -m unittest discover -s tests/foundation
	cd services/worker && python3 -B -m unittest discover -s tests
	cd services/search && python3 -B -m unittest discover -s tests

test-rust:
	cd services/lexical && cargo test --offline

test-contracts:
	python3 -B -m unittest discover -s tests/contracts

compose-config:
	docker compose config --quiet

test-compose:
	python3 -B -m unittest discover -s tests/compose
