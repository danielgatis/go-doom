package doom

import (
	"context"
	"fmt"
	"io"
	"os"
	"testing/fstest"

	"github.com/tetratelabs/wazero"
	"github.com/tetratelabs/wazero/api"
	"github.com/tetratelabs/wazero/imports/wasi_snapshot_preview1"
)

// Runtime manages the WASM runtime and module
type Runtime struct {
	ctx     context.Context
	runtime wazero.Runtime
	module  api.Module
	memory  api.Memory
}

// RuntimeConfig holds configuration for creating a runtime
type RuntimeConfig struct {
	WASMData []byte
	IWADData []byte
	IWADName string
	Args     []string
	Verbose  bool
}

// NewRuntime creates a new WASM runtime with the DOOM module
func NewRuntime(cfg RuntimeConfig, game *Game) (*Runtime, error) {
	ctx := context.Background()
	r := wazero.NewRuntime(ctx)

	// Instantiate WASI for file system access
	wasi_snapshot_preview1.MustInstantiate(ctx, r)

	// Define host functions (env module)
	if err := registerHostFunctions(ctx, r, game); err != nil {
		return nil, err
	}

	// Configure stdout/stderr
	var stdout, stderr io.Writer
	if cfg.Verbose {
		stdout = os.Stdout
		stderr = os.Stderr
	} else {
		stdout = io.Discard
		stderr = io.Discard
	}

	// Create virtual filesystem with IWAD
	memFS := fstest.MapFS{
		cfg.IWADName: &fstest.MapFile{Data: cfg.IWADData},
	}

	// Mount the virtual filesystem
	config := wazero.NewModuleConfig().
		WithStdout(stdout).
		WithStderr(stderr).
		WithArgs(cfg.Args...).
		WithFSConfig(wazero.NewFSConfig().
			WithFSMount(memFS, "/"))

	module, err := r.InstantiateWithConfig(ctx, cfg.WASMData, config)
	if err != nil {
		return nil, fmt.Errorf("instantiate WASM module: %w", err)
	}

	return &Runtime{
		ctx:     ctx,
		runtime: r,
		module:  module,
		memory:  module.Memory(),
	}, nil
}

// registerHostFunctions registers all DOOM host functions
func registerHostFunctions(ctx context.Context, r wazero.Runtime, game *Game) error {
	_, err := r.NewHostModuleBuilder("env").
		// DOOM functions
		NewFunctionBuilder().WithFunc(game.dgInit).Export("DG_Init").
		NewFunctionBuilder().WithFunc(game.dgDrawFrame).Export("DG_DrawFrame").
		NewFunctionBuilder().WithFunc(game.dgSleepMs).Export("DG_SleepMs").
		NewFunctionBuilder().WithFunc(game.dgGetTicksMs).Export("DG_GetTicksMs").
		NewFunctionBuilder().WithFunc(game.dgGetKey).Export("DG_GetKey").
		NewFunctionBuilder().WithFunc(game.dgSetWindowTitle).Export("DG_SetWindowTitle").
		NewFunctionBuilder().WithFunc(game.dgLog).Export("DG_Log").
		// Sound functions
		NewFunctionBuilder().WithFunc(game.dgInitSound).Export("DG_InitSound").
		NewFunctionBuilder().WithFunc(game.dgShutdownSound).Export("DG_ShutdownSound").
		NewFunctionBuilder().WithFunc(game.dgStartSound).Export("DG_StartSound").
		NewFunctionBuilder().WithFunc(game.dgStopSound).Export("DG_StopSound").
		NewFunctionBuilder().WithFunc(game.dgSoundIsPlaying).Export("DG_SoundIsPlaying").
		// Music functions
		NewFunctionBuilder().WithFunc(game.dgInitMusic).Export("DG_InitMusic").
		NewFunctionBuilder().WithFunc(game.dgShutdownMusic).Export("DG_ShutdownMusic").
		NewFunctionBuilder().WithFunc(game.dgSetMusicVolume).Export("DG_SetMusicVolume").
		NewFunctionBuilder().WithFunc(game.dgPauseMusic).Export("DG_PauseMusic").
		NewFunctionBuilder().WithFunc(game.dgResumeMusic).Export("DG_ResumeMusic").
		NewFunctionBuilder().WithFunc(game.dgPlayMusic).Export("DG_PlayMusic").
		NewFunctionBuilder().WithFunc(game.dgStopMusic).Export("DG_StopMusic").
		NewFunctionBuilder().WithFunc(game.dgMusicIsPlaying).Export("DG_MusicIsPlaying").
		// Libc stubs required by WASM
		NewFunctionBuilder().WithFunc(stubSystem).Export("system").
		NewFunctionBuilder().WithFunc(stubClock).Export("clock").
		Instantiate(ctx)
	if err != nil {
		return fmt.Errorf("instantiate env module: %w", err)
	}
	return nil
}

// Module returns the WASM module
func (r *Runtime) Module() api.Module {
	return r.module
}

// ExportedFunction returns an exported function by name
func (r *Runtime) ExportedFunction(name string) api.Function {
	return r.module.ExportedFunction(name)
}

// Memory returns the WASM memory
func (r *Runtime) Memory() api.Memory {
	return r.memory
}

// Context returns the runtime context
func (r *Runtime) Context() context.Context {
	return r.ctx
}

// Close cleans up the runtime
func (r *Runtime) Close() error {
	return r.runtime.Close(r.ctx)
}
