// Goes into internal/web/view of a copy of the Go source. Writes the input and the HTML of every case to $VIEW_CASES.
package view

import (
	"bytes"
	"context"
	"encoding/binary"
	"fmt"
	"math/rand/v2"
	"os"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/rawizhere/pabochan/internal/board"
)

type writer struct{ bytes.Buffer }

func (w *writer) num(n int64) { _ = binary.Write(w, binary.LittleEndian, n) }
func (w *writer) flag(on bool) {
	if on {
		w.num(1)
	} else {
		w.num(0)
	}
}
func (w *writer) text(s string) { w.num(int64(len(s))); w.WriteString(s) }
func (w *writer) maybeTime(at *time.Time) {
	w.flag(at != nil)
	if at != nil {
		w.num(at.UnixMicro())
	}
}

func list[T any](w *writer, items []T, write func(T)) {
	w.num(int64(len(items)))
	for _, item := range items {
		write(item)
	}
}

func (w *writer) board(b board.Board) {
	w.text(b.Slug)
	w.text(b.Title)
	w.text(b.Description)
	w.text(b.Accent)
	w.num(int64(b.MaxFiles))
	w.flag(b.NSFW)
	w.flag(b.ReadOnly)
	w.flag(b.StaffOnly)
}

func (w *writer) link(l board.Link) { w.num(l.PostID); w.num(l.ThreadID); w.text(l.Board) }

func (w *writer) file(f board.File) {
	w.text(f.SHA256)
	w.text(string(f.Kind))
	w.text(f.Ext)
	w.num(f.Size)
	w.num(int64(f.Width))
	w.num(int64(f.Height))
	w.text(f.ThumbExt)
	w.num(int64(f.ThumbWidth))
	w.num(int64(f.ThumbHeight))
	w.num(f.DurationMS)
	w.text(f.Codec)
	w.flag(f.HasAudio)
	w.text(f.Name)
	w.flag(f.Spoiler)
}

func (w *writer) post(p board.Post) {
	w.num(p.ID)
	w.num(p.ThreadID)
	w.text(p.Board)
	w.text(p.Body)
	list(w, p.Rolls, func(n int32) { w.num(int64(n)) })
	w.flag(p.Sage)
	w.flag(p.ByOP)
	for _, s := range []string{p.Capcode, p.Author, p.Tripcode, p.Icon, p.StickerID, string(p.Source)} {
		w.text(s)
	}
	w.num(p.CreatedAt.UnixMicro())
	list(w, p.Files, w.file)
	w.num(int64(len(p.Links)))
	for id, l := range p.Links {
		w.num(id)
		w.link(l)
	}
	list(w, p.Replies, w.link)
	w.flag(p.ReactionsEnabled)
	list(w, p.Reactions, func(r board.Reaction) { w.text(r.Emoji); w.num(int64(r.Total)); w.num(int64(r.Telegram)) })
	w.flag(p.Poll != nil)
	if p.Poll != nil {
		w.text(p.Poll.Question)
		w.num(int64(p.Poll.Total))
		list(w, p.Poll.Options, func(o board.PollOption) { w.num(o.ID); w.text(o.Label); w.num(int64(o.Votes)) })
	}
}

func (w *writer) thread(t board.Thread) {
	w.num(t.ID)
	w.text(t.Board)
	w.text(t.Subject)
	w.flag(t.Sticky)
	w.flag(t.Locked)
	w.maybeTime(t.ArchivedAt)
	w.num(int64(t.PostCount))
	w.num(int64(t.FileCount))
	w.flag(t.Chat)
	w.flag(t.Topic)
	list(w, t.Posts, w.post)
}

func (w *writer) release(r board.Release) {
	w.num(r.Day.Unix() / 86400)
	w.maybeTime(r.At)
	for _, s := range []string{r.Artist, r.Kind, r.Title, r.Track, r.YouTube, r.Spotify, r.SourceURL, r.Cover} {
		w.text(s)
	}
	list(w, r.ArtistIDs, w.num)
}

func (w *writer) form(f *Form) {
	w.flag(f != nil)
	if f == nil {
		return
	}
	w.board(f.Board)
	w.num(f.ThreadID)
	w.text(f.Body)
	for _, on := range []bool{f.Names, f.Icons, f.Stickers, f.Files, f.AudioVideo, f.URLUploads, f.Polls} {
		w.flag(on)
	}
	w.num(int64(f.MaxFileMB))
	w.text(f.CaptchaID)
	w.text(f.Stamp)
}

func (w *writer) page(p Page) {
	for _, s := range []string{p.Theme, p.Name, p.CSS, p.JS, p.Icon, p.Title, p.Description, p.Image, p.Accent, p.Current} {
		w.text(s)
	}
	list(w, p.Boards, w.board)
	w.num(p.ThreadID)
	for _, on := range []bool{p.Players, p.YouTubeNoCookie, p.SearchEnabled, p.ChatFeed, p.Releases, p.Live, p.Reactions, p.Rooms, p.Framed} {
		w.flag(on)
	}
}

// suite collects cases. Every case is rendered in both languages.
type suite struct {
	*testing.T
	out   writer
	r     *rand.Rand
	count int
	zone  *time.Location
}

const origin = "https://chan.example:8443/a b?x=1&y='\"<ы>"

func (s *suite) add(name, kind string, input func(w *writer), c templ.Component) {
	for _, lang := range []string{"en", "ru"} {
		var html strings.Builder
		if err := c.Render(WithLang(WithOrigin(context.Background(), origin), lang), &html); err != nil {
			s.Fatal(err)
		}
		var one writer
		one.text(name + "/" + lang)
		one.text(kind)
		one.text(lang)
		one.text(s.zone.String())
		one.text(origin)
		input(&one)
		one.text(html.String())
		s.out.text(one.String())
		s.count++
	}
}

func (s *suite) chance(n int) bool { return s.r.IntN(n) == 0 }
func (s *suite) coin() bool        { return s.chance(2) }

func pick[T any](s *suite, items ...T) T { return items[s.r.IntN(len(items))] }

func many[T any](s *suite, low, high int, make func() T) []T {
	var out []T
	for range low + s.r.IntN(high-low+1) {
		out = append(out, make())
	}
	return out
}

const nasty = `<b>"Tom" & 'Jerry'</b>`

func (s *suite) text() string {
	return pick(s, nasty, "", "plain", "Привет, мир", "a<b", "a>b", "a&amp;b", `"`, "'", "  two  spaces ", "🎵 emoji", "nul\x00", "bad\xff\xc3(utf8", "new\nline", "</script><script>alert(1)</script>", "Sticky", "Admin")
}

func (s *suite) body() string {
	return pick(s, "", nasty, ">quote <&\"'>\nnext line", ">>101 >>102 >>103 and >>999", "**bold** *it* ~~no~~ ||sp <i>|| `c<o>de`",
		"/roll 1-100 and /flip 50%", "https://example.com/?a=1&b=2 text", "https://youtu.be/dQw4w9WgXcQ", "```\nblock <&>\n```",
		strings.Repeat("слово <x> & ", 30), strings.Repeat("a", 139)+"&", strings.Repeat("b", 140), strings.Repeat("ы", 141), "one\n\ntwo\n>three")
}

func (s *suite) time() time.Time {
	if s.chance(12) {
		return pick(s, time.Unix(0, 0), time.Unix(-1, 999_000_000), time.Date(1999, 12, 31, 23, 59, 59, 999_999_000, time.UTC),
			time.Date(2024, 2, 29, 21, 0, 0, 0, time.UTC), time.Date(2025, 3, 9, 6, 59, 59, 0, time.UTC), time.Date(2025, 3, 9, 7, 0, 0, 0, time.UTC),
			time.Date(2025, 11, 2, 5, 59, 59, 0, time.UTC), time.Date(2025, 11, 2, 6, 0, 0, 0, time.UTC))
	}
	return time.UnixMicro(s.r.Int64N(int64(4102444800) * 1_000_000 / 2)).UTC()
}

func (s *suite) maybeTime() *time.Time {
	if s.coin() {
		return nil
	}
	at := s.time()
	return &at
}

func (s *suite) slug() string { return pick(s, "b", "k", "test", "a1", "x&\"<'>") }

func (s *suite) board() board.Board {
	return board.Board{Slug: s.slug(), Title: s.text(), Description: s.text(), Accent: pick(s, "rose", "sky", "mint", "a\"<&'>"),
		MaxFiles: s.r.IntN(11), NSFW: s.coin(), ReadOnly: s.coin(), StaffOnly: s.chance(3)}
}

func (s *suite) file() board.File {
	f := board.File{SHA256: pick(s, strings.Repeat("ab12", 16), "s&<\"'> ы"), Kind: pick(s, board.KindImage, board.KindVideo, board.KindAudio),
		Ext: pick(s, "jpg", "webm", "mp3", "p&g <'\">"), Size: pick(s, 0, 1, 1023, 1024, 2047, 1<<20-1, 1<<20, 1<<20+52428, 1<<20+52429, 1572864, 10<<20+77777, 1<<33, s.r.Int64N(1<<26)),
		Width: pick(s, 0, 1, 640, 4000), Height: pick(s, 0, 1, 480, 9000), ThumbExt: pick(s, "", "webp", "jpg", "w<&\"'>"),
		ThumbWidth: pick(s, 0, 1, 100, 239, 240, 241, 400, 3000), ThumbHeight: pick(s, 0, 1, 100, 199, 200, 201, 333, 5000),
		DurationMS: pick(s, 0, 1, 999, 1000, 59_999, 60_000, 3_725_500, s.r.Int64N(10_000_000)), Codec: pick(s, "", "h264", "Vp9", "a<&\"'>z"),
		HasAudio: s.coin(), Name: s.text(), Spoiler: s.chance(4)}
	return f
}

func (s *suite) link() board.Link {
	return board.Link{PostID: 1 + s.r.Int64N(1<<40), ThreadID: pick[int64](s, 100, 101, 7), Board: s.slug()}
}

func (s *suite) poll() *board.Poll {
	p := &board.Poll{ID: 5, Question: s.text(), Total: pick(s, 0, 1, 2, 3, 5, 11, 21, 101, 1000)}
	p.Options = many(s, 0, 5, func() board.PollOption {
		return board.PollOption{ID: s.r.Int64N(1000), Label: s.text(), Votes: s.r.IntN(p.Total + 1)}
	})
	return p
}

func (s *suite) post(id int64) board.Post {
	p := board.Post{ID: id, ThreadID: pick(s, id, 100), Board: s.slug(), Body: s.body(), Rolls: many(s, 0, 3, func() int32 { return s.r.Int32N(3) }),
		Sage: s.chance(3), ByOP: s.chance(3), Capcode: pick(s, "", "", "Admin", "Moderator", "Janitor", nasty), Author: s.text(), Tripcode: pick(s, "", "!abc", nasty),
		Icon: pick(s, "", "aespa", "lesserafim", "unknown", nasty), StickerID: pick(s, "", "", "AbC_-9", nasty), Source: pick(s, board.SourceWeb, board.SourceTelegram),
		CreatedAt: s.time(), Files: many(s, 0, 4, s.file), Replies: many(s, 0, 3, s.link), ReactionsEnabled: s.coin()}
	p.Links = map[int64]board.Link{}
	for _, n := range []int64{101, 102, 103} {
		if s.coin() {
			l := s.link()
			l.PostID = n
			l.Board = pick(s, "b", "k", "a1") // writeRef in Go does not escape it, and C++ does; real slugs are [a-z0-9]
			p.Links[n] = l
		}
	}
	p.Reactions = many(s, 0, 4, func() board.Reaction {
		total := s.r.IntN(50)
		return board.Reaction{Emoji: pick(s, "👍", "❤", "🫡", "🦄", nasty), Total: total, Telegram: s.r.IntN(total + 1)}
	})
	if s.chance(3) {
		p.Poll = s.poll()
	}
	return p
}

func (s *suite) thread(posts int) board.Thread {
	t := board.Thread{ID: 100, Board: s.slug(), Subject: s.text(), Sticky: s.chance(3), Locked: s.chance(3), ArchivedAt: nil,
		PostCount: pick(s, 0, 1, 2, 3, 5, 6, 12, 22, 112, 1300), FileCount: s.r.IntN(300), Chat: s.chance(3), Topic: s.chance(3)}
	if s.chance(3) {
		t.ArchivedAt = s.maybeTime()
	}
	for i := range posts {
		t.Posts = append(t.Posts, s.post(int64(100+i)))
	}
	return t
}

func (s *suite) form(threadID int64) *Form {
	if s.chance(4) {
		return nil
	}
	f := &Form{Board: s.board(), ThreadID: threadID, Body: pick(s, "", ">>101\n", nasty), Names: s.coin(), Icons: s.coin(), Stickers: s.coin(),
		Files: s.coin(), AudioVideo: s.coin(), URLUploads: s.coin(), Polls: s.coin(), MaxFileMB: s.r.IntN(100),
		CaptchaID: pick(s, "", "Ab-_9", nasty), Stamp: pick(s, "1767000000.abc", nasty)}
	f.NeedCaptcha = f.CaptchaID != ""
	return f
}

func (s *suite) page() Page {
	return Page{Players: s.coin(), YouTubeNoCookie: s.coin(), SearchEnabled: s.coin(), ChatFeed: s.coin(), Releases: s.coin(), Live: s.coin(),
		Reactions: s.coin(), Rooms: s.coin(), Framed: s.coin(), ThreadID: pick[int64](s, 0, 0, 100),
		Site: Site{Name: pick(s, "pabochan", nasty), BaseURL: origin, Location: s.zone, CSS: pick(s, "/static/app.css?v=1&w=2", "javascript:x"),
			JS: pick(s, "/static/abc/app.js", "/static/app.js?v=1", "app.js", "data:app.js"), Icon: pick(s, "/static/icon.svg?a&b", "x:y")},
		Title: s.text(), Theme: pick(s, "", "light", "dark"), Description: s.text(), Image: pick(s, "", "/thumb/a.webp", nasty),
		Accent: pick(s, "", "sky", nasty), Boards: many(s, 0, 4, s.board), Current: pick(s, "", "b", "k", "all", "releases", "rooms", nasty)}
}

func (s *suite) url() string {
	return pick(s, "", "https://youtu.be/a?b=1&c=2", "HTTPS://X.example/", "http://a/\"><script>'", "javascript:alert(1)", "JavaScript:alert('x')", "data:text/html,<b>",
		"//host/path:1", "/local:1", "mailto:a@b", "tel:1", "ftp://x", "FTPS://x", "java\nscript:x", " https://x", ":x", "vbscript:", "httpss://x", "htt:x", "host:80/path", "?q=a:b", "#a:b", "плохо:x")
}

func (s *suite) release(day time.Time) board.Release {
	return board.Release{Day: day, At: s.maybeTime(), Artist: s.text(), Kind: s.text(), Title: s.text(), Track: s.text(), YouTube: s.url(), Spotify: s.url(),
		SourceURL: s.url(), Cover: pick(s, "", "12-ab.webp", nasty), ArtistIDs: many(s, 0, 2, func() int64 { return 1 + s.r.Int64N(1000) })}
}

func (s *suite) posts(name string, t board.Thread, number, size int) {
	s.add(name, "posts", func(w *writer) { w.thread(t); w.num(int64(number)); w.num(int64(size)) }, Posts(t, number, size, s.zone))
}

func (s *suite) previews(name string, threads []board.Thread) {
	s.add(name, "previews", func(w *writer) { list(w, threads, w.thread) }, Previews(threads, s.zone))
}

func (s *suite) cards(name string, cards []board.Card, boards []board.Board, show bool) {
	s.add(name, "cards", func(w *writer) {
		list(w, cards, func(c board.Card) {
			w.thread(c.Thread)
			w.text(c.Body)
			w.flag(c.Cover != nil)
			if c.Cover != nil {
				w.file(*c.Cover)
			}
		})
		list(w, boards, w.board)
		w.flag(show)
	}, Cards(cards, boards, show))
}

func (s *suite) home(name string, p Page, latest string, upcoming *string) {
	var c templ.Component
	if upcoming != nil {
		c = templ.Raw(*upcoming)
	}
	s.add(name, "home", func(w *writer) {
		w.page(p)
		w.text(latest)
		w.flag(upcoming != nil)
		if upcoming != nil {
			w.text(*upcoming)
		}
	}, Home(p, templ.Raw(latest), c))
}

func (s *suite) boardPage(name string, p Page, b board.Board, number, total int, f *Form) {
	s.add(name, "board", func(w *writer) { w.page(p); w.board(b); w.num(int64(number)); w.num(int64(total)); w.text("<i>T</i>"); w.form(f) },
		Board(p, b, number, total, templ.Raw("<i>T</i>"), f))
}

func (s *suite) threadPage(name string, p Page, b board.Board, t board.Thread, pager Pager, f *Form, live bool) {
	s.add(name, "thread", func(w *writer) {
		w.page(p)
		w.board(b)
		w.thread(t)
		w.num(int64(pager.Number))
		w.num(int64(pager.Total))
		w.text("<i>P</i>")
		w.form(f)
		w.flag(live)
		w.text(PageTitle(t))
	}, Thread(p, b, t, nil, pager, templ.Raw("<i>P</i>"), f, live))
}

func (s *suite) releases(name string, f board.ReleaseFilter, years []int, artists []board.ReleaseArtist, found []board.Release, today time.Time) {
	s.add(name, "release-list", func(w *writer) {
		w.num(int64(f.Year))
		w.num(int64(f.Month))
		w.num(f.ArtistID)
		list(w, years, func(y int) { w.num(int64(y)) })
		list(w, artists, func(a board.ReleaseArtist) { w.num(a.ID); w.text(a.Name) })
		list(w, found, w.release)
		w.num(today.Unix() / 86400)
	}, ReleaseList(f, years, artists, found, today))
}

func (s *suite) releaseCards(name string, found []board.Release, today time.Time, year bool) {
	s.add(name, "release-cards", func(w *writer) { list(w, found, w.release); w.num(today.Unix() / 86400); w.flag(year) }, ReleaseCards(found, today, year))
}

func (s *suite) sortedReleases(low, high int, first time.Time, days int) []board.Release {
	found := many(s, low, high, func() board.Release { return s.release(first.AddDate(0, 0, s.r.IntN(days))) })
	slices.SortStableFunc(found, func(a, b board.Release) int { return a.Day.Compare(b.Day) })
	return found
}

// named covers by hand what the task lists, one feature at a time.
func (s *suite) named() {
	at := time.Date(2025, 7, 4, 20, 5, 9, 123_456_000, time.UTC)
	day := func(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }
	base := board.Post{ID: 101, ThreadID: 100, Board: "b", Body: "text", Source: board.SourceWeb, CreatedAt: at}
	variant := func(name string, change func(p *board.Post)) {
		p := base
		change(&p)
		s.posts("post "+name, board.Thread{ID: 100, Board: "b", Subject: "s", PostCount: 1, Posts: []board.Post{p}}, 0, 50)
	}
	image := board.File{SHA256: strings.Repeat("ab12", 16), Kind: board.KindImage, Ext: "png", Size: 123_456, Width: 800, Height: 600, ThumbExt: "webp", ThumbWidth: 320, ThumbHeight: 240, Codec: "png", Name: nasty}
	video, audio := image, image
	video.Kind, video.Ext, video.Codec, video.DurationMS, video.HasAudio = board.KindVideo, "mp4", "h264", 65_400, true
	audio.Kind, audio.Ext, audio.Codec, audio.DurationMS, audio.Width, audio.Height, audio.ThumbExt = board.KindAudio, "mp3", "", 185_000, 0, 0, ""
	hidden := image
	hidden.Spoiler = true
	variant("plain", func(*board.Post) {})
	variant("op", func(p *board.Post) { p.ID, p.ByOP = 100, true })
	variant("sage", func(p *board.Post) { p.Sage = true })
	variant("telegram", func(p *board.Post) { p.Source = board.SourceTelegram })
	variant("author, tripcode, capcode", func(p *board.Post) { p.Author, p.Tripcode, p.Capcode = nasty, nasty, "Admin" })
	variant("sticker without text", func(p *board.Post) { p.StickerID, p.Body = "AbCd_-1", "" })
	variant("image", func(p *board.Post) { p.Files = []board.File{image} })
	variant("video", func(p *board.Post) { p.Files = []board.File{video} })
	variant("audio", func(p *board.Post) { p.Files = []board.File{audio} })
	variant("spoiler, then two images", func(p *board.Post) { p.Files = []board.File{hidden, audio, image, image} })
	variant("replies", func(p *board.Post) { p.Replies = []board.Link{{PostID: 105, ThreadID: 100, Board: "b"}, {PostID: 7, ThreadID: 6, Board: "k"}} })
	variant("reactions", func(p *board.Post) {
		p.ReactionsEnabled = true
		p.Reactions = []board.Reaction{{Emoji: "👍", Total: 5, Telegram: 2}, {Emoji: "🦄", Total: 1, Telegram: 1}}
	})
	variant("poll", func(p *board.Post) {
		p.Poll = &board.Poll{Question: nasty, Total: 3, Options: []board.PollOption{{ID: 1, Label: nasty, Votes: 2}, {ID: 2, Label: "b", Votes: 1}, {ID: 3, Label: "c"}}}
	})
	variant("poll without votes", func(p *board.Post) { p.Poll = &board.Poll{Question: "q", Options: []board.PollOption{{ID: 1, Label: "a"}}} })
	for _, icon := range board.Icons {
		variant("icon "+icon.Slug, func(p *board.Post) { p.Icon = icon.Slug })
	}

	s.previews("no threads", nil)
	s.cards("no cards", nil, nil, true)
	s.releaseCards("no releases", nil, at, true)

	b := board.Board{Slug: "b", Title: nasty, Description: nasty, Accent: "sky", MaxFiles: 4, NSFW: true}
	for _, theme := range []string{"", "light", "dark"} {
		p := Page{Theme: theme, Site: Site{Name: nasty, BaseURL: origin, Location: s.zone, CSS: "/static/app.css", JS: "/static/app.js", Icon: "/static/icon.svg"},
			Title: nasty, Description: nasty, Boards: []board.Board{b, {Slug: "mod", Title: "hidden", StaffOnly: true}}, Current: "b", Rooms: true, Releases: true, SearchEnabled: true, Reactions: true}
		s.home("home "+theme, p, "<i>L</i>", nil)
		upcoming := "<i>U</i>"
		s.home("home with releases "+theme, p, "<i>L</i>", &upcoming)
		s.message("message "+theme, p, "Page not found", nasty)
		f := &Form{Board: b, Files: true, AudioVideo: true, URLUploads: true, Polls: true, Names: true, Icons: true, Stickers: true, MaxFileMB: 20, CaptchaID: "x1", NeedCaptcha: true, Stamp: "1.a"}
		s.boardPage("board "+theme, p, b, 1, 3, f)
		reply := *f
		reply.ThreadID = 100
		archived := at
		for name, t := range map[string]board.Thread{"open": {}, "locked": {Locked: true}, "sticky": {Sticky: true}, "archived": {ArchivedAt: &archived, Locked: true}, "chat": {Chat: true}, "topic": {Topic: true}} {
			t.ID, t.Board, t.Subject, t.PostCount = 100, "b", nasty, 23
			s.threadPage("thread "+name+" "+theme, p, b, t, Pager{0, 1}, &reply, true)
			s.threadPage("thread closed "+name+" "+theme, p, b, t, Pager{0, 1}, nil, true)
		}
		s.releasesPage("releases loading "+theme, p, board.CalendarStatus{}, "")
		s.releasesPage("releases "+theme, p, board.CalendarStatus{Ready: true, FinishedAt: &at}, "<i>R</i>")
	}
	p := Page{Site: Site{Location: s.zone, JS: "/app.js"}, ChatFeed: true}
	for total := range 12 {
		for number := range total + 1 {
			s.threadPage(fmt.Sprintf("pager %d of %d", number, total), p, b, board.Thread{ID: 5, Board: "b", Chat: true, PostCount: 40}, Pager{number, total}, nil, true)
			s.boardPage(fmt.Sprintf("board pager %d of %d", number, total), p, b, number, total, nil)
		}
	}
	for posts := range 9 {
		for number := range 5 {
			s.posts(fmt.Sprintf("earlier %d on %d", posts, number), board.Thread{ID: 101, Board: "b", PostCount: posts, Posts: []board.Post{base, base}}, number, 3)
		}
	}
	for d := range 366 {
		s.releaseCards("day", []board.Release{{Day: day(2024, 1, 1+d), SourceURL: "https://x"}}, day(2024, 1, 1), d%2 == 0)
	}
	for hour := range 24 {
		when := time.Date(2025, 1, 1, hour, 30, 0, 0, time.UTC)
		s.releaseCards("hour", []board.Release{{Day: day(2025, 1, 1), At: &when, SourceURL: "https://x"}}, day(2025, 1, 1), true)
	}
	today := day(2025, 7, 15)
	july := s.sortedReleases(30, 30, day(2025, 7, 1), 31)
	for m := range 13 {
		for _, y := range []int{0, 2024, 2025, 2031} {
			for _, artist := range []int64{0, 7} {
				f := board.ReleaseFilter{Year: y, Month: time.Month(m), ArtistID: artist}
				artists := []board.ReleaseArtist{{ID: 7, Name: nasty}, {ID: 8, Name: "b"}}
				s.releases(fmt.Sprintf("filter %d-%d artist %d", y, m, artist), f, []int{2026, 2025, 2024}, artists, july, today)
				s.releases(fmt.Sprintf("filter %d-%d artist %d empty", y, m, artist), f, nil, nil, nil, today)
			}
		}
	}
	now := board.ReleaseFilter{Year: 2025, Month: 7}
	s.releases("all past", now, []int{2025}, nil, july, day(2025, 7, 31).AddDate(0, 0, 0))
	s.releases("all past, last day over", now, []int{2025}, nil, july[:3], day(2025, 7, 31))
	s.releases("none past", now, []int{2025}, nil, july, day(2025, 7, 1))
	s.releases("limit", board.ReleaseFilter{}, []int{2025}, nil, s.sortedReleases(board.ReleaseLimit, board.ReleaseLimit, day(2020, 1, 1), 2000), today)
}

func (s *suite) message(name string, p Page, heading, text string) {
	s.add(name, "message", func(w *writer) { w.page(p); w.text(heading); w.text(text) }, Message(p, heading, text))
}

func (s *suite) releasesPage(name string, p Page, status board.CalendarStatus, body string) {
	s.add(name, "releases", func(w *writer) { w.page(p); w.flag(status.Ready); w.maybeTime(status.FinishedAt); w.text(body) }, Releases(p, status, templ.Raw(body)))
}

func (s *suite) random(rounds int) {
	for range rounds {
		s.zone = pick(s, s.zones()...)
		s.posts("random posts", s.thread(s.r.IntN(5)), s.r.IntN(4), 1+s.r.IntN(6))
		s.previews("random previews", many(s, 0, 3, func() board.Thread { return s.thread(s.r.IntN(4)) }))
		boards := many(s, 0, 3, s.board)
		s.cards("random cards", many(s, 0, 7, func() board.Card {
			c := board.Card{Thread: s.thread(0), Body: s.body()}
			if s.coin() {
				f := s.file()
				c.Cover = &f
			}
			return c
		}), boards, s.coin())
		var upcoming *string
		if s.coin() {
			upcoming = &[]string{""}[0]
		}
		s.home("random home", s.page(), "", upcoming)
		s.message("random message", s.page(), s.text(), s.text())
		s.boardPage("random board", s.page(), s.board(), s.r.IntN(5), s.r.IntN(5), s.form(0))
		total := s.r.IntN(30)
		s.threadPage("random thread", s.page(), s.board(), s.thread(0), Pager{s.r.IntN(total + 1), total}, s.form(100), s.coin())
		s.releasesPage("random releases page", s.page(), board.CalendarStatus{Ready: s.coin(), FinishedAt: s.maybeTime()}, "x")
		first := time.Date(2020+s.r.IntN(10), time.Month(1+s.r.IntN(12)), 1, 0, 0, 0, 0, time.UTC)
		today := first.AddDate(0, 0, s.r.IntN(28))
		f := board.ReleaseFilter{Year: pick(s, 0, first.Year(), 1990, 2100), Month: pick(s, 0, first.Month(), 1, 12), ArtistID: pick[int64](s, 0, 3)}
		s.releases("random filter", f, pick(s, nil, []int{2100, 2025, 1990}), many(s, 0, 3, func() board.ReleaseArtist { return board.ReleaseArtist{ID: 1 + s.r.Int64N(4), Name: s.text()} }),
			s.sortedReleases(0, 8, first, 28), today)
		s.releaseCards("random cards of releases", s.sortedReleases(0, 5, first, 60), today, s.coin())
	}
}

func (s *suite) zones() []*time.Location {
	var out []*time.Location
	for _, name := range []string{"UTC", "Europe/Moscow", "America/New_York", "Asia/Kolkata", "Australia/Lord_Howe"} { // not Pacific/Apia: libstdc++ 13 is an hour off there in early 2012
		zone, err := time.LoadLocation(name)
		if err != nil {
			s.Fatal(err)
		}
		out = append(out, zone)
	}
	return out
}

func TestWriteCases(t *testing.T) {
	path := os.Getenv("VIEW_CASES")
	if path == "" {
		t.Skip("VIEW_CASES is not set")
	}
	s := &suite{T: t, r: rand.New(rand.NewPCG(1, 2))}
	s.zone = s.zones()[1]
	s.named()
	s.random(400)
	if err := os.WriteFile(path, s.out.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Logf("%d cases, %d bytes", s.count, s.out.Len())
}
