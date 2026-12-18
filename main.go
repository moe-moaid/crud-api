package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

type album struct {
	ID     string 
	Title  string 
	Artist string 
	Price  string 
}

var albums = []album{
	{ID: "album1", Title: "singing on mars", Artist: "Moe", Price: "22.99"},
	{ID: "album1",Title: "singing on mars", Artist: "Moe", Price: "22.99"},
	{ID: "album1", Title: "singing on mars", Artist: "Moe", Price: "22.99"},
	{ID: "album1", Title: "singing on mars", Artist: "Moe", Price: "22.99"},
}

func getAlbums(c *gin.Context) {
	c.JSON(http.StatusOK, albums)
}

func main() {
	r := gin.Default()

	r.GET("/ping", func(c *gin.Context) {
		c.(http.StatusOK,
			gin.H{
			"message": "Pong",
		})
	})

	r.GET("/albums", getAlbums)

	r.Run()
}
