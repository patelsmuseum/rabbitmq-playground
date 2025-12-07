package main

import (
	"fmt"

	"github.com/streadway/amqp"
)

func main() {
	fmt.Println("Rabbitmq project starting")

	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		fmt.Println("Error while connecting to rabbitmq")
	}

	defer conn.Close()

	fmt.Println("Succesffuly connected to rabbitmq instance ")

	ch, err := conn.Channel()
	if err != nil {
		fmt.Println("error while creating the rabbitmq channel " + err.Error())
		panic(err)
	}

	defer ch.Close()

	queue, err := ch.QueueDeclare(
		"testQueue",
		true,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		fmt.Println("error in declaring the queue" + err.Error())
		panic(err)
	}

	fmt.Println(queue)

	err = ch.Publish(
		"",
		"testQueue",
		false,
		false,
		amqp.Publishing{
			ContentType: "text/plain",
			Body:        []byte("hello world"),
		},
	)

	if err != nil {
		fmt.Println("error while publising to rabbitmq " + err.Error())
		panic(err)
	}

	fmt.Println("successfully published to queue")

	// time.Sleep(1 * time.Minute)

}
