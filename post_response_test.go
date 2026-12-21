package main

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/bwmarrin/discordgo"
	gatewaysdk "github.com/mlund01/squadron-gateway-sdk/v2"
)

type fakeDiscordTransport struct{}

func (fakeDiscordTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	return &http.Response{StatusCode: http.StatusOK, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(`{"id":"456","channel_id":"123"}`)), Request: req}, nil
}

func TestPostMessageReturnsChannelAndMessageID(t *testing.T) {
	session, err := discordgo.New("Bot test-token")
	if err != nil {
		t.Fatal(err)
	}
	session.Client = &http.Client{Transport: fakeDiscordTransport{}}
	g := newDiscordGateway()
	g.session = session
	g.channelID = "123"
	result, err := g.PostMessage(context.Background(), gatewaysdk.PostMessageRequest{Payload: `{"text":"example"}`})
	if err != nil || result.MessageID != "123:456" {
		t.Fatalf("post result=%#v err=%v", result, err)
	}
}
