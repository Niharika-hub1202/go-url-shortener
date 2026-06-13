package main

import (
	"log"

	"go-url-shortener/internal/database"
	"go-url-shortener/internal/handlers"

	"github.com/gin-gonic/gin"
)

func main() {

	err := database.Connect()

	if err != nil {
		log.Fatal(err)
	}

	r := gin.Default()

	r.LoadHTMLGlob("templates/*")

	r.Static("/static", "./static")

	r.GET("/", handlers.Home)

	r.POST("/shorten", handlers.ShortenURL)

	r.GET("/:code", handlers.Redirect)

	r.Run(":8080")
}
