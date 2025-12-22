package doom

import (
	"bytes"
	"encoding/binary"
	"log/slog"
	"os"
	"sync"
	"time"

	"github.com/danielgatis/go-soundfont/pkg/soundfont"
	"github.com/ebitengine/oto/v3"
)

const (
	sampleRate     = 44100
	numChannels    = 2
	maxSfxChannels = 8
)

// SoundSystem handles sound effects and music playback
type SoundSystem struct {
	ctx *oto.Context
	mu  sync.Mutex

	// Sound effect channels
	sfxPlayers [maxSfxChannels]*oto.Player
	sfxPlaying [maxSfxChannels]bool

	// SoundFont synthesizer for MIDI
	synth    *soundfont.SoundFont
	sfLoaded bool

	// Music state
	musicPlayer *oto.Player
	musicStream *MusicStream
	musicVolume float64
	musicPaused bool
	verbose     bool
}

// SoundConfig holds configuration for creating a sound system
type SoundConfig struct {
	SoundFontPath string
	SoundFontData []byte
	Verbose       bool
}

// NewSoundSystem creates a new sound system
func NewSoundSystem(cfg SoundConfig) (*SoundSystem, error) {
	op := &oto.NewContextOptions{
		SampleRate:   sampleRate,
		ChannelCount: numChannels,
		Format:       oto.FormatSignedInt16LE,
	}

	ctx, ready, err := oto.NewContext(op)
	if err != nil {
		return nil, err
	}
	<-ready

	s := &SoundSystem{
		ctx:         ctx,
		musicVolume: 1.0,
		verbose:     cfg.Verbose,
	}

	// Initialize SoundFont synthesizer
	if err := s.loadSoundFont(cfg); err != nil && cfg.Verbose {
		slog.Warn("failed to load SoundFont", "error", err)
	}

	return s, nil
}

// loadSoundFont loads the SoundFont from path or embedded data
func (s *SoundSystem) loadSoundFont(cfg SoundConfig) error {
	var sfPath string
	var tmpPath string

	if cfg.SoundFontPath != "" {
		sfPath = cfg.SoundFontPath
	} else if len(cfg.SoundFontData) > 0 {
		// Create temp file for soundfont data
		tmpFile, err := os.CreateTemp("", "soundfont-*.sf2")
		if err != nil {
			return err
		}
		tmpPath = tmpFile.Name()

		if _, err := tmpFile.Write(cfg.SoundFontData); err != nil {
			tmpFile.Close()
			os.Remove(tmpPath)
			return err
		}
		tmpFile.Close()
		sfPath = tmpPath
	} else {
		return nil // No SoundFont configured
	}

	synth, err := soundfont.New(sfPath)

	// Clean up temp file after loading
	if tmpPath != "" {
		os.Remove(tmpPath)
	}

	if err != nil {
		return err
	}

	synth.SetOutput(soundfont.OutputStereo, sampleRate, 0)
	s.synth = synth
	s.sfLoaded = true
	return nil
}

// NewSoundSystemFromData creates a new sound system from embedded data (deprecated: use NewSoundSystem)
func NewSoundSystemFromData(soundFontData []byte, verbose bool) (*SoundSystem, error) {
	return NewSoundSystem(SoundConfig{
		SoundFontData: soundFontData,
		Verbose:       verbose,
	})
}

// Close cleans up the sound system
func (s *SoundSystem) Close() {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.stopMusicLocked()

	for i := range s.sfxPlayers {
		if s.sfxPlayers[i] != nil {
			s.sfxPlayers[i] = nil
		}
	}
}

// StartSound plays a sound effect
func (s *SoundSystem) StartSound(id, channel, vol, sep int, data []byte) int {
	if s.ctx == nil || len(data) < 24 {
		return -1
	}

	format := binary.LittleEndian.Uint16(data[0:2])
	if format != 3 {
		return -1
	}

	soundSampleRate := binary.LittleEndian.Uint16(data[2:4])
	numSamples := binary.LittleEndian.Uint32(data[4:8])

	dataOffset := uint32(24)
	if uint32(len(data)) < dataOffset+numSamples {
		numSamples = uint32(len(data)) - dataOffset
	}

	samples := data[dataOffset : dataOffset+numSamples]
	stereoData := convertToStereo(samples, int(soundSampleRate), vol, sep)

	s.mu.Lock()

	ch := channel % maxSfxChannels
	if ch < 0 {
		ch = 0
	}

	// Stop previous player on this channel if it exists
	if s.sfxPlayers[ch] != nil {
		// Player will be cleaned up automatically when replaced
		s.sfxPlaying[ch] = false
	}

	player := s.ctx.NewPlayer(bytes.NewReader(stereoData))
	s.sfxPlayers[ch] = player
	s.sfxPlaying[ch] = true
	s.mu.Unlock()

	player.Play()

	// Monitor player completion without busy-waiting
	go func() {
		for player.IsPlaying() {
			// Sleep to avoid busy-waiting and reduce CPU usage
			// Check every ~10ms (typical audio buffer size)
			time.Sleep(10 * time.Millisecond)
		}
		s.mu.Lock()
		// Only update if this is still the current player
		if s.sfxPlayers[ch] == player {
			s.sfxPlaying[ch] = false
		}
		s.mu.Unlock()
	}()

	return ch
}

func (s *SoundSystem) StopSound(channel int) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if channel >= 0 && channel < maxSfxChannels && s.sfxPlayers[channel] != nil {
		s.sfxPlayers[channel] = nil
		s.sfxPlaying[channel] = false
	}
}

func (s *SoundSystem) SoundIsPlaying(channel int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if channel >= 0 && channel < maxSfxChannels {
		return s.sfxPlaying[channel]
	}
	return false
}

// PlayMusic starts MIDI music playback
func (s *SoundSystem) PlayMusic(data []byte, looping bool) {
	s.mu.Lock()
	defer s.mu.Unlock()

	s.stopMusicLocked()

	if s.synth == nil || !s.sfLoaded || len(data) == 0 {
		return
	}

	// Parse MIDI data
	midi, err := ParseMIDI(data)
	if err != nil {
		return
	}

	// Create audio stream
	s.musicStream = &MusicStream{
		synth:   s.synth,
		midi:    midi,
		volume:  s.musicVolume,
		playing: true,
		looping: looping,
		verbose: s.verbose,
	}

	// Create Oto player for audio output
	s.musicPlayer = s.ctx.NewPlayer(s.musicStream)
	s.musicPlayer.Play()
}

func (s *SoundSystem) stopMusicLocked() {
	if s.musicStream != nil {
		s.musicStream.Stop()
	}
	if s.musicPlayer != nil {
		s.musicPlayer = nil
	}
	s.musicStream = nil
	if s.synth != nil {
		s.synth.NoteOffAll()
	}
}

func (s *SoundSystem) StopMusic() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.stopMusicLocked()
}

func (s *SoundSystem) SetMusicVolume(volume int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.musicVolume = float64(volume) / 127.0
	if s.musicStream != nil {
		s.musicStream.SetVolume(s.musicVolume)
	}
}

func (s *SoundSystem) PauseMusic() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.musicPaused = true
	if s.musicStream != nil {
		s.musicStream.SetPaused(true)
	}
}

func (s *SoundSystem) ResumeMusic() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.musicPaused = false
	if s.musicStream != nil {
		s.musicStream.SetPaused(false)
	}
}

func (s *SoundSystem) MusicIsPlaying() bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.musicStream != nil && s.musicStream.IsPlaying()
}

func convertToStereo(samples []byte, srcRate, vol, sep int) []byte {
	// Pre-calculate ratio once
	ratio := float64(srcRate) / float64(sampleRate)
	outLen := int(float64(len(samples)) / ratio)
	out := make([]byte, outLen*4)

	// Pre-calculate volume multipliers to avoid repeated divisions
	volume := float64(vol) / 127.0
	leftVol, rightVol := volume, volume
	if sep < 127 {
		rightVol = volume * float64(sep) / 127.0
	} else if sep > 127 {
		leftVol = volume * float64(254-sep) / 127.0
	}

	// Pre-calculate constants outside loop
	const sampleOffset = 128
	const sampleScale = 256

	// Optimize: calculate srcIdx increment to avoid repeated float64 multiplication
	srcIdxFloat := 0.0
	srcIdxIncrement := ratio

	for i := 0; i < outLen; i++ {
		srcIdx := int(srcIdxFloat)
		if srcIdx >= len(samples) {
			srcIdx = len(samples) - 1
		}
		srcIdxFloat += srcIdxIncrement

		// Optimize: reduce type conversions
		sample := int16((int(samples[srcIdx]) - sampleOffset) * sampleScale)
		left := int16(float64(sample) * leftVol)
		right := int16(float64(sample) * rightVol)

		idx := i * 4
		out[idx] = byte(left)
		out[idx+1] = byte(left >> 8)
		out[idx+2] = byte(right)
		out[idx+3] = byte(right >> 8)
	}

	return out
}
