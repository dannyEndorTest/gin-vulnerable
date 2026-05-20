package main

import (
	"log"

	"github.com/gin-gonic/gin"
)

// Demo consumer for CVE-2023-29401. The vulnerable code path is
// Context.FileAttachment with a user-controlled filename — Endor's
// configexposurescanner detects this pattern and tags the finding
// as EXPLOITABLE.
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
