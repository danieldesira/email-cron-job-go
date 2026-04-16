package main

import (
	"context"
	"encoding/json"
	"fmt"
	"net/smtp"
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

func getNextEmail(client *redis.Client) (Email, error) {
	currentEmail := client.LPop(context.Background(), "emails")
	if currentEmail.Val() == "" {
		return Email{}, fmt.Errorf("no emails in the queue")
	} else {
		var email Email
		json.Unmarshal([]byte(currentEmail.Val()), &email)
		return email, nil
	}
}

func sendEmail(e Email) {
	host := os.Getenv("SMTP_HOST")
	port := os.Getenv("SMTP_PORT")
	username := os.Getenv("SMTP_USERNAME")
	password := os.Getenv("SMTP_PASSWORD")
	from := os.Getenv("EMAIL_FROM")
	auth := smtp.PlainAuth("", username, password, host)
	err := smtp.SendMail(host+":"+port, auth, from, []string{e.Receiver}, []byte("Subject: "+e.Subject+"\r\n\r\n"+e.Body))
	if err != nil {
		fmt.Println("Error sending email:", err)
	} else {
		fmt.Println("Email sent successfully to", e.Receiver)
	}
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

	var email Email

	for email, err = getNextEmail(client); email != (Email{}); email, err = getNextEmail(client) {
		if err != nil {
			fmt.Println("Error getting next email:", err)
		} else {
			fmt.Println(email)
			sendEmail(email)
		}
	}
}
