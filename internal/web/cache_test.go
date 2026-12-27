package web

import (
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/rawizhere/pabochan/internal/board"
	"github.com/rawizhere/pabochan/internal/web/view"

	"github.com/a-h/templ"
)

func TestFragments(t *testing.T) {
	c := fragments{builds: newGate(parallelBuilds, buildQueue)}
	var builds atomic.Int32
	var failure error
	build := func(context.Context) (fragment, templ.Component, error) {
		builds.Add(1)
		return fragment{pages: 3}, templ.Raw("x"), failure
	}
	read := func(changes uint64) {
		if f, err := c.get(t.Context(), "k", changes, build); err != nil || f.pages != 3 || f.size < 1 {
			t.Errorf("fragment %+v, %v", f, err)
		}
	}
	var readers sync.WaitGroup
	for range 50 {
		readers.Go(func() { read(1) })
	}
	readers.Wait()
	if n := builds.Swap(0); n != 1 {
		t.Errorf("%d builds for one version", n)
	}

	// A write in the middle of a build must not leave the old page in the cache.
	_, err := c.get(t.Context(), "slow", 1, func(ctx context.Context) (fragment, templ.Component, error) {
		read(2)
		return build(ctx)
	})
	if err != nil {
		t.Fatal(err)
	}
	builds.Store(0)
	read(2)
	if builds.Load() != 0 {
		t.Error("the late build evicted the new version")
	}
	if _, err := c.get(t.Context(), "slow", 2, build); err != nil || builds.Load() != 1 {
		t.Fatal("the old result survived", err)
	}
	builds.Store(0)

	failure = errors.New("database")
	for range 2 {
		if _, err := c.get(t.Context(), "bad", 2, build); !errors.Is(err, failure) {
			t.Errorf("error %v", err)
		}
	}
	if n := builds.Load(); n != 2 {
		t.Errorf("%d builds, want 2: errors are not cached", n)
	}
}

func TestLateReaderKeepsNewVersion(t *testing.T) {
	c := fragments{builds: newGate(parallelBuilds, buildQueue)}
	for _, version := range []uint64{2, 1, 2} {
		f, err := c.get(t.Context(), "key", version, func(context.Context) (fragment, templ.Component, error) {
			return fragment{pages: int(version)}, templ.Raw("post"), nil
		})
		if err != nil || f.pages != int(version) || c.version != 2 {
			t.Fatalf("read %d, cache %d, pages %d: %v", version, c.version, f.pages, err)
		}
	}
}

func BenchmarkThreadFragment(b *testing.B) {
	thread := board.Thread{ID: 1, Board: "kpop", PostCount: 1000, Posts: make([]board.Post, 1000)}
	for i := range thread.Posts {
		thread.Posts[i] = board.Post{ID: int64(i + 1), ThreadID: 1, Board: "kpop", Body: "Привет **мир**!", ReactionsEnabled: true}
	}
	for _, tc := range []struct {
		name    string
		reserve bool
	}{{"unreserved", false}, {"reserved", true}} {
		b.Run(tc.name, func(b *testing.B) {
			c := fragments{builds: newGate(parallelBuilds, buildQueue)}
			build := func(context.Context) (fragment, templ.Component, error) {
				var f fragment
				if tc.reserve {
					f.size = postsSizeHint(thread.Posts)
				}
				return f, view.Posts(thread, 0, 1000, time.UTC), nil
			}
			b.ReportAllocs()
			var version uint64
			for b.Loop() {
				version++
				if _, err := c.get(b.Context(), "thread", version, build); err != nil {
					b.Fatal(err)
				}
			}
		})
	}
}
