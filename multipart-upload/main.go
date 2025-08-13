package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	r.POST("/mf", func(c *gin.Context) {
		// Get the multipart form
		form, err := c.MultipartForm()
		if err != nil {
			log.Println("Error getting form:", err)
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid form data"})
			return
		}

		// Get the file from the form
		multipartsfileHeader, ok := form.File["files"]
		if !ok {
			log.Println("Error: 'files' not found in form")
			c.JSON(http.StatusBadRequest, gin.H{"error": "'files' not found in form"})
			return
		}

		uploadDir := "./uploads"
		if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
			err := os.Mkdir(uploadDir, os.ModePerm)
			if err != nil {
				log.Println("Could not create upload directory:", err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Server error"})
				return
			}
		}

		// Loop over all the uploaded files and handle them
		for _, fileHeader := range multipartsfileHeader {
			// Example: Save the file to the server
			// You can change this to your desired directory

			safeFilename := filepath.Base(fileHeader.Filename)
			savePath := filepath.Join(uploadDir, safeFilename, "_", time.Now().Format(time.RFC3339))

			if err := c.SaveUploadedFile(fileHeader, savePath); err != nil {
				log.Printf("Error saving file %s: %v", safeFilename, err)
				c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save file"})
				return
			}
		}

		// Return success response
		c.JSON(http.StatusOK, gin.H{"message": "Files uploaded successfully"})
	})

	// Start the server on port 8080
	r.Run(":8080")
}
