IMAGE ?= universal-sonar:latest
PROJECT_DIR ?= $(PWD)

.PHONY: test build dry-run detect format format-write prettier-check prettier-write lint install-hooks up-full down-full

test:
	docker build --target test -t universal-sonar:test .

build:
	docker build -t $(IMAGE) .

detect:
	docker run --rm -v "$(PROJECT_DIR):/app:ro" $(IMAGE) detect /app

dry-run:
	docker run --rm -e DRY_RUN=true -v "$(PROJECT_DIR):/app:ro" $(IMAGE)

format:
	docker run --rm -v "$(PROJECT_DIR):/app:ro" $(IMAGE) format /app

format-write:
	docker run --rm -v "$(PROJECT_DIR):/app" $(IMAGE) format --write /app

prettier-check:
	npx --yes prettier@3 --check .

prettier-write:
	npx --yes prettier@3 --write .

lint: prettier-check test

install-hooks:
	chmod +x scripts/pre-commit.sh
	ln -sf ../../scripts/pre-commit.sh .git/hooks/pre-commit

up-full:
	docker compose -f docker/compose/full-stack.yaml up -d sonarqube

down-full:
	docker compose -f docker/compose/full-stack.yaml down

