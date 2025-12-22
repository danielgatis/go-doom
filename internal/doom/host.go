package doom

import (
	"context"
	"fmt"
	"time"
)

// Host function implementations for DOOM

func (g *Game) dgInit(ctx context.Context) {
	// Called when DOOM initializes
}

func (g *Game) dgDrawFrame(ctx context.Context) {
	g.frameReady = true
}

func (g *Game) dgSleepMs(ctx context.Context, ms uint32) {
	time.Sleep(time.Duration(ms) * time.Millisecond)
}

func (g *Game) dgGetTicksMs(ctx context.Context) uint32 {
	return uint32(time.Since(g.startTime).Milliseconds())
}

func (g *Game) dgGetKey(ctx context.Context, pressedPtr, keyPtr uint32) int32 {
	event := g.keyboard.GetEvent()
	if event == nil {
		return 0
	}

	pressed := uint32(0)
	if event.Pressed {
		pressed = 1
	}
	// Use cached memory if available, otherwise get from runtime
	memory := g.cachedMemory
	if memory == nil {
		memory = g.runtime.Memory()
	}
	memory.WriteUint32Le(pressedPtr, pressed)
	memory.WriteByte(keyPtr, event.Key)
	return 1
}

func (g *Game) dgSetWindowTitle(ctx context.Context, titlePtr uint32) {
	title := g.readString(titlePtr)
	g.windowTitle = title
}

func (g *Game) dgLog(ctx context.Context, msgPtr uint32) {
	if g.verbose {
		msg := g.readString(msgPtr)
		fmt.Print(msg)
	}
}

// Sound host functions

func (g *Game) dgInitSound(ctx context.Context, samplerate int32) int32 {
	if g.sound == nil {
		return 0
	}
	return 1
}

func (g *Game) dgShutdownSound(ctx context.Context) {
}

func (g *Game) dgStartSound(ctx context.Context, id, channel, vol, sep int32, dataPtr, dataLen uint32) int32 {
	if g.sound == nil {
		return -1
	}
	data := g.readBytes(dataPtr, dataLen)
	if data == nil {
		return -1
	}
	return int32(g.sound.StartSound(int(id), int(channel), int(vol), int(sep), data))
}

func (g *Game) dgStopSound(ctx context.Context, channel int32) {
	if g.sound != nil {
		g.sound.StopSound(int(channel))
	}
}

func (g *Game) dgSoundIsPlaying(ctx context.Context, channel int32) int32 {
	if g.sound == nil {
		return 0
	}
	if g.sound.SoundIsPlaying(int(channel)) {
		return 1
	}
	return 0
}

// Music host functions

func (g *Game) dgInitMusic(ctx context.Context) int32 {
	if g.sound == nil {
		return 0
	}
	return 1
}

func (g *Game) dgShutdownMusic(ctx context.Context) {
}

func (g *Game) dgSetMusicVolume(ctx context.Context, volume int32) {
	if g.sound != nil {
		g.sound.SetMusicVolume(int(volume))
	}
}

func (g *Game) dgPauseMusic(ctx context.Context) {
	if g.sound != nil {
		g.sound.PauseMusic()
	}
}

func (g *Game) dgResumeMusic(ctx context.Context) {
	if g.sound != nil {
		g.sound.ResumeMusic()
	}
}

func (g *Game) dgPlayMusic(ctx context.Context, dataPtr, dataLen uint32, looping int32) {
	if g.sound == nil {
		return
	}
	data := g.readBytes(dataPtr, dataLen)
	if data == nil {
		return
	}
	g.sound.PlayMusic(data, looping != 0)
}

func (g *Game) dgStopMusic(ctx context.Context) {
	if g.sound != nil {
		g.sound.StopMusic()
	}
}

func (g *Game) dgMusicIsPlaying(ctx context.Context) int32 {
	if g.sound == nil {
		return 0
	}
	if g.sound.MusicIsPlaying() {
		return 1
	}
	return 0
}

// Libc stub functions

func stubSystem(ctx context.Context, cmdPtr uint32) int32 {
	return -1
}

func stubClock(ctx context.Context) int32 {
	return int32(time.Now().UnixNano() / 1000)
}
