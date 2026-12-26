package rooms

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/rawizhere/pabochan/internal/board"
)

const (
	videosAPI        = "https://www.googleapis.com/youtube/v3/videos"
	searchAPI        = "https://www.googleapis.com/youtube/v3/search"
	playlistItemsAPI = "https://www.googleapis.com/youtube/v3/playlistItems"
	maxSearchResults = 20
	playlistPageSize = 50
	playlistMaxPages = board.RoomPlaylistLimit / playlistPageSize
	lookupTimeout    = 6 * time.Second
	maxAnswer        = 256 << 10
	maxErrorBody     = 8 << 10

	videoFields    = "items(id,snippet(title,channelTitle,liveBroadcastContent),contentDetails(duration,contentRating/ytRating),status(embeddable,privacyStatus))"
	searchFields   = "items(id/videoId,snippet(title,channelTitle))"
	playlistFields = "nextPageToken,items(contentDetails/videoId)"

	videoMissing    = board.Invalid("Видео не найдено или закрыто автором.")
	videoNoEmbed    = board.Invalid("Автор запретил показ этого видео на других сайтах.")
	videoAgeLimited = board.Invalid("Видео с ограничением по возрасту не открывается в плеере.")
	videoLive       = board.Invalid("Прямые эфиры и премьеры пока не поддерживаются.")
	playlistMissing = board.Invalid("Плейлист не найден или закрыт автором.")
	playlistEmpty   = board.Invalid("В плейлисте нет видео, которые можно показать в плеере.")
	searchTooShort  = board.Invalid("Введите хотя бы 2 символа для поиска.")
	ErrYouTubeDown  = board.Invalid("YouTube сейчас не отвечает. Попробуйте позже.")
)

type Lookup interface {
	Video(ctx context.Context, id string) (board.Video, error)
	Search(ctx context.Context, query string) ([]board.Video, error)
	Playlist(ctx context.Context, id string) ([]board.Video, error)
}

type YouTube struct {
	key    string
	client *http.Client
}

func NewYouTube(key string) *YouTube {
	return &YouTube{key: key, client: &http.Client{Timeout: lookupTimeout}}
}

func (y *YouTube) Video(ctx context.Context, id string) (board.Video, error) {
	data, err := y.get(ctx, videosAPI, url.Values{"part": {"snippet,contentDetails,status"}, "fields": {videoFields}, "id": {id}})
	if err != nil {
		if ctx.Err() != nil {
			return board.Video{}, err
		}
		slog.ErrorContext(ctx, "youtube lookup", "video", id, "err", err)
		return board.Video{}, ErrYouTubeDown
	}
	v, err := parseVideo(data, id)
	if errors.Is(err, ErrYouTubeDown) {
		slog.ErrorContext(ctx, "youtube parse video", "video", id)
	}
	return v, err
}

func (y *YouTube) Search(ctx context.Context, query string) ([]board.Video, error) {
	params := url.Values{
		"part":            {"snippet"},
		"fields":          {searchFields},
		"type":            {"video"},
		"videoEmbeddable": {"true"},
		"maxResults":      {strconv.Itoa(maxSearchResults)},
		"q":               {query},
	}
	data, err := y.get(ctx, searchAPI, params)
	if err != nil {
		if ctx.Err() != nil {
			return nil, err
		}
		slog.ErrorContext(ctx, "youtube search", "err", err)
		return nil, ErrYouTubeDown
	}
	out, err := parseSearch(data)
	if err != nil {
		slog.ErrorContext(ctx, "youtube parse search")
		return nil, err
	}
	if len(out) == 0 {
		return out, nil
	}
	ids := make([]string, len(out))
	for i, v := range out {
		ids[i] = v.Video
	}
	details, err := y.get(ctx, videosAPI, url.Values{
		"part":   {"snippet,contentDetails,status"},
		"fields": {videoFields},
		"id":     {strings.Join(ids, ",")},
	})
	if err != nil {
		if ctx.Err() != nil {
			return nil, err
		}
		slog.ErrorContext(ctx, "youtube search details", "err", err)
		return out, nil
	}
	videos, err := parseVideos(details, ids)
	if err != nil {
		slog.ErrorContext(ctx, "youtube parse search details")
		return out, nil
	}
	return videos, nil
}

func (y *YouTube) Playlist(ctx context.Context, id string) ([]board.Video, error) {
	seen := make(map[string]struct{}, playlistPageSize)
	var ids []string
	pageToken := ""
	for range playlistMaxPages {
		params := url.Values{
			"part":       {"contentDetails"},
			"fields":     {playlistFields},
			"playlistId": {id},
			"maxResults": {strconv.Itoa(playlistPageSize)},
		}
		if pageToken != "" {
			params.Set("pageToken", pageToken)
		}
		data, status, err := y.getStatus(ctx, playlistItemsAPI, params)
		if err != nil {
			if ctx.Err() != nil {
				return nil, err
			}
			reason := youtubeErrorReason(data)
			if len(ids) == 0 && (status == http.StatusNotFound || (status == http.StatusForbidden && (reason == "playlistNotFound" || reason == "playlistItemsNotAccessible"))) {
				return nil, playlistMissing
			}
			slog.ErrorContext(ctx, "youtube playlist", "playlist", id, "status", status, "reason", reason, "err", err)
			return nil, ErrYouTubeDown
		}
		pageIDs, nextToken, err := parsePlaylistPage(data)
		if err != nil {
			slog.ErrorContext(ctx, "youtube parse playlist", "playlist", id)
			return nil, err
		}
		for _, vid := range pageIDs {
			if _, dup := seen[vid]; dup {
				continue
			}
			seen[vid] = struct{}{}
			ids = append(ids, vid)
		}
		if nextToken == "" || len(ids) >= board.RoomPlaylistLimit {
			break
		}
		pageToken = nextToken
	}
	if len(ids) == 0 {
		return nil, playlistMissing
	}
	videos := make([]board.Video, 0, len(ids))
	for chunk := range slices.Chunk(ids, playlistPageSize) {
		vdata, err := y.get(ctx, videosAPI, url.Values{
			"part":   {"snippet,contentDetails,status"},
			"fields": {videoFields},
			"id":     {strings.Join(chunk, ",")},
		})
		if err != nil {
			if ctx.Err() != nil {
				return nil, err
			}
			slog.ErrorContext(ctx, "youtube playlist videos", "playlist", id, "err", err)
			return nil, ErrYouTubeDown
		}
		part, err := parseVideos(vdata, chunk)
		if err != nil {
			slog.ErrorContext(ctx, "youtube parse playlist videos", "playlist", id)
			return nil, err
		}
		videos = append(videos, part...)
	}
	if len(videos) == 0 {
		return nil, playlistEmpty
	}
	return videos, nil
}

func (y *YouTube) get(ctx context.Context, endpoint string, query url.Values) ([]byte, error) {
	data, _, err := y.getStatus(ctx, endpoint, query)
	return data, err
}

func (y *YouTube) getStatus(ctx context.Context, endpoint string, query url.Values) ([]byte, int, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return nil, 0, err
	}
	// The key stays out of the address, because errors and logs repeat addresses.
	req.Header.Set("X-Goog-Api-Key", y.key)
	resp, err := y.client.Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, maxErrorBody))
		return body, resp.StatusCode, fmt.Errorf("status %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxAnswer+1))
	if err != nil {
		return nil, resp.StatusCode, err
	}
	if len(data) > maxAnswer {
		return nil, resp.StatusCode, fmt.Errorf("response exceeds %d bytes", maxAnswer)
	}
	return data, resp.StatusCode, nil
}

func youtubeErrorReason(data []byte) string {
	var answer struct {
		Error struct {
			Errors []struct {
				Reason string `json:"reason"`
			} `json:"errors"`
		} `json:"error"`
	}
	if json.Unmarshal(data, &answer) != nil || len(answer.Error.Errors) == 0 {
		return ""
	}
	return answer.Error.Errors[0].Reason
}

func parseSearch(data []byte) ([]board.Video, error) {
	var answer struct {
		Items []struct {
			ID struct {
				VideoID string `json:"videoId"`
			} `json:"id"`
			Snippet struct {
				Title        string `json:"title"`
				ChannelTitle string `json:"channelTitle"`
			} `json:"snippet"`
		} `json:"items"`
	}
	if err := json.Unmarshal(data, &answer); err != nil {
		return nil, ErrYouTubeDown
	}
	out := make([]board.Video, 0, len(answer.Items))
	for _, item := range answer.Items {
		if !board.ValidPlayerID("youtube", item.ID.VideoID) {
			continue
		}
		out = append(out, board.Video{
			Video:   item.ID.VideoID,
			Title:   board.NormalizeLine(html.UnescapeString(item.Snippet.Title)),
			Channel: board.NormalizeLine(html.UnescapeString(item.Snippet.ChannelTitle)),
		})
	}
	return out, nil
}

func parsePlaylistPage(data []byte) ([]string, string, error) {
	var answer struct {
		NextPageToken string `json:"nextPageToken"`
		Items         []struct {
			ContentDetails struct {
				VideoID string `json:"videoId"`
			} `json:"contentDetails"`
		} `json:"items"`
	}
	if err := json.Unmarshal(data, &answer); err != nil {
		return nil, "", ErrYouTubeDown
	}
	out := make([]string, 0, len(answer.Items))
	for _, item := range answer.Items {
		id := item.ContentDetails.VideoID
		if !board.ValidPlayerID("youtube", id) {
			continue
		}
		out = append(out, id)
	}
	return out, answer.NextPageToken, nil
}

type ytVideoItem struct {
	ID      string `json:"id"`
	Snippet struct {
		Title        string `json:"title"`
		ChannelTitle string `json:"channelTitle"`
		Live         string `json:"liveBroadcastContent"`
	} `json:"snippet"`
	ContentDetails struct {
		Duration string `json:"duration"`
		Rating   struct {
			YouTube string `json:"ytRating"`
		} `json:"contentRating"`
	} `json:"contentDetails"`
	Status struct {
		Embeddable bool   `json:"embeddable"`
		Privacy    string `json:"privacyStatus"`
	} `json:"status"`
}

func checkVideoItem(v ytVideoItem) (board.Video, error) {
	if v.Status.Privacy == "private" {
		return board.Video{}, videoMissing
	}
	seconds, err := parseDuration(v.ContentDetails.Duration)
	switch {
	case !v.Status.Embeddable:
		return board.Video{}, videoNoEmbed
	case v.ContentDetails.Rating.YouTube == "ytAgeRestricted":
		return board.Video{}, videoAgeLimited
	case v.Snippet.Live != "none" || err != nil || seconds == 0:
		return board.Video{}, videoLive
	}
	return board.Video{
		Video:   v.ID,
		Title:   board.NormalizeLine(html.UnescapeString(v.Snippet.Title)),
		Channel: board.NormalizeLine(html.UnescapeString(v.Snippet.ChannelTitle)),
		Seconds: seconds,
	}, nil
}

func parseVideos(data []byte, order []string) ([]board.Video, error) {
	var answer struct {
		Items []ytVideoItem `json:"items"`
	}
	if err := json.Unmarshal(data, &answer); err != nil {
		return nil, ErrYouTubeDown
	}
	byID := make(map[string]board.Video, len(answer.Items))
	for _, item := range answer.Items {
		if v, err := checkVideoItem(item); err == nil {
			byID[v.Video] = v
		}
	}
	out := make([]board.Video, 0, len(byID))
	for _, id := range order {
		if v, ok := byID[id]; ok {
			out = append(out, v)
		}
	}
	return out, nil
}

func parseVideo(data []byte, id string) (board.Video, error) {
	var answer struct {
		Items []ytVideoItem `json:"items"`
	}
	if err := json.Unmarshal(data, &answer); err != nil {
		return board.Video{}, ErrYouTubeDown
	}
	if len(answer.Items) == 0 || answer.Items[0].ID != id {
		return board.Video{}, videoMissing
	}
	return checkVideoItem(answer.Items[0])
}

var isoDuration = regexp.MustCompile(`^P(?:(\d{1,3})D)?(?:T(?:(\d{1,4})H)?(?:(\d{1,4})M)?(?:(\d{1,4})S)?)?$`)

func parseDuration(text string) (int, error) {
	m := isoDuration.FindStringSubmatch(text)
	if m == nil {
		return 0, errors.New("unknown duration")
	}
	total := 0
	for i, unit := range []int{24 * 60 * 60, 60 * 60, 60, 1} {
		n, _ := strconv.Atoi(m[i+1])
		total += n * unit
	}
	return total, nil
}
