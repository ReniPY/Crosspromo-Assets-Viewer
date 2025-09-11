package db

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

func ImportJSON(client *mongo.Client, dbName, colName, filePath string) error {
	col := client.Database(dbName).Collection(colName)

	data, err := os.ReadFile(filePath)
	if err != nil {
		return err
	}

	var docs []AssetDocument
	if err := json.Unmarshal(data, &docs); err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	for _, doc := range docs {
		filter := bson.M{"Cluster.AppId": doc.Cluster.AppId}
		update := bson.M{"$set": doc}
		opts := options.Update().SetUpsert(true)

		result, err := col.UpdateOne(ctx, filter, update, opts)
		if err != nil {
			return err
		}

		fmt.Printf("Matched: %d, Modified: %d, UpsertedID: %v\n", result.MatchedCount, result.ModifiedCount, result.UpsertedID)
	}

	return nil
}
