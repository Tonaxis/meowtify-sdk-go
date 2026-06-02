package meowtify

import (
	"context"
	"errors"
	"net/http"
	"strings"
)

// Subscriptions lists links and filters them by optional producer and consumer
// identities.
func (c *Client) Subscriptions(ctx context.Context, options SubscriptionOptions) ([]Link, error) {
	consumerID := strings.TrimSpace(options.ConsumerID)

	listOptions := ListLinksOptions{}
	if consumerID != "" {
		listOptions.ConsumerID = consumerID
		listOptions.ConsumerType = options.ConsumerType
	}
	if options.ProducerType != "" {
		listOptions.ProducerType = options.ProducerType
		listOptions.ProducerID = options.ProducerID
	}

	links, err := c.ListLinks(ctx, listOptions)
	if err != nil {
		return nil, err
	}

	filtered := links[:0]
	for _, link := range links {
		if options.ProducerType != "" && link.ProducerType != options.ProducerType {
			continue
		}
		if options.ProducerID != "" && link.ProducerID != options.ProducerID {
			continue
		}
		if options.ConsumerType != "" && link.ConsumerType != options.ConsumerType {
			continue
		}
		if consumerID != "" && link.ConsumerID != consumerID {
			continue
		}
		filtered = append(filtered, link)
	}

	return filtered, nil
}

// Subcriptions is a tolerant alias for Subscriptions.
func (c *Client) Subcriptions(ctx context.Context, options SubscriptionOptions) ([]Link, error) {
	return c.Subscriptions(ctx, options)
}

// Subscribe creates a link between one producer identity and one consumer.
//
// The current Meowtify API requires consumerID.
func (c *Client) Subscribe(
	ctx context.Context,
	producerType string,
	producerID string,
	producerData JSONObject,
	consumerType string,
	consumerID string,
	consumerData JSONObject,
	filter JSONObject,
) (Link, error) {
	consumerID = strings.TrimSpace(consumerID)
	if consumerID == "" {
		return Link{}, errors.New("consumerID is required")
	}

	return c.CreateLink(ctx, CreateLinkInput{
		ProducerType: producerType,
		ProducerID:   producerID,
		ProducerData: producerData,
		ConsumerType: consumerType,
		ConsumerID:   consumerID,
		ConsumerData: consumerData,
		Filter:       filter,
	})
}

// Unsubscribe deletes a link by ID.
func (c *Client) Unsubscribe(ctx context.Context, linkID string) error {
	return c.DeleteLink(ctx, linkID)
}

// ConsumerOptions configures a high-level notification consumer.
type ConsumerConfig struct {
	QueueURL       string
	ConsumerToken  string
	ExchangeName   string
	QueueName      string
	RoutingKey     string
	Prefetch       int
	RequeueOnError bool
}

// Consumer is the high-level consumer wrapper returned by NewConsumer.
type Consumer struct {
	consumerToken string
	rabbit        *RabbitDeliveryConsumer
}

// ConsumerNotificationHandler handles one delivery job consumed by Consumer.
type ConsumerNotificationHandler func(context.Context, DeliveryJob) error

// NewConsumer creates a high-level notification consumer.
func NewConsumer(options ConsumerConfig) *Consumer {
	return &Consumer{
		consumerToken: options.ConsumerToken,
		rabbit: NewRabbitDeliveryConsumer(RabbitConsumerConfig{
			URL:            options.QueueURL,
			ExchangeName:   options.ExchangeName,
			QueueName:      options.QueueName,
			RoutingKey:     options.RoutingKey,
			Prefetch:       options.Prefetch,
			RequeueOnError: options.RequeueOnError,
		}),
	}
}

// OnNotification starts consuming delivery jobs and invokes handler for each
// notification.
func (c *Consumer) OnNotification(ctx context.Context, handler ConsumerNotificationHandler) error {
	if handler == nil {
		return errors.New("handler is required")
	}

	return c.rabbit.Start(ctx, func(ctx context.Context, message RabbitDeliveryMessage) error {
		return handler(ctx, message.Job)
	})
}

// Stop closes the underlying RabbitMQ resources.
func (c *Consumer) Stop() error {
	return c.rabbit.Stop()
}

// ProducerConstructorOptions configures the high-level producer wrapper returned by NewProducer.
type ProducerConstructorOptions struct {
	APIURL        string
	ProducerToken string
	ProducerType  string
}

// Producer is the high-level producer wrapper returned by NewProducer.
type Producer struct {
	client       *Client
	producerType string
}

// NewProducer creates a high-level notification producer.
func NewProducer(options ProducerConstructorOptions) (*Producer, error) {
	client, err := NewClient(ClientOptions{
		APIURL:        options.APIURL,
		ProviderToken: options.ProducerToken,
	})
	if err != nil {
		return nil, err
	}

	return &Producer{
		client:       client,
		producerType: options.ProducerType,
	}, nil
}

// Notify publishes a normalized producer notification to Meowtify.
func (p *Producer) Notify(ctx context.Context, notification Notification) (NotifyResult, error) {
	input, err := buildNotifyInput(p.producerType, notification)
	if err != nil {
		return NotifyResult{}, err
	}

	return p.client.Notify(ctx, input)
}

// Healthcheck returns a local producer healthcheck handler.
func (p *Producer) Healthcheck() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"status":"ok"}`))
	})
}

// HealthcheckHandler is a compatibility alias for Healthcheck.
func (p *Producer) HealthcheckHandler() http.Handler {
	return p.Healthcheck()
}

// Register registers this producer as an available provider.
func (p *Producer) Register(ctx context.Context, input RegisterProviderInput) (Provider, error) {
	registerInput := input
	if strings.TrimSpace(registerInput.Type) == "" {
		registerInput.Type = p.producerType
	}
	if strings.TrimSpace(registerInput.BaseURL) == "" {
		return Provider{}, errors.New("RegisterProviderInput.BaseURL is required")
	}

	return p.client.RegisterProvider(ctx, registerInput)
}

// Unregister marks this producer provider as stopped.
func (p *Producer) Unregister(ctx context.Context, providerID string) error {
	return p.client.UnregisterProvider(ctx, p.producerType, providerID)
}

// ProducerClientOptions is a backward-friendly alias for ProducerConstructorOptions.
type ProducerClientOptions = ProducerConstructorOptions

// ProducerClient is a backward-friendly alias for Producer.
type ProducerClient = Producer

// ConsumerOptions is a backward-friendly alias for ConsumerConfig.
type ConsumerOptions = ConsumerConfig

// NotificationConsumer is a backward-friendly alias for Consumer.
type NotificationConsumer = Consumer

func buildNotifyInput(providerType string, notification Notification) (NotifyInput, error) {
	producerID := strings.TrimSpace(notification.ProducerID)
	if producerID == "" {
		producerID = resolveProducerID(notification.Data)
	}
	if producerID == "" {
		return NotifyInput{}, errors.New("notification.data.producer_id is required")
	}

	eventType := strings.TrimSpace(notification.Type)
	if eventType == "" {
		eventType = "event"
	}

	title := strings.TrimSpace(notification.Title)
	if title == "" {
		title = eventType
	}

	data := notification.Data
	if data == nil {
		data = JSONObject{}
	}

	return NotifyInput{
		Producer: ProducerIdentity{
			ProducerType: providerType,
			ProducerID:   producerID,
			ProducerData: notification.ProducerData,
		},
		Notification: Notification{
			ProducerType: providerType,
			Type:         eventType,
			Title:        title,
			Text:         notification.Text,
			Link:         notification.Link,
			Thumbnail:    notification.Thumbnail,
		},
		Data: data,
	}, nil
}

func resolveProducerID(data JSONObject) string {
	for _, key := range []string{"producer_id", "producerId", "id"} {
		if value, ok := data[key].(string); ok && strings.TrimSpace(value) != "" {
			return strings.TrimSpace(value)
		}
	}

	return ""
}
