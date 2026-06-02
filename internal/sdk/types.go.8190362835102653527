package meowtify

import "time"

// JSONValue represents any JSON-serializable value accepted by the Meowtify
// API for integration-owned metadata and notification filter data.
type JSONValue = any

// JSONObject represents JSON object fields persisted by the Meowtify API.
//
// Link metadata fields such as producer_data, consumer_data, and filter are
// stored as JSONB objects by the API, so SDK request types model those fields as
// maps rather than arbitrary JSON values.
type JSONObject map[string]any

// ProducerIdentity identifies the source side of a Meowtify notification.
//
// Notifications sent with the same ProducerType and ProducerID are matched
// against persisted links with the same producer identity.
type ProducerIdentity struct {
	ProducerType string    `json:"producer_type"`
	ProducerID   string    `json:"producer_id"`
	ProducerData JSONValue `json:"producer_data,omitempty"`
}

// ConsumerIdentity describes the destination side of a Meowtify link.
//
// Delivery workers receive the consumer identity and metadata in every
// DeliveryJob published by the API.
type ConsumerIdentity struct {
	ConsumerType string    `json:"consumer_type"`
	ConsumerID   string    `json:"consumer_id"`
	ConsumerData JSONValue `json:"consumer_data,omitempty"`
}

// Notification is the user-facing payload emitted by a producer.
//
// Type is required by the API. The remaining fields are optional producer and
// display fields forwarded unchanged to downstream delivery workers.
type Notification struct {
	ProducerID   string     `json:"producer_id,omitempty"`
	ProducerData JSONObject `json:"producer_data,omitempty"`
	ProducerType string     `json:"producer_type,omitempty"`
	Type         string     `json:"type"`
	Link         string     `json:"link,omitempty"`
	Thumbnail    string     `json:"thumbnail,omitempty"`
	Text         string     `json:"text,omitempty"`
	Title        string     `json:"title,omitempty"`
	Data         JSONObject `json:"data,omitempty"`
}

// ProducerNotification is a backward-friendly alias for Notification.
type ProducerNotification = Notification

// Link is a persisted relationship between one producer identity and one
// consumer destination.
//
// When a matching notification is submitted, the API evaluates Filter against
// the notification data and publishes a delivery job for links that match.
type Link struct {
	ID           string     `json:"id"`
	ProducerType string     `json:"producer_type"`
	ProducerID   string     `json:"producer_id"`
	ProducerData JSONObject `json:"producer_data"`
	ConsumerType string     `json:"consumer_type"`
	ConsumerID   string     `json:"consumer_id"`
	ConsumerData JSONObject `json:"consumer_data"`
	Filter       JSONObject `json:"filter"`
	CreatedAt    time.Time  `json:"created_at"`
	UpdatedAt    time.Time  `json:"updated_at"`
}

// CreateLinkInput is the request body for POST /v1/links.
//
// ProducerType, ProducerID, ConsumerType, and ConsumerID are required by the
// API. Metadata and filter fields are optional and default to empty objects.
type CreateLinkInput struct {
	ProducerType string     `json:"producer_type"`
	ProducerID   string     `json:"producer_id"`
	ProducerData JSONObject `json:"producer_data,omitempty"`
	ConsumerType string     `json:"consumer_type"`
	ConsumerID   string     `json:"consumer_id"`
	ConsumerData JSONObject `json:"consumer_data,omitempty"`
	Filter       JSONObject `json:"filter,omitempty"`
}

// UpdateLinkInput is the request body for PATCH /v1/links/{id}.
//
// Only non-nil fields are sent to the API. Omitted fields keep their current
// persisted values.
type UpdateLinkInput struct {
	ProducerData JSONObject `json:"producer_data,omitempty"`
	ConsumerData JSONObject `json:"consumer_data,omitempty"`
	Filter       JSONObject `json:"filter,omitempty"`
}

// ListLinksOptions contains query filters for GET /v1/links.
//
// ConsumerType may be provided only when ConsumerID is also provided, matching
// the API validation rules. ProducerID may be provided only when ProducerType
// is also provided.
type ListLinksOptions struct {
	ConsumerID   string
	ConsumerType string
	ProducerType string
	ProducerID   string
}

// SubscriptionOptions contains optional filters for high-level subscription
// listing helpers.
type SubscriptionOptions struct {
	ProducerType string
	ProducerID   string
	ConsumerType string
	ConsumerID   string
}

// NotifyInput is the request body for POST /v1/notify.
//
// The provider token is required when sending this request through Client.
type NotifyInput struct {
	Producer     ProducerIdentity `json:"producer"`
	Notification Notification     `json:"notification"`
	Data         JSONObject       `json:"data,omitempty"`
}

// NotifyResult is returned by POST /v1/notify after link matching and delivery
// publication complete.
type NotifyResult struct {
	MatchedLinks     int `json:"matched_links"`
	PublishedJobs    int `json:"published_jobs"`
	FilteredOutLinks int `json:"filtered_out_links"`
}

// DeliveryJob is the RabbitMQ message envelope emitted by the Meowtify API.
//
// The API publishes jobs to a topic exchange with routing keys shaped as
// consumer.<consumer_type>, for example consumer.discord.
type DeliveryJob struct {
	ID           string           `json:"id"`
	LinkID       string           `json:"link_id"`
	Consumer     ConsumerIdentity `json:"consumer"`
	Notification Notification     `json:"notification"`
	CreatedAt    time.Time        `json:"created_at"`
}

// HealthStatus is returned by /health and /ready.
type HealthStatus struct {
	Status string `json:"status"`
}

// ProviderStatus is the API-side availability state for a registered provider.
type ProviderStatus string

const (
	// ProviderStatusAvailable means the provider is registered and healthy.
	ProviderStatusAvailable ProviderStatus = "available"

	// ProviderStatusUnavailable means the provider is registered but health
	// checks or callbacks currently fail.
	ProviderStatusUnavailable ProviderStatus = "unavailable"

	// ProviderStatusStopped means the provider explicitly unregistered.
	ProviderStatusStopped ProviderStatus = "stopped"
)

// Provider describes a provider process known by the Meowtify API.
type Provider struct {
	Type          string         `json:"type"`
	ID            string         `json:"id"`
	DisplayName   string         `json:"display_name"`
	BaseURL       string         `json:"base_url"`
	Metadata      JSONObject     `json:"metadata"`
	Status        ProviderStatus `json:"status"`
	LastSeenAt    time.Time      `json:"last_seen_at"`
	LastCheckedAt time.Time      `json:"last_checked_at"`
	LastError     string         `json:"last_error,omitempty"`
}

// RegisterProviderInput is sent by a provider to announce that it is running.
type RegisterProviderInput struct {
	Type        string     `json:"type"`
	ID          string     `json:"id"`
	DisplayName string     `json:"display_name"`
	BaseURL     string     `json:"base_url"`
	Metadata    JSONObject `json:"metadata,omitempty"`
}

// ApiProducer is a backward-friendly alias for ProducerIdentity.
type ApiProducer = ProducerIdentity

// ApiConsumer is a backward-friendly alias for ConsumerIdentity.
type ApiConsumer = ConsumerIdentity

// LinkEvent is sent by the API to a provider when a related link changes.
//
// Action is one of created, updated, or deleted.
type LinkEvent struct {
	Action string `json:"action"`
	Link   Link   `json:"link"`
}
