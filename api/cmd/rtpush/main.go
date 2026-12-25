package main

import (
	"bytes"
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/url"
	"os"

	"github.com/alhaos/ClearRT/internal/rutube"
)

func main() {

	addLink := flag.String("add", "", "rtpush -add <link>")
	rmID := flag.String("rm", "", "rtpush -rm <video id>")
	flag.Parse()

	token := os.Getenv("RT_TOKEN")
	if token == "" {
		fmt.Fprintln(os.Stderr, "Environment variable RT_TOKEN not set or empty")
		os.Exit(1)
	}

	u := os.Getenv("RT_URL")
	if u == "" {
		fmt.Fprintln(os.Stderr, "Environment variable RT_URL not set or empty")
		os.Exit(1)
	}

	switch {
	case *addLink != "" && *rmID != "":
		flag.Usage()
		os.Exit(1)
	case *addLink != "":

		videoID, err := rutube.VideoID(*addLink)
		if err != nil {
			fmt.Fprintln(os.Stderr, "get video id error:", err.Error())
			os.Exit(2)
		}

		info, err := rutube.Fetch(context.Background(), videoID)
		if err != nil {
			fmt.Fprintln(os.Stderr, "fetch info error:", err.Error())
			os.Exit(2)
		}

		reqData, err := json.Marshal(info)
		if err != nil {
			fmt.Fprintln(os.Stderr, "marshal info result error:", err.Error())
			os.Exit(2)
		}

		reader := bytes.NewReader(reqData)

		endpoint, err := url.JoinPath(u, "api", "items")
		if err != nil {
			fmt.Fprintln(os.Stderr, "bad RT_URL:", err.Error())
			os.Exit(2)
		}

		req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, endpoint, reader)
		if err != nil {
			fmt.Fprintln(os.Stderr, "request init error:", err.Error())
			os.Exit(2)
		}

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, "add request error:", err.Error())
			os.Exit(2)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusNoContent {
			fmt.Fprintln(os.Stderr, "invalid status code:", resp.StatusCode)
			os.Exit(2)
		}

		fmt.Println("added:", info.Title)
	case *rmID != "":

		endpoint, err := url.JoinPath(u, "api", "items", *rmID)
		if err != nil {
			fmt.Fprintln(os.Stderr, "bad RT_URL:", err.Error())
			os.Exit(2)
		}

		req, err := http.NewRequestWithContext(context.Background(), http.MethodDelete, endpoint, nil)
		if err != nil {
			fmt.Fprintln(os.Stderr, "request init error:", err.Error())
			os.Exit(2)
		}

		req.Header.Set("Authorization", "Bearer "+token)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			fmt.Fprintln(os.Stderr, "remove request error:", err.Error())
			os.Exit(2)
		}
		defer resp.Body.Close()

		switch resp.StatusCode {
		case http.StatusNoContent:
			fmt.Println("removed:", *rmID)
		case http.StatusNotFound:
			fmt.Fprintln(os.Stderr, "not found")
			os.Exit(2)
		default:
			fmt.Fprintln(os.Stderr, "invalid status", resp.Status)
			os.Exit(2)
		}
	default:
		flag.Usage()
		os.Exit(1)
	}
}
