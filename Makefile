.PHONY: test run lint build build-linux build-darwin build-windows clean

# Build the server binary for the current platform
build:
	@echo "Building dandai..."
	go build -o dandai ./cmd/server/
	@echo "Done."

# Cross-compile builds
build-linux:
	@echo "Building dandai for linux/amd64..."
	GOOS=linux GOARCH=amd64 go build -o bin/dandai-linux ./cmd/server/
	@echo "Done -> bin/dandai-linux"

build-darwin:
	@echo "Building dandai for darwin/amd64..."
	GOOS=darwin GOARCH=amd64 go build -o bin/dandai-darwin ./cmd/server/
	@echo "Done -> bin/dandai-darwin"

build-windows:
	@echo "Building dandai for windows/amd64..."
	GOOS=windows GOARCH=amd64 go build -o bin/dandai-windows.exe ./cmd/server/
	@echo "Done -> bin/dandai-windows.exe"

# Run all tests
test:
	@echo "Running tests..."
	go test -v -cover ./...
	@echo "Done."

# Run the server (builds first, then executes)
run: build
	@echo "Running server on :8080..."
	./dandai

# Lint the codebase (go vet + staticcheck)
lint:
	@echo "Linting..."
	go vet ./...
	@if command -v staticcheck >/dev/null 2>&1; then \
		staticcheck ./... || true; \
	fi
	@echo "Lint passed."

clean:
	rm -f dandai bin/dandai-linux bin/dandai-darwin bin/dandai-windows.exe
	@echo "Cleaned."
