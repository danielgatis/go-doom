package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"runtime/pprof"

	"github.com/alecthomas/kong"
	"github.com/danielgatis/go-doom/internal/app"
	"github.com/danielgatis/go-doom/internal/assets"
	"github.com/danielgatis/go-doom/internal/doom"
	"github.com/hajimehoshi/ebiten/v2"
)

var version = "dev"

var cli struct {
	WAD        string           `short:"w" type:"existingfile" help:"Path to custom WAD file"`
	SoundFont  string           `short:"f" type:"existingfile" help:"Path to custom SoundFont file"`
	Scale      int              `short:"s" default:"1" help:"Window scale factor"`
	Verbose    bool             `short:"v" help:"Show DOOM log output"`
	CPUProfile string           `help:"Write CPU profile to file"`
	MemProfile string           `help:"Write memory profile to file"`
	Version    kong.VersionFlag `short:"V" help:"Show version"`
}

func main() {
	kong.Parse(&cli,
		kong.Name("doom"),
		kong.Description("DOOM in Go"),
		kong.Vars{"version": version},
	)

	// Start CPU profiling if requested
	if cli.CPUProfile != "" {
		f, err := os.Create(cli.CPUProfile)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to create CPU profile: %v\n", err)
			os.Exit(1)
		}
		defer f.Close()
		if err := pprof.StartCPUProfile(f); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to start CPU profile: %v\n", err)
			os.Exit(1)
		}
		defer pprof.StopCPUProfile()
	}

	// Setup memory profiling if requested
	if cli.MemProfile != "" {
		defer func() {
			f, err := os.Create(cli.MemProfile)
			if err != nil {
				fmt.Fprintf(os.Stderr, "Failed to create memory profile: %v\n", err)
				return
			}
			defer f.Close()
			runtime.GC() // Get up-to-date statistics
			if err := pprof.WriteHeapProfile(f); err != nil {
				fmt.Fprintf(os.Stderr, "Failed to write memory profile: %v\n", err)
			}
		}()
	}

	var wadData []byte
	var wadName string

	if cli.WAD != "" {
		// Load custom WAD from file
		data, err := os.ReadFile(cli.WAD)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to load WAD %s: %v\n", cli.WAD, err)
			os.Exit(1)
		}
		wadData = data
		wadName = filepath.Base(cli.WAD)
	} else {
		// Use embedded WAD
		wadData = assets.WADData
		wadName = assets.WADName
	}

	// Load SoundFont
	var soundFontData []byte
	if cli.SoundFont != "" {
		data, err := os.ReadFile(cli.SoundFont)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to load SoundFont %s: %v\n", cli.SoundFont, err)
			os.Exit(1)
		}
		soundFontData = data
	} else {
		soundFontData = assets.SoundFontData
	}

	cfg := doom.Config{
		WASMData:      assets.WASMData,
		IWADData:      wadData,
		IWADName:      wadName,
		SoundFontData: soundFontData,
		Verbose:       cli.Verbose,
	}

	doomGame, err := doom.NewGame(cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create DOOM: %v\n", err)
		os.Exit(1)
	}
	defer doomGame.Close()

	game := app.New(doomGame, cli.Scale)

	ebiten.SetWindowSize(game.ScreenWidth()*game.Scale(), game.ScreenHeight()*game.Scale())
	ebiten.SetWindowTitle("DOOM")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetVsyncEnabled(true)
	ebiten.SetTPS(35) // DOOM runs at 35 ticks per second

	if err := ebiten.RunGame(game); err != nil && !errors.Is(err, doom.ErrGameExit) {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}
