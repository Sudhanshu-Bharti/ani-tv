// Package discord shows "Watching …" on the user's Discord profile through the
// Discord app's local connection (no account access, no network).
package discord

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

// AppID is ani-tv's Discord application; empty hides the feature.
var AppID = "1580140382895739043"

const site = "https://sudhanshu-bharti.github.io/ani-tv/"

type Activity struct {
	Title, State string
	Image        string // cover URL, may be empty
	Start        time.Time
}

// Show sets the activity in the background and returns stop, which clears it.
// Errors are dropped: no Discord running is the normal case.
func Show(a Activity) (stop func()) {
	done := make(chan struct{})
	go func() {
		c, err := dial()
		if err != nil {
			return
		}
		defer c.Close() // closing the connection clears the status
		if set(c, AppID, a) == nil {
			<-done
		}
	}()
	return func() { close(done) }
}

func dial() (io.ReadWriteCloser, error) {
	for i := range 10 {
		if runtime.GOOS == "windows" {
			if f, err := os.OpenFile(fmt.Sprintf(`\\.\pipe\discord-ipc-%d`, i), os.O_RDWR, 0); err == nil {
				return f, nil
			}
			continue
		}
		for _, dir := range socketDirs() {
			if c, err := net.Dial("unix", filepath.Join(dir, fmt.Sprintf("discord-ipc-%d", i))); err == nil {
				return c, nil
			}
		}
	}
	return nil, errors.New("discord is not running")
}

func socketDirs() []string {
	var dirs []string
	for _, k := range []string{"XDG_RUNTIME_DIR", "TMPDIR", "TMP", "TEMP"} {
		if d := os.Getenv(k); d != "" {
			dirs = append(dirs, d)
		}
	}
	var all []string
	for _, d := range append(dirs, "/tmp") { // flatpak and snap Discord put it one level down
		all = append(all, d, filepath.Join(d, "app/com.discordapp.Discord"), filepath.Join(d, "snap.discord"))
	}
	return all
}

// set does the handshake, then SET_ACTIVITY, checking Discord's reply to each.
func set(rw io.ReadWriter, appID string, a Activity) error {
	if err := write(rw, 0, map[string]any{"v": 1, "client_id": appID}); err != nil {
		return err
	}
	if err := read(rw); err != nil {
		return err
	}
	act := map[string]any{
		"type":    3, // Watching
		"details": a.Title, "state": a.State,
		"timestamps": map[string]int64{"start": a.Start.Unix()},
		"buttons":    []map[string]string{{"label": "Get ani-tv", "url": site}},
	}
	if a.Image != "" {
		act["assets"] = map[string]string{"large_image": a.Image, "large_text": a.Title}
	}
	err := write(rw, 1, map[string]any{"cmd": "SET_ACTIVITY", "nonce": fmt.Sprint(time.Now().UnixNano()),
		"args": map[string]any{"pid": os.Getpid(), "activity": act}})
	if err != nil {
		return err
	}
	return read(rw)
}

// A frame is opcode and length (little-endian uint32s), then JSON.
func write(w io.Writer, op uint32, v any) error {
	body, err := json.Marshal(v)
	if err != nil {
		return err
	}
	b := binary.LittleEndian.AppendUint32(nil, op)
	b = binary.LittleEndian.AppendUint32(b, uint32(len(body)))
	_, err = w.Write(append(b, body...))
	return err
}

func read(r io.Reader) error {
	var h [8]byte
	if _, err := io.ReadFull(r, h[:]); err != nil {
		return err
	}
	n := binary.LittleEndian.Uint32(h[4:])
	if n > 1<<20 {
		return errors.New("discord: reply too large")
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(r, body); err != nil {
		return err
	}
	var reply struct{ Evt string }
	json.Unmarshal(body, &reply)
	if binary.LittleEndian.Uint32(h[:4]) == 2 || reply.Evt == "ERROR" { // 2 = Discord closed (bad app id)
		return fmt.Errorf("discord: %s", body)
	}
	return nil
}
