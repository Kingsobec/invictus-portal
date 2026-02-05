package database

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

func ConnectDB() *mongo.Client {
	err := godotenv.Load(".env")
	if err != nil {
		log.Fatal("Error loading env file")
	}

	MongoDb := os.Getenv("MONGODB_URI")
 if MongoDb == "" {
	log.Fatal("MONGODB_URI not set")
 }

 fmt.Println("MongoDb URI: ", MongoDb)

 clientOptions := options.Client().ApplyURI(MongoDb)
 client, err := mongo.Connect(clientOptions)
 if err != nil {
	return nil
 }
 return client
}

func OpenCollection(collectionName string, client *mongo.Client) *mongo.Collection {
	err := godotenv.Load(".env"); if err != nil {
		log.Println("Warning: unable to find .env file")
	}

	databaseName := os.Getenv("DATABASE_NAME")
	fmt.Println("DATABSE_NAME: ", databaseName)

	collection := client.Database(databaseName).Collection(collectionName)

	if collection == nil {
		return nil
	}
	return collection
}