package web

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/a-h/templ"
)

func TestBusyServerRefusesNewPages(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := fragments{builds: newGate(1, time.Second)}
		release := make(chan struct{})
		go func() {
			_, _ = c.get(t.Context(), "slow", 1, func(context.Context) (fragment, templ.Component, error) {
				<-release
				return fragment{}, templ.Raw("slow"), nil
			})
		}()
		synctest.Wait()
		quick := func(context.Context) (fragment, templ.Component, error) { return fragment{}, templ.Raw("quick"), nil }
		start := time.Now()
		_, err := c.get(t.Context(), "quick", 1, quick)
		if !errors.Is(err, errBusy) || time.Since(start) != time.Second {
			t.Fatalf("after %v: %v", time.Since(start), err)
		}
		if status, _ := explain(t.Context(), err); status != http.StatusServiceUnavailable {
			t.Errorf("status %d", status)
		}
		close(release)
		synctest.Wait()
		if _, err := c.get(t.Context(), "quick", 1, quick); err != nil {
			t.Errorf("a free server: %v", err)
		}
	})
}

type uploadResponse struct{ *httptest.ResponseRecorder }

func (uploadResponse) SetReadDeadline(time.Time) error  { return nil }
func (uploadResponse) SetWriteDeadline(time.Time) error { return nil }

func TestUploadSlots(t *testing.T) {
	s := Server{uploads: make(chan struct{}, 1)}
	s.uploads <- struct{}{}
	if err := s.readUpload(nil, nil); !errors.Is(err, errBusy) {
		t.Fatal(err)
	}
	<-s.uploads
	for range 2 {
		req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader("--form--\r\n"))
		req.Header.Set("Content-Type", "multipart/form-data; boundary=form")
		if err := s.readUpload(uploadResponse{httptest.NewRecorder()}, req); err != nil {
			t.Fatal(err)
		}
		if len(s.uploads) != 0 {
			t.Fatal("processing holds the upload slot")
		}
	}
}
