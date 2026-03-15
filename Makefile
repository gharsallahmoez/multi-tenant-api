VERSION=1.0.0

APP_NAME=multi-tenant-api
SERVER_PATH=./cmd/api
BINARY_NAME=api
DOCKER_IMAGE_TAG=gharsallahmoez/multi-tenant-api
DOCKER_PORT=8080

# Go params
GOCMD=go
GOBUILD=$(GOCMD) build
GOCLEAN=$(GOCMD) clean
GOTEST=$(GOCMD) test
GOGET=$(GOCMD) get
GOINSTALL=$(GOCMD) install
GORUN=$(GOCMD) run
GOVET=$(GOCMD) vet
GOFMT=$(GOCMD) fmt
GOMOD=$(GOCMD) mod

.PHONY: init tidy run build tool-lint tool-swag tool-mock lint govulncheck mock test test-e2e test-race test-coverage clean clean-test-cache clean-mod-cache docker-build docker-run

init:
	$(GOMOD) download

tidy:
	$(GOMOD) tidy

run:
	$(GORUN) $(SERVER_PATH)

build:
	$(GOBUILD) -o ./bin/$(BINARY_NAME) -v $(SERVER_PATH)

# Tools
tool-lint:
	$(GOINSTALL) github.com/golangci/golangci-lint/cmd/golangci-lint@latest

tool-swag:
	$(GOINSTALL) github.com/swaggo/swag/cmd/swag@latest

tool-mock:
	$(GOINSTALL) github.com/vektra/mockery/v2@latest

# Lint
lint:
	golangci-lint run ./...

# Vulnerability check
govulncheck:
	@command -v govulncheck > /dev/null || $(GOINSTALL) golang.org/x/vuln/cmd/govulncheck@latest
	govulncheck ./...

# Generate mock
mock:
	mockery

# Testing
test:
	$(GOTEST) -v ./internal/...

test-e2e:
	$(GOTEST) -v -tags=e2e ./e2e/...

test-race:
	$(GOTEST) --race -v ./...

test-coverage:
	$(GOTEST) -v -coverprofile=cover.out $$(find ./internal -type d -not -path "*/mocks*" -not -path "./internal")
	go tool cover -func=cover.out

# Cleanup
clean:
	$(GOCLEAN)
	rm -rf bin/ cover.out cover.out.tmp

clean-test-cache:
	$(GOCLEAN) -testcache

clean-mod-cache:
	$(GOCLEAN) -modcache

# Docker
docker-build:
	docker build -t $(DOCKER_IMAGE_TAG) .

docker-run:
	docker run -p $(DOCKER_PORT):$(DOCKER_PORT) $(DOCKER_IMAGE_TAG)
