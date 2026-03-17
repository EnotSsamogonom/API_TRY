package main

import (
	"github.com/gin-gonic/gin"
)

func main() {

	router := gin.Default()
	api := router.Group("/api")
	api.GET("/authory", VivodVsexAvtorov) // GET /api/authory
	api.POST("/knigi", VivodKnig)
	api.POST("/dobavAutor", CreateDanniiAuthor)
	api.POST("/dobavBook", CreateDanniiBooks)
	api.POST("/deliteAutor", YdalenieAuthor)
	api.POST("/deliteBook", YdalenieBook)
	router.Run(":8081")

}
