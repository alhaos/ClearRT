package handlers

import (
	"fmt"
	"net/http"
	"time"

	"github.com/alhaos/ClearRT/internal/rutube"
	"github.com/alhaos/ClearRT/internal/store"
	"github.com/gin-gonic/gin"
)

var (
	client = &http.Client{Timeout: 10 * time.Second}
)

type Handlers struct {
	store *store.Store
	token string
}

type VideoIDRequest struct {
	URL string `json:"url"`
}

type VideoLinkResp struct {
	EmbedURL string `json:"embed_url"`
}

func New(s *store.Store, token string) *Handlers {
	return &Handlers{
		store: s,
		token: token,
	}
}

func (h *Handlers) Register(router *gin.Engine) {
	api := router.Group("/api")
	{
		api.POST("/embed", h.embedLinkHandler)
		api.POST("/playlists", h.playlistsHandler)
		api.GET("/items", h.itemsHandler)
	}

	secured := api.Group("", requireToken(h.token))
	{
		secured.POST("/items", h.addItemHandler)
		secured.DELETE("/items/:id", h.deleteItemHandler)
	}
}

func (h *Handlers) embedLinkHandler(ctx *gin.Context) {
	var req VideoIDRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "bad request"})
		return
	}

	id, err := rutube.VideoID(req.URL)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var resp VideoLinkResp
	endpoint := fmt.Sprintf("https://rutube.ru/api/video/%s/", id)
	err = rutube.GetJSON(ctx.Request.Context(), endpoint, &resp)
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

	id, err := rutube.VideoID(req.URL)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var video VideoAuthor
	endpoint := fmt.Sprintf("https://rutube.ru/api/video/%s/", id)
	err = rutube.GetJSON(ctx.Request.Context(), endpoint, &video)
	if err != nil {
		ctx.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	out := []PlaylistRest{}
	endpoint = fmt.Sprintf("https://rutube.ru/api/playlist/user/%s/", video.Author.ID)
	for endpoint != "" {

		var page Results

		err = rutube.GetJSON(ctx.Request.Context(), endpoint, &page)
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

func (h *Handlers) streamHandler(ctx *gin.Context) {

	var req VideoIDRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "bad request"})
		return
	}

	id, err := rutube.VideoID(req.URL)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	var resp rutube.StreamResponse
	endpoint := fmt.Sprintf("https://rutube.ru/api/play/options/%s/", id)
	err = rutube.GetJSON(ctx.Request.Context(), endpoint, &resp)
	if err != nil {
		ctx.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	src := resp.VideoBalancer.M3U8
	if src == "" {
		src = resp.VideoBalancer.Default
	}

	if src == "" {
		ctx.JSON(http.StatusBadGateway, gin.H{"error": "stream not found"})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{"src": src})
}

func (h *Handlers) itemsHandler(ctx *gin.Context) {
	items := h.store.List()
	ctx.JSON(http.StatusOK, gin.H{"items": items})
}
