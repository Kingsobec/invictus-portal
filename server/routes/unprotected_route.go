package routes

import (
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"github.com/Kingsobec/invictus-portal/server/handlers"
)

func SetUpUnprotectedRoutes(router *gin.Engine, client *mongo.Client) {
	router.POST("/register", handlers.RegisterStudent(client))
	router.POST("/login", handlers.LoginStudent(client))
}
