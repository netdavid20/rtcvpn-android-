package mobile

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"sync"
	"time"

	"github.com/pion/webrtc/v3"
)

type Client struct {
	mu       sync.Mutex
	pc       *webrtc.PeerConnection
	dc       *webrtc.DataChannel
	ctx      context.Context
	cancel   context.CancelFunc
	onData   func(sid uint32, data []byte)
	onOpened func(sid uint32)
	onErr    func(sid uint32, code byte, msg string)
	onClose  func(sid uint32)
	closed   bool
}

func NewClient() *Client {
	return &Client{}
}

func (c *Client) SetHandlers(onData func(uint32, []byte), onOpened func(uint32), onErr func(uint32, byte, string), onClose func(uint32)) {
	c.onData = onData
	c.onOpened = onOpened
	c.onErr = onErr
	c.onClose = onClose
}

func (c *Client) CreateOffer(serverURL string) (string, error) {
	cfg := webrtc.Configuration{
		ICEServers: []webrtc.ICEServer{{URLs: []string{"stun:stun.l.google.com:19302"}}},
	}
	pc, err := webrtc.NewPeerConnection(cfg)
	if err != nil {
		return "", err
	}
	c.pc = pc
	dc, err := pc.CreateDataChannel("rtcvpn", nil)
	if err != nil {
		return "", err
	}
	c.setupDC(dc)
	offer, err := pc.CreateOffer(nil)
	if err != nil {
		return "", err
	}
	if err := pc.SetLocalDescription(offer); err != nil {
		return "", err
	}
	<-webrtc.GatheringCompletePromise(pc)
	b, _ := json.Marshal(pc.LocalDescription())
	return string(b), nil
}

func (c *Client) SetAnswer(answerJSON string) error {
	var ans webrtc.SessionDescription
	if err := json.Unmarshal([]byte(answerJSON), &ans); err != nil {
		return err
	}
	return c.pc.SetRemoteDescription(ans)
}

func (c *Client) setupDC(dc *webrtc.DataChannel) {
	c.dc = dc
	dc.OnOpen(func() {
		go c.keepAlive()
	})
	dc.OnMessage(func(msg webrtc.DataChannelMessage) {
		c.handleIncoming(msg.Data)
	})
	dc.OnClose(func() {
		c.mu.Lock()
		c.closed = true
		c.mu.Unlock()
	})
}

func (c *Client) keepAlive() {
	t := time.NewTicker(10 * time.Second)
	defer t.Stop()
	for range t.C {
		c.mu.Lock()
		closed := c.closed
		c.mu.Unlock()
		if closed {
			return
		}
		_ = c.sendRaw(encodePing())
	}
}

func (c *Client) sendRaw(b []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.dc == nil || c.closed {
		return fmt.Errorf("not connected")
	}
	return c.dc.Send(b)
}

func (c *Client) handleIncoming(buf []byte) {
	for len(buf) > 0 {
		f := decodeFrame(buf)
		if f == nil {
			return
		}
		buf = buf[f.Consumed:]
		switch f.Type {
		case FrameData:
			if c.onData != nil {
				c.onData(f.StreamID, f.Payload)
			}
		case FrameOpened:
			if c.onOpened != nil {
				c.onOpened(f.StreamID)
			}
		case FrameErr:
			if c.onErr != nil && len(f.Payload) > 0 {
				c.onErr(f.StreamID, f.Payload[0], string(f.Payload[1:]))
			}
		case FrameClose:
			if c.onClose != nil {
				c.onClose(f.StreamID)
			}
		case FramePing:
			_ = c.sendRaw(encodePong())
		}
	}
}

func (c *Client) Open(sid uint32, hostPort string) error {
	return c.sendRaw(encodeOpen(sid, hostPort))
}

func (c *Client) Write(sid uint32, data []byte) error {
	for _, fr := range chunked(sid, data) {
		if err := c.sendRaw(fr); err != nil {
			return err
		}
	}
	return nil
}

func (c *Client) CloseStream(sid uint32) error {
	return c.sendRaw(encodeClose(sid))
}

func (c *Client) Close() {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.closed = true
	if c.cancel != nil {
		c.cancel()
	}
	if c.dc != nil {
		_ = c.dc.Close()
	}
	if c.pc != nil {
		_ = c.pc.Close()
	}
}

func DialCheck(hostPort string) (net.Conn, error) {
	d := net.Dialer{Timeout: 5 * time.Second}
	return d.Dial("tcp", hostPort)
}

var _ = context.Background
