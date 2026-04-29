package bootstrap

import "github.com/twmb/franz-go/pkg/kgo"

func InitializeKafkaClient() *kgo.Client {
	seeds := []string{"localhost:9092"}
	// One client can both produce and consume!
	// Consuming can either be direct (no consumer group), or through a group. Below, we use a group.
	cl, err := kgo.NewClient(
		kgo.SeedBrokers(seeds...),
		kgo.ConsumerGroup("my-group-identifier"),
		kgo.ConsumeTopics("click-count"),
	)
	if err != nil {
		panic(err)
	}
	return cl
}

func CloseKafkaClient(client *kgo.Client) {
	client.Close()
}
