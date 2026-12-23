package player

import (
	"testing"
	"time"

	"github.com/egoist/mygo/audio"
	"mygo-music/internal/music"
)

type listens chan music.Listen

func (c listens) Scrobble(l music.Listen) { c <- l }

// Skips count only playback between jumps, including sections heard twice.
func TestScrobbleSeeks(t *testing.T) {
	c := make(listens, 2)
	p := &Player{after: func(time.Duration, func()) {}, track: &music.Track{ID: "7"}, out: audio.NewPlayer(silence{}), listen: listening{sink: c}}
	// Advance the output directly to simulate audio heard without a real device.
	p.out.Seek(3 * time.Second)
	p.Seek(30 * time.Second)
	p.out.Seek(34 * time.Second)
	p.Seek(time.Second)
	p.out.Seek(3 * time.Second)
	p.stop()
	select {
	case l := <-c:
		if l.ID != "7" || l.Listened != 9000 || l.Completed {
			t.Fatal(l)
		}
	case <-time.After(time.Second):
		t.Fatal("missing skip")
	}
}

// Every completed repeat reports separately, even when the track ID stays the same.
func TestScrobbleRepeat(t *testing.T) {
	c := make(listens, 3)
	p := &Player{}
	p.track = &music.Track{ID: "8"}
	p.out = audio.NewPlayer(silence{})
	defer p.out.Close()
	p.repeat = RepeatOne
	p.listen.sink = c
	for range 2 {
		p.out.Seek(600 * time.Second)
		p.ended()
		p.out.Pause()
		select {
		case l := <-c:
			if l.Listened != 600000 || !l.Completed || l.Duration != 600000 {
				t.Fatal(l)
			}
		case <-time.After(time.Second):
			t.Fatal("missing repeat")
		}
	}
}
