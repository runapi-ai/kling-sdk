package kling

import (
	"context"
	"encoding/json"
	"testing"
)

func TestTextToImageOrderedResults(t *testing.T) {
	transport := &sequenceHTTPClient{responses: []json.RawMessage{
		json.RawMessage(`{"id":"images"}`),
		json.RawMessage(`{"id":"images","status":"completed","images":[{"url":"https://file.runapi.ai/first.jpg"},{"url":"https://file.runapi.ai/second.png"}]}`),
	}}
	client := NewClientWithHTTP(transport)
	result, err := client.TextToImage.Run(context.Background(), TextToImageParams{Model: ModelKlingV4Image, Prompt: "two scenes", Mode: "series", OutputCount: 2})
	if err != nil {
		t.Fatal(err)
	}
	if len(result.Images) != 2 || result.Images[0].URL != "https://file.runapi.ai/first.jpg" || result.Images[1].URL != "https://file.runapi.ai/second.png" {
		t.Fatalf("unexpected images: %#v", result.Images)
	}
	if transport.paths[0] != "/api/v1/kling/text_to_image" || transport.paths[1] != "/api/v1/kling/text_to_image/images" {
		t.Fatalf("unexpected paths: %#v", transport.paths)
	}
}
