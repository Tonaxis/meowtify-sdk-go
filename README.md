# meowtify-sdk-go

Go SDK for Meowtify. It provides the shared environment types plus high-level helpers for clients, producers, and consumers.

The Go package now mirrors the TypeScript SDK surface as closely as Go allows:

- `Client` for subscription management.
- `Producer`, created with `NewProducer`, for notification publishing and provider lifecycle.
- `Consumer`, created with `NewConsumer`, for receiving delivery jobs from RabbitMQ.

## Install

```sh
go get github.com/Tonaxis/meowtify-sdk-go
```

For local development inside this repository:

```go
replace github.com/Tonaxis/meowtify-sdk-go => ../../sdk/meowtify-sdk-go
```

## Architecture

```mermaid
flowchart LR
  Producer[Producer SDK] -->|Notify| API[Meowtify API]
  Client[Client SDK] -->|Subscribe / Unsubscribe| API
  API -->|Match subscriptions| Links[(Links)]
  API -->|Publish delivery jobs| Rabbit[(RabbitMQ)]
  Rabbit -->|OnNotification| Consumer[Consumer SDK]
```

## Client

Use `Client` when an application wants to list, create, or delete subscriptions.

```go
client, err := meowtify.NewClient(meowtify.ClientOptions{
	APIURL:      "http://localhost:8080",
	ClientToken: "dev-client-token",
})
if err != nil {
	panic(err)
}

link, err := client.Subscribe(
	context.Background(),
	"twitch",
	"channel-42",
	meowtify.JSONObject{"display_name": "Streamer"},
	"discord",
	"discord:123456789",
	meowtify.JSONObject{"channel_id": "123456789"},
	meowtify.JSONObject{"event_type": "stream.online"},
)
if err != nil {
	panic(err)
}

subscriptions, err := client.Subscriptions(context.Background(), meowtify.SubscriptionOptions{
	ProducerType: "twitch",
	ConsumerType: "discord",
})
if err != nil {
	panic(err)
}

err = client.Unsubscribe(context.Background(), link.ID)
```

`consumerID` is passed to `Subscribe` because one client may manage several consumer destinations. `Subscriptions` can still filter by `ConsumerID` through its options.

## Producer

Use `NewProducer` inside a service that emits notifications.

```go
producer, err := meowtify.NewProducer(meowtify.ProducerConstructorOptions{
	APIURL:        "http://localhost:8080",
	ProducerToken: "dev-provider-token",
	ProducerType:  "twitch",
})
if err != nil {
	panic(err)
}

_, err = producer.Register(context.Background(), meowtify.RegisterProviderInput{
	Type:        "twitch",
	ID:          "eventsub",
	DisplayName: "meowtify-p-twitch",
	BaseURL:     "https://producer.example.com",
})
if err != nil {
	panic(err)
}

_, err = producer.Notify(context.Background(), meowtify.Notification{
	ProducerID:   "channel-42",
	ProducerData: meowtify.JSONObject{"display_name": "Streamer"},
	Type:         "stream.online",
	Title:        "Streamer is live",
	Text:         "Building a new integration",
	Link:         "https://twitch.tv/streamer",
	Data: meowtify.JSONObject{
		"category": "Science & Technology",
	},
})
if err != nil {
	panic(err)
}

http.Handle("/health", producer.Healthcheck())

err = producer.Unregister(context.Background(), "eventsub")
```

## Consumer

Use `NewConsumer` in delivery workers that receive notifications from RabbitMQ.

```go
consumer := meowtify.NewConsumer(meowtify.ConsumerConfig{
	QueueURL:       "amqp://guest:guest@localhost:5672/",
	ConsumerToken:  "dev-consumer-token",
	ExchangeName:   "meowtify.deliveries",
	QueueName:      "meowtify.discord.deliveries",
	RoutingKey:     "consumer.discord",
	Prefetch:       10,
	RequeueOnError: false,
})

err := consumer.OnNotification(context.Background(), func(ctx context.Context, delivery meowtify.DeliveryJob) error {
	fmt.Println(delivery.Notification.Type, delivery.Consumer.ConsumerID)
	return nil
})
```
