package main

import (
	"encoding/json"
	"fmt"
	"log"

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
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	failOnError(err, "Falha ao conectar")
	defer conn.Close()

	ch, err := conn.Channel()
	failOnError(err, "Falha ao abrir canal")
	defer ch.Close()

	msgs, err := ch.Consume("logout_queue", "", true, false, false, false, nil)
	failOnError(err, "Falha ao registrar consumidor")

	fmt.Println(" [*] Aguardando mensagens da logout_queue")
	for d := range msgs {
		var e Event
		_ = json.Unmarshal(d.Body, &e)
		fmt.Printf("[LOGOUT] %s acabou de sair do sistema!\n", e.User)
	}
}
