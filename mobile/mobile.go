package mobile

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type Handler interface {
	OnData(sid int, data []byte)
	OnOpened(sid int)
	OnError(sid int, code int, msg string)
	OnClosed(sid int)
}

var (
	client   *Client
	handler  Handler
	nextSID  uint32 = 1
	mu       sync.Mutex
	running  int32
)

func SetHandler(h Handler) {
	handler = h
}

func Start(offerOut func(string)) string {
	mu.Lock()
	defer mu.Unlock()
	if atomic.LoadInt32(&running) == 1 {
		return "already running"
	}
	c := NewClient()
	client = c
	c.SetHandlers(
		func(sid uint32, data []byte) {
			if handler != nil {
				handler.OnData(int(sid), data)
			}
		},
		func(sid uint32) {
			if handler != nil {
				handler.OnOpened(int(sid))
			}
		},
		func(sid uint32, code byte, msg string) {
			if handler != nil {
				handler.OnError(int(sid), int(code), msg)
			}
		},
		func(sid uint32) {
			if handler != nil {
				handler.OnClosed(int(sid))
			}
		},
	)
	offer, err := c.CreateOffer("")
	if err != nil {
		return "error: " + err.Error()
	}
	atomic.StoreInt32(&running, 1)
	if offerOut != nil {
		offerOut(offer)
	}
	return offer
}

func SetAnswer(answerJSON string) string {
	mu.Lock()
	defer mu.Unlock()
	if client == nil {
		return "not started"
	}
	if err := client.SetAnswer(answerJSON); err != nil {
		return "error: " + err.Error()
	}
	return "ok"
}

func Open(hostPort string) int {
	mu.Lock()
	defer mu.Unlock()
	if client == nil {
		return -1
	}
	sid := nextSID
	nextSID++
	if err := client.Open(sid, hostPort); err != nil {
		return -1
	}
	return int(sid)
}

func Write(sid int, data []byte) string {
	mu.Lock()
	defer mu.Unlock()
	if client == nil {
		return "not started"
	}
	if err := client.Write(uint32(sid), data); err != nil {
		return "error: " + err.Error()
	}
	return "ok"
}

func CloseStream(sid int) string {
	mu.Lock()
	defer mu.Unlock()
	if client == nil {
		return "not started"
	}
	if err := client.CloseStream(uint32(sid)); err != nil {
		return "error: " + err.Error()
	}
	return "ok"
}

func Stop() string {
	mu.Lock()
	defer mu.Unlock()
	if client != nil {
		client.Close()
		client = nil
	}
	atomic.StoreInt32(&running, 0)
	return "stopped"
}

func Check(hostPort string) string {
	conn, err := DialCheck(hostPort)
	if err != nil {
		return "fail: " + err.Error()
	}
	_ = conn.Close()
	return fmt.Sprintf("ok: %s reachable", hostPort)
}
