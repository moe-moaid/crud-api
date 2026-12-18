package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

type album struct {
	ID     string `json:"id"`
	Title  string `json:"title"`
	Artist string `json:"artist"`
	Price  string `json:"price"`
}

var albums = []album{
	{ID: "album1", Title: "singing on mars", Artist: "Moe", Price: "22.99"},
	{ID: "album1",Title: "singing on mars", Artist: "Moe", Price: "22.99"},
	{ID: "album1", Title: "singing on mars", Artist: "Moe", Price: "22.99"},
	{ID: "album1", Title: "singing on mars", Artist: "Moe", Price: "52.76"},
}

func getAlbums(c *gin.Context) {
	c.JSON(http.StatusOK, albums)
}

func main() {
	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.IndentedJSON(http.StatusOK,
			gin.H{
			"message": "Pong",
		})
	})

	r.GET("/albums", getAlbums)

	r.Run()
}
