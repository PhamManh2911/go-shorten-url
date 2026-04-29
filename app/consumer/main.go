package main

import (
	"context"
	"fmt"
	"shorten-url/bootstrap"

	"go.mongodb.org/mongo-driver/v2/bson"
)

func main() {
	ctx := context.Background()
	databaseClient := bootstrap.InitializeDatabaseClient()
	defer bootstrap.CloseDatabaseClient(databaseClient)

	shortenUrlCollection := databaseClient.Database("shorten-url").Collection("shortenurls")

	// initiate kafka client
	kafkaClient := bootstrap.InitializeKafkaClient()
	defer bootstrap.CloseKafkaClient(kafkaClient)

	for {
		fetches := kafkaClient.PollFetches(ctx)
		if errs := fetches.Errors(); len(errs) > 0 {
			// All errors are retried internally when fetching, but non-retriable errors are
			// returned from polls so that users can notice and take action.
			panic(fmt.Sprint(errs))
		}

		// We can iterate through a record iterator...
		iter := fetches.RecordIter()
		for !iter.Done() {
			record := iter.Next()
			shortenUrlCollection.UpdateByID(ctx, string(record.Value), bson.M{"$inc": bson.M{"clickCount": 1}})
			fmt.Println(string(record.Value), "from an iterator!")
		}
	}
}
