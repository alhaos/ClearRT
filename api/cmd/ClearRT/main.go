package main

import (
	"fmt"
	"os"

	"github.com/alhaos/ClearRT/internal/handlers"
	"github.com/alhaos/ClearRT/internal/store"
	"github.com/gin-gonic/gin"
)

func main() {

	token := os.Getenv("CLEARRT_TOKEN")
	if token == "" {
		fmt.Fprintf(os.Stderr, "variable CLEARRT_TOKEN not set or empty")
		os.Exit(1)
	}

	r := gin.Default()

	s := store.New()

	h := handlers.New(s, token)
	h.Register(r)

	addr := os.Getenv("ADDR")
	if addr == "" {
		addr = "127.0.0.1:8090"
	}

	if err := r.Run(addr); err != nil {
		panic(err)
	}
}
