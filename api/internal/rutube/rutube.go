package rutube

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"strconv"
	"time"
)

var idRe = regexp.MustCompile(`^[0-9a-f]{32}$`)

const timeout = time.Second * 5

type Info struct {
	ID      string `json:"id"`
	Title   string `json:"title"`
	Src     string `json:"src"`
	Expires int64  `json:"expires"`
}

type StreamResponse struct {
	VideoBalancer struct {
		Default string `json:"default"`
		M3U8    string `json:"m3u8"`
	} `json:"video_balancer"`
}

func VideoID(raw string) (string, error) {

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

func GetJSON(ctx context.Context, endpoint string, out any) error {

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

func Fetch(ctx context.Context, id string) (Info, error) {

	var result Info

	result.ID = id

	var titleInfo struct {
		Title string `json:"title"`
	}

	endpoint := fmt.Sprintf("https://rutube.ru/api/video/%s/", id)

	if err := GetJSON(ctx, endpoint, &titleInfo); err != nil {
		return Info{}, err
	}

	result.Title = titleInfo.Title

	endpoint = fmt.Sprintf("https://rutube.ru/api/play/options/%s/", id)

	var streamOptions StreamResponse

	if err := GetJSON(ctx, endpoint, &streamOptions); err != nil {
		return Info{}, err
	}

	result.Src = streamOptions.VideoBalancer.M3U8

	if result.Src == "" {
		result.Src = streamOptions.VideoBalancer.Default
	}

	if result.Src == "" {
		return Info{}, fmt.Errorf("stream not found")
	}

	u, err := url.Parse(result.Src)
	if err != nil {
		return Info{}, fmt.Errorf("url parsing error: %w", err)
	}

	expire := u.Query().Get("expire")

	expireInt, err := strconv.ParseInt(expire, 10, 64)
	if err != nil {
		return Info{}, fmt.Errorf("expire string to int convert error: %w", err)
	}

	result.Expires = expireInt

	return result, nil
}
