package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"time"

	"github.com/gin-gonic/gin"
)

var (
	idRe   = regexp.MustCompile(`^[0-9a-f]{32}$`)
	client = &http.Client{Timeout: 10 * time.Second}
)

type Handlers struct{}

type EmbedRequest struct {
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
	}
}

func (h *Handlers) embedLinkHandler(ctx *gin.Context) {
	var req EmbedRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "bad request"})
		return
	}

	u, err := url.Parse(req.URL)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "bad url"})
		return
	}

	id := path.Base(u.Path)
	if !idRe.MatchString(id) {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "bad video id"})
		return
	}

	resp, err := client.Get(fmt.Sprintf("https://rutube.ru/api/video/%s/", id))
	if err != nil {
		ctx.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		ctx.JSON(http.StatusBadGateway, gin.H{"error": "rutube: " + resp.Status})
		return
	}

	var v VideoLinkResp
	if err := json.NewDecoder(resp.Body).Decode(&v); err != nil {
		ctx.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(http.StatusOK, v)
}
