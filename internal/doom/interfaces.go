package doom

// GameEngine defines the interface for a DOOM game engine
type GameEngine interface {
	// Tick runs one game frame
	Tick() error

	// GetScreenBuffer returns the screen pixels as RGBA
	GetScreenBuffer() ([]byte, error)

	// ScreenWidth returns the screen width
	ScreenWidth() int

	// ScreenHeight returns the screen height
	ScreenHeight() int

	// FrameReady returns true if a new frame is ready
	FrameReady() bool

	// WindowTitle returns the current window title
	WindowTitle() string

	// Close cleans up resources
	Close() error
}

// SoundPlayer defines the interface for sound playback
type SoundPlayer interface {
	// StartSound plays a sound effect
	StartSound(id, channel, vol, sep int, data []byte) int

	// StopSound stops a sound effect
	StopSound(channel int)

	// SoundIsPlaying returns true if a sound is playing
	SoundIsPlaying(channel int) bool

	// PlayMusic starts MIDI music playback
	PlayMusic(data []byte, looping bool)

	// StopMusic stops music playback
	StopMusic()

	// SetMusicVolume sets the music volume
	SetMusicVolume(volume int)

	// PauseMusic pauses music playback
	PauseMusic()

	// ResumeMusic resumes music playback
	ResumeMusic()

	// MusicIsPlaying returns true if music is playing
	MusicIsPlaying() bool

	// Close cleans up resources
	Close()
}

// Ensure Game implements GameEngine
var _ GameEngine = (*Game)(nil)

// Ensure SoundSystem implements SoundPlayer
var _ SoundPlayer = (*SoundSystem)(nil)
