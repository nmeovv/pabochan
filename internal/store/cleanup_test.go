package store_test

import (
	"bytes"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"path/filepath"
	"testing"

	"github.com/rawizhere/pabochan/internal/board"
	"github.com/rawizhere/pabochan/internal/media"
	"github.com/rawizhere/pabochan/internal/store"
	"github.com/rawizhere/pabochan/internal/store/storetest"
)

func TestSimilarBan(t *testing.T) {
	settings := storetest.Relaxed()
	s := storetest.New(t, settings)
	storetest.Board(t, s, "kpop", nil)
	a, b := testFile("a"), testFile("b")
	a.Fingerprint = 0x456789ab01234567
	b.Fingerprint = a.Fingerprint ^ 127
	keep := func() error { return nil }
	id, err := s.SaveFile(ctx, a, keep)
	if err != nil {
		t.Fatal(err)
	}
	op := post(t, s, store.NewPost{Body: "first", Files: []store.Attachment{{FileID: id}}})
	if _, err := s.Moderate(ctx, storetest.Admin, op, store.Verdict{BanFiles: true, Delete: true}); err != nil {
		t.Fatal(err)
	}
	copyID, err := s.SaveFile(ctx, b, keep)
	if err != nil {
		t.Fatal(err)
	}
	settings.SimilarBans = true
	if err := s.SaveSettings(ctx, storetest.Admin, settings); err != nil {
		t.Fatal(err)
	}
	if _, err := s.SaveFile(ctx, b, keep); err == nil {
		t.Fatal("accepted copy")
	}
	if _, err := s.CreatePost(ctx, store.NewPost{Board: "kpop", Staff: storetest.Admin, Subject: "copy", Files: []store.Attachment{{FileID: copyID}}}); err == nil {
		t.Fatal("reattached copy")
	}
	saveFile(t, s, "c")
}

func TestCleanMedia(t *testing.T) {
	s, dsn := storetest.Open(t, storetest.Relaxed())
	storetest.Board(t, s, "kpop", nil)
	root := t.TempDir()
	lib, err := media.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	img := image.NewGray(image.Rect(0, 0, 100, 100))
	for y := range 100 {
		for x := range 50 {
			img.SetGray(x, y, color.Gray{Y: 200})
		}
	}
	if err := jpeg.Encode(&buf, img, nil); err != nil {
		t.Fatal(err)
	}
	clean, err := lib.Stage(ctx, bytes.NewReader(buf.Bytes()), "x.jpg", storetest.Relaxed())
	if err != nil {
		t.Fatal(err)
	}
	defer clean.Discard()
	id, err := s.SaveFile(ctx, clean.File, clean.Keep)
	if err != nil {
		t.Fatal(err)
	}
	dirty := append(buf.Bytes(), []byte("GPS")...)
	old := clean.File
	old.SHA256 = fmt.Sprintf("%x", sha256.Sum256(dirty))
	path, err := lib.Source(old.SourceName())
	if err != nil {
		t.Fatal(err)
	}
	if err = os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	oldID, err := s.SaveFile(ctx, old, func() error { return os.WriteFile(path, dirty, 0o600) })
	if err != nil {
		t.Fatal(err)
	}
	op := post(t, s, store.NewPost{Body: "legacy", Files: []store.Attachment{{FileID: oldID}}})
	sqlExec(t, dsn, `INSERT INTO media_aliases(original,thumbnail,file_id) VALUES ('earlier.jpg','earlier.jpg',$1)`, oldID)
	sqlExec(t, dsn, `UPDATE files SET clean_after=now(), fingerprint=0 WHERE id=$1`, oldID)
	if err = s.CleanMedia(ctx, lib); err != nil {
		t.Fatal(err)
	}
	if got := thread(t, s, op).Posts[0].Files[0].ID; got != id {
		t.Fatal(got)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal("original lost before collection", err)
	}
	lib, err = media.Open(root)
	if err != nil {
		t.Fatal(err)
	}
	if err = s.DropUnusedFiles(ctx, lib.Remove); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("old original still public")
	}
	for _, thumb := range []bool{false, true} {
		if earlier, err := s.MediaAlias(ctx, "earlier.jpg", thumb); err != nil || earlier != clean.File.SourceName() {
			t.Fatal(earlier, err)
		}
		name, err := s.MediaAlias(ctx, old.SourceName(), thumb)
		if err != nil || name != clean.File.SourceName() {
			t.Fatal(name, err)
		}
	}
	if err = s.CleanMedia(ctx, lib); err != nil {
		t.Fatal(err)
	}
	sqlExec(t, dsn, `DO $$ BEGIN IF NOT EXISTS(SELECT FROM files WHERE fingerprint<>0 AND clean_after IS NULL) THEN RAISE EXCEPTION 'missing hash'; END IF; END $$`)
}

func TestFailedPublicationAndCollectorRetry(t *testing.T) {
	s, dsn := storetest.Open(t, storetest.Relaxed())
	failed := errors.New("write failed")
	if _, err := s.SaveFile(ctx, testFile("a"), func() error { return failed }); !errors.Is(err, failed) {
		t.Fatal(err)
	}
	sqlExec(t, dsn, `DO $$ BEGIN IF EXISTS(SELECT FROM files) THEN RAISE EXCEPTION 'incomplete file'; END IF; END $$`)
	sqlExec(t, dsn, `UPDATE media_cleanup_queue SET ready_at=now()`)
	saveFile(t, s, "b")
	sqlExec(t, dsn, "UPDATE files SET touched_at='-infinity'")
	var seen []string
	err := s.DropUnusedFiles(ctx, func(f board.File) error {
		seen = append(seen, f.SHA256)
		if len(seen) == 1 {
			return failed
		}
		return nil
	})
	if !errors.Is(err, failed) || len(seen) != 2 {
		t.Fatal(err, seen)
	}
	var retried []string
	err = s.DropUnusedFiles(ctx, func(f board.File) error { retried = append(retried, f.SHA256); return nil })
	if err != nil || len(retried) != 1 || retried[0] != seen[0] {
		t.Fatal(err, retried)
	}
}

func TestDuplicateFileMetadata(t *testing.T) {
	s := storetest.New(t, storetest.Relaxed())
	storetest.Board(t, s, "kpop", nil)
	id := saveFile(t, s, "a")
	op := post(t, s, store.NewPost{Body: "photo", Files: []store.Attachment{{FileID: id}}})
	version := s.Changes()
	if saveFile(t, s, "a") != id || s.Changes() != version {
		t.Fatal("duplicate changed pages")
	}
	f := testFile("a")
	f.ThumbExt, f.ThumbWidth = "png", 42
	if _, err := s.SaveFile(ctx, f, func() error { return nil }); err != nil {
		t.Fatal(err)
	}
	got := thread(t, s, op).Posts[0].Files[0]
	if s.Changes() == version || got.ThumbExt != "png" || got.ThumbWidth != 42 {
		t.Fatal(got)
	}
}

func TestReuploadBeforeCleanup(t *testing.T) {
	s, dsn := storetest.Open(t, storetest.Relaxed())
	old := saveFile(t, s, "a")
	sqlExec(t, dsn, "UPDATE files SET touched_at='-infinity'")
	failed := errors.New("disk busy")
	if err := s.DropUnusedFiles(ctx, func(board.File) error { return failed }); !errors.Is(err, failed) {
		t.Fatal(err)
	}
	if saveFile(t, s, "a") == old {
		t.Fatal("uncommitted deletion")
	}
	if err := s.DropUnusedFiles(ctx, func(board.File) error { t.Fatal("removed new copy"); return nil }); err != nil {
		t.Fatal(err)
	}
}

func TestCancelledCommitCollectsPublishedFile(t *testing.T) {
	s, dsn := storetest.Open(t, storetest.Relaxed())
	lib, err := media.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewGray(image.Rect(0, 0, 10, 10)), nil); err != nil {
		t.Fatal(err)
	}
	staged, err := lib.Stage(ctx, &buf, "a.jpg", storetest.Relaxed())
	if err != nil {
		t.Fatal(err)
	}
	defer staged.Discard()
	upload, cancel := context.WithCancel(t.Context())
	defer cancel()
	_, err = s.SaveFile(upload, staged.File, func() error {
		if err := staged.Keep(); err != nil {
			return err
		}
		cancel()
		return nil
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("commit: %v", err)
	}
	path, err := lib.Source(staged.File.SourceName())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	sqlExec(t, dsn, "UPDATE media_cleanup_queue SET ready_at=now()")
	if err := s.DropUnusedFiles(ctx, lib.Remove); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("untracked original", err)
	}
}
