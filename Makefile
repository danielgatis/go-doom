VERSION ?= dev
LDFLAGS := -s -w -X main.version=$(VERSION)
BIN_DIR := bin

# Suppress remaining macOS deprecation warnings from CoreVideo
CGO_CFLAGS := -Wno-deprecated-declarations

GAMES := doom1 doom doomu doom2 plutonia tnt

.PHONY: all
all: $(GAMES)

.PHONY: $(GAMES)
$(GAMES): %:
	@echo "Building $@..."
	@mkdir -p $(BIN_DIR)
	@CGO_CFLAGS="$(CGO_CFLAGS)" go build -tags=$@ -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/$@ .

.PHONY: build
build: doom1

.PHONY: clean
clean:
	rm -rf $(BIN_DIR)

.PHONY: run
run: build
	./$(BIN_DIR)/doom1

.PHONY: size
size:
	@for bin in $(GAMES); do \
		if [ -f "$(BIN_DIR)/$$bin" ]; then \
			ls -lh "$(BIN_DIR)/$$bin" | awk '{print $$9 ": " $$5}'; \
		fi \
	done

.PHONY: lint
lint:
	@go tool golangci-lint run

.PHONY: lint-fix
lint-fix:
	@go tool golangci-lint run --fix

.PHONY: profile-cpu
profile-cpu: build
	@echo "Running with CPU profiling..."
	@echo "Play for a few minutes, then close the game"
	@./$(BIN_DIR)/doom1 --cpu-profile=cpu.pprof

.PHONY: profile-mem
profile-mem: build
	@echo "Running with memory profiling..."
	@echo "Play for a few minutes, then close the game"
	@./$(BIN_DIR)/doom1 --mem-profile=mem.pprof

.PHONY: profile-both
profile-both: build
	@echo "Running with CPU and memory profiling..."
	@echo "Play for a few minutes, then close the game"
	@./$(BIN_DIR)/doom1 --cpu-profile=cpu.pprof --mem-profile=mem.pprof

.PHONY: profile-view-cpu
profile-view-cpu:
	@if [ ! -f cpu.pprof ]; then \
		echo "Error: cpu.pprof not found. Run 'make profile-cpu' first."; \
		exit 1; \
	fi
	@echo "Opening CPU profile in web browser..."
	@go tool pprof -http=:8080 $(BIN_DIR)/doom1 cpu.pprof

.PHONY: profile-view-mem
profile-view-mem:
	@if [ ! -f mem.pprof ]; then \
		echo "Error: mem.pprof not found. Run 'make profile-mem' first."; \
		exit 1; \
	fi
	@echo "Opening memory profile in web browser..."
	@go tool pprof -http=:8080 $(BIN_DIR)/doom1 mem.pprof

.PHONY: profile-top-cpu
profile-top-cpu:
	@if [ ! -f cpu.pprof ]; then \
		echo "Error: cpu.pprof not found. Run 'make profile-cpu' first."; \
		exit 1; \
	fi
	@echo "Top CPU-consuming functions:"
	@go tool pprof -top $(BIN_DIR)/doom1 cpu.pprof

.PHONY: profile-top-mem
profile-top-mem:
	@if [ ! -f mem.pprof ]; then \
		echo "Error: mem.pprof not found. Run 'make profile-mem' first."; \
		exit 1; \
	fi
	@echo "Top memory-allocating functions:"
	@go tool pprof -top $(BIN_DIR)/doom1 mem.pprof

.PHONY: profile-clean
profile-clean:
	@echo "Cleaning profile files..."
	@rm -f cpu.pprof mem.pprof
	@echo "Profile files cleaned."
