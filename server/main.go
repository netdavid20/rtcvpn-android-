package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"sync"

	"github.com/pion/webrtc/v3"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	http.HandleFunc("/offer", handleOffer)
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("rtcvpn server ok"))
	})
	log.Println("listening on :" + port)
	log.Fatal(http.ListenAndServe(":"+port, nil))
}

func handleOffer(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")
	if r.Method == "OPTIONS" {
		return
	}
	var offer webrtc.SessionDescription
	if err := json.NewDecoder(r.Body).Decode(&offer); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	cfg := webrtc.Configuration{
		ICEServers: []webrtc.ICEServer{{URLs: []string{"stun:stun.l.google.com:19302"}}},
	}
	pc, err := webrtc.NewPeerConnection(cfg)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	dcCh := make(chan *webrtc.DataChannel, 1)
	pc.OnDataChannel(func(d *webrtc.DataChannel) {
		dcCh <- d
	})
	if err := pc.SetRemoteDescription(offer); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	answer, err := pc.CreateAnswer(nil)
	if err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	if err := pc.SetLocalDescription(answer); err != nil {
		http.Error(w, err.Error(), 500)
		return
	}
	<-webrtc.GatheringCompletePromise(pc)
	json.NewEncoder(w).Encode(pc.LocalDescription())
	go func() {
		dc := <-dcCh
		handleDC(dc)
	}()
}

func handleDC(dc *webrtc.DataChannel) {
	var mu sync.Mutex
	conns := map[uint32]net.Conn{}
	send := func(b []byte) {
		mu.Lock()
		defer mu.Unlock()
		_ = dc.Send(b)
	}
	dc.OnMessage(func(msg webrtc.DataChannelMessage) {
		buf := msg.Data
		for len(buf) >= 7 {
			ftype := buf[0]
			sid := uint32(buf[1])<<24 | uint32(buf[2])<<16 | uint32(buf[3])<<8 | uint32(buf[4])
			plen := int(buf[5])<<8 | int(buf[6])
			if len(buf) < 7+plen {
				return
			}
			payload := buf[7 : 7+plen]
			buf = buf[7+plen:]
			switch ftype {
			case 0:
				go func(sid uint32, hp string) {
					c, err := net.DialTimeout("tcp", hp, 10000000000)
					if err != nil {
						out := make([]byte, 8+len(err.Error()))
						out[0] = 3
						out[1] = byte(sid >> 24)
						out[2] = byte(sid >> 16)
						out[3] = byte(sid >> 8)
						out[4] = byte(sid)
						out[5] = byte((1 + len(err.Error())) >> 8)
						out[6] = byte(1 + len(err.Error()))
						out[7] = 1
						copy(out[8:], err.Error())
						send(out)
						return
					}
					mu.Lock()
					conns[sid] = c
					mu.Unlock()
					out := []byte{4, byte(sid >> 24), byte(sid >> 16), byte(sid >> 8), byte(sid), 0, 0}
					send(out)
					tmp := make([]byte, 16384)
					for {
						n, err := c.Read(tmp)
						if n > 0 {
							fr := make([]byte, 7+n)
							fr[0] = 1
							fr[1] = byte(sid >> 24)
							fr[2] = byte(sid >> 16)
							fr[3] = byte(sid >> 8)
							fr[4] = byte(sid)
							fr[5] = byte(n >> 8)
							fr[6] = byte(n)
							copy(fr[7:], tmp[:n])
							send(fr)
						}
						if err != nil {
							break
						}
					}
					mu.Lock()
					delete(conns, sid)
					mu.Unlock()
					c.Close()
					out2 := []byte{2, byte(sid >> 24), byte(sid >> 16), byte(sid >> 8), byte(sid), 0, 0}
					send(out2)
				}(sid, string(payload))
			case 1:
				mu.Lock()
				c := conns[sid]
				mu.Unlock()
				if c != nil {
					_, _ = c.Write(payload)
				}
			case 2:
				mu.Lock()
				c := conns[sid]
				delete(conns, sid)
				mu.Unlock()
				if c != nil {
					c.Close()
				}
			case 5:
				out := []byte{6, 0, 0, 0, 0, 0, 0}
				send(out)
			}
		}
	})
	dc.OnClose(func() {
		mu.Lock()
		defer mu.Unlock()
		for _, c := range conns {
			c.Close()
		}
	})
	_ = io.Discard
	fmt.Println("client connected")
}
