package media

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"time"
	"unicode/utf8"

	"github.com/rawizhere/pabochan/internal/board"
)

const (
	downloadTimeout = 90 * time.Second
	dnsTimeout      = 5 * time.Second
	maxVideoURL     = 500
	maxYTDLPStderr  = 4096
)

const (
	errBadVideoURL   = board.Invalid("Only TikTok, YouTube Shorts and X links are supported.")
	errBlockedHost   = board.Invalid("The server does not download files from this address.")
	errNoYTDLP       = board.Invalid("The server is not set up to download from links.")
	errDownloadFail  = board.Invalid("Could not download the video from the link.")
	errDownloadSlow  = board.Invalid("The video took too long to download.")
	errInvalidRotate = board.Invalid("Video rotation must be 0, 90, 180 or 270 degrees.")
)

var (
	youtubeIDRe   = regexp.MustCompile(`^[A-Za-z0-9_-]{11}$`)
	tiktokPathRe  = regexp.MustCompile(`^/(?:@[A-Za-z0-9_.-]+/video/([0-9]+)|v/([0-9]+)|t/([A-Za-z0-9_-]+))$`)
	tiktokShortRe = regexp.MustCompile(`^/[A-Za-z0-9_-]+$`)
	twitterPostRe = regexp.MustCompile(`^/[A-Za-z0-9_]+(?:/web)?/status(?:es)?/([0-9]+)(?:/(?:photo|video)/[0-9]+)?$`)
)

func validRotation(deg int) bool {
	return deg == 0 || deg == 90 || deg == 180 || deg == 270
}

// CheckVideoURL applies the rules that need no download.
func CheckVideoURL(raw string, rotate int) error {
	if !validRotation(rotate) {
		return errInvalidRotate
	}
	_, _, _, err := parseVideoURL(raw)
	return err
}

func parseVideoURL(raw string) (canonicalURL, host, name string, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" || utf8.RuneCountInString(raw) > maxVideoURL {
		return "", "", "", errBadVideoURL
	}
	u, err := url.Parse(raw)
	if err != nil || u.User != nil || (u.Scheme != "http" && u.Scheme != "https") || u.RawPath != "" || u.Port() != "" {
		return "", "", "", errBadVideoURL
	}
	host = strings.ToLower(u.Hostname())
	if host == "" || net.ParseIP(host) != nil {
		return "", "", "", errBadVideoURL
	}
	path := strings.TrimSuffix(u.Path, "/")
	switch host {
	case "tiktok.com", "www.tiktok.com", "m.tiktok.com":
		if m := tiktokPathRe.FindStringSubmatch(path); m != nil {
			id := strings.Join(m[1:], "")
			return "https://www.tiktok.com" + path, "www.tiktok.com", "tiktok_" + id + ".mp4", nil
		}
	case "vm.tiktok.com", "vt.tiktok.com":
		if tiktokShortRe.MatchString(path) {
			return "https://" + host + path + "/", host, "tiktok_" + path[1:] + ".mp4", nil
		}
	case "youtube.com", "www.youtube.com", "m.youtube.com":
		kind, id, rest := strings.Cut(strings.TrimPrefix(path, "/"), "/")
		if rest && kind == "shorts" && youtubeIDRe.MatchString(id) {
			return "https://www.youtube.com/shorts/" + id, "www.youtube.com", "shorts_" + id + ".mp4", nil
		}
	case "youtu.be":
		id := strings.TrimPrefix(path, "/")
		if youtubeIDRe.MatchString(id) {
			return "https://youtu.be/" + id, "youtu.be", "youtube_" + id + ".mp4", nil
		}
	case "x.com", "www.x.com", "mobile.x.com", "twitter.com", "www.twitter.com", "mobile.twitter.com":
		if m := twitterPostRe.FindStringSubmatch(path); m != nil {
			return "https://x.com/i/status/" + m[1], "x.com", "x_" + m[1] + ".mp4", nil
		}
	}
	return "", "", "", errBadVideoURL
}

func isPublicIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsValid() || !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() ||
		ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return false
	}
	if ip.Is4() {
		b := ip.As4()
		// Reject RFC 6598 CGNAT (100.64.0.0/10) and RFC 2544 benchmark (198.18.0.0/15).
		if b[0] == 100 && b[1] >= 64 && b[1] <= 127 {
			return false
		}
		if b[0] == 198 && (b[1] == 18 || b[1] == 19) {
			return false
		}
	}
	return true
}

func (l *Library) checkPublicHost(ctx context.Context, host string) error {
	ctx, cancel := context.WithTimeout(ctx, dnsTimeout)
	defer cancel()
	ips, err := l.lookupNetIP(ctx, "ip", host)
	if err != nil || len(ips) == 0 {
		return errBlockedHost
	}
	for _, ip := range ips {
		if !isPublicIP(ip) {
			return errBlockedHost
		}
	}
	return nil
}

type downloaded struct {
	name string
	path string
	dir  string
}

// StageURL downloads a video from a supported site and stages it. The caller must Discard the result.
func (l *Library) StageURL(ctx context.Context, rawURL string, rotate int, settings board.Settings) (*Staged, error) {
	video, err := l.downloadVideo(ctx, rawURL, settings.MaxFileMB)
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(video.dir) }()
	src, err := os.Open(video.path)
	if err != nil {
		return nil, err
	}
	defer func() { _ = src.Close() }()
	return l.stage(ctx, src, video.name, settings, rotate)
}

func (l *Library) downloadVideo(ctx context.Context, rawURL string, maxMB int) (*downloaded, error) {
	canonicalURL, host, name, err := parseVideoURL(rawURL)
	if err != nil {
		return nil, err
	}
	select {
	case l.downloads <- struct{}{}:
		defer func() { <-l.downloads }()
	default:
		return nil, ErrBusy
	}
	if err := l.checkPublicHost(ctx, host); err != nil {
		return nil, err
	}
	bin, err := l.lookPath("yt-dlp")
	if err != nil {
		return nil, errNoYTDLP
	}
	root, err := filepath.Abs(l.TempDir())
	if err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp(root, "dl-")
	if err != nil {
		return nil, err
	}
	dlCtx, cancel := context.WithTimeout(ctx, downloadTimeout)
	defer cancel()

	maxSize := fmt.Sprintf("%dM", maxMB)
	format := fmt.Sprintf(
		"bestvideo[vcodec^=avc1][filesize<=%[1]s]+bestaudio[acodec^=mp4a]/bestvideo[ext=mp4]+bestaudio[ext=m4a]/best[ext=mp4]/bestvideo+bestaudio/best",
		maxSize,
	)
	args := []string{
		"--ignore-config",
		"--no-playlist",
		"--no-playlist-reverse",
		"--no-part",
		"--socket-timeout", "20",
		"--retries", "2",
		"--fragment-retries", "2",
		"--max-filesize", maxSize,
		"-f", format,
		"--merge-output-format", "mp4",
		"-o", filepath.Join(dir, "video.%(ext)s"),
		"--", canonicalURL,
	}
	stderr, err := l.runYTDLP(dlCtx, bin, dir, args)
	if err != nil {
		_ = os.RemoveAll(dir)
		if errors.Is(dlCtx.Err(), context.DeadlineExceeded) {
			return nil, errDownloadSlow
		}
		if ctx.Err() != nil {
			return nil, ctx.Err()
		}
		slog.WarnContext(ctx, "yt-dlp download failed", "host", host, "err", err, "stderr", stderr)
		return nil, errDownloadFail
	}
	filePath, err := findDownloadedFile(dir)
	if err != nil {
		_ = os.RemoveAll(dir)
		return nil, errDownloadFail
	}
	info, err := os.Stat(filePath)
	if err != nil || info.Size() == 0 {
		_ = os.RemoveAll(dir)
		return nil, errDownloadFail
	}
	if info.Size() > int64(maxMB)<<20 {
		_ = os.RemoveAll(dir)
		return nil, board.Invalid(fmt.Sprintf("The file is larger than %d MB.", maxMB))
	}
	return &downloaded{name: name, path: filePath, dir: dir}, nil
}

func findDownloadedFile(dir string) (string, error) {
	for _, ext := range []string{".mp4", ".webm", ".mkv", ".mov"} {
		p := filepath.Join(dir, "video"+ext)
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p, nil
		}
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	for _, e := range entries {
		if !e.IsDir() {
			return filepath.Join(dir, e.Name()), nil
		}
	}
	return "", os.ErrNotExist
}

// execYTDLP kills the whole process group on cancellation so child ffmpeg processes do not linger.
func execYTDLP(ctx context.Context, bin, dir string, args []string) (string, error) {
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = dir
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "TMPDIR=" + dir, "HOME=" + dir}
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	cmd.Cancel = func() error { return syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL) }
	cmd.WaitDelay = time.Second
	var stderr bytes.Buffer
	cmd.Stderr = &limitedBuffer{buf: &stderr, limit: maxYTDLPStderr}
	err := cmd.Run()
	return strings.TrimSpace(stderr.String()), err
}

type limitedBuffer struct {
	buf   *bytes.Buffer
	limit int
}

func (l *limitedBuffer) Write(p []byte) (int, error) {
	n := len(p)
	if rem := l.limit - l.buf.Len(); rem > 0 {
		if len(p) > rem {
			p = p[:rem]
		}
		_, _ = l.buf.Write(p)
	}
	return n, nil
}
