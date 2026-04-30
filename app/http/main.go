package main

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/rand"
	"net/http"
	"shorten-url/bootstrap"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/twmb/franz-go/pkg/kgo"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type ShortenUrlCreatePayload struct {
	Url string `json:"url"`
}

type ShortenUrl struct {
	Id         string `bson:"_id"`
	Url        string `bson:"url,omitempty"`
	ClickCount int    `bson:"clickCount"`
}

func main() {
	ctx := context.Background()
	databaseClient := bootstrap.InitializeDatabaseClient()
	defer bootstrap.CloseDatabaseClient(databaseClient)

	shortenUrlCollection := databaseClient.Database("shorten-url").Collection("shortenurls")

	// initialize caching layer
	opt, err := redis.ParseURL("redis://127.0.0.1:6379")
	if err != nil {
		panic(err)
	}

	cacheClient := redis.NewClient(opt)

	// initialize kafka client
	kafkaClient := bootstrap.InitializeKafkaClient()
	defer bootstrap.CloseKafkaClient(kafkaClient)

	http.HandleFunc("/health-check", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(200)
		w.Write([]byte("Ok"))
	})
	http.HandleFunc("/shorten-url", func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "POST":
			body := make([]byte, r.ContentLength)
			r.Body.Read(body)

			payload := &ShortenUrlCreatePayload{}

			error := json.Unmarshal(body, payload)
			if error != nil {
				w.WriteHeader(400)
				w.Write([]byte("Invalid JSON"))
				return
			}
			for i := range 1000 {
				hash := sha256.Sum256([]byte(payload.Url + fmt.Sprintf(":%d", i)))
				shortenUrl := base64.StdEncoding.EncodeToString(hash[:])[:8]
				lockKey := "lock:" + shortenUrl
				// Using redis as distributed locking system
				// Other way is creating whole database (with hashing id and empty url) for row locking
				err := cacheClient.SetArgs(ctx, lockKey, 1, redis.SetArgs{Mode: "NX", TTL: time.Duration(10) * time.Second}).Err()

				if err != nil {
					if err == redis.Nil {
						continue
					}
					w.WriteHeader(500)
					w.Write([]byte("Something wrong with the cache"))
					break
				}

				var result ShortenUrl
				err = shortenUrlCollection.FindOne(ctx, bson.M{"_id": shortenUrl}).Decode(&result)

				// The url hashing value already existed => continue probing
				if err == nil {
					cacheClient.Del(ctx, lockKey)
					continue
				}
				if err != mongo.ErrNoDocuments {
					w.WriteHeader(500)
					w.Write([]byte("Something wrong with the database"))
					break
				}
				// The url hashing value is not taken => write to database
				newShortenUrl := &ShortenUrl{
					Id:         shortenUrl,
					Url:        payload.Url,
					ClickCount: 0,
				}
				if _, err := shortenUrlCollection.InsertOne(ctx, newShortenUrl); err != nil {
					w.WriteHeader(500)
					w.Write([]byte("Failed to create shorten url"))
					cacheClient.Del(ctx, lockKey)
					break
				}
				cacheClient.Del(ctx, lockKey)
				w.WriteHeader(201)
				w.Write([]byte(payload.Url))

				break
			}
		default:
			w.WriteHeader(404)
			w.Write([]byte("Un-support method"))
		}
	})

	http.HandleFunc("/shorten-url/{id}", func(w http.ResponseWriter, r *http.Request) {
		urlId := r.PathValue("id")
		switch r.Method {
		case "GET":
			var shortenUrl string
			val, err := cacheClient.Get(ctx, urlId).Result()

			if err == redis.Nil {
				fmt.Println("Url id not cached yet, get from database")
				var shortenUrlDocument ShortenUrl
				if shortenUrlCollection.FindOne(ctx, bson.M{"_id": urlId}).Decode(&shortenUrlDocument) != nil {
					w.WriteHeader(404)
					w.Write([]byte("Url not found"))
					return
				}
				shortenUrl = shortenUrlDocument.Url
				err = cacheClient.Set(ctx, urlId, shortenUrl, time.Duration((10+rand.Intn(5))*int(time.Hour))).Err()
				if err != nil {
					panic(err)
				}
			} else {
				shortenUrl = val
			}
			record := &kgo.Record{Topic: "click-count", Value: []byte(urlId)}
			kafkaClient.Produce(ctx, record, func(_ *kgo.Record, err error) {
				if err != nil {
					fmt.Printf("record had a produce error: %v\n", err)
				}
			})
			http.Redirect(w, r, shortenUrl, 200)
		default:
			w.WriteHeader(404)
			w.Write([]byte("Un-support method"))
		}
	})
	http.ListenAndServe(":3000", nil)
}
