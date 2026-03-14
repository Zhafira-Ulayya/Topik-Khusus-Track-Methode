.PHONY: run build test lint clean

APP_NAME=go-redis-tracker
BUILD_DIR=bin

## run: Run the application
run:
	go run cmd/server/main.go

## build: Build the application binary
build:
	@mkdir -p $(BUILD_DIR)
	go build -ldflags="-s -w" -o $(BUILD_DIR)/$(APP_NAME) cmd/server/main.go

## test: Run all tests
test:
	go test -v -race -count=1 ./...

## lint: Run linter (requires golangci-lint)
lint:
	golangci-lint run ./...

## clean: Remove build artifacts
clean:
	rm -rf $(BUILD_DIR)

## help: Show this help
help:
	@echo "Usage:"
	@sed -n 's/^##//p' ${MAKEFILE_LIST} | column -t -s ':' | sed -e 's/^/ /'
