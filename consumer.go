package main

import (
	"fmt"

	"github.com/streadway/amqp"
)

func main() {
	fmt.Println("consumer started")

	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672")

	if err != nil {
		fmt.Println("error in connecting rabbitmq " + err.Error())
		panic(err)
	}

	defer conn.Close()

	ch, err := conn.Channel()
	if err != nil {
		fmt.Println("error in making consumer channel " + err.Error())
		panic(err)
	}

	defer ch.Close()

	msgs, err := ch.Consume(
		"testQueue",
		"",
		true,
		false,
		false,
		false,
		nil,
	)

	if err != nil {
		fmt.Println("error in getting msgs " + err.Error())
	}

	forever := make(chan bool)

	go func() {
		for msg := range msgs {
			fmt.Printf("recieved msg is %s \n", msg.Body)
		}
	}()

	fmt.Println("msg recived ")

	<-forever

}
