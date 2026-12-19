package handlers

import(
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/htetsoemoe/go-api/services"
)

func GetUsers(c *gin.Context) {
	users := services.GetUsers()

	c.JSON(http.StatusOK, gin.H{
		"success": true,
		"data": users,
	})
}