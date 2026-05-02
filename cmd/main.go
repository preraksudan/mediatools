package main

import (
	"mediatools/internal/handlers"

	"github.com/gin-gonic/gin"
)

func main() {

	router := gin.Default()

	router.POST("/upload", handlers.UploadAndCompressImage)

	router.Static("/download", "./processed")

	router.Run(":8081")
}
