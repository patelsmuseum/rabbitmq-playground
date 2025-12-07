# RabbitMQ Go Project

This project demonstrates a  RabbitMQ publisher and consumer implementation in Go.

## Prerequisites

- Go 1.25.4 or higher
- Docker (for running RabbitMQ)

## Setup

### 1. Start RabbitMQ using Docker

Run the following command to start a RabbitMQ container with management UI:

```bash
sudo docker run -d \
  --name rabbitmq \
  -p 5672:5672 \
  -p 15672:15672 \
  -v rabbitmq_data:/var/lib/rabbitmq \
  rabbitmq:3-management
```

This command:
- Runs RabbitMQ in detached mode (`-d`)
- Names the container `rabbitmq`
- Exposes port `5672` for AMQP connections
- Exposes port `15672` for the management UI
- Creates a named volume `rabbitmq_data` for data persistence

**Access the Management UI:**
- URL: http://localhost:15672
- Username: `guest`
- Password: `guest`

### 2. Install Go Dependencies

```bash
go mod download
```

## Running the Application

### Run the Consumer

In one terminal, start the consumer:

```bash
go run consumer.go
```

The consumer will:
- Connect to RabbitMQ
- Listen for messages on the `testQueue` queue
- Print received messages to the console
- Run indefinitely until stopped (Ctrl+C)

### Run the Publisher

In another terminal, start the publisher:

```bash
go run publisher.go
```

The publisher will:
- Connect to RabbitMQ
- Declare the `testQueue` queue
- Publish a "hello world" message to the queue
- Exit after publishing

## Testing

1. Start RabbitMQ (see Setup section)
2. Start the consumer in one terminal
3. Run the publisher in another terminal
4. You should see the message "hello world" appear in the consumer terminal

## Docker Commands

### Stop RabbitMQ Container

```bash
sudo docker stop rabbitmq
```

### Start RabbitMQ Container (if already created)

```bash
sudo docker start rabbitmq
```

### Remove RabbitMQ Container

```bash
sudo docker rm -f rabbitmq
```

### View RabbitMQ Logs

```bash
sudo docker logs rabbitmq
```

## Project Structure

- `publisher.go` - Publishes messages to RabbitMQ queue
- `consumer.go` - Consumes messages from RabbitMQ queue
- `go.mod` - Go module dependencies

## Queue Details

- **Queue Name:** `testQueue`
- **Durable:** Yes
- **Connection:** `amqp://guest:guest@localhost:5672/`

