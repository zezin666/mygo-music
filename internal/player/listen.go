package player

import (
	"time"

	"mygo-music/internal/music"
)

// Count changes in the audio output's playback position between seeks.
// Preloading, pauses and stalls don't advance that clock.
type listening struct {
	sink           music.Scrobbler
	start, elapsed time.Duration
}

func (l *listening) advance(pos time.Duration) {
	l.elapsed += max(0, pos-l.start)
	l.start = pos
}

func (p *Player) seekOutput(to time.Duration) {
	p.listen.advance(p.out.Position())
	p.out.Seek(to)
	p.listen.start = p.out.Position()
}

func (p *Player) finishListen(completed bool) {
	if p.out == nil || p.track == nil || p.listen.sink == nil {
		return
	}
	p.listen.advance(p.out.Position())
	ms := p.listen.elapsed.Milliseconds()
	p.listen.elapsed = 0
	if ms > 0 {
		go p.listen.sink.Scrobble(music.Listen{ID: p.track.ID, Duration: p.Duration().Milliseconds(), Listened: ms, Completed: completed})
	}
}
