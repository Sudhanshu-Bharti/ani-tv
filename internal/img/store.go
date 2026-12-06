package img

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	_ "image/jpeg" // AniList covers are JPEG
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Store downloads images once, keeps them on disk forever, and memoises renders.
type Store struct {
	Dir  string
	HTTP *http.Client

	mu      sync.Mutex
	images  map[string]image.Image
	renders map[string]string
}

func NewStore(dir string) *Store {
	return &Store{Dir: dir, HTTP: &http.Client{Timeout: 15 * time.Second}}
}

func (s *Store) Load(ctx context.Context, url string) (image.Image, error) {
	s.mu.Lock()
	if m, ok := s.images[url]; ok {
		s.mu.Unlock()
		return m, nil
	}
	s.mu.Unlock()

	sum := sha256.Sum256([]byte(url))
	path := filepath.Join(s.Dir, hex.EncodeToString(sum[:]))
	b, err := os.ReadFile(path)
	fromDisk := err == nil
	if !fromDisk {
		if b, err = s.fetch(ctx, url); err != nil {
			return nil, err
		}
	}
	m, err := decode(b)
	if err != nil {
		return nil, err
	}
	if !fromDisk {
		os.MkdirAll(s.Dir, 0o755)
		os.WriteFile(path, b, 0o644) // cache write failure only costs a refetch
	}
	s.mu.Lock()
	if s.images == nil {
		s.images, s.renders = map[string]image.Image{}, map[string]string{}
	}
	s.images[url] = m
	s.mu.Unlock()
	return m, nil
}

func decode(b []byte) (image.Image, error) {
	m, _, err := image.Decode(bytes.NewReader(b))
	return m, err
}

// Render returns the cached half-block render of a loaded image.
func (s *Store) Render(url string, cols, rows int, crop bool) (string, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	m, ok := s.images[url]
	if !ok {
		return "", false
	}
	key := fmt.Sprintf("%s|%d|%d|%v", url, cols, rows, crop)
	if r, ok := s.renders[key]; ok {
		return r, true
	}
	r := HalfBlock(m, cols, rows, crop)
	s.renders[key] = r
	return r, true
}

// maxDownloads caps parallel cover downloads so slow links aren't swamped.
const maxDownloads = 6

var downloads = make(chan struct{}, maxDownloads)

func (s *Store) fetch(ctx context.Context, url string) ([]byte, error) {
	select {
	case downloads <- struct{}{}:
		defer func() { <-downloads }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := s.HTTP.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("image: HTTP %d", resp.StatusCode)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 10<<20))
}
