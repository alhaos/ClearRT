package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"time"
)

var idRe = regexp.MustCompile(`^[0-9a-f]{32}$`)

type Author struct {
	ID json.Number `json:"id"`
}

type Results struct {
	Playlists []Playlist `json:"results"`
	Next      string     `json:"next"`
}

type Playlist struct {
	ID    json.Number `json:"id"`
	Title string      `json:"title"`
}

type PlaylistRest struct {
	Title string `json:"title"`
	URL   string `json:"url"`
}

type VideoAuthor struct {
	Author Author `json:"author"`
}

type StreamResponse struct {
	VideoBalancer struct {
		Default string `json:"default"`
		M3U8    string `json:"m3u8"`
	} `json:"video_balancer"`
}

func videoID(raw string) (string, error) {

	u, err := url.Parse(raw)
	if err != nil {
		return "", fmt.Errorf("bad url: %w", err)
	}

	id := path.Base(u.Path)

	if !idRe.MatchString(id) {
		return "", errors.New("invalid id")
	}

	return id, nil
}

func getJSON(ctx context.Context, endpoint string, out any) error {

	const timeout = time.Second * 5

	ctxWT, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	req, err := http.NewRequestWithContext(ctxWT, http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return fmt.Errorf("request error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("rutube: %s", resp.Status)
	}

	err = json.NewDecoder(resp.Body).Decode(out)
	if err != nil {
		return fmt.Errorf("response json parse error: %w", err)
	}

	return nil
}
