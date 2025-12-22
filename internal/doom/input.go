package doom

import "github.com/hajimehoshi/ebiten/v2"

// Doom key codes (from doomkeys.h)
const (
	KEY_RIGHTARROW = 0xae
	KEY_LEFTARROW  = 0xac
	KEY_UPARROW    = 0xad
	KEY_DOWNARROW  = 0xaf
	KEY_STRAFE_L   = 0xa0
	KEY_STRAFE_R   = 0xa1
	KEY_USE        = 0xa2
	KEY_FIRE       = 0xa3
	KEY_ESCAPE     = 27
	KEY_ENTER      = 13
	KEY_TAB        = 9
	KEY_F1         = (0x80 + 0x3b)
	KEY_F2         = (0x80 + 0x3c)
	KEY_F3         = (0x80 + 0x3d)
	KEY_F4         = (0x80 + 0x3e)
	KEY_F5         = (0x80 + 0x3f)
	KEY_F6         = (0x80 + 0x40)
	KEY_F7         = (0x80 + 0x41)
	KEY_F8         = (0x80 + 0x42)
	KEY_F9         = (0x80 + 0x43)
	KEY_F10        = (0x80 + 0x44)
	KEY_F11        = (0x80 + 0x57)
	KEY_F12        = (0x80 + 0x58)
	KEY_BACKSPACE  = 0x7f
	KEY_PAUSE      = 0xff
	KEY_EQUALS     = 0x3d
	KEY_MINUS      = 0x2d
	KEY_RSHIFT     = (0x80 + 0x36)
	KEY_RCTRL      = (0x80 + 0x1d)
	KEY_RALT       = (0x80 + 0x38)
	KEY_LALT       = KEY_RALT
	KEY_CAPSLOCK   = (0x80 + 0x3a)
)

// keyMapping maps Ebitengine keys to Doom keys
var keyMapping = map[ebiten.Key]byte{
	ebiten.KeyArrowRight:   KEY_RIGHTARROW,
	ebiten.KeyArrowLeft:    KEY_LEFTARROW,
	ebiten.KeyArrowUp:      KEY_UPARROW,
	ebiten.KeyArrowDown:    KEY_DOWNARROW,
	ebiten.KeyEscape:       KEY_ESCAPE,
	ebiten.KeyEnter:        KEY_ENTER,
	ebiten.KeyTab:          KEY_TAB,
	ebiten.KeyF1:           KEY_F1,
	ebiten.KeyF2:           KEY_F2,
	ebiten.KeyF3:           KEY_F3,
	ebiten.KeyF4:           KEY_F4,
	ebiten.KeyF5:           KEY_F5,
	ebiten.KeyF6:           KEY_F6,
	ebiten.KeyF7:           KEY_F7,
	ebiten.KeyF8:           KEY_F8,
	ebiten.KeyF9:           KEY_F9,
	ebiten.KeyF10:          KEY_F10,
	ebiten.KeyF11:          KEY_F11,
	ebiten.KeyF12:          KEY_F12,
	ebiten.KeyBackspace:    KEY_BACKSPACE,
	ebiten.KeyPause:        KEY_PAUSE,
	ebiten.KeyEqual:        KEY_EQUALS,
	ebiten.KeyMinus:        KEY_MINUS,
	ebiten.KeyShiftRight:   KEY_RSHIFT,
	ebiten.KeyShiftLeft:    KEY_RSHIFT,
	ebiten.KeyControlRight: KEY_FIRE, // Ctrl = Fire in DOOM
	ebiten.KeyControlLeft:  KEY_FIRE, // Ctrl = Fire in DOOM
	ebiten.KeyAltRight:     KEY_RALT,
	ebiten.KeyAltLeft:      KEY_LALT,
	ebiten.KeyCapsLock:     KEY_CAPSLOCK,
	ebiten.KeySpace:        KEY_USE, // Space = Use (open doors, activate)
	// Letter keys
	ebiten.KeyA: 'a',
	ebiten.KeyB: 'b',
	ebiten.KeyC: 'c',
	ebiten.KeyD: 'd',
	ebiten.KeyE: 'e',
	ebiten.KeyF: 'f',
	ebiten.KeyG: 'g',
	ebiten.KeyH: 'h',
	ebiten.KeyI: 'i',
	ebiten.KeyJ: 'j',
	ebiten.KeyK: 'k',
	ebiten.KeyL: 'l',
	ebiten.KeyM: 'm',
	ebiten.KeyN: 'n',
	ebiten.KeyO: 'o',
	ebiten.KeyP: 'p',
	ebiten.KeyQ: 'q',
	ebiten.KeyR: 'r',
	ebiten.KeyS: 's',
	ebiten.KeyT: 't',
	ebiten.KeyU: 'u',
	ebiten.KeyV: 'v',
	ebiten.KeyW: 'w',
	ebiten.KeyX: KEY_USE, // X = Use (open doors, activate)
	ebiten.KeyY: 'y',
	ebiten.KeyZ: KEY_FIRE, // Z = Fire
	// Number keys
	ebiten.KeyDigit0: '0',
	ebiten.KeyDigit1: '1',
	ebiten.KeyDigit2: '2',
	ebiten.KeyDigit3: '3',
	ebiten.KeyDigit4: '4',
	ebiten.KeyDigit5: '5',
	ebiten.KeyDigit6: '6',
	ebiten.KeyDigit7: '7',
	ebiten.KeyDigit8: '8',
	ebiten.KeyDigit9: '9',
}

// KeyEvent represents a keyboard event
type KeyEvent struct {
	Pressed bool
	Key     byte
}

// KeyboardState tracks the state of all keys
type KeyboardState struct {
	currState map[ebiten.Key]bool
	prevState map[ebiten.Key]bool
	events    []KeyEvent
	eventIdx  int
}

// NewKeyboardState creates a new keyboard state tracker
func NewKeyboardState() *KeyboardState {
	return &KeyboardState{
		currState: make(map[ebiten.Key]bool),
		prevState: make(map[ebiten.Key]bool),
		events:    make([]KeyEvent, 0, 32),
		eventIdx:  0,
	}
}

// Update checks for key state changes and generates events
func (k *KeyboardState) Update() {
	// Shift remaining unconsumed events to the beginning
	if k.eventIdx > 0 {
		remaining := len(k.events) - k.eventIdx
		if remaining > 0 {
			copy(k.events, k.events[k.eventIdx:])
		}
		k.events = k.events[:remaining]
		k.eventIdx = 0
	}

	// Check all mapped keys for state changes
	for key, doomKey := range keyMapping {
		pressed := ebiten.IsKeyPressed(key)
		wasPressed := k.prevState[key]

		if pressed != wasPressed {
			k.events = append(k.events, KeyEvent{
				Pressed: pressed,
				Key:     doomKey,
			})
		}

		k.prevState[key] = pressed
	}
}

// GetEvent returns the next key event, or nil if none
func (k *KeyboardState) GetEvent() *KeyEvent {
	if k.eventIdx >= len(k.events) {
		return nil
	}
	event := &k.events[k.eventIdx]
	k.eventIdx++
	return event
}

// HasEvents returns true if there are pending events
func (k *KeyboardState) HasEvents() bool {
	return k.eventIdx < len(k.events)
}
