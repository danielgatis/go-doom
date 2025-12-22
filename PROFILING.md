# Profiling Guide

## Quick Start (Using Make Commands)

### CPU Profiling
```bash
make profile-cpu        # Run game with CPU profiling
make profile-view-cpu   # View CPU profile in web browser
make profile-top-cpu    # Show top CPU-consuming functions
```

### Memory Profiling
```bash
make profile-mem        # Run game with memory profiling
make profile-view-mem   # View memory profile in web browser
make profile-top-mem    # Show top memory-allocating functions
```

### Both CPU and Memory
```bash
make profile-both       # Run with both CPU and memory profiling
```

### Cleanup
```bash
make profile-clean      # Remove profile files
```

## Detailed Usage

### CPU Profiling

1. **Run with CPU profiling:**
```bash
make profile-cpu
# Or manually:
./bin/doom1 --cpu-profile=cpu.pprof
```

2. **Play for a few minutes** (or until the issue appears)

3. **Analyze the profile:**
```bash
# Quick view (top functions)
make profile-top-cpu

# Web interface (recommended)
make profile-view-cpu
# Then open http://localhost:8080 in your browser

# Interactive mode
go tool pprof ./bin/doom1 cpu.pprof

# Inside pprof:
# - Type 'top' to see functions that consume the most CPU
# - Type 'top 20' to see top 20 functions
# - Type 'list FunctionName' to see annotated source code
# - Type 'web' to generate a graph (requires graphviz)
# - Type 'quit' to exit
```

### Memory Profiling

1. **Run with memory profiling:**
```bash
make profile-mem
# Or manually:
./bin/doom1 --mem-profile=mem.pprof
```

2. **Play for a few minutes**

3. **Analyze the profile:**
```bash
# Quick view (top functions)
make profile-top-mem

# Web interface (recommended)
make profile-view-mem

# Interactive mode
go tool pprof ./bin/doom1 mem.pprof

# Inside pprof:
# - Type 'top' to see functions that allocate the most memory
# - Type 'top -cum' to see cumulative allocations
# - Type 'list FunctionName' to see annotated source code
```

### Both at the same time

```bash
make profile-both
# Or manually:
./bin/doom1 --cpu-profile=cpu.pprof --mem-profile=mem.pprof
```

## Useful pprof commands

- `top` - Top 10 functions by time/allocations
- `top 20` - Top 20 functions
- `top -cum` - Sorted by cumulative time
- `list FunctionName` - Shows annotated source code
- `web` - Generates SVG graph (requires graphviz)
- `png` - Generates PNG graph
- `svg` - Generates SVG graph
- `help` - Lists all commands

## Example analysis

```bash
# View top functions
go tool pprof ./bin/doom1 cpu.pprof
(pprof) top

# View code of a specific function
(pprof) list github.com/danielgatis/go-doom/internal/app.Game.Draw

# View flame graph
go tool pprof -http=:8080 ./bin/doom1 cpu.pprof
```

## Tips

- **For performance issues:** Use CPU profiling to find hot paths
- **For memory leaks:** Use memory profiling and look for functions that keep growing
- **For both:** Run both profiles simultaneously
- **Best practice:** Profile during normal gameplay, not just at startup
- **Duration:** Run for at least 1-2 minutes to get meaningful data
