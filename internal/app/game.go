package app

import (
	"github.com/danielgatis/go-doom/internal/doom"
	"github.com/hajimehoshi/ebiten/v2"
)

// Game implements ebiten.Game interface
type Game struct {
	doomGame doom.GameEngine
	screen   *ebiten.Image
	scale    int
	pixels   []byte
	drawOpts *ebiten.DrawImageOptions // Reusable draw options

	// Cached values to avoid repeated function calls
	cachedWidth  int
	cachedHeight int
	lastTitle    string
}

// New creates a new game instance
func New(doomGame doom.GameEngine, scale int) *Game {
	opts := &ebiten.DrawImageOptions{}
	opts.GeoM.Scale(float64(scale), float64(scale))
	width := doomGame.ScreenWidth()
	height := doomGame.ScreenHeight()
	return &Game{
		doomGame:     doomGame,
		scale:        scale,
		pixels:       make([]byte, width*height*4),
		drawOpts:     opts,
		cachedWidth:  width,
		cachedHeight: height,
	}
}

// Update is called every tick (1/60 second)
func (g *Game) Update() error {
	if err := g.doomGame.Tick(); err != nil {
		return err
	}

	// Update cached dimensions if screen size changed
	width := g.doomGame.ScreenWidth()
	height := g.doomGame.ScreenHeight()
	if width != g.cachedWidth || height != g.cachedHeight {
		g.cachedWidth = width
		g.cachedHeight = height
		// Resize pixels buffer if needed
		newSize := width * height * 4
		if len(g.pixels) < newSize {
			g.pixels = make([]byte, newSize)
		}
	}

	// Only update window title if it changed
	title := g.doomGame.WindowTitle()
	if title != "" && title != g.lastTitle {
		ebiten.SetWindowTitle(title)
		g.lastTitle = title
	}

	return nil
}

// Draw renders the game screen
func (g *Game) Draw(screen *ebiten.Image) {
	if !g.doomGame.FrameReady() {
		return
	}

	buffer, err := g.doomGame.GetScreenBuffer()
	if err != nil {
		return
	}

	// Use cached dimensions directly - they're already updated in Update if needed
	width := g.cachedWidth
	height := g.cachedHeight

	if g.screen == nil || g.screen.Bounds().Dx() != width {
		g.screen = ebiten.NewImage(width, height)
	}

	// Convert DOOM's XRGB to RGBA
	// DOOM uses XRGB (0x00RRGGBB), we need RGBA
	// Optimized: ensure buffer lengths match, then process without bounds checks
	bufLen := len(buffer)
	pixLen := len(g.pixels)
	if bufLen > pixLen {
		bufLen = pixLen
	}

	// Process 4 bytes at a time (one pixel)
	// Optimized: ensure alignment for better cache performance
	end := bufLen &^ 3 // Same as: bufLen - (bufLen % 4), but faster

	// Unroll loop for better performance - process 4 pixels (16 bytes) at a time
	// This reduces loop overhead and improves cache locality
	const unroll = 16 // 4 pixels = 16 bytes
	unrollEnd := end &^ (unroll - 1)

	// Process in chunks of 4 pixels
	for i := 0; i < unrollEnd; i += unroll {
		// DOOM format: B G R X (little endian XRGB)
		// Process 4 pixels at once
		g.pixels[i] = buffer[i+2]   // R
		g.pixels[i+1] = buffer[i+1] // G
		g.pixels[i+2] = buffer[i]   // B
		g.pixels[i+3] = 255         // A

		g.pixels[i+4] = buffer[i+6] // R
		g.pixels[i+5] = buffer[i+5] // G
		g.pixels[i+6] = buffer[i+4] // B
		g.pixels[i+7] = 255         // A

		g.pixels[i+8] = buffer[i+10] // R
		g.pixels[i+9] = buffer[i+9]  // G
		g.pixels[i+10] = buffer[i+8] // B
		g.pixels[i+11] = 255         // A

		g.pixels[i+12] = buffer[i+14] // R
		g.pixels[i+13] = buffer[i+13] // G
		g.pixels[i+14] = buffer[i+12] // B
		g.pixels[i+15] = 255          // A
	}

	// Handle remaining pixels (less than 4)
	for i := unrollEnd; i < end; i += 4 {
		g.pixels[i] = buffer[i+2]   // R
		g.pixels[i+1] = buffer[i+1] // G
		g.pixels[i+2] = buffer[i]   // B
		g.pixels[i+3] = 255         // A
	}

	g.screen.WritePixels(g.pixels)

	// Reuse draw options (already scaled in New)
	screen.DrawImage(g.screen, g.drawOpts)
}

// Layout returns the screen dimensions
func (g *Game) Layout(outsideWidth, outsideHeight int) (int, int) {
	// Use cached dimensions
	return g.cachedWidth * g.scale, g.cachedHeight * g.scale
}

// ScreenWidth returns the screen width
func (g *Game) ScreenWidth() int {
	return g.doomGame.ScreenWidth()
}

// ScreenHeight returns the screen height
func (g *Game) ScreenHeight() int {
	return g.doomGame.ScreenHeight()
}

// Scale returns the scale factor
func (g *Game) Scale() int {
	return g.scale
}
