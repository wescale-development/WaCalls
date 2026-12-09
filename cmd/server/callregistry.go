package main

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"wacalls/internal/voip/call"
)

type activeCall struct {
	cm *call.CallManager
	bridge *Bridge
	recording *callRecording
}
type callRecording struct {
	mu sync.Mutex
	started time.Time
	operator, peer []int16
	path string
}

func recordingEnabled() bool {
	value := strings.ToLower(strings.TrimSpace(os.Getenv("WACALLS_RECORDING_ENABLED")))
	return value != "false" && value != "0" && value != "no" && value != "off"
}

func newCallRecording(sid, id string) (*callRecording, error) {
	dir := os.Getenv("WACALLS_RECORDINGS_DIR")
	if dir == "" {
		dir = "/data/recordings"
	}
	if err := os.MkdirAll(dir, 0750); err != nil {
		return nil, err
	}
	return &callRecording{
		started: time.Now(),
		path: filepath.Join(dir, sid+"_"+id+".wav"),
	}, nil
}

// add places each incoming PCM block on a shared 16 kHz timeline.
// The previous implementation concatenated each side independently and
// interleaved by array index, which lost the real timing between streams.
func (r *callRecording) add(pcm []float32, operator bool) {
	if len(pcm) == 0 {
		return
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	dst := &r.peer
	if operator {
		dst = &r.operator
	}
	offset := int(time.Since(r.started).Seconds() * 16000)
	if offset > len(*dst) {
		*dst = append(*dst, make([]int16, offset-len(*dst))...)
	}
	// If callbacks arrive slightly late/overlapping, don't duplicate samples.
	skip := len(*dst) - offset
	if skip < 0 {
		skip = 0
	}
	if skip >= len(pcm) {
		return
	}
	for _, sample := range pcm[skip:] {
		v := math.Max(-1, math.Min(1, float64(sample)))
		*dst = append(*dst, int16(v*32767))
	}
}

func (r *callRecording) save() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	frames := len(r.operator)
	if len(r.peer) > frames {
		frames = len(r.peer)
	}
	if frames == 0 {
		return nil
	}

	f, err := os.Create(r.path)
	if err != nil {
		return err
	}
	defer f.Close()

	dataSize := uint32(frames * 4)
	if _, err := f.Write([]byte("RIFF")); err != nil { return err }
	if err := binary.Write(f, binary.LittleEndian, uint32(36)+dataSize); err != nil { return err }
	if _, err := f.Write([]byte("WAVEfmt ")); err != nil { return err }
	if err := binary.Write(f, binary.LittleEndian, uint32(16)); err != nil { return err }
	if err := binary.Write(f, binary.LittleEndian, uint16(1)); err != nil { return err }
	if err := binary.Write(f, binary.LittleEndian, uint16(2)); err != nil { return err }
	if err := binary.Write(f, binary.LittleEndian, uint32(16000)); err != nil { return err }
	if err := binary.Write(f, binary.LittleEndian, uint32(64000)); err != nil { return err }
	if err := binary.Write(f, binary.LittleEndian, uint16(4)); err != nil { return err }
	if err := binary.Write(f, binary.LittleEndian, uint16(16)); err != nil { return err }
	if _, err := f.Write([]byte("data")); err != nil { return err }
	if err := binary.Write(f, binary.LittleEndian, dataSize); err != nil { return err }

	for i := 0; i < frames; i++ {
		var left, right int16
		if i < len(r.operator) { left = r.operator[i] }
		if i < len(r.peer) { right = r.peer[i] }
		if err := binary.Write(f, binary.LittleEndian, left); err != nil { return err }
		if err := binary.Write(f, binary.LittleEndian, right); err != nil { return err }
	}
	return nil
}

type callRegistry struct {
	mu    sync.Mutex
	calls map[string]*activeCall
}

func newCallRegistry() *callRegistry {
	return &callRegistry{calls: map[string]*activeCall{}}
}

func (r *callRegistry) add(callID string, ac *activeCall) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.calls[callID] = ac
}

func (r *callRegistry) get(callID string) (*activeCall, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ac, ok := r.calls[callID]
	return ac, ok
}

func (r *callRegistry) remove(callID string) (*activeCall, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ac, ok := r.calls[callID]
	if !ok {
		return nil, false
	}
	delete(r.calls, callID)
	return ac, true
}

func (r *callRegistry) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.calls)
}

func (r *callRegistry) setBridge(callID string, b *Bridge) (*Bridge, bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	ac, ok := r.calls[callID]
	if !ok {
		return nil, false
	}
	oldB := ac.bridge
	ac.bridge = b
	return oldB, true
}

func (r *callRegistry) drain() []*activeCall {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]*activeCall, 0, len(r.calls))
	for _, ac := range r.calls {
		out = append(out, ac)
	}
	r.calls = map[string]*activeCall{}
	return out
}
