package main

import (
	"github.com/debg48/Ocean-Store/api/routes"
	"github.com/gin-gonic/gin"
)

type Server struct {
	engine       *gin.Engine
	serverRoutes *routes.Routes
}

func NewServer() *Server {
	s := &Server{
		engine:       gin.Default(),
		serverRoutes: routes.InitRoutes(),
	}
	s.serverRoutes.RegisterRoutes(s.engine)
	return s
}

func main() {
	server := NewServer()
	server.engine.Run()
}
