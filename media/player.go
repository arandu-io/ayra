package media

import (
	"sync"
	"time"
)

// Playback is where the player stands.
type Playback struct {
	// Key is what the sound being played was named by in Play: a message's
	// id, an address. Empty when nothing is loaded.
	Key string
	// Playing is the sound playing now; false when it is paused, when it
	// came to its end (and went back to the start), and when none is loaded.
	Playing bool
	// Position is how far into the sound the player is, and Duration how
	// long the sound lasts, once it is loaded.
	Position, Duration time.Duration
}

// Progress is the fraction of the sound already played, from 0 to 1.
func (p Playback) Progress() float64 {
	if p.Duration <= 0 {
		return 0
	}
	return min(max(float64(p.Position)/float64(p.Duration), 0), 1)
}

// The player plays one sound at a time, as a messenger does: a second voice
// message started stops the first. It is the platform's own (MediaPlayer,
// AVAudioPlayer), playing the bytes it was given from the application's cache,
// so a sound downloaded with the application's session needs no address the
// player could reach by itself. It plays through the loudspeaker, as media,
// under the person's volume.
var player struct {
	mu  sync.Mutex
	key string
}

// Play plays a sound, named by key. The sound already loaded under that key
// resumes where it was paused; another key stops what was playing, loads the
// new one and plays it from its start. The player says how far it went in
// [Current], which a screen reads on every frame while Playing is true.
func Play(key string, f File) error {
	if !supported {
		return ErrUnsupported
	}
	player.mu.Lock()
	defer player.mu.Unlock()
	if key != player.key || key == "" {
		if len(f.Data) == 0 {
			return ErrEmpty
		}
		f.Name = SafeName(f.Name, f.Type)
		player.key = ""
		if err := playerLoad(f); err != nil {
			return err
		}
		player.key = key
	}
	return playerStart()
}

// Pause holds the sound where it is; Play with the same key goes on from
// there.
func Pause() {
	if !supported {
		return
	}
	player.mu.Lock()
	defer player.mu.Unlock()
	if player.key != "" {
		playerPause()
	}
}

// Seek moves the sound loaded to a position, held to its length; it keeps
// playing if it was.
func Seek(to time.Duration) {
	if !supported {
		return
	}
	player.mu.Lock()
	defer player.mu.Unlock()
	if player.key != "" {
		playerSeek(max(to.Milliseconds(), 0))
	}
}

// Stop stops the sound and lets the player go; Current then answers an empty
// Playback. A screen that leaves the conversation calls it.
func Stop() {
	if !supported {
		return
	}
	player.mu.Lock()
	defer player.mu.Unlock()
	if player.key != "" {
		playerRelease()
		player.key = ""
	}
}

// Current says what the player is playing and how far it is.
func Current() Playback {
	if !supported {
		return Playback{}
	}
	player.mu.Lock()
	defer player.mu.Unlock()
	if player.key == "" {
		return Playback{}
	}
	playing, pos, dur := playerState()
	return Playback{Key: player.key, Playing: playing,
		Position: time.Duration(pos) * time.Millisecond, Duration: time.Duration(dur) * time.Millisecond}
}
