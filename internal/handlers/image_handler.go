package handlers

import (
	"fmt"
	"math/rand"
	"net/http"
	"path/filepath"
	"time"

	"github.com/disintegration/imaging"
	"github.com/gin-gonic/gin"
)

func generateFileName(originalName string) string {

	ext := filepath.Ext(originalName)

	timestamp := time.Now().Unix()

	randomPart := rand.Intn(100000)

	return fmt.Sprintf(
		"%d_%d%s",
		timestamp,
		randomPart,
		ext,
	)
}

func UploadAndCompressImage(c *gin.Context) {

	file, err := c.FormFile("image")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Image upload failed",
		})
		return
	}

	generatedFileName := generateFileName(file.Filename)

	uploadPath := filepath.Join(
		"uploads",
		generatedFileName,
	)

	err = c.SaveUploadedFile(file, uploadPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to save uploaded image",
		})
		return
	}

	srcImage, err := imaging.Open(uploadPath)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to open image",
		})
		return
	}

	outputPath := filepath.Join("processed", "compressed_"+generatedFileName)

	err = imaging.Save(srcImage, outputPath, imaging.JPEGQuality(50))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to compress image",
		})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message": "Image compressed successfully",
		"file":    outputPath,
		"url":     fmt.Sprintf("/download/%s", "compressed_"+generatedFileName),
	})
}
