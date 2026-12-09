package main

import (
	"encoding/binary"
	"math"
	"os"
	"path/filepath"
	"sync"

	"wacalls/internal/voip/call"
)

type activeCall struct {
	cm *call.CallManager
	bridge *Bridge
	recording *callRecording
}
type callRecording struct {
	mu sync.Mutex
	operator, peer []int16
	path string
}
func newCallRecording(sid, id string) (*callRecording, error) {
	dir := os.Getenv("WACALLS_RECORDINGS_DIR")
	if dir == "" { dir = "/data/recordings" }
	if err := os.MkdirAll(dir, 0750); err != nil { return nil, err }
	return &callRecording{path: filepath.Join(dir, sid+"_"+id+".wav")}, nil
}
func (r *callRecording) add(pcm []float32, operator bool) {
	r.mu.Lock(); defer r.mu.Unlock()
	dst := &r.peer; if operator { dst = &r.operator }
	for _, x := range pcm { v := math.Max(-1, math.Min(1, float64(x))); *dst = append(*dst, int16(v*32767)) }
}
func (r *callRecording) save() error {
	r.mu.Lock(); defer r.mu.Unlock()
	n := len(r.operator); if len(r.peer)>n { n=len(r.peer) }; if n==0 { return nil }
	f, err := os.Create(r.path); if err!=nil { return err }; defer f.Close()
	size:=uint32(n*4)
	f.Write([]byte("RIFF")); binary.Write(f,binary.LittleEndian,uint32(36)+size); f.Write([]byte("WAVEfmt "))
	binary.Write(f,binary.LittleEndian,uint32(16)); binary.Write(f,binary.LittleEndian,uint16(1)); binary.Write(f,binary.LittleEndian,uint16(2))
	binary.Write(f,binary.LittleEndian,uint32(16000)); binary.Write(f,binary.LittleEndian,uint32(64000)); binary.Write(f,binary.LittleEndian,uint16(4)); binary.Write(f,binary.LittleEndian,uint16(16))
	f.Write([]byte("data")); binary.Write(f,binary.LittleEndian,size)
	for i:=0;i<n;i++ { var l,rh int16; if i<len(r.operator){l=r.operator[i]}; if i<len(r.peer){rh=r.peer[i]}; if err:=binary.Write(f,binary.LittleEndian,l);err!=nil{return err}; if err:=binary.Write(f,binary.LittleEndian,rh);err!=nil{return err} }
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
