package meowtify

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"strings"
)

// ParseDeliveryJob decodes and minimally validates a RabbitMQ delivery payload.
//
// The validation is intentionally narrow: it checks the shared Meowtify
// envelope fields and leaves consumer-specific metadata validation to concrete
// delivery workers.
func ParseDeliveryJob(content []byte) (DeliveryJob, error) {
	var job DeliveryJob
	if err := json.Unmarshal(content, &job); err != nil {
		return DeliveryJob{}, err
	}

	if strings.TrimSpace(job.ID) == "" || strings.TrimSpace(job.LinkID) == "" || job.CreatedAt.IsZero() {
		return DeliveryJob{}, errors.New("delivery job is missing id, link_id, or created_at")
	}
	if strings.TrimSpace(job.Consumer.ConsumerType) == "" || strings.TrimSpace(job.Consumer.ConsumerID) == "" {
		return DeliveryJob{}, errors.New("delivery job consumer is invalid")
	}
	if strings.TrimSpace(job.Notification.Type) == "" {
		return DeliveryJob{}, errors.New("delivery job notification is invalid")
	}

	return job, nil
}

// ReadJSONField reads a field from a JSON object-like value.
func ReadJSONField(value any, key string) (any, bool) {
	fields, ok := value.(map[string]any)
	if !ok {
		if object, ok := value.(JSONObject); ok {
			fields = map[string]any(object)
		} else {
			return nil, false
		}
	}

	field, ok := fields[key]
	return field, ok
}

// ReadStringField reads a non-empty string field from a JSON object-like value.
func ReadStringField(value any, key string) (string, bool) {
	field, ok := ReadJSONField(value, key)
	if !ok {
		return "", false
	}

	text, ok := field.(string)
	if !ok || strings.TrimSpace(text) == "" {
		return "", false
	}

	return text, true
}

// ReadIntegerField reads an integer field from a JSON object-like value.
func ReadIntegerField(value any, key string) (int, bool) {
	field, ok := ReadJSONField(value, key)
	if !ok {
		return 0, false
	}

	switch typed := field.(type) {
	case int:
		return typed, true
	case int64:
		if typed < math.MinInt || typed > math.MaxInt {
			return 0, false
		}
		return int(typed), true
	case float64:
		if math.Trunc(typed) != typed || typed < math.MinInt || typed > math.MaxInt {
			return 0, false
		}
		return int(typed), true
	case json.Number:
		integer, err := typed.Int64()
		if err != nil || integer < math.MinInt || integer > math.MaxInt {
			return 0, false
		}
		return int(integer), true
	default:
		return 0, false
	}
}

// MustJSONObject converts a value to JSONObject or returns an error.
//
// This helper is useful when consumers decode arbitrary JSON metadata and need
// to ensure a field is object-shaped before passing it to the SDK client.
func MustJSONObject(value any) (JSONObject, error) {
	switch typed := value.(type) {
	case nil:
		return nil, errors.New("value is nil")
	case JSONObject:
		return typed, nil
	case map[string]any:
		return JSONObject(typed), nil
	default:
		return nil, fmt.Errorf("value must be a JSON object, got %T", value)
	}
}
