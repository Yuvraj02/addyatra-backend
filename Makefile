BIN=bin/addyatra-backend
DOCKER_IMAGE?=addyatra-backend
MODULES=users auth businesses vehicles drivers routes advertisements bookings payments analytics

# Prefer PATH, then common local Go installs used on this machine.
GO ?= $(shell command -v go 2>/dev/null)
ifeq ($(strip $(GO)),)
  ifneq ($(wildcard /usr/local/go/bin/go),)
    GO := /usr/local/go/bin/go
  else ifneq ($(wildcard $(HOME)/go/bin/go),)
    GO := $(HOME)/go/bin/go
  else
    GO := go
  endif
endif
export PATH := $(dir $(GO)):$(PATH)

.PHONY: build test lint tidy run \
	db-setup migrate migrate-status migrate-hash migrate-validate \
	bootstrap-owner seed docker-build check-lines

build:
	mkdir -p bin
	go build -o $(BIN) ./cmd/server

test:
	go test ./...

lint:
	gofmt -l .
	go vet ./...
	python3 ./scripts/check_line_count.py

tidy:
	go mod tidy

run: build
	set -a && [ -f .env ] && . ./.env; set +a; ./$(BIN)

db-setup:
	./scripts/setup-db.sh

migrate:
	./scripts/migrate.sh

migrate-status:
	./scripts/migrate.sh --status

migrate-hash:
	@for m in $(MODULES); do \
		echo "==> hash $$m"; \
		atlas migrate hash --dir file://internal/modules/$$m/migrations; \
	done

migrate-validate:
	./scripts/validate-migrations.sh

bootstrap-owner:
	set -a && [ -f .env ] && . ./.env; set +a; \
	go run ./cmd/bootstrap-owner

seed:
	./scripts/seed.sh

check-lines:
	python3 ./scripts/check_line_count.py

docker-build:
	docker build -t $(DOCKER_IMAGE) .
