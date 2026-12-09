package main

import (
	"log/slog"
	"os"
	"strings"
	"sync/atomic"

	"wacalls/internal/voip/media"

	"github.com/pion/webrtc/v4"
)

const pcmChannelLabel = "pcm"

type Bridge struct {
	pc  *webrtc.PeerConnection
	dc  atomic.Pointer[webrtc.DataChannel]
	log *slog.Logger

	browserPCMLogged atomic.Bool
	peerPCMLogged    atomic.Bool

	OnBrowserPCM  func(pcm []float32)
	OnTerminalICE func()
}

func configuredICEServers() []webrtc.ICEServer {
	url := strings.TrimSpace(os.Getenv("WACALLS_TURN_URL"))
	username := strings.TrimSpace(os.Getenv("WACALLS_TURN_USERNAME"))
	credential := os.Getenv("WACALLS_TURN_CREDENTIAL")
	if url == "" || username == "" || credential == "" {
		return nil
	}
	return []webrtc.ICEServer{{
		URLs: []string{url},
		Username: username,
		Credential: credential,
		CredentialType: webrtc.ICECredentialTypePassword,
	}}
}

func NewBridge(offerSDP string, log *slog.Logger) (*Bridge, string, error) {
	pc, err := webrtc.NewPeerConnection(webrtc.Configuration{ICEServers: configuredICEServers()})
	if err != nil {
		return nil, "", err
	}
	br := &Bridge{pc: pc, log: log}

	pc.OnDataChannel(func(dc *webrtc.DataChannel) {
		if dc.Label() != pcmChannelLabel {
			log.Warn("unexpected browser data channel", "label", dc.Label())
			return
		}
		br.dc.Store(dc)
		log.Info("browser PCM data channel negotiated", "label", dc.Label())

		dc.OnOpen(func() {
			log.Info("browser PCM data channel opened")
		})
		dc.OnClose(func() {
			log.Warn("browser PCM data channel closed")
			br.dc.CompareAndSwap(dc, nil)
		})
		dc.OnError(func(err error) {
			log.Error("browser PCM data channel error", "err", err)
		})
		dc.OnMessage(func(msg webrtc.DataChannelMessage) {
			if len(msg.Data) == 0 {
				return
			}
			if br.browserPCMLogged.CompareAndSwap(false, true) {
				log.Info("browser microphone PCM received", "bytes", len(msg.Data))
			}
			if cb := br.OnBrowserPCM; cb != nil {
				cb(media.PCMInt16LEToFloat32(msg.Data))
			}
		})
	})

	pc.OnICEConnectionStateChange(func(state webrtc.ICEConnectionState) {
		log.Info("browser ICE connection state", "state", state.String())
		if state == webrtc.ICEConnectionStateFailed || state == webrtc.ICEConnectionStateClosed {
			if br.OnTerminalICE != nil {
				br.OnTerminalICE()
			}
		}
	})

	pc.OnConnectionStateChange(func(state webrtc.PeerConnectionState) {
		log.Info("browser peer connection state", "state", state.String())
	})

	if err := pc.SetRemoteDescription(webrtc.SessionDescription{Type: webrtc.SDPTypeOffer, SDP: offerSDP}); err != nil {
		pc.Close()
		return nil, "", err
	}
	answer, err := pc.CreateAnswer(nil)
	if err != nil {
		pc.Close()
		return nil, "", err
	}
	gatherComplete := webrtc.GatheringCompletePromise(pc)
	if err := pc.SetLocalDescription(answer); err != nil {
		pc.Close()
		return nil, "", err
	}
	<-gatherComplete

	return br, pc.LocalDescription().SDP, nil
}

func (b *Bridge) WritePCM(pcm []float32) error {
	if len(pcm) == 0 {
		return nil
	}
	dc := b.dc.Load()
	if dc == nil {
		return nil
	}
	if dc.ReadyState() != webrtc.DataChannelStateOpen {
		return nil
	}
	if b.peerPCMLogged.CompareAndSwap(false, true) {
		b.log.Info("WhatsApp peer PCM forwarded to browser", "samples", len(pcm))
	}
	return dc.Send(media.PCMFloat32ToInt16LE(pcm))
}

func (b *Bridge) Close() {
	if b.pc != nil {
		_ = b.pc.Close()
	}
}
