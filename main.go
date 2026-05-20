package main

import (
	"log"

	"github.com/gin-gonic/gin"
)

// Demo consumer for CVE-2023-29401. The vulnerable code path is
// Context.FileAttachment with a user-controlled filename. The unsanitized
// filename reaches the Content-Disposition header and lets an attacker
// force the browser to save the response as a different filename — or
// inject header values via CR/LF.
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
