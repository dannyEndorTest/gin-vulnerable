package main

import (
	"log"
	"net/http"
	"path/filepath"

	"github.com/gin-gonic/gin"
	_ "github.com/ollama/ollama/api"
)

// CVE-2023-29401 mitigation: the gin v1.7.0 dependency is vulnerable to
// Content-Disposition header injection via Context.FileAttachment when the
// filename argument comes from request input. There is a fix in gin v1.9.1
// but for callers blocked on that upgrade, the load-bearing fix is to never
// pass attacker-controlled bytes to FileAttachment.
//
// Two-line fix: clean the path, then take just the basename. filepath.Base
// strips any directory separators (rejecting "../etc/passwd"); filepath.Clean
// collapses redundant separators and ".." segments before that. The result
// is always a plain filename with no path semantics.
//
// We also short-circuit empty / dot-only requests with a 400 rather than
// surface a confusing 404 from FileAttachment.

func main() {
	r := gin.Default()

	r.GET("/download/:filename", func(c *gin.Context) {
		raw := c.Param("filename")
		safeName := filepath.Base(filepath.Clean(raw))
		if safeName == "." || safeName == "/" || safeName == "" {
			c.String(http.StatusBadRequest, "invalid filename")
			return
		}
		c.FileAttachment(filepath.Join("./uploads", safeName), safeName)
	})

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
