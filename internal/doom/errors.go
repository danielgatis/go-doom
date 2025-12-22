package doom

import "errors"

var (
	// ErrGameExit is returned when the game exits normally
	ErrGameExit = errors.New("game exit")

	// ErrMissingExports is returned when required WASM exports are missing
	ErrMissingExports = errors.New("missing required WASM exports")

	// ErrInvalidScreenDimensions is returned when screen dimensions are invalid
	ErrInvalidScreenDimensions = errors.New("invalid screen dimensions")

	// ErrNoScreenBuffer is returned when screen buffer pointer is not available
	ErrNoScreenBuffer = errors.New("no screen buffer pointer returned")

	// ErrReadScreenBuffer is returned when reading screen buffer fails
	ErrReadScreenBuffer = errors.New("failed to read screen buffer")

	// ErrMIDITooShort is returned when MIDI data is too short
	ErrMIDITooShort = errors.New("MIDI data too short")

	// ErrMIDIInvalidHeader is returned when MIDI header is invalid
	ErrMIDIInvalidHeader = errors.New("invalid MIDI header")

	// ErrNotMIDI is returned when data is not a MIDI file
	ErrNotMIDI = errors.New("not a MIDI file")
)
