package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type Routes struct {
}

func InitRoutes() *Routes {
	return &Routes{}
}

func (rt *Routes) RegisterRoutes(r *gin.Engine) {
	r.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "pong",
		})
	})
}
