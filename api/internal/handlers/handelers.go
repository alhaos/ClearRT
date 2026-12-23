package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

var (
	client = &http.Client{Timeout: 10 * time.Second}
)

type Handlers struct{}

type VideoIDRequest struct {
	URL string `json:"url"`
}

type VideoLinkResp struct {
	EmbedURL string `json:"embed_url"`
}

func New() *Handlers {
	return &Handlers{}
}

func (h *Handlers) Register(router *gin.Engine) {
	api := router.Group("/api")
	{
		api.POST("/embed", h.embedLinkHandler)
		api.POST("/playlists", h.playlistsHandler)
	}
}

func (h *Handlers) embedLinkHandler(ctx *gin.Context) {
	var req VideoIDRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "bad request"})
		return
	}

	id, err := videoID(req.URL)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var resp VideoLinkResp
	endpoint := fmt.Sprintf("https://rutube.ru/api/video/%s/", id)
	err = getJSON(ctx.Request.Context(), endpoint, &resp)
	if err != nil {
		ctx.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, resp)
}

func (h *Handlers) playlistsHandler(ctx *gin.Context) {

	var req VideoIDRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "bad request"})
		return
	}

	id, err := videoID(req.URL)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var video VideoAuthor
	endpoint := fmt.Sprintf("https://rutube.ru/api/video/%s/", id)
	err = getJSON(ctx.Request.Context(), endpoint, &video)
	if err != nil {
		ctx.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	out := []PlaylistRest{}
	endpoint = fmt.Sprintf("https://rutube.ru/api/playlist/user/%s/", video.Author.ID)
	for endpoint != "" {

		var page Results

		err = getJSON(ctx.Request.Context(), endpoint, &page)
		if err != nil {
			ctx.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
			return
		}

		for _, p := range page.Playlists {
			out = append(out, PlaylistRest{Title: p.Title, URL: "https://rutube.ru/plst/" + p.ID.String() + "/"})
		}

		endpoint = page.Next
	}
	ctx.JSON(http.StatusOK, gin.H{"playlists": out})
}
