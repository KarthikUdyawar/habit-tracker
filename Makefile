# Habit Tracker — developer commands.
# Run `make` or `make help` to list targets.

APP_NAME    := Habit Tracker
APP_BIN     := habit-tracker
APP_ID      := com.habittracker.app
ICON        := assets/Icon.png
BUILD_DIR   := build
VERSION     ?= 1.0.0
BUILD       ?= 1
APK_OUT     := $(BUILD_DIR)/Habit_Tracker-$(VERSION)-$(BUILD).apk
GO          ?= go
FYNE        ?= fyne

.DEFAULT_GOAL := help
.PHONY: help deps tools run build bin fmt fmt-check vet test test-verbose cover tidy \
        md-check md-fix apk check clean db-reset

help: ## Show this help
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ {printf "  \033[36m%-14s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

deps: ## Download Go modules
	$(GO) mod download

tools: ## Install the Fyne CLI (needed for `make apk`)
	$(GO) install fyne.io/tools/cmd/fyne@latest

run: ## Run the app from source
	$(GO) run .

build: ## Compile all packages (no binary output)
	$(GO) build ./...

bin: ## Build the desktop binary into build/
	@mkdir -p $(BUILD_DIR)
	$(GO) build -o $(BUILD_DIR)/$(APP_BIN) .

fmt: ## Format all Go files
	gofmt -w .

fmt-check: ## Fail if any Go file is not gofmt-clean
	@out=$$(gofmt -l .); if [ -n "$$out" ]; then echo "Not formatted:"; echo "$$out"; exit 1; fi

vet: ## Run go vet
	$(GO) vet ./...

test: ## Run tests
	$(GO) test ./...

test-verbose: ## Run tests with verbose output
	$(GO) test -v ./...

cover: ## Run tests with coverage report
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -func=coverage.out

tidy: ## Tidy go.mod and go.sum
	$(GO) mod tidy

md-check: ## Check Markdown formatting with Prettier (via npx, no project install)
	npx --yes prettier --check "**/*.md"

md-fix: ## Format Markdown with Prettier (via npx, no project install)
	npx --yes prettier --write "**/*.md"

apk: ## Build Android APK into build/ (VERSION=x.y.z BUILD=n; needs Android SDK/NDK and make tools)
	@mkdir -p $(BUILD_DIR)
	$(FYNE) package -os android -appID $(APP_ID) -name "$(APP_NAME)" -icon $(ICON) -appVersion $(VERSION) -appBuild $(BUILD)
	@apk=$$(ls -t *.apk 2>/dev/null | head -1); \
	if [ -z "$$apk" ]; then echo "fyne wrote no .apk in the project directory; see the fyne output above"; exit 1; fi; \
	mv "$$apk" "$(APK_OUT)" && echo "Wrote $(APK_OUT)"

check: fmt-check vet test build md-check ## Run all local quality checks

clean: ## Remove build output and coverage files (keeps the database)
	rm -rf $(BUILD_DIR) coverage.out

db-reset: ## Delete the desktop database (destructive; requires CONFIRM=1)
	@if [ "$(CONFIRM)" != "1" ]; then echo "Refusing: run 'make db-reset CONFIRM=1' to delete ~/.habit-tracker/habits.db"; exit 1; fi
	rm -f "$(HOME)/.habit-tracker/habits.db" "$(HOME)/.habit-tracker/habits.db-wal" "$(HOME)/.habit-tracker/habits.db-shm"
	@echo "Deleted desktop database."
