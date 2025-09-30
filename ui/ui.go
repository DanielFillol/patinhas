package ui

import (
	"embed"
	"io/fs"
	"net/http"

	"github.com/gin-gonic/gin"
)

//go:embed static/*
var content embed.FS

func Mount(r *gin.Engine) {
	assets, _ := fs.Sub(content, "static")
	r.StaticFS("/assets", http.FS(assets))

	index, err := fs.ReadFile(assets, "index.html")
	if err != nil {
		serveErr := func(c *gin.Context) { c.String(http.StatusInternalServerError, "index.html não encontrado") }
		r.GET("/", serveErr)
		r.HEAD("/", serveErr)
		r.GET("/ui", serveErr)
		r.HEAD("/ui", serveErr)
		r.GET("/ui/*any", serveErr)
		r.HEAD("/ui/*any", serveErr)
		return
	}

	serveGET := func(c *gin.Context) { c.Data(http.StatusOK, "text/html; charset=utf-8", index) }
	serveHEAD := func(c *gin.Context) {
		c.Header("Content-Type", "text/html; charset=utf-8")
		c.Status(http.StatusOK)
	}

	// UI em 3 pontos de entrada
	r.GET("/", serveGET)
	r.HEAD("/", serveHEAD)
	r.GET("/ui", serveGET)
	r.HEAD("/ui", serveHEAD)
	r.GET("/ui/*any", serveGET)
	r.HEAD("/ui/*any", serveHEAD)
}
