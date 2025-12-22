package doom

import (
	"encoding/binary"
	"sync"

	"github.com/danielgatis/go-soundfont/pkg/soundfont"
)

// MIDI event types
const (
	MIDINoteOff       = 0x80
	MIDINoteOn        = 0x90
	MIDIControlChange = 0xB0
	MIDIProgramChange = 0xC0
)

// MIDIEvent represents a MIDI event
type MIDIEvent struct {
	Time       float64 // Time in seconds
	Type       int
	Channel    int
	Key        int
	Velocity   int
	Program    int
	Controller int
	Value      int
}

// MIDIFile represents a parsed MIDI file
type MIDIFile struct {
	Events []MIDIEvent
}

// ParseMIDI parses MIDI data
func ParseMIDI(data []byte) (*MIDIFile, error) {
	if len(data) < 14 {
		return nil, ErrMIDITooShort
	}

	// Check header
	if string(data[0:4]) != "MThd" {
		return nil, ErrNotMIDI
	}

	headerLen := binary.BigEndian.Uint32(data[4:8])
	if headerLen < 6 {
		return nil, ErrMIDIInvalidHeader
	}

	format := binary.BigEndian.Uint16(data[8:10])
	numTracks := binary.BigEndian.Uint16(data[10:12])
	division := binary.BigEndian.Uint16(data[12:14])

	_ = format // We handle format 0 and 1

	ticksPerBeat := float64(division)
	tempo := 500000.0 // Default: 120 BPM (microseconds per beat)

	// Pre-allocate Events slice with estimated capacity to reduce allocations
	// Most MIDI files have 100-1000 events, so we start with 512
	midi := &MIDIFile{
		Events: make([]MIDIEvent, 0, 512),
	}
	pos := 8 + int(headerLen)

	for track := 0; track < int(numTracks) && pos < len(data)-8; track++ {
		if string(data[pos:pos+4]) != "MTrk" {
			break
		}
		trackLen := binary.BigEndian.Uint32(data[pos+4 : pos+8])
		trackEnd := pos + 8 + int(trackLen)
		pos += 8

		var absoluteTicks uint32
		var runningStatus byte

		for pos < trackEnd && pos < len(data) {
			// Read delta time
			deltaTime, bytesRead := readVarLen(data[pos:])
			pos += bytesRead
			absoluteTicks += deltaTime

			// Calculate time in seconds
			timeSeconds := float64(absoluteTicks) / ticksPerBeat * (tempo / 1000000.0)

			if pos >= len(data) {
				break
			}

			status := data[pos]

			// Handle running status
			if status < 0x80 {
				status = runningStatus
			} else {
				pos++
				if status < 0xF0 {
					runningStatus = status
				}
			}

			eventType := status & 0xF0
			channel := int(status & 0x0F)

			switch eventType {
			case MIDINoteOff:
				if pos+1 < len(data) {
					key := int(data[pos])
					velocity := int(data[pos+1])
					pos += 2
					midi.Events = append(midi.Events, MIDIEvent{
						Time:     timeSeconds,
						Type:     MIDINoteOff,
						Channel:  channel,
						Key:      key,
						Velocity: velocity,
					})
				}
			case MIDINoteOn:
				if pos+1 < len(data) {
					key := int(data[pos])
					velocity := int(data[pos+1])
					pos += 2
					midi.Events = append(midi.Events, MIDIEvent{
						Time:     timeSeconds,
						Type:     MIDINoteOn,
						Channel:  channel,
						Key:      key,
						Velocity: velocity,
					})
				}
			case 0xA0: // Aftertouch
				pos += 2
			case MIDIControlChange:
				if pos+1 < len(data) {
					controller := int(data[pos])
					value := int(data[pos+1])
					pos += 2
					midi.Events = append(midi.Events, MIDIEvent{
						Time:       timeSeconds,
						Type:       MIDIControlChange,
						Channel:    channel,
						Controller: controller,
						Value:      value,
					})
				}
			case MIDIProgramChange:
				if pos < len(data) {
					program := int(data[pos])
					pos++
					midi.Events = append(midi.Events, MIDIEvent{
						Time:    timeSeconds,
						Type:    MIDIProgramChange,
						Channel: channel,
						Program: program,
					})
				}
			case 0xD0: // Channel pressure
				pos++
			case 0xE0: // Pitch bend
				pos += 2
			case 0xF0: // System messages
				if status == 0xFF {
					// Meta event
					if pos+1 < len(data) {
						metaType := data[pos]
						pos++
						metaLen, bytesRead := readVarLen(data[pos:])
						pos += bytesRead

						if metaType == 0x51 && metaLen == 3 && pos+3 <= len(data) {
							// Tempo change
							tempo = float64(uint32(data[pos])<<16 | uint32(data[pos+1])<<8 | uint32(data[pos+2]))
						}
						pos += int(metaLen)
					}
				} else if status == 0xF0 || status == 0xF7 {
					// SysEx
					sysexLen, bytesRead := readVarLen(data[pos:])
					pos += bytesRead + int(sysexLen)
				}
			}
		}

		pos = trackEnd
	}

	return midi, nil
}

func readVarLen(data []byte) (uint32, int) {
	var value uint32
	var bytesRead int

	for i := 0; i < len(data) && i < 4; i++ {
		b := data[i]
		value = (value << 7) | uint32(b&0x7F)
		bytesRead++
		if b&0x80 == 0 {
			break
		}
	}

	return value, bytesRead
}

// MusicStream implements io.Reader for SoundFont audio playback
type MusicStream struct {
	synth   *soundfont.SoundFont
	midi    *MIDIFile
	volume  float64
	paused  bool
	playing bool
	looping bool
	verbose bool
	mu      sync.Mutex

	// Playback state
	currentTime float64
	eventIndex  int
	_           float64 // samplesPerTic (unused)

	// Debug counters
	noteOnCount  int
	renderCalls  int
	debugPrinted bool

	// Reusable buffer to avoid allocations
	floatBuf []float32
}

func (m *MusicStream) Read(buf []byte) (int, error) {
	m.mu.Lock()
	if !m.playing {
		m.mu.Unlock()
		return 0, nil
	}
	paused := m.paused
	synth := m.synth
	midi := m.midi
	m.mu.Unlock()

	numSamples := len(buf) / 4

	if paused || synth == nil || midi == nil {
		// Output silence - use clear() for better performance
		clear(buf)
		return len(buf), nil
	}

	// Render audio in small chunks, processing MIDI events between chunks
	// Reuse buffer to avoid allocations
	if cap(m.floatBuf) < numSamples*2 {
		m.floatBuf = make([]float32, numSamples*2)
	}
	floatBuf := m.floatBuf[:numSamples*2]
	const chunkSize = 64 // Process events every 64 samples (~1.5ms at 44100Hz)

	samplesRendered := 0
	for samplesRendered < numSamples {
		chunk := chunkSize
		if samplesRendered+chunk > numSamples {
			chunk = numSamples - samplesRendered
		}

		// Process MIDI events for this chunk
		m.processMIDIEvents(chunk)

		// Render this chunk
		chunkBuf := floatBuf[samplesRendered*2 : (samplesRendered+chunk)*2]
		synth.Render(chunkBuf, chunk, false)

		samplesRendered += chunk
	}

	// Apply volume and convert to 16-bit
	// Pre-calculate volume multiplier to avoid repeated multiplication
	volumeMul := float32(m.volume) * 32767.0
	const maxSample = float32(32767.0)
	const minSample = float32(-32768.0)

	for i := 0; i < numSamples*2; i++ {
		s := floatBuf[i] * volumeMul
		// Use faster clamping with min/max
		if s > maxSample {
			s = maxSample
		} else if s < minSample {
			s = minSample
		}
		sample := int16(s)
		// Write both bytes at once using little-endian encoding
		buf[i*2] = byte(sample)
		buf[i*2+1] = byte(sample >> 8)
	}

	return numSamples * 4, nil
}

func (m *MusicStream) processMIDIEvents(numSamples int) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if m.midi == nil || len(m.midi.Events) == 0 {
		return
	}

	// Calculate time increment
	timeIncrement := float64(numSamples) / sampleRate

	// Process events up to current time
	endTime := m.currentTime + timeIncrement

	for m.eventIndex < len(m.midi.Events) {
		event := &m.midi.Events[m.eventIndex]
		if event.Time > endTime {
			break
		}

		// Process event
		switch event.Type {
		case MIDINoteOn:
			if event.Velocity > 0 {
				m.noteOnCount++
				m.synth.ChannelNoteOn(event.Channel, event.Key, float32(event.Velocity)/127.0)
			} else {
				m.synth.ChannelNoteOff(event.Channel, event.Key)
			}
		case MIDINoteOff:
			m.synth.ChannelNoteOff(event.Channel, event.Key)
		case MIDIProgramChange:
			presetIdx := m.synth.GetPresetIndex(0, event.Program)
			if presetIdx >= 0 {
				m.synth.ChannelSetPreset(event.Channel, presetIdx)
			}
		case MIDIControlChange:
			// Handle volume control
			if event.Controller == 7 {
				m.synth.ChannelSetVolume(event.Channel, float32(event.Value)/127.0)
			}
		}

		m.eventIndex++
	}

	m.currentTime = endTime
	m.renderCalls++

	// Check for end of track
	if m.eventIndex >= len(m.midi.Events) {
		if m.looping {
			m.eventIndex = 0
			m.currentTime = 0
			m.synth.NoteOffAll()
			m.debugPrinted = false
		} else {
			m.playing = false
		}
	}
}

func (m *MusicStream) Stop() {
	m.mu.Lock()
	m.playing = false
	m.mu.Unlock()
}

func (m *MusicStream) SetPaused(paused bool) {
	m.mu.Lock()
	m.paused = paused
	m.mu.Unlock()
}

func (m *MusicStream) SetVolume(vol float64) {
	m.mu.Lock()
	m.volume = vol
	m.mu.Unlock()
}

func (m *MusicStream) IsPlaying() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.playing
}
