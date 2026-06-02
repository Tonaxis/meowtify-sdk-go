package meowtify

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

type apiNotifyInput struct {
	Producer struct {
		ProducerType string `json:"producer_type"`
		ProducerID   string `json:"producer_id"`
		ProducerData any    `json:"producer_data,omitempty"`
	} `json:"producer"`
	Notification struct {
		ProducerType string `json:"producer_type"`
		Type         string `json:"type"`
		Link         string `json:"link"`
		Thumbnail    string `json:"thumbnail"`
		Text         string `json:"text"`
		Title        string `json:"title"`
	} `json:"notification"`
	Data map[string]any `json:"data"`
}

type fakeNotifier struct {
	notification Notification
	err          error
}

func (n *fakeNotifier) Notify(_ context.Context, notification Notification) (NotifyResult, error) {
	n.notification = notification
	return NotifyResult{MatchedLinks: 1, PublishedJobs: 1}, n.err
}

func TestProducerNotifyUsesExplicitProducerID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/notify" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer producer-token" {
			t.Fatalf("unexpected authorization header: %q", got)
		}

		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		var input apiNotifyInput
		if err := decoder.Decode(&input); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if input.Producer.ProducerID != "channel-42" {
			t.Fatalf("unexpected producer_id: %q", input.Producer.ProducerID)
		}
		if input.Notification.Type != "stream.online" {
			t.Fatalf("unexpected notification type: %q", input.Notification.Type)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"matched_links":1,"published_jobs":1,"filtered_out_links":0}`))
	}))
	defer server.Close()

	producer, err := NewProducer(ProducerConstructorOptions{
		APIURL:        server.URL,
		ProducerToken: "producer-token",
		ProducerType:  "twitch",
	})
	if err != nil {
		t.Fatalf("create producer: %v", err)
	}

	result, err := producer.Notify(context.Background(), Notification{
		ProducerID: "channel-42",
		Type:       "stream.online",
		Title:      "Live",
		Text:       "Now live",
	})
	if err != nil {
		t.Fatalf("notify: %v", err)
	}
	if result.MatchedLinks != 1 || result.PublishedJobs != 1 {
		t.Fatalf("unexpected result: %#v", result)
	}
}

func TestProducerNotifyResolvesProducerIDFromData(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		var input apiNotifyInput
		if err := decoder.Decode(&input); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if input.Producer.ProducerID != "channel-42" {
			t.Fatalf("unexpected producer_id: %q", input.Producer.ProducerID)
		}
		if input.Notification.Type != "stream.online" {
			t.Fatalf("unexpected notification type: %q", input.Notification.Type)
		}
		if got := input.Data["producer_id"]; got != "channel-42" {
			t.Fatalf("unexpected data producer_id: %#v", got)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"matched_links":1,"published_jobs":1,"filtered_out_links":0}`))
	}))
	defer server.Close()

	producer, err := NewProducer(ProducerConstructorOptions{
		APIURL:        server.URL,
		ProducerToken: "producer-token",
		ProducerType:  "twitch",
	})
	if err != nil {
		t.Fatalf("create producer: %v", err)
	}

	_, err = producer.Notify(context.Background(), Notification{
		Type: "stream.online",
		Data: JSONObject{"producer_id": "channel-42"},
	})
	if err != nil {
		t.Fatalf("notify: %v", err)
	}
}

func TestProducerNotifyRequiresProducerID(t *testing.T) {
	producer, err := NewProducer(ProducerConstructorOptions{
		APIURL:        "http://127.0.0.1:1",
		ProducerToken: "producer-token",
		ProducerType:  "twitch",
	})
	if err != nil {
		t.Fatalf("create producer: %v", err)
	}

	_, err = producer.Notify(context.Background(), Notification{Type: "stream.online"})
	if err == nil {
		t.Fatal("expected error")
	}
	if got := err.Error(); got != "notification.data.producer_id is required" {
		t.Fatalf("unexpected error: %v", err)
	}
}
