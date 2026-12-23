package main

import (
	"os"

	"github.com/alhaos/ClearRT/internal/handlers"
	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	h := handlers.New()
	h.Register(r)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8090"
	}

	if err := r.Run(addr); err != nil {
		panic(err)
	}
}
