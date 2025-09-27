package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"time"

	amqp "github.com/rabbitmq/amqp091-go"
)

type Event struct {
	User      string `json:"user"`
	Event     string `json:"event"`
	Timestamp string `json:"timestamp"`
}

func failOnError(err error, msg string) {
	if err != nil {
		log.Fatalf("%s: %s", msg, err)
	}
}

func main() {

	user := flag.String("user", "João", "Nome do usuário")
	event := flag.String("event", "user.login", "Evento: user.login | user.upload | user.logout")
	flag.Parse()

	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	failOnError(err, "Falha ao conectar")
	defer conn.Close()

	ch, err := conn.Channel()
	failOnError(err, "Falha ao abrir canal")
	defer ch.Close()

	msg := Event{
		User:      *user,
		Event:     *event,
		Timestamp: time.Now().UTC().Format(time.RFC3339),
	}
	body, _ := json.Marshal(msg)

	err = ch.Publish(
		"user_events",
		*event,
		false,
		false,
		amqp.Publishing{
			ContentType: "application/json",
			Body:        body,
		},
	)
	failOnError(err, "Falha ao publicar")

	fmt.Printf("Mensagem enviada: %s\n", body)
}
