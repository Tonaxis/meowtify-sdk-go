package meowtify

import impl "github.com/Tonaxis/meowtify-sdk-go/internal/sdk"

type JSONValue = impl.JSONValue
type JSONObject = impl.JSONObject

type ProducerIdentity = impl.ProducerIdentity
type ConsumerIdentity = impl.ConsumerIdentity

type Notification = impl.Notification
type ProducerNotification = impl.ProducerNotification

type Link = impl.Link
type CreateLinkInput = impl.CreateLinkInput
type UpdateLinkInput = impl.UpdateLinkInput
type ListLinksOptions = impl.ListLinksOptions
type SubscriptionOptions = impl.SubscriptionOptions
type NotifyInput = impl.NotifyInput
type NotifyResult = impl.NotifyResult
type DeliveryJob = impl.DeliveryJob
type HealthStatus = impl.HealthStatus
type ProviderStatus = impl.ProviderStatus

type Provider = impl.Provider
type RegisterProviderInput = impl.RegisterProviderInput
type LinkEvent = impl.LinkEvent

type ClientOptions = impl.ClientOptions
type Client = impl.Client

type APIError = impl.APIError

type RabbitConsumerConfig = impl.RabbitConsumerConfig
type RabbitDeliveryMessage = impl.RabbitDeliveryMessage
type RabbitDeliveryHandler = impl.RabbitDeliveryHandler
type RabbitDeliveryConsumer = impl.RabbitDeliveryConsumer

type ConsumerConfig = impl.ConsumerConfig
type Consumer = impl.Consumer
type ConsumerNotificationHandler = impl.ConsumerNotificationHandler

type ProducerConstructorOptions = impl.ProducerConstructorOptions
type Producer = impl.Producer
type ProducerClientOptions = impl.ProducerClientOptions
type ProducerClient = impl.ProducerClient
type ConsumerOptions = impl.ConsumerOptions
type NotificationConsumer = impl.NotificationConsumer

type ApiProducer = impl.ApiProducer
type ApiConsumer = impl.ApiConsumer

func NewClient(options ClientOptions) (*Client, error) {
	return impl.NewClient(options)
}

func NewRabbitDeliveryConsumer(config RabbitConsumerConfig) *RabbitDeliveryConsumer {
	return impl.NewRabbitDeliveryConsumer(config)
}

func NewConsumer(options ConsumerConfig) *Consumer {
	return impl.NewConsumer(options)
}

func NewProducer(options ProducerConstructorOptions) (*Producer, error) {
	return impl.NewProducer(options)
}

func ParseDeliveryJob(content []byte) (DeliveryJob, error) {
	return impl.ParseDeliveryJob(content)
}

func ReadJSONField(value any, key string) (any, bool) {
	return impl.ReadJSONField(value, key)
}

func ReadStringField(value any, key string) (string, bool) {
	return impl.ReadStringField(value, key)
}

func ReadIntegerField(value any, key string) (int, bool) {
	return impl.ReadIntegerField(value, key)
}

func MustJSONObject(value any) (JSONObject, error) {
	return impl.MustJSONObject(value)
}
