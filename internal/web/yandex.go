package web

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"golang.org/x/sync/singleflight"

	"github.com/rawizhere/pabochan/internal/board"
)

const (
	yandexUploadURL = "https://yandex.ru/images/search?rpt=imageview&format=json&request=%7B%22blocks%22%3A%5B%7B%22block%22%3A%22b-page_type_search-by-image__link%22%7D%5D%7D"
	yandexMaxCached = 512
	yandexMaxBytes  = 2 << 20
	yandexTTL       = time.Hour
	yandexTimeout   = 15 * time.Second
)

var errYandexTooLarge = errors.New("image exceeds upload limit and has no thumbnail")

type yandexEntry struct {
	cbirID  string
	expires time.Time
}

type yandexClient struct {
	mu        sync.Mutex
	byName    map[string]yandexEntry
	flight    singleflight.Group
	client    *http.Client
	uploadURL string
}

func (c *yandexClient) get(name string) string {
	c.mu.Lock()
	defer c.mu.Unlock()
	e, ok := c.byName[name]
	if !ok || time.Now().After(e.expires) {
		delete(c.byName, name)
		return ""
	}
	return e.cbirID
}

func (c *yandexClient) put(name, cbirID string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.byName == nil || len(c.byName) >= yandexMaxCached {
		c.byName = map[string]yandexEntry{}
	}
	c.byName[name] = yandexEntry{cbirID: cbirID, expires: time.Now().Add(yandexTTL)}
}

func (c *yandexClient) httpClient() *http.Client {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.client == nil {
		c.client = &http.Client{Timeout: yandexTimeout}
	}
	return c.client
}

func (c *yandexClient) endpoint() string {
	if c.uploadURL != "" {
		return c.uploadURL
	}
	return yandexUploadURL
}

func yandexResultURL(cbirID string) string {
	return "https://yandex.ru/images/search?rpt=imageview&cbir_id=" + url.QueryEscape(cbirID)
}

func (s *Server) yandexSearch(w http.ResponseWriter, r *http.Request, v *visitor) error {
	name := r.PathValue("name")
	switch strings.ToLower(filepath.Ext(name)) {
	case ".jpg", ".png", ".gif", ".webp":
	default:
		return board.ErrNotFound
	}
	m, err := s.openStored(r.Context(), name, s.Library.Source, false)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) || errors.Is(err, board.ErrNotFound) {
			return board.ErrNotFound
		}
		return err
	}
	if cbirID := s.yandex.get(m.name); cbirID != "" {
		_ = m.file.Close()
		http.Redirect(w, r, yandexResultURL(cbirID), http.StatusFound)
		return nil
	}
	if !s.yandexLimits.allow(v.actor) {
		_ = m.file.Close()
		return tooManyRequests
	}
	uploadName, data, err := s.readForYandex(r.Context(), m)
	if err != nil {
		slog.Warn("yandex read image", "name", m.name, "err", err)
		http.Error(w, "Yandex image search is unavailable for this image.", http.StatusBadGateway)
		return nil
	}

	res, err, _ := s.yandex.flight.Do(m.name, func() (any, error) {
		if cbirID := s.yandex.get(m.name); cbirID != "" {
			return cbirID, nil
		}
		ctx, cancel := context.WithTimeout(context.WithoutCancel(r.Context()), yandexTimeout)
		defer cancel()
		cbirID, err := s.yandex.upload(ctx, uploadName, data)
		if err != nil {
			return "", err
		}
		s.yandex.put(m.name, cbirID)
		return cbirID, nil
	})
	if err != nil {
		slog.Warn("yandex upload failed", "name", m.name, "err", err)
		http.Error(w, "Yandex image search is temporarily unavailable. Try again.", http.StatusBadGateway)
		return nil
	}
	http.Redirect(w, r, yandexResultURL(res.(string)), http.StatusFound)
	return nil
}

func (s *Server) readForYandex(ctx context.Context, m mediaFile) (string, []byte, error) {
	defer func() { _ = m.file.Close() }()
	if m.info.Size() <= yandexMaxBytes {
		data, err := io.ReadAll(io.LimitReader(m.file, yandexMaxBytes+1))
		return m.name, data, err
	}
	stem := strings.TrimSuffix(m.name, filepath.Ext(m.name))
	for _, ext := range []string{".jpg", ".png"} {
		thumb, err := s.openStored(ctx, stem+ext, s.Library.Thumb, true)
		if err != nil {
			continue
		}
		data, readErr := io.ReadAll(io.LimitReader(thumb.file, yandexMaxBytes))
		_ = thumb.file.Close()
		if readErr == nil && len(data) > 0 {
			return thumb.name, data, nil
		}
	}
	return "", nil, errYandexTooLarge
}

func (c *yandexClient) upload(ctx context.Context, name string, data []byte) (string, error) {
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	part, err := mw.CreateFormFile("upfile", name)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(data); err != nil {
		return "", err
	}
	if err := mw.Close(); err != nil {
		return "", err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.endpoint(), &body)
	if err != nil {
		return "", err
	}
	req.Header.Set("Content-Type", mw.FormDataContentType())
	resp, err := c.httpClient().Do(req)
	if err != nil {
		return "", err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return "", errors.New("yandex status " + resp.Status)
	}
	var payload struct {
		Blocks []struct {
			Params struct {
				CbirID string `json:"cbirId"`
			} `json:"params"`
		} `json:"blocks"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payload); err != nil {
		return "", err
	}
	for _, block := range payload.Blocks {
		if block.Params.CbirID != "" {
			return block.Params.CbirID, nil
		}
	}
	return "", errors.New("yandex response missing cbirId")
}
