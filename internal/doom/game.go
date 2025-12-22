package doom

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/sys"
)

// Game holds the WASM runtime and game state
type Game struct {
	runtime *Runtime

	// Exported functions
	fnCreate       api.Function
	fnTick         api.Function
	fnScreenBuffer api.Function
	fnScreenWidth  api.Function
	fnScreenHeight api.Function
	fnMalloc       api.Function
	fnFree         api.Function

	// Screen dimensions
	screenWidth  int
	screenHeight int
	_            uint32 // screenBuffer: pointer to screen buffer in WASM memory (unused)
	
	// Cached values to avoid repeated calls
	cachedCtx    context.Context
	cachedMemory api.Memory
	bufferSize   uint32 // Cached: screenWidth * screenHeight * 4

	// State
	keyboard    *KeyboardState
	sound       *SoundSystem
	startTime   time.Time
	frameReady  bool
	windowTitle string
	verbose     bool
}

// Config holds the configuration for a new game
type Config struct {
	WASMData      []byte
	IWADData      []byte
	IWADName      string
	SoundFontData []byte
	Verbose       bool
	ExtraArgs     []string
}

// NewGame creates a new DOOM game instance
func NewGame(cfg Config) (*Game, error) {
	game := &Game{
		keyboard:  NewKeyboardState(),
		startTime: time.Now(),
		verbose:   cfg.Verbose,
	}

	// Initialize sound system
	sound, err := NewSoundSystemFromData(cfg.SoundFontData, cfg.Verbose)
	if err != nil && cfg.Verbose {
		slog.Warn("sound initialization failed", "error", err)
	}
	game.sound = sound

	// Build args for DOOM
	args := []string{"doomgeneric", "-iwad", "/" + cfg.IWADName}
	args = append(args, cfg.ExtraArgs...)

	// Create the WASM runtime
	runtimeCfg := RuntimeConfig{
		WASMData: cfg.WASMData,
		IWADData: cfg.IWADData,
		IWADName: cfg.IWADName,
		Args:     args,
		Verbose:  cfg.Verbose,
	}

	runtime, err := NewRuntime(runtimeCfg, game)
	if err != nil {
		return nil, err
	}
	game.runtime = runtime

	// Get exported functions
	module := runtime.Module()
	game.fnCreate = module.ExportedFunction("doomgeneric_Create")
	game.fnTick = module.ExportedFunction("doomgeneric_Tick")
	game.fnScreenBuffer = module.ExportedFunction("DG_ScreenBuffer")
	game.fnScreenWidth = module.ExportedFunction("DG_GetScreenWidth")
	game.fnScreenHeight = module.ExportedFunction("DG_GetScreenHeight")
	game.fnMalloc = module.ExportedFunction("doom_malloc")
	game.fnFree = module.ExportedFunction("doom_free")

	if game.fnCreate == nil || game.fnTick == nil || game.fnScreenBuffer == nil {
		return nil, ErrMissingExports
	}

	// Initialize DOOM
	if err := game.initialize(args); err != nil {
		return nil, err
	}

	return game, nil
}

// initialize calls doomgeneric_Create
func (g *Game) initialize(args []string) error {
	ctx := g.runtime.Context()
	memory := g.runtime.Memory()

	// Allocate memory for argv in WASM
	argc := len(args)

	// Allocate array of pointers
	argvPtr, err := g.malloc(uint32(argc * 4))
	if err != nil {
		return err
	}

	// Allocate and write each string
	for i, arg := range args {
		strPtr, err := g.malloc(uint32(len(arg) + 1))
		if err != nil {
			return err
		}

		// Write string to WASM memory
		data, ok := memory.Read(strPtr, uint32(len(arg)+1))
		if !ok {
			return fmt.Errorf("failed to read memory for arg %d", i)
		}
		copy(data, arg)
		data[len(arg)] = 0 // null terminator

		// Write pointer to argv array
		memory.WriteUint32Le(argvPtr+uint32(i*4), strPtr)
	}

	// Call doomgeneric_Create(argc, argv)
	_, err = g.fnCreate.Call(ctx, uint64(argc), uint64(argvPtr))
	if err != nil {
		return fmt.Errorf("doomgeneric_Create failed: %w", err)
	}

	// Get screen dimensions
	if g.fnScreenWidth != nil {
		results, _ := g.fnScreenWidth.Call(ctx)
		if len(results) > 0 {
			g.screenWidth = int(results[0])
		}
	}
	if g.fnScreenHeight != nil {
		results, _ := g.fnScreenHeight.Call(ctx)
		if len(results) > 0 {
			g.screenHeight = int(results[0])
		}
	}

	// Default dimensions if not available
	if g.screenWidth == 0 {
		g.screenWidth = 320
	}
	if g.screenHeight == 0 {
		g.screenHeight = 200
	}

	// Cache context, memory, and buffer size
	g.cachedCtx = ctx
	g.cachedMemory = memory
	g.bufferSize = uint32(g.screenWidth * g.screenHeight * 4)

	if g.verbose {
		slog.Info("DOOM initialized", "width", g.screenWidth, "height", g.screenHeight)
	}

	if g.screenWidth <= 0 || g.screenHeight <= 0 {
		return ErrInvalidScreenDimensions
	}

	return nil
}

// Tick runs one game frame
func (g *Game) Tick() error {
	g.keyboard.Update()
	g.frameReady = false
	// Use cached context if available, otherwise get from runtime
	ctx := g.cachedCtx
	if ctx == nil {
		ctx = g.runtime.Context()
	}
	_, err := g.fnTick.Call(ctx)
	if err != nil {
		var exitErr *sys.ExitError
		if errors.As(err, &exitErr) && exitErr.ExitCode() == 0 {
			return ErrGameExit
		}
	}
	return err
}

// GetScreenBuffer returns the screen pixels as RGBA
func (g *Game) GetScreenBuffer() ([]byte, error) {
	// Use cached context if available, otherwise get from runtime
	ctx := g.cachedCtx
	if ctx == nil {
		ctx = g.runtime.Context()
	}
	results, err := g.fnScreenBuffer.Call(ctx)
	if err != nil {
		return nil, fmt.Errorf("screen buffer call: %w", err)
	}
	if len(results) == 0 {
		return nil, ErrNoScreenBuffer
	}

	ptr := uint32(results[0])
	// Use cached memory and buffer size if available
	memory := g.cachedMemory
	if memory == nil {
		memory = g.runtime.Memory()
	}
	bufferSize := g.bufferSize
	if bufferSize == 0 {
		bufferSize = uint32(g.screenWidth * g.screenHeight * 4)
	}
	data, ok := memory.Read(ptr, bufferSize)
	if !ok {
		return nil, ErrReadScreenBuffer
	}

	return data, nil
}

// ScreenWidth returns the screen width
func (g *Game) ScreenWidth() int {
	return g.screenWidth
}

// ScreenHeight returns the screen height
func (g *Game) ScreenHeight() int {
	return g.screenHeight
}

// FrameReady returns true if a new frame is ready
func (g *Game) FrameReady() bool {
	return g.frameReady
}

// WindowTitle returns the current window title
func (g *Game) WindowTitle() string {
	return g.windowTitle
}

// Close cleans up resources
func (g *Game) Close() error {
	if g.sound != nil {
		g.sound.Close()
	}
	return g.runtime.Close()
}

// malloc allocates memory in WASM
func (g *Game) malloc(size uint32) (uint32, error) {
	// Use cached context if available, otherwise get from runtime
	ctx := g.cachedCtx
	if ctx == nil {
		ctx = g.runtime.Context()
	}
	results, err := g.fnMalloc.Call(ctx, uint64(size))
	if err != nil {
		return 0, err
	}
	return uint32(results[0]), nil
}

// Memory helper functions

func (g *Game) readString(ptr uint32) string {
	// Use cached memory if available, otherwise get from runtime
	memory := g.cachedMemory
	if memory == nil {
		memory = g.runtime.Memory()
	}
	// Pre-allocate buffer with reasonable capacity to avoid repeated allocations
	bytes := make([]byte, 0, 256)
	for {
		b, ok := memory.ReadByte(ptr)
		if !ok || b == 0 {
			break
		}
		bytes = append(bytes, b)
		ptr++
	}
	return string(bytes)
}

func (g *Game) readBytes(ptr uint32, len uint32) []byte {
	// Use cached memory if available, otherwise get from runtime
	memory := g.cachedMemory
	if memory == nil {
		memory = g.runtime.Memory()
	}
	data, ok := memory.Read(ptr, len)
	if !ok {
		return nil
	}
	// Return a copy to avoid issues if the underlying memory changes
	// This is necessary for safety, but we can optimize by using the slice directly
	// if the caller doesn't need to modify it
	result := make([]byte, len)
	copy(result, data)
	return result
}
