package data

import (
	"context"
	"log"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

var Client *mongo.Client

const (
	envDatabase   = "MONGO_DATABASE"
	envRecords    = "RECORD_COLLECTION"
	envHeaders    = "BLOCK_HEADER_COLLECTION"
	envProtocolID = "ROOT_PROTOCOL_NAME"
)

func InitMongoDB() {
	clientOptions := options.Client().ApplyURI("mongodb://localhost:27017")
	client, err := mongo.Connect(context.TODO(), clientOptions)
	if err != nil {
		log.Fatal(err)
	}
	err = client.Ping(context.TODO(), nil)
	if err != nil {
		log.Fatal(err)
	}
	Client = client
	log.Println("Connected to MongoDB!")
}
