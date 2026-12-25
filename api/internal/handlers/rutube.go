package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/alhaos/ClearRT/internal/rutube"
	"github.com/gin-gonic/gin"
)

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

func (h *Handlers) addItemHandler(ctx *gin.Context) {

	var item rutube.Info

	err := ctx.ShouldBindJSON(&item)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	if item.ID == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "empty id"})
		return
	}

	if item.Src == "" {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "empty source"})
		return
	}

	if item.Expires <= time.Now().Unix() {
		ctx.JSON(http.StatusBadRequest, gin.H{"error": "link is expired"})
		return
	}

	h.store.Add(item)

	ctx.Status(http.StatusNoContent)
}

func (h *Handlers) deleteItemHandler(ctx *gin.Context) {

	id := ctx.Param("id")

	if !h.store.Delete(id) {
		ctx.JSON(http.StatusNotFound, gin.H{"error": "not found"})
		return
	}

	ctx.Status(http.StatusNoContent)
}
