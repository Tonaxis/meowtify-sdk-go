package meowtify

import "testing"

func TestParseDeliveryJob(t *testing.T) {
	job, err := ParseDeliveryJob([]byte(`{
		"id":"job-1",
		"link_id":"link-1",
		"consumer":{
			"consumer_type":"discord",
			"consumer_id":"discord:123",
			"consumer_data":{"channel_id":"123","color":42}
		},
		"notification":{"type":"build.failed","title":"Build failed"},
		"created_at":"2026-05-04T12:00:00Z"
	}`))
	if err != nil {
		t.Fatalf("parse delivery job: %v", err)
	}
	if job.ID != "job-1" || job.Notification.Type != "build.failed" {
		t.Fatalf("unexpected job: %#v", job)
	}

	channelID, ok := ReadStringField(job.Consumer.ConsumerData, "channel_id")
	if !ok || channelID != "123" {
		t.Fatalf("unexpected channel_id: %q %v", channelID, ok)
	}

	color, ok := ReadIntegerField(job.Consumer.ConsumerData, "color")
	if !ok || color != 42 {
		t.Fatalf("unexpected color: %d %v", color, ok)
	}
}

func TestParseDeliveryJobRejectsInvalidEnvelope(t *testing.T) {
	_, err := ParseDeliveryJob([]byte(`{"id":"job-1"}`))
	if err == nil {
		t.Fatal("expected validation error")
	}
}
