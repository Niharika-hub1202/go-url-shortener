package handlers

import (
	"math/rand"
	"net/http"

	"go-url-shortener/internal/database"

	"github.com/gin-gonic/gin"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func generateCode(length int) string {
	b := make([]byte, length)

	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}

	return string(b)
}

func Home(c *gin.Context) {
	c.HTML(http.StatusOK, "index.html", nil)
}

func ShortenURL(c *gin.Context) {

	url := c.PostForm("url")

	code := generateCode(6)

	_, err := database.DB.Exec(
		"INSERT INTO urls(original, shortcode) VALUES (?, ?)",
		url,
		code,
	)

	if err != nil {
		c.JSON(http.StatusInternalServerError,
			gin.H{"error": err.Error()})
		return
	}

	shortURL := "http://localhost:8080/" + code

	c.HTML(http.StatusOK,
		"index.html",
		gin.H{
			"short": shortURL,
		},
	)
}

func Redirect(c *gin.Context) {

	code := c.Param("code")

	var original string

	err := database.DB.QueryRow(
		"SELECT original FROM urls WHERE shortcode=?",
		code,
	).Scan(&original)

	if err != nil {
		c.JSON(http.StatusNotFound,
			gin.H{"error": "URL not found"})
		return
	}

	c.Redirect(http.StatusFound, original)
}
