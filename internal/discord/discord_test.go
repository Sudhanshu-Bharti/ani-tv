package discord

import (
	"encoding/binary"
	"encoding/json"
	"io"
	"net"
	"strings"
	"testing"
	"time"
)

// fakeDiscord reads two frames and answers each with reply; it returns what it got.
func fakeDiscord(t *testing.T, c net.Conn, replyOp uint32, reply string) chan []string {
	got := make(chan []string, 1)
	go func() {
		var frames []string
		for range 2 {
			var h [8]byte
			if _, err := io.ReadFull(c, h[:]); err != nil {
				break
			}
			body := make([]byte, binary.LittleEndian.Uint32(h[4:]))
			io.ReadFull(c, body)
			frames = append(frames, string(body))
			write(c, replyOp, json.RawMessage(reply))
		}
		got <- frames
	}()
	return got
}

func TestSet(t *testing.T) {
	a, b := net.Pipe()
	got := fakeDiscord(t, b, 1, `{"evt":"READY"}`)
	err := set(a, "123", Activity{Title: "Frieren", State: "Episode 20", Image: "https://img/x.jpg", Start: time.Unix(5, 0)})
	if err != nil {
		t.Fatal(err)
	}
	f := <-got
	if len(f) != 2 || !strings.Contains(f[0], `"client_id":"123"`) {
		t.Fatalf("handshake: %v", f)
	}
	for _, want := range []string{`"SET_ACTIVITY"`, `"details":"Frieren"`, `"state":"Episode 20"`, `"type":3`, `"large_image":"https://img/x.jpg"`, `"start":5`} {
		if !strings.Contains(f[1], want) {
			t.Errorf("activity lacks %s: %s", want, f[1])
		}
	}
}

func TestSetRejected(t *testing.T) {
	a, b := net.Pipe()
	fakeDiscord(t, b, 2, `{"code":4000,"message":"Invalid Client ID"}`)
	if err := set(a, "bad", Activity{}); err == nil {
		t.Fatal("bad app id accepted")
	}
}
