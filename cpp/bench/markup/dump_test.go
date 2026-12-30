// Copied by run.sh into internal/web/view of a scratch copy of the Go source, because body, tr and plural are private.
package view

import (
	"bufio"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"os"
	"strconv"
	"strings"
	"testing"

	"github.com/rawizhere/pabochan/internal/board"
	"github.com/rawizhere/pabochan/internal/markup"
)

type testCase struct {
	Board  string
	Thread int64
	Body   string
	Rolls  []int32
	Links  []board.Link
}

func (c testCase) fields() []string {
	rolls, links := "", ""
	for _, r := range c.Rolls {
		rolls += strconv.Itoa(int(r)) + " "
	}
	for _, l := range c.Links {
		links += fmt.Sprintf("%d %d %s ", l.PostID, l.ThreadID, l.Board)
	}
	return []string{c.Board, strconv.FormatInt(c.Thread, 10), c.Body, rolls, links}
}

var limits = []int{-1, 0, 1, 7, 60, 200}

// Everything outside printable ASCII is written as \xx, so each result is one line.
func quoted(w *bufio.Writer, s string) {
	for i := 0; i < len(s); i++ {
		if c := s[i]; c >= ' ' && c < 0x7f && c != '\\' {
			w.WriteByte(c)
		} else {
			fmt.Fprintf(w, `\%02x`, c)
		}
	}
	w.WriteByte('\n')
}

func tree(b *strings.Builder, nodes []markup.Node) {
	for _, n := range nodes {
		fmt.Fprintf(b, "(%d %d %d:%s", n.Kind, n.ID, len(n.Text), n.Text)
		tree(b, n.Children)
		b.WriteByte(')')
	}
}

func TestDump(t *testing.T) {
	dir := os.Getenv("CHECK_DIR")
	sets := map[string][]testCase{"db": database(t, dir+"/posts.jsonl"), "known": known(), "generated": generated()}
	ctx := map[string]context.Context{"en": WithLang(context.Background(), "en"), "ru": WithLang(context.Background(), "ru")}
	for name, cases := range sets {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			in, out := create(t, dir+"/"+name+".in"), create(t, dir+"/"+name+".go.txt")
			urls, media := 0, map[string]int{}
			for _, c := range cases {
				for _, f := range c.fields() {
					binary.Write(in, binary.LittleEndian, uint32(len(f)))
					in.WriteString(f)
				}
				post := board.Post{ThreadID: c.Thread, Board: c.Board, Body: c.Body, Rolls: c.Rolls, Links: map[int64]board.Link{}}
				for _, l := range c.Links {
					post.Links[l.PostID] = l
				}
				var b strings.Builder
				nodes := markup.Parse(c.Body)
				tree(&b, nodes)
				quoted(out, b.String())
				for _, lang := range []string{"en", "ru"} {
					b.Reset()
					if err := body(post).Render(ctx[lang], &b); err != nil {
						t.Fatal(err)
					}
					quoted(out, b.String())
				}
				for _, part := range strings.Split(b.String(), `data-media="`)[1:] {
					media[part[:strings.IndexByte(part, '/')]]++
				}
				urls += strings.Count(b.String(), `rel="nofollow`)
				for _, limit := range limits {
					quoted(out, Excerpt(c.Body, limit))
				}
			}
			in.Flush()
			out.Flush()
			fmt.Printf("%s: %d inputs, %d links, media %v\n", name, len(cases), urls, media)
		})
	}

	in, out := create(t, dir+"/i18n.in"), create(t, dir+"/i18n.go.txt")
	texts := []string{"", "x", "reply", "unknown text", "Rotate ", "rotate", "Повернуть", strings.Repeat("a", 300)}
	for key := range ruStrings {
		texts = append(texts, key, key+"x", key[1:], key[:len(key)-1])
	}
	for _, s := range texts {
		binary.Write(in, binary.LittleEndian, uint32(len(s)))
		in.WriteString(s)
		for _, lang := range []string{"en", "ru"} {
			quoted(out, tr(ctx[lang], s))
		}
	}
	for _, one := range []string{"minute", "hour", "reply", "report", "vote", "", "unknown"} {
		for n := -130; n <= 1300; n++ {
			for _, lang := range []string{"en", "ru"} {
				quoted(out, plural(ctx[lang], n, one))
			}
		}
	}
	in.Flush()
	out.Flush()
	fmt.Printf("i18n: %d texts from %d entries\n", len(texts), len(ruStrings))
}

func create(t *testing.T, path string) *bufio.Writer {
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	return bufio.NewWriterSize(f, 1<<20)
}

func database(t *testing.T, path string) (out []testCase) {
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	for d := json.NewDecoder(f); ; {
		var c testCase
		if err := d.Decode(&c); err == io.EOF {
			return out
		} else if err != nil {
			t.Fatal(err)
		}
		out = append(out, c)
	}
}

// The cases of markup_test.go and preview_test.go, then small sweeps that random text rarely hits.
func known() (out []testCase) {
	links := []board.Link{{PostID: 1, ThreadID: 1, Board: "b"}, {PostID: 2, ThreadID: 1, Board: "b"}, {PostID: 12, ThreadID: 9, Board: "k"}}
	add := func(body string) {
		out = append(out, testCase{"b", 1, body, []int32{4, 1, 0, 1}, links}, testCase{"b", 1, body, nil, nil})
	}
	for _, s := range []string{
		"*МИР*", "*\u00a0текст*", "@ab*c @de**f @gh*****i", "**@ab***c** *@de*f*", "просто текст", ">цитата", ">>12 да", "a\nb",
		"**a *b* c**", "2 * 3 * 4", "**не закрыто", "||тайна||", "`**код**`", "```\n>>1\n*x*\n```", "```\nбез конца",
		"https://a.b/c.", "(https://a.b)", "javascript:x", "/roll 1-6", "/roll 6-1", "/flip 50%",
		">>1 **>>2** >>1 `>>3`", "/roll 3-5\n/flip 0%", "**a||b**||\n>q\n```\nx\n```\n/roll 1-2 https://x.y",
		"https://mobile.twitter.com/user/status/123", "https://fixupx.com/i/web/status/123",
		"https://example.org/user/status/123456789012345", "https://i.imgur.com/abcDE.gifv",
		"https://open.spotify.com/intl-en/track/1234567890123456789012", "https://spoti.fi/example",
		"https://youtu.be/dQw4w9WgXcQ?t=42", "https://www.youtube.com/watch?v=dQw4w9WgXcQ",
		"https://open.spotify.com.example.com/track/1234567890123456789012", "https://user@youtu.be/dQw4w9WgXcQ",
		"", "\n", "\n\n", "```", "```\n```", "```\n\n```", "```go\nx\n ``` \u2003\n", "```\nx\n```\n", "```a\n```b\n```\n```\n```", "``", "` `",
		"/roll 1-6\n/roll 1-6\n/flip 9%\n/flip 100%\n/flip 0%\n/flip 1%\n/roll 0-999\n/roll 001-002\n/roll 1-2 ",
		">>1\n>>2\n>>12\n>>007\n>>1234567890123456789012\n>>>1\n>> 1\n>>",
		"https://\u212a.com https://www.youtube-noco\u212aie.com/embed/dQw4w9WgXcQ https://\u0130.imgur.com/abcde https://%C4%B0.IMGUR.com/abcde https://www.youtube-noco%E2%84%AAie.com/live/dQw4w9WgXcQ/",
		"https://youtube.com/watch?" + strings.Repeat("&", 9998) + "v=dQw4w9WgXcQ",
		"https://youtube.com/watch?" + strings.Repeat("&", 9999) + "v=dQw4w9WgXcQ",
		"https://youtube.com/watch?" + strings.Repeat("&", 10000) + "v=dQw4w9WgXcQ",
	} {
		add(s)
	}
	out = append(out, testCase{board.RoomsSlug, 1, board.SharedRoomText, nil, nil}, testCase{board.RoomsSlug, 1, board.SharedRoomText + " ", nil, nil}, testCase{"b", 1, board.SharedRoomText, nil, nil})

	// Deep and unbalanced nesting, twice the longest post.
	for _, s := range []string{"*", "**", "**~~||%%*", "*a", "**a*b", ">", "`", "~~x", "@ab*", "https://[", "h", "```\n", "%%||", "* "} {
		add(strings.Repeat(s, 10000/len(s)))
	}
	add("**~~||%%*x*%%||~~**")
	add(">" + strings.Repeat("**~~||%%*x*%%||~~** ", 200))

	// Each byte, plain and escaped, in each part of a link.
	for _, format := range []string{
		"https://%s/", "https://a%sb.c/x", "https://a.b%s", "https://a.b:%s", "https://a.b:8%s0/x", "https://u%sp@a.b/", "https://%s@a.b", "https://u:%s@a.b", "https://a.b/%s",
		"https://a.b/x%sy?q", "https://a.b/?%s", "https://a.b/?a%sb", "https://a.b/#%s", "https://a.b/#a%sb", "https://a.b/?x#%s", "https://[::1%s]/", "https://[::1%%25%s]/", "https://[::1%%25a%sb]:80/", "https://[%s::1]", "https://[::1]%s", "https://%s[::1]/x",
		"https://youtu.be/dQw4w9%sgXcQ", "https://youtube.com/watch?v=dQw4w9%sgXcQ", "https://youtube.com/watch?%sv=dQw4w9WgXcQ", "https://youtube.com/watch?v%s=dQw4w9WgXcQ", "https://youtube.com/watch?a%s&v=dQw4w9WgXcQ&v=bbbbbbbbbbb",
		"https://you%stube.com/shorts/dQw4w9WgXcQ", "https://x.com/us%ser/status/123", "https://x.com/user/status/12%s3", "https://x.com/user/status/123%s", "https://imgur.com/abc%sde", "https://imgur.com/abcde%s", "https://imgur.com/abcde.p%sng",
		"%shttps://a.b", "*%sx*", "*x%s*", "**%s**", "@a%s*x *y*", "/roll 1%s2", "/flip 5%s%%", "```\nx\n%s```%[1]s\ny", ">>1%s2", "`%s`", "~~%s~~x",
	} {
		for c := 0; c < 256; c++ {
			add(fmt.Sprintf(format, string([]byte{byte(c)})))
			add(fmt.Sprintf(format, fmt.Sprintf("%%%02x", c)))
			add(fmt.Sprintf(format, fmt.Sprintf("%%%02X%%A", c)))
		}
	}
	for _, host := range []string{
		"[]", "[", "]", "[::]", "[::1", "::1", "[::1]:", "[::1]:80", "[::1]:x", "[::1]x", "[1.2.3.4]", "[::1.2.3.4]", "[::1.2.3]", "[::1.2.3.4.5]", "[::01.2.3.4]", "[::256.1.1.1]", "[::a.1.1.1]", "[1:2:3:4:5:6:7:8]",
		"[1:2:3:4:5:6:7]", "[1:2:3:4:5:6:7:8:9]", "[1:2:3:4:5:6:7::]", "[1:2:3:4:5:6:7:8::]", "[::1:2:3:4:5:6:7]", "[::1:2:3:4:5:6:7:8]", "[1:2:3:4:5:6:1.2.3.4]", "[1:2:3:4:5:1.2.3.4]", "[1:2:3:4:5:6:7:1.2.3.4]",
		"[1::2::3]", "[12345::]", "[1:]", "[:1]", "[:]", "[:::]", "[1:::2]", "[::ffff:1.2.3.4%25eth0]", "[fe80::1%25]", "[fe80::1%25en0]", "[fe80::1%en0]", "[%25en0]", "[fe80::1%25%20]", "[fe80::1%25a%25]", "[fe80::1%25%80]", "[fe80::%31]", "[fe80::1%25é]",
		"[[::1]]", "a[::1]", "[::1][::1]", "a.b:80:80", "a.b::80", "a.b:", ":80", ":", "a:b@c:80", "@a", "a@", "a@b@c", "@", "a@[::1]", "%", "%2", "%zz", "%41", "%C3%A9.com", "é.com", "a b", "x.com:", "x.com:80", "www.m.x.com", "WWW.X.COM", "m.fxtwitter.com", "x.com.", ".x.com", "g.twitter.com", "youtu.be:", "YOUTU.BE",
	} {
		for _, path := range []string{"", "/", "/u/status/123", "/dQw4w9WgXcQ", "?x", "#x", "/%"} {
			add("https://" + host + path)
			add("http://" + host + path)
		}
	}
	// Every code point: before a link for letters and digits, inside marks for spaces, around a fence for trimming.
	for first := 0; first <= 0x10ffff; first += 256 {
		var b strings.Builder
		for r := first; r < first+256; r++ {
			if r != '\n' {
				fmt.Fprintf(&b, "%chttps://a.b *%cx* *x%[2]c*\n", r, r)
			}
		}
		out = append(out, testCase{Board: "b", Thread: 1, Body: b.String()})
		if first < 0x3100 {
			for r := first; r < first+256; r++ {
				out = append(out, testCase{Board: "b", Thread: 1, Body: fmt.Sprintf("```\nx\n%c```%[1]c\n%[1]c", r)})
			}
		}
	}
	return out
}

func generated() []testCase {
	r := rand.New(rand.NewSource(20260730))
	pick := func(list []string) string { return list[r.Intn(len(list))] }
	text := []string{"a", "b c", "h", "http", "ht", "текст", "Ы", "1", "42", " ", " ", "\t", "\r", "\v", "\u00a0", "\u2003", "\u3000", "🙂", "👩‍👩‍👧", "é", "e\u0301", "<b>", "&", "&amp;", "<script>alert('x')</script>", `"`, "'", "<", ">", "\x00", "\x1b", "\x7f", "\u0085", "\u2028", "\ufffd",
		"\xff", "\xc3", "\xe2\x82", "\xf0\x9f\x99", "\x80", "\xc0\xaf", "\xed\xa0\x80", "\xf4\x90\x80\x80", "\xc2", "\\", "@", "@ab*c", "@de**f", "@gh*****i", "@ab***", "_"}
	marks := []string{"*", "*", "**", "**", "***", "~~", "~~", "||", "||", "%%", "%%", "`", "`", "~", "|", "%", "```"}
	lines := []string{"\n", "\n", "\n\n", "\n>", "\n>>", "\n> ", "\n```\n", "\n```\n", "\n```go\n", "\n ``` \n", "\n```\u00a0\n", "\r\n", "\n/roll 1-6\n", "\n/roll 6-1\n", "\n/roll 10-100\n", "\n/roll 1-1000\n", "\n/flip 50%\n", "\n/flip 100%\n", "\n/flip 7%\n", "\n/roll 1-6 \n"}
	refs := []string{">>1", ">>2", ">>3", ">>10", ">>007", ">>999999999999999999", ">>1234567890123456789", ">>>1", ">>x"}
	hosts := []string{"a.b", "example.com", "x.com", "twitter.com", "mobile.twitter.com", "www.x.com", "d.fxtwitter.com", "vxtwitter.com", "fixvx.com", "youtu.be", "youtube.com", "www.youtube.com", "music.youtube.com", "www.youtube-nocookie.com", "imgur.com", "i.imgur.com", "open.spotify.com", "spotify.link", "spoti.fi", "YouTube.com", "X.com", "пример.рф", "[::1]", "[fe80::1%25en0]", "[1.2.3.4]", "127.0.0.1", "", "a_b", "a%20b", "%D0%B0.b"}
	paths := []string{"", "/", "/watch?v=dQw4w9WgXcQ", "/watch?t=1&v=dQw4w9WgXcQ", "/watch?v=dQw4w9WgXcQ&v=x", "/watch?a;b&%76=dQw4w9Wg%58cQ", "/dQw4w9WgXcQ", "/dQw4w9WgXcQ/?t=42", "/shorts/dQw4w9WgXcQ", "/embed/dQw4w9WgXcQ/", "/live/a_-4w9WgXcQ", "/user/status/1234567890", "/i/web/status/123", "/user/status/0123", "/a_long_user_name_16/status/1", "/abcDE", "/abcDE.gifv", "/abcDE.jpg/", "/abcDE.webp",
		"/track/1234567890123456789012", "/intl-en/embed/album/1234567890123456789012/", "/embed/playlist/1234567890123456789012", "/intl-/track/1234567890123456789012", "/a(b)", "/a)", "/a).,", "/path?a=1&b=<2>", "/%zz", "/%41", "/a%", "/я?q=й#ю", "#", "#%", "#%41", "?", "??", "/a**b", "/a~~b", "/a||b", "/a%%b", "/it's", "/;", "/*`"}
	noise := []string{"%", "%4", "%41", "%00", ":", ":80", "@", "[", "]", "/", "?", "#", "&", ";", "=", "+", ".", ",", ")", "(", "!", "'", "*", "|", "~", "`", "\\", "^", "{", "\x01", "\x7f", "\xff", "é", "İ", "K", "0", "z", " "}
	link := func() string {
		s := pick([]string{"https://", "https://", "https://", "http://", "HTTPS://", "https:/", "http:"}) + pick([]string{"", "", "", "", "", "", "u@", "u:p@", "u%zz@", "@"}) + pick(hosts) + pick([]string{"", "", "", "", "", "", ":", ":80", ":x", ":8:0"}) + pick(paths)
		for r.Intn(3) == 0 {
			i := r.Intn(len(s) + 1)
			s = s[:i] + pick(noise) + s[i+r.Intn(min(2, len(s)-i+1)):]
		}
		return s
	}
	var out []testCase
	for range 300000 {
		var b strings.Builder
		if r.Intn(4) == 0 {
			b.WriteString(strings.TrimLeft(pick(lines), "\n"))
		}
		for range 1 + r.Intn(14) {
			switch n := r.Intn(20); {
			case n < 6:
				b.WriteString(pick(text))
			case n < 12:
				b.WriteString(pick(marks))
			case n < 14:
				b.WriteString(pick(lines))
			case n < 15:
				b.WriteString(pick(refs))
			case n < 17:
				b.WriteString(link())
			case n < 19:
				mark := pick(marks)
				b.WriteString(mark + pick(text) + pick(marks) + pick(text) + mark)
			default:
				b.WriteByte(byte(r.Intn(256)))
			}
		}
		c := testCase{Board: pick([]string{"b", "k", "rooms"}), Thread: int64(1 + r.Intn(3)), Body: b.String()}
		for range r.Intn(6) {
			c.Rolls = append(c.Rolls, int32(r.Intn(4)))
		}
		for _, id := range []int64{1, 2, 3, 7, 10, 999999999999999999} {
			if r.Intn(2) == 0 {
				c.Links = append(c.Links, board.Link{PostID: id, ThreadID: int64(1 + r.Intn(3)), Board: pick([]string{"b", "k", "rooms"})})
			}
		}
		out = append(out, c)
	}
	return out
}
