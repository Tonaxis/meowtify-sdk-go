package meowtify

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestClientCreateLinkSendsClientToken(t *testing.T) {
	now := time.Now().UTC()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/links" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer client-token" {
			t.Fatalf("unexpected authorization header: %q", got)
		}

		var input CreateLinkInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if input.ProducerType != "github" || input.ConsumerType != "discord" {
			t.Fatalf("unexpected input: %#v", input)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(Link{
			ID:           "link-1",
			ProducerType: input.ProducerType,
			ProducerID:   input.ProducerID,
			ProducerData: JSONObject{},
			ConsumerType: input.ConsumerType,
			ConsumerID:   input.ConsumerID,
			ConsumerData: JSONObject{"channel_id": "123"},
			Filter:       JSONObject{},
			CreatedAt:    now,
			UpdatedAt:    now,
		})
	}))
	defer server.Close()

	client, err := NewClient(ClientOptions{
		BaseURL:     server.URL,
		ClientToken: "client-token",
	})
	if err != nil {
		t.Fatalf("create client: %v", err)
	}

	link, err := client.CreateLink(context.Background(), CreateLinkInput{
		ProducerType: "github",
		ProducerID:   "repo-1",
		ConsumerType: "discord",
		ConsumerID:   "discord:123",
	})
	if err != nil {
		t.Fatalf("create link: %v", err)
	}
	if link.ID != "link-1" || link.ConsumerData["channel_id"] != "123" {
		t.Fatalf("unexpected link: %#v", link)
	}
}

func TestClientReturnsAPIError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"error":"consumer_id is required"}`))
	}))
	defer server.Close()

	client, err := NewClient(ClientOptions{
		BaseURL:     server.URL,
		ClientToken: "client-token",
	})
	if err != nil {
		t.Fatalf("create client: %v", err)
	}

	_, err = client.ListLinks(context.Background(), ListLinksOptions{ConsumerType: "discord"})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("expected APIError, got %T: %v", err, err)
	}
	if apiErr.Status != http.StatusBadRequest || apiErr.Error() != "consumer_id is required" {
		t.Fatalf("unexpected APIError: %#v", apiErr)
	}
}

func TestClientSubscribeUsesConsumerIDArgument(t *testing.T) {
	now := time.Now().UTC()
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/links" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}

		var input CreateLinkInput
		if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
			t.Fatalf("decode request body: %v", err)
		}
		if input.ConsumerID != "discord:channel-123" {
			t.Fatalf("unexpected consumer_id: %q", input.ConsumerID)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		_ = json.NewEncoder(w).Encode(Link{
			ID:           "link-1",
			ProducerType: input.ProducerType,
			ProducerID:   input.ProducerID,
			ProducerData: input.ProducerData,
			ConsumerType: input.ConsumerType,
			ConsumerID:   input.ConsumerID,
			ConsumerData: input.ConsumerData,
			Filter:       input.Filter,
			CreatedAt:    now,
			UpdatedAt:    now,
		})
	}))
	defer server.Close()

	client, err := NewClient(ClientOptions{
		APIURL:      server.URL,
		ClientToken: "client-token",
	})
	if err != nil {
		t.Fatalf("create client: %v", err)
	}

	link, err := client.Subscribe(
		context.Background(),
		"twitch",
		"channel-42",
		JSONObject{"display_name": "Streamer"},
		"discord",
		"discord:channel-123",
		JSONObject{"channel_id": "123"},
		JSONObject{"event_type": "stream.online"},
	)
	if err != nil {
		t.Fatalf("subscribe: %v", err)
	}
	if link.ConsumerID != "discord:channel-123" {
		t.Fatalf("unexpected link consumer_id: %q", link.ConsumerID)
	}
}

func TestClientSubscriptionsUsesOptionConsumerID(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet || r.URL.Path != "/v1/links" {
			t.Fatalf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.URL.Query().Get("consumer_id"); got != "discord:configured" {
			t.Fatalf("unexpected consumer_id query: %q", got)
		}
		if got := r.URL.Query().Get("consumer_type"); got != "discord" {
			t.Fatalf("unexpected consumer_type query: %q", got)
		}

		now := time.Now().UTC()
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]Link{{
			ID:           "link-1",
			ProducerType: "twitch",
			ProducerID:   "channel-42",
			ProducerData: JSONObject{},
			ConsumerType: "discord",
			ConsumerID:   "discord:configured",
			ConsumerData: JSONObject{},
			Filter:       JSONObject{},
			CreatedAt:    now,
			UpdatedAt:    now,
		}})
	}))
	defer server.Close()

	client, err := NewClient(ClientOptions{
		APIURL:      server.URL,
		ClientToken: "client-token",
	})
	if err != nil {
		t.Fatalf("create client: %v", err)
	}

	links, err := client.Subscriptions(context.Background(), SubscriptionOptions{
		ConsumerType: "discord",
		ConsumerID:   "discord:configured",
	})
	if err != nil {
		t.Fatalf("subscriptions: %v", err)
	}
	if len(links) != 1 || links[0].ConsumerID != "discord:configured" {
		t.Fatalf("unexpected links: %#v", links)
	}
}
