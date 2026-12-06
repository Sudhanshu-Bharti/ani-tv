package ui

// Kitty graphics protocol (kitty, Ghostty). Unlike Sixel, images live on their
// own layer: text redraws never erase them, so nothing is repainted on normal
// navigation. Each image is uploaded once and then placed by id; placements
// that moved or disappeared must be deleted explicitly.

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"hash/fnv"
	"image/png"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"

	"ani-tv/internal/img"
)

func fnv32(s string) uint32 {
	h := fnv.New32a()
	h.Write([]byte(s))
	return max(h.Sum32(), 1) // 0 is not a valid id
}

func (g *graphics) kittyImageID(p placement) uint32 {
	return fnv32(fmt.Sprintf("%s|%dx%d|%dx%d", p.url, p.cols, p.rows, g.cellW, g.cellH))
}

// kittyAfterRender queues placements that are new or moved, and deletions for
// ones that are gone.
func (m *Model) kittyAfterRender(frame string) tea.Cmd {
	g := m.gfx
	ps := g.findPlacements(frame)
	g.order = g.order[:0]
	now := map[string]placement{}
	for _, p := range ps {
		now[p.key()] = p
	}
	changed := false
	for _, p := range g.prev {
		if _, ok := now[p.key()]; !ok {
			g.removed[p.key()] = p
			delete(g.pending, p.key())
			changed = true
		}
	}
	prevKeys := map[string]bool{}
	for _, p := range g.prev {
		prevKeys[p.key()] = true
	}
	for k, p := range now {
		if !prevKeys[k] {
			g.pending[k] = p
			delete(g.removed, k) // came back before the delete was sent
			changed = true
		}
	}
	g.prev, g.prevFrame = ps, frame
	if !changed {
		return nil
	}
	g.gen++
	gen := g.gen
	return tick(25*time.Millisecond, func(time.Time) tea.Msg { return gfxPaintMsg{gen: gen} })
}

// kittyPaint builds deletes, uploads (first use only) and placements.
func (m *Model) kittyPaint(gen int) tea.Cmd {
	g := m.gfx
	removed := make([]placement, 0, len(g.removed))
	for _, p := range g.removed {
		removed = append(removed, p)
	}
	todo := make([]placement, 0, len(g.pending))
	for _, p := range g.pending {
		todo = append(todo, p)
	}
	if len(removed) == 0 && len(todo) == 0 {
		return nil
	}
	sent := map[uint32]bool{}
	for id := range g.sent {
		sent[id] = true
	}
	store, cw, ch := m.d.Img, g.cellW, g.cellH
	return func() tea.Msg {
		var b strings.Builder
		var done, gone []string
		var uploaded []uint32
		for _, p := range removed {
			fmt.Fprintf(&b, "\x1b_Ga=d,d=i,i=%d,p=%d,q=2\x1b\\", g.kittyImageID(p), fnv32(p.key()))
			gone = append(gone, p.key())
		}
		for _, p := range todo {
			id := g.kittyImageID(p)
			if !sent[id] {
				data := kittyPNG(store, p, cw, ch)
				if data == "" {
					continue
				}
				writeKittyUpload(&b, id, data)
				sent[id] = true
				uploaded = append(uploaded, id)
			}
			// z=-1: under the text layer, so toasts and dialogs stay readable
			fmt.Fprintf(&b, "\x1b7\x1b[%d;%dH\x1b_Ga=p,i=%d,p=%d,c=%d,r=%d,C=1,z=-1,q=2\x1b\\\x1b8",
				p.y+1, p.x+1, id, fnv32(p.key()), p.cols, p.rows)
			done = append(done, p.key())
		}
		return gfxRawMsg{gen: gen, seq: b.String(), done: done, gone: gone, uploaded: uploaded}
	}
}

func (m *Model) kittyRaw(msg gfxRawMsg) tea.Cmd {
	g := m.gfx
	if msg.gen != g.gen || msg.seq == "" {
		return nil
	}
	for _, k := range msg.done {
		delete(g.pending, k)
	}
	for _, k := range msg.gone {
		delete(g.removed, k)
	}
	for _, id := range msg.uploaded {
		g.sent[id] = true
	}
	return tea.Raw(msg.seq)
}

// kittyPNG is the cover scaled to the placement's pixel size, base64 PNG.
func kittyPNG(store *img.Store, p placement, cw, ch int) string {
	src, ok := store.Image(p.url)
	if !ok {
		return ""
	}
	var b bytes.Buffer
	if err := png.Encode(&b, img.Scale(src, p.cols*cw, p.rows*ch, true)); err != nil {
		return ""
	}
	return base64.StdEncoding.EncodeToString(b.Bytes())
}

// writeKittyUpload sends base64 data in ≤4096-byte chunks (protocol limit).
func writeKittyUpload(b *strings.Builder, id uint32, data string) {
	for i := 0; i < len(data); i += 4096 {
		chunk := data[i:min(len(data), i+4096)]
		more := 0
		if i+4096 < len(data) {
			more = 1
		}
		if i == 0 {
			fmt.Fprintf(b, "\x1b_Gf=100,a=t,i=%d,q=2,m=%d;%s\x1b\\", id, more, chunk)
		} else {
			fmt.Fprintf(b, "\x1b_Gm=%d;%s\x1b\\", more, chunk)
		}
	}
}
