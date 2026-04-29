package bootstrap

import (
	"context"
	"fmt"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

func InitializeDatabaseClient() *mongo.Client {
	// initialize mongo client
	// why using wrong username and password, it will not throw error until we try to access the collection
	// answer: due to lazy connection
	const uri = "mongodb://root:example@127.0.0.1:27017"

	// Uses the SetServerAPIOptions() method to set the Stable API version to 1
	serverAPI := options.ServerAPI(options.ServerAPIVersion1)
	// Defines the options for the MongoDB client
	opts := options.Client().ApplyURI(uri).SetServerAPIOptions(serverAPI)

	databaseClient, err := mongo.Connect(opts)

	if err != nil {
		panic(err)
	}

	// Sends a ping to confirm a successful connection
	var result bson.M

	if err := databaseClient.Database("admin").RunCommand(context.TODO(), bson.D{{"ping", 1}}).Decode(&result); err != nil {
		panic(err)
	}
	fmt.Println("Pinged your deployment. You successfully connected to MongoDB!")
	return databaseClient
}

func CloseDatabaseClient(client *mongo.Client) {
	if err := client.Disconnect(context.Background()); err != nil {
		panic(err)
	}
}
