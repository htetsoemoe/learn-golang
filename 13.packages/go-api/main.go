package main

import(
	"github.com/gin-gonic/gin"
	"github.com/htetsoemoe/go-api/handlers"
)

func main() {
	router := gin.Default()

	router.GET("/users", handlers.GetUsers)

	router.Run(":8080")
}