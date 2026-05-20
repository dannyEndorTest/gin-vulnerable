package main

import (
	"log"

	"github.com/gin-gonic/gin"
	_ "github.com/ollama/ollama/api"
)

// Demo consumer for two CVEs:
//   CVE-2023-29401 — gin Context.FileAttachment with user-controlled filename.
//                    Exploit conditions met in this repo → EXPLOITABLE.
//   CVE-2024-12886 — ollama dependency present, but no untrusted-upstream
//                    Modelfile / NetworkPolicy in the repo → NOT_EXPLOITABLE.
func main() {
	r := gin.Default()

	r.GET("/download/:filename", func(c *gin.Context) {
		filename := c.Param("filename")
		c.FileAttachment("./uploads/"+filename, filename)
	})

	if err := r.Run(":8080"); err != nil {
		log.Fatal(err)
	}
}
