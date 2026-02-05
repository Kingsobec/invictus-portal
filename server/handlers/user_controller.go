package handlers

import (
	"context"
	"net/http"
	"time"

	"github.com/Kingsobec/invictus-portal/server/database"
	"github.com/Kingsobec/invictus-portal/server/models"
	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func RegisterStudent(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		var student models.Student

		if err := c.ShouldBindJSON(&student); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}

		validate := validator.New()
		if err := validate.Struct(student); err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Validation failed: " + err.Error()})
			return
		}

		var ctx, cancel = context.WithTimeout(c, 100*time.Second)
		defer cancel()

		var userCollection *mongo.Collection = database.OpenCollection("students", client)

		count, err := userCollection.CountDocuments(ctx, bson.M{"reg_number": student.RegNumber})
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error checking for existing user: " + err.Error()})
			return
		}
		if count > 0 {
			c.JSON(http.StatusConflict, gin.H{"error": "User with this registration number already exists"})
			return
		}

		student.UserId = bson.NewObjectID().Hex()

		for i := range student.Results {
			for j := range student.Results[i].Courses {
				student.Results[i].Courses[j].Grade = calculateGrade(student.Results[i].Courses[j])
				student.Results[i].Courses[j].Point = calculatePoint(student.Results[i].Courses[j])
			}
		}

		result, err := userCollection.InsertOne(ctx, student)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Error creating user: " + err.Error()})
			return
		}

		c.JSON(http.StatusCreated, result)
	}
}

func LoginStudent(client *mongo.Client) gin.HandlerFunc {
	return func(c *gin.Context) {
		// Handler logic for logging in a student
	}
}

