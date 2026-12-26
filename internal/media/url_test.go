package media

import (
	"context"
	"errors"
	"net/netip"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/rawizhere/pabochan/internal/board"
)

func TestParseVideoURL(t *testing.T) {
	valid := []struct {
		raw       string
		canonical string
		host      string
	}{
		{"https://www.tiktok.com/@aespa_official/video/7321000000000000001?is_from_webapp=1", "https://www.tiktok.com/@aespa_official/video/7321000000000000001", "www.tiktok.com"},
		{"https://vm.tiktok.com/ZM6abc123/", "https://vm.tiktok.com/ZM6abc123/", "vm.tiktok.com"},
		{"https://vt.tiktok.com/ZS2xyz789", "https://vt.tiktok.com/ZS2xyz789/", "vt.tiktok.com"},
		{"https://www.youtube.com/shorts/dQw4w9WgXcQ?feature=share", "https://www.youtube.com/shorts/dQw4w9WgXcQ", "www.youtube.com"},
		{"https://youtu.be/dQw4w9WgXcQ?si=123", "https://youtu.be/dQw4w9WgXcQ", "youtu.be"},
		{"https://x.com/kpop/status/1800000000000000001/video/1", "https://x.com/i/status/1800000000000000001", "x.com"},
		{"https://mobile.twitter.com/user/statuses/1800000000000000002", "https://x.com/i/status/1800000000000000002", "x.com"},
	}
	for _, tc := range valid {
		canonical, host, name, err := parseVideoURL(tc.raw)
		if err != nil {
			t.Errorf("parseVideoURL(%q): unexpected error: %v", tc.raw, err)
			continue
		}
		if canonical != tc.canonical || host != tc.host || name == "" {
			t.Errorf("parseVideoURL(%q) = (%q, %q, %q), want (%q, %q, non-empty)", tc.raw, canonical, host, name, tc.canonical, tc.host)
		}
	}

	invalid := []string{
		"",
		"ftp://www.tiktok.com/@a/video/123",
		"file:///etc/passwd",
		"https://127.0.0.1/shorts/dQw4w9WgXcQ",
		"https://localhost/shorts/dQw4w9WgXcQ",
		"https://evil.com/@a/video/123",
		"https://tiktok.com.evil.com/@a/video/123",
		"https://www.tiktok.com:8080/@a/video/123",
		"https://user:pass@www.tiktok.com/@a/video/123",
		"https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		"https://x.com/home",
		"--exec=whoami https://x.com/a/status/1",
	}
	for _, raw := range invalid {
		if _, _, _, err := parseVideoURL(raw); err == nil {
			t.Errorf("parseVideoURL(%q): expected error", raw)
		} else if _, ok := errors.AsType[board.Invalid](err); !ok {
			t.Errorf("parseVideoURL(%q): err=%v, want board.Invalid", raw, err)
		}
	}
}

func TestCheckPublicHostSSRF(t *testing.T) {
	lib := open(t)
	blocked := []string{
		"127.0.0.1",
		"::1",
		"10.0.0.1",
		"172.16.5.1",
		"192.168.1.1",
		"169.254.169.254",
		"100.64.0.1",
		"fc00::1",
		"fe80::1",
		"0.0.0.0",
		"::ffff:127.0.0.1",
	}
	for _, raw := range blocked {
		lib.lookupNetIP = func(context.Context, string, string) ([]netip.Addr, error) {
			return []netip.Addr{netip.MustParseAddr(raw)}, nil
		}
		if err := lib.checkPublicHost(t.Context(), "x.com"); !errors.Is(err, errBlockedHost) {
			t.Errorf("ip %s: got %v, want errBlockedHost", raw, err)
		}
	}

	// Mixed public and private IPs must still be rejected.
	lib.lookupNetIP = func(context.Context, string, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("93.184.216.34"), netip.MustParseAddr("10.0.0.2")}, nil
	}
	if err := lib.checkPublicHost(t.Context(), "x.com"); !errors.Is(err, errBlockedHost) {
		t.Errorf("mixed ips: got %v, want errBlockedHost", err)
	}

	lib.lookupNetIP = func(context.Context, string, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
	}
	if err := lib.checkPublicHost(t.Context(), "x.com"); err != nil {
		t.Errorf("public ip: unexpected error %v", err)
	}
}

// downloads replaces DNS and yt-dlp: every video is a file with these bytes.
func downloads(lib *Library, video []byte) {
	lib.lookupNetIP = func(context.Context, string, string) ([]netip.Addr, error) {
		return []netip.Addr{netip.MustParseAddr("93.184.216.34")}, nil
	}
	lib.lookPath = func(string) (string, error) { return "/usr/bin/yt-dlp", nil }
	lib.runYTDLP = func(_ context.Context, _, dir string, _ []string) (string, error) {
		return "", os.WriteFile(filepath.Join(dir, "video.mp4"), video, 0o640)
	}
}

func tempFiles(t *testing.T, lib *Library) int {
	t.Helper()
	files, err := os.ReadDir(lib.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return len(files)
}

func TestStageURLErrors(t *testing.T) {
	settings := small
	settings.MaxFileMB = 1
	for name, tc := range map[string]struct {
		video []byte
		tune  func(*Library)
		want  error
	}{
		"no yt-dlp": {tune: func(l *Library) {
			l.lookPath = func(string) (string, error) { return "", errors.New("not found") }
		}, want: errNoYTDLP},
		"yt-dlp fails": {tune: func(l *Library) {
			l.runYTDLP = func(context.Context, string, string, []string) (string, error) { return "", errors.New("exit 1") }
		}, want: errDownloadFail},
		"empty file":  {want: errDownloadFail},
		"too large":   {video: make([]byte, 2<<20), want: board.Invalid("Файл больше 1 МБ.")},
		"not a video": {video: []byte("fake-mp4-data"), want: errUnsupported},
	} {
		t.Run(name, func(t *testing.T) {
			lib := open(t)
			downloads(lib, tc.video)
			if tc.tune != nil {
				tc.tune(lib)
			}
			if _, err := lib.StageURL(t.Context(), "https://x.com/a/status/12345", 0, settings); !errors.Is(err, tc.want) {
				t.Errorf("got %v, want %v", err, tc.want)
			}
			if n := tempFiles(t, lib); n != 0 {
				t.Errorf("%d temporary directories left", n)
			}
		})
	}
}

func TestRotateVideo(t *testing.T) {
	if _, err := exec.LookPath("ffmpeg"); err != nil {
		t.Skip("ffmpeg not installed")
	}
	dir := t.TempDir()
	srcPath := filepath.Join(dir, "clip.mp4")
	cmd := exec.CommandContext(t.Context(), "ffmpeg", "-v", "error",
		"-f", "lavfi", "-i", "color=c=blue:s=64x32:d=0.4",
		"-c:v", "libx264", "-pix_fmt", "yuv420p", "-y", srcPath)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("generate test mp4: %v: %s", err, out)
	}
	raw, err := os.ReadFile(srcPath)
	if err != nil {
		t.Fatal(err)
	}
	lib := open(t)
	downloads(lib, raw)
	staged, err := lib.StageURL(t.Context(), "https://x.com/a/status/12345", 90, small)
	if err != nil {
		t.Fatalf("StageURL(90): %v", err)
	}
	if n := tempFiles(t, lib); n != 1 {
		t.Errorf("%d temporary directories, want only the staged one", n)
	}
	defer staged.Discard()
	if staged.File.Width != 32 || staged.File.Height != 64 {
		t.Fatalf("rotated size = %dx%d, want 32x64", staged.File.Width, staged.File.Height)
	}

	if _, err := lib.StageURL(t.Context(), "https://x.com/a/status/12345", 45, small); !errors.Is(err, errInvalidRotate) {
		t.Fatalf("invalid rotation: got %v, want errInvalidRotate", err)
	}
}
