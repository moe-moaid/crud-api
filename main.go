package main

import (
	"net/http"
	"github.com/gin-gonic/gin"
	"fmt"
)

type album struct {
	ID       string `json:"id"`
	UserName string `json:"userName"`
	Email    string `json:"email"`
	Age      float32 `json:"age"`
}

var albums = []album{
	{ID: "1", UserName: "singing on mars", Email: "Moe", Age: 55},
	{ID: "2", UserName: "singing on mars", Email: "Moe", Age: 32},
	{ID: "3", UserName: "singing on mars", Email: "Moe", Age: 41},
	{ID: "4", UserName: "singing on mars", Email: "Moe", Age: 24},
}

func getAlbums(c *gin.Context) {
	c.JSON(http.StatusOK, albums)
}

func main() {
	r := gin.Default()
	type NewType struct{
		Message string
		Newthing int
	}

	v:= NewType{"testing message value", 69}

	fmt.Println(v)

	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, NewType{
			Message: "69",
			Newthing: 69,
		})
	})

	r.GET("/albums", getAlbums)

	r.Run()
}
