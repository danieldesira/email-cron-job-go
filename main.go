package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/joho/godotenv"
	"github.com/redis/go-redis/v9"
)

func initRedisClient() *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr:     os.Getenv("REDIS_HOST"),
		Username: os.Getenv("REDIS_USERNAME"),
		Password: os.Getenv("REDIS_PASSWORD"),
	})
}

type Email struct {
	Receiver  string `json:"Receiver"`
	Subject   string `json:"Subject"`
	Body      string `json:"Body"`
	CreatedAt string `json:"CreatedAt"`
}

func main() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Error loading .env file")
		panic(0)
	}

	client := initRedisClient()
	currentEmail := client.LPop(context.Background(), "emails")
	fmt.Printf("Current email: %v\n", currentEmail)

	if currentEmail.Val() != "" {
		var email Email
		err = json.Unmarshal([]byte(currentEmail.Val()), &email)
		if err != nil {
			fmt.Println("Error unmarshaling JSON")
			panic(0)
		}

		fmt.Println(email)
	}
}
