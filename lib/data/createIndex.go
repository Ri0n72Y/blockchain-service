package data

import (
	"context"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

func CreateIndexes(ctx context.Context, coll *mongo.Collection) error {
	indexModels := []mongo.IndexModel{
		{
			Keys: bson.D{{Key: "protocolHash", Value: 1}},
		},
	}

	_, err := coll.Indexes().CreateMany(ctx, indexModels)
	return err
}
