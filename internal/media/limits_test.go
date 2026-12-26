package media

import (
	"bytes"
	"context"
	"errors"
	"image"
	"os"
	"sync"
	"testing"
	"time"

	"golang.org/x/image/draw"

	"github.com/rawizhere/pabochan/internal/board"
)

func TestImageBudget(t *testing.T) {
	settings := small
	settings.MaxFileMB = 2000
	src := bytes.NewReader(append([]byte(pngMagic), make([]byte, 91<<20)...))
	_, err := open(t).Stage(t.Context(), src, "large.png", settings)
	if _, ok := errors.AsType[board.Invalid](err); !ok || src.Len() == 0 {
		t.Errorf("read entire oversized image: %v", err)
	}
}

func TestQueueFull(t *testing.T) {
	l := open(t)
	ctx, cancel := context.WithTimeout(t.Context(), time.Second)
	defer cancel()
	if err := l.jobs.Acquire(ctx, parallelJobs); err != nil {
		t.Fatal(err)
	}
	defer l.jobs.Release(parallelJobs)
	data := jpegBytes(t, 2, 2)
	done := make(chan error, 12)
	for range cap(done) {
		go func() { _, err := l.Stage(ctx, bytes.NewReader(data), "a.jpg", small); done <- err }()
	}
	busy := 0
	for range cap(done) {
		if err := <-done; err != nil && !errors.Is(err, context.DeadlineExceeded) {
			busy++
		}
	}
	if busy == 0 {
		t.Fatal("all jobs queued")
	}
}

func TestCoverUsesImageBudget(t *testing.T) {
	l := open(t)
	src := jpegBytes(t, 600, 400)
	if !l.jobs.TryAcquire(parallelJobs) {
		t.Fatal("busy")
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := l.SaveCover(ctx, src); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	l.jobs.Release(parallelJobs)
	var wg sync.WaitGroup
	for range 8 {
		wg.Go(func() {
			if _, err := l.SaveCover(t.Context(), src); err != nil {
				t.Error(err)
			}
		})
	}
	wg.Wait()
	if files, err := os.ReadDir(l.TempDir()); err != nil || len(files) != 0 {
		t.Fatal(files, err)
	}
}

func TestDownloadCapacity(t *testing.T) {
	l := open(t)
	for range cap(l.downloads) {
		l.downloads <- struct{}{}
	}
	if _, err := l.DownloadVideo(t.Context(), "https://x.com/a/status/12345", 40); !errors.Is(err, ErrBusy) {
		t.Fatal(err)
	}
}

func TestDisabledVideoStopsAfterSniff(t *testing.T) {
	s := small
	s.AudioVideo = false
	src := bytes.NewReader(append([]byte("OggS"), make([]byte, 1<<20)...))
	if _, err := open(t).Stage(t.Context(), src, "a.ogg", s); !errors.Is(err, errOnlyImages) || src.Len() == 0 {
		t.Fatal(err, src.Len())
	}
}

func TestToolTempDir(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TMPDIR", dir)
	out, err := run(t.Context(), "printenv", "TMPDIR")
	if err != nil || string(out) != dir+"\n" {
		t.Fatal(string(out), err)
	}
}

func TestResizePlanMatchesCatmullRom(t *testing.T) {
	for _, size := range []image.Point{{600, 400}, {600, 400}, {401, 599}, {600, 400}} {
		src := sample(size.X, size.Y, 200)
		got := shrink(src, thumbBox)
		want := image.NewRGBA(got.Bounds())
		draw.CatmullRom.Scale(want, want.Bounds(), src, src.Bounds(), draw.Src, nil)
		if !bytes.Equal(want.Pix, got.Pix) {
			t.Fatal(size)
		}
	}
}

func TestCancelledStageSkipsInput(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	src := bytes.NewReader(jpegBytes(t, 100, 100))
	if _, err := open(t).Stage(ctx, src, "a.jpg", small); !errors.Is(err, context.Canceled) || int64(src.Len()) != src.Size() {
		t.Fatal(err, src.Len())
	}
}
