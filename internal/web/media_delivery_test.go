package web_test

import (
	"bytes"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/rawizhere/pabochan/internal/board"
	"github.com/rawizhere/pabochan/internal/media"
	"github.com/rawizhere/pabochan/internal/store/storetest"
)

func TestPublicMediaDelivery(t *testing.T) {
	var queries queryCount
	settings := storetest.Relaxed()
	settings.Releases = true
	s := newSite(t, settings, func(c *pgxpool.Config) { c.ConnConfig.Tracer = &queries })

	const password = "long enough password"
	if err := s.store.CreateAccount(t.Context(), nil, "staff", password, true); err != nil {
		t.Fatal(err)
	}
	staff := s.browser()
	staff.form("/staff/login", "name", "staff", "password", password)

	lib, err := media.Open(s.data)
	if err != nil {
		t.Fatal(err)
	}
	coverName, err := lib.SaveCover(t.Context(), photo())
	if err != nil {
		t.Fatal(err)
	}
	if err := lib.SaveSticker("stk123", bytes.NewReader([]byte("RIFF\x00\x00\x00\x00WEBP"))); err != nil {
		t.Fatal(err)
	}

	origSHA := strings.Repeat("a", 64)
	origName := origSHA + ".jpg"
	thumbName := origSHA + ".webp"
	origBody := []byte("0123456789abcdef")
	thumbBody := []byte("thumb-v1")
	origPath := filepath.Join(s.data, "media", origSHA[:2], origName)
	thumbPath := filepath.Join(s.data, "thumb", origSHA[:2], thumbName)
	for path, data := range map[string][]byte{origPath: origBody, thumbPath: thumbBody} {
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, data, 0o600); err != nil {
			t.Fatal(err)
		}
	}

	mediaPath := "/media/" + origName
	thumbURL := "/thumb/" + thumbName
	stickerURL := "/sticker/stk123.webp"
	coverURL := "/releases/cover/" + coverName

	for _, path := range []string{mediaPath, thumbURL, stickerURL, coverURL} {
		queries.n.Store(0)
		p := staff.get(path)
		if p.status != http.StatusOK {
			t.Fatalf("%s: got %d", path, p.status)
		}
		if got := queries.n.Load(); got != 0 {
			t.Errorf("%s: ran %d DB queries for staff session, want 0", path, got)
		}
		if cc := p.header.Get("Cache-Control"); !strings.Contains(cc, "immutable") {
			t.Errorf("%s: Cache-Control=%q", path, cc)
		}
		if cdn := p.header.Get("CDN-Cache-Control"); cdn != "public, max-age=600" {
			t.Errorf("%s: CDN-Cache-Control=%q", path, cdn)
		}
		if csp := p.header.Get("Content-Security-Policy"); csp != "default-src 'none'; sandbox" {
			t.Errorf("%s: CSP=%q", path, csp)
		}
		if nosniff := p.header.Get("X-Content-Type-Options"); nosniff != "nosniff" {
			t.Errorf("%s: X-Content-Type-Options=%q", path, nosniff)
		}
	}

	for path, wantETag := range map[string]string{
		mediaPath: `"` + origName + `"`,
		coverURL:  `"` + coverName + `"`,
	} {
		p := staff.get(path)
		if got := p.header.Get("ETag"); got != wantETag {
			t.Errorf("%s: ETag=%q, want %q", path, got, wantETag)
		}
		req, _ := http.NewRequest(http.MethodGet, s.url+path, nil)
		req.Header.Set("If-None-Match", wantETag)
		if cond := staff.do(req); cond.status != http.StatusNotModified {
			t.Errorf("%s If-None-Match: got %d, want 304", path, cond.status)
		}
	}

	for _, tc := range []struct {
		url  string
		path string
		next []byte
	}{
		{thumbURL, thumbPath, []byte("thumb-v2-longer")},
		{stickerURL, filepath.Join(s.data, "stickers", "stk123.webp"), []byte("RIFF\x00\x00\x00\x00WEBP-v2")},
	} {
		first := staff.get(tc.url)
		etag := first.header.Get("ETag")
		if !strings.HasPrefix(etag, `W/"`) {
			t.Fatalf("%s: ETag=%q, want weak ETag", tc.url, etag)
		}
		req, _ := http.NewRequest(http.MethodGet, s.url+tc.url, nil)
		req.Header.Set("If-None-Match", etag)
		if cond := staff.do(req); cond.status != http.StatusNotModified {
			t.Errorf("%s If-None-Match: got %d, want 304", tc.url, cond.status)
		}
		if err := os.WriteFile(tc.path, tc.next, 0o600); err != nil {
			t.Fatal(err)
		}
		future := time.Now().Add(2 * time.Second)
		if err := os.Chtimes(tc.path, future, future); err != nil {
			t.Fatal(err)
		}
		req2, _ := http.NewRequest(http.MethodGet, s.url+tc.url, nil)
		req2.Header.Set("If-None-Match", etag)
		updated := staff.do(req2)
		if updated.status != http.StatusOK {
			t.Errorf("%s after replace: got %d, want 200", tc.url, updated.status)
		}
		if updated.header.Get("ETag") == etag {
			t.Errorf("%s after replace: ETag did not change (%q)", tc.url, etag)
		}
	}

	rangeReq, _ := http.NewRequest(http.MethodGet, s.url+mediaPath, nil)
	rangeReq.Header.Set("Range", "bytes=0-3")
	partial := staff.do(rangeReq)
	if partial.status != http.StatusPartialContent || partial.body != "0123" {
		t.Errorf("range: status=%d body=%q", partial.status, partial.body)
	}
	if cr := partial.header.Get("Content-Range"); cr != "bytes 0-3/16" {
		t.Errorf("Content-Range=%q, want bytes 0-3/16", cr)
	}

	rangeReq.Header.Set("Range", "bytes=1000-")
	if bad := staff.do(rangeReq); bad.status != http.StatusRequestedRangeNotSatisfiable || bad.header.Get("CDN-Cache-Control") != "" || strings.Contains(bad.header.Get("Cache-Control"), "public") {
		t.Fatal(bad.status, bad.header)
	}
	oldSHA := strings.Repeat("d", 64)
	f := board.File{SHA256: origSHA, Kind: board.KindImage, Ext: "jpg", ThumbExt: "webp", Size: int64(len(origBody)), Width: 1, Height: 1}
	fileID, err := s.store.SaveFile(t.Context(), f, func() error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	conn, err := pgx.Connect(t.Context(), s.dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = conn.Close(t.Context()) }()
	if _, err := conn.Exec(t.Context(), `INSERT INTO media_aliases (original, thumbnail, file_id) VALUES ($1, $2, $3)`, oldSHA+".png", oldSHA+".jpg", fileID); err != nil {
		t.Fatal(err)
	}
	aliasOrig := staff.get("/media/" + oldSHA + ".png")
	if aliasOrig.status != http.StatusOK || aliasOrig.header.Get("ETag") != `"`+origName+`"` {
		t.Errorf("alias original: status=%d etag=%q", aliasOrig.status, aliasOrig.header.Get("ETag"))
	}
	aliasThumb := staff.get("/thumb/" + oldSHA + ".jpg")
	if aliasThumb.status != http.StatusOK || !strings.HasPrefix(aliasThumb.header.Get("ETag"), `W/"`) {
		t.Errorf("alias thumb: status=%d etag=%q", aliasThumb.status, aliasThumb.header.Get("ETag"))
	}

	for _, missing := range []string{
		"/media/" + strings.Repeat("e", 64) + ".jpg",
		"/thumb/" + strings.Repeat("e", 64) + ".webp",
		"/sticker/missing.webp",
		"/releases/cover/" + strings.Repeat("e", 64) + ".jpg",
	} {
		p := staff.get(missing)
		if p.status != http.StatusNotFound {
			t.Errorf("%s: got %d, want 404", missing, p.status)
		}
		if cc := p.header.Get("Cache-Control"); strings.Contains(cc, "public") || strings.Contains(cc, "immutable") {
			t.Errorf("%s: 404 Cache-Control=%q", missing, cc)
		}
		if cdn := p.header.Get("CDN-Cache-Control"); cdn != "" {
			t.Errorf("%s: 404 CDN-Cache-Control=%q", missing, cdn)
		}
	}

	settings.Releases = false
	if err := s.store.SaveSettings(t.Context(), storetest.Admin, settings); err != nil {
		t.Fatal(err)
	}
	gated := staff.get(coverURL)
	if gated.status != http.StatusNotFound {
		t.Errorf("cover with releases off: got %d, want 404", gated.status)
	}
	if cc := gated.header.Get("Cache-Control"); strings.Contains(cc, "public") || strings.Contains(cc, "immutable") {
		t.Errorf("cover with releases off: Cache-Control=%q", cc)
	}
}

func TestStaticIconCache(t *testing.T) {
	b := newSite(t, storetest.Relaxed()).browser()

	icon := b.get("/static/icons/aespa.png")
	if icon.status != http.StatusOK {
		t.Fatalf("icon: got %d", icon.status)
	}
	cc := icon.header.Get("Cache-Control")
	if cc != "public, max-age=86400" || strings.Contains(cc, "immutable") {
		t.Errorf("icon Cache-Control=%q", cc)
	}
	etag := icon.header.Get("ETag")
	if etag == "" || strings.HasPrefix(etag, "W/") {
		t.Errorf("icon ETag=%q, want strong ETag", etag)
	}
	req, _ := http.NewRequest(http.MethodGet, b.url+"/static/icons/aespa.png", nil)
	req.Header.Set("If-None-Match", etag)
	if cond := b.do(req); cond.status != http.StatusNotModified {
		t.Errorf("icon If-None-Match: got %d, want 304", cond.status)
	}

	missing := b.get("/static/icons/missing.png")
	if missing.status != http.StatusNotFound {
		t.Errorf("missing icon: got %d, want 404", missing.status)
	}
	if cc := missing.header.Get("Cache-Control"); strings.Contains(cc, "public") || strings.Contains(cc, "immutable") {
		t.Errorf("missing icon Cache-Control=%q", cc)
	}
}
