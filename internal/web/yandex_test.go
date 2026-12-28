package web

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/png"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rawizhere/pabochan/internal/board"
	"github.com/rawizhere/pabochan/internal/media"
	"github.com/rawizhere/pabochan/internal/store/storetest"
	"github.com/rawizhere/pabochan/internal/web/view"
)

func TestYandexSearch(t *testing.T) {
	lib, err := media.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var pngBuf bytes.Buffer
	img := image.NewRGBA(image.Rect(0, 0, 8, 8))
	img.Set(0, 0, color.RGBA{R: 255, A: 255})
	if err := png.Encode(&pngBuf, img); err != nil {
		t.Fatal(err)
	}
	staged, err := lib.Stage(t.Context(), bytes.NewReader(pngBuf.Bytes()), "sample.png", board.DefaultSettings())
	if err != nil {
		t.Fatal(err)
	}
	defer staged.Discard()
	if err := staged.Keep(); err != nil {
		t.Fatal(err)
	}
	storedName := staged.File.SourceName()

	var hits atomic.Int32
	var failUpstream atomic.Bool
	var uploadedName atomic.Value
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if failUpstream.Load() {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		_, fh, err := r.FormFile("upfile")
		if err != nil || fh.Filename == "" {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		uploadedName.Store(fh.Filename)
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"blocks":[{"params":{"cbirId":"123/abc"}}]}`))
	}))
	defer upstream.Close()

	st := storetest.New(t, storetest.Relaxed())
	srv := &Server{
		Deps:         Deps{Store: st, Library: lib},
		yandexLimits: newLimiter(time.Millisecond, 20),
		site:         view.Site{BaseURL: "https://example.com"},
		yandex:       yandexClient{uploadURL: upstream.URL, client: upstream.Client()},
	}
	call := func(name string) (*httptest.ResponseRecorder, error) {
		req := httptest.NewRequest(http.MethodGet, "/media/yandex/"+name, http.NoBody)
		req.SetPathValue("name", name)
		rec := httptest.NewRecorder()
		err := srv.yandexSearch(rec, req, &visitor{actor: []byte("actor")})
		return rec, err
	}

	if _, err := call("abc.mp4"); !errors.Is(err, board.ErrNotFound) {
		t.Fatalf("non-image error = %v, want ErrNotFound", err)
	}
	if _, err := call(strings.Repeat("0", 64) + ".png"); !errors.Is(err, board.ErrNotFound) {
		t.Fatalf("missing image error = %v, want ErrNotFound", err)
	}

	rec, err := call(storedName)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusFound || rec.Header().Get("Location") != "https://yandex.ru/images/search?rpt=imageview&cbir_id=123%2Fabc" {
		t.Fatalf("first redirect: %d %q", rec.Code, rec.Header().Get("Location"))
	}
	rec, err = call(storedName)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusFound || hits.Load() != 1 {
		t.Fatalf("cached redirect: code=%d hits=%d", rec.Code, hits.Load())
	}

	srv.yandex.mu.Lock()
	clear(srv.yandex.byName)
	srv.yandex.mu.Unlock()
	failUpstream.Store(true)

	rec, err = call(storedName)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("upstream failure: code=%d, want 502", rec.Code)
	}

	failUpstream.Store(false)
	srcPath, err := lib.Source(storedName)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(srcPath, make([]byte, yandexMaxBytes+1), 0o600); err != nil {
		t.Fatal(err)
	}
	rec, err = call(storedName)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusFound || uploadedName.Load() != staged.File.ThumbName() {
		t.Fatalf("large image thumb fallback: code=%d uploaded=%v want=%s", rec.Code, uploadedName.Load(), staged.File.ThumbName())
	}

	srv.yandex.mu.Lock()
	clear(srv.yandex.byName)
	srv.yandex.mu.Unlock()
	thumbPath, err := lib.Thumb(staged.File.ThumbName())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Remove(thumbPath); err != nil {
		t.Fatal(err)
	}
	rec, err = call(storedName)
	if err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusBadGateway {
		t.Fatalf("large image without thumb: code=%d, want 502", rec.Code)
	}
}
