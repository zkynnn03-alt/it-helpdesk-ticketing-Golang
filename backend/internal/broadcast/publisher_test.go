package broadcast

import (
	"bufio"
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"

	"it-helpdesk-ticketing-golang/backend/pkg/config"
)

func TestPusherPublisherMatchesPusherHTTPContract(t *testing.T) {
	const secret = "test-secret"
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.Method != http.MethodPost || request.URL.Path != "/apps/42/events" {
			t.Errorf("request = %s %s", request.Method, request.URL.Path)
		}
		body, err := io.ReadAll(request.Body)
		if err != nil {
			t.Fatal(err)
		}
		query := request.URL.Query()
		if query.Get("auth_key") != "test-key" || query.Get("auth_version") != "1.0" {
			t.Errorf("unexpected auth query: %v", query)
		}
		expected := pusherSignature(secret, http.MethodPost, request.URL.Path, url.Values{
			"auth_key":       {query.Get("auth_key")},
			"auth_timestamp": {query.Get("auth_timestamp")},
			"auth_version":   {query.Get("auth_version")},
			"body_md5":       {query.Get("body_md5")},
		})
		if query.Get("auth_signature") != expected {
			t.Errorf("auth signature = %q, want %q", query.Get("auth_signature"), expected)
		}
		var event struct {
			Name     string   `json:"name"`
			Data     string   `json:"data"`
			Channels []string `json:"channels"`
		}
		if err := json.Unmarshal(body, &event); err != nil {
			t.Fatal(err)
		}
		if event.Name != "NewTicketNotification" ||
			event.Channels[0] != "private-notifications.7" ||
			!strings.Contains(event.Data, `"ticket_id":9`) {
			t.Errorf("published event = %#v", event)
		}
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()

	endpoint, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	host, port, err := net.SplitHostPort(endpoint.Host)
	if err != nil {
		t.Fatal(err)
	}
	publisher, err := NewPublisher(config.BroadcastConfig{
		Driver: "pusher", PusherAppID: "42", PusherKey: "test-key", PusherSecret: secret,
		PusherHost: host, PusherPort: port, PusherScheme: "http",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := publisher.Publish(context.Background(), Event{
		Name: "NewTicketNotification", UserIDs: []int64{7},
		Payload: map[string]any{"ticket_id": 9, "action": "new_ticket"},
	}); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}
}

func TestAblyPublisherUsesLaravelChannelAndMessageShape(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, request *http.Request) {
		if request.URL.Path != "/channels/private:notifications.7/messages" {
			t.Errorf("request path = %q", request.URL.Path)
		}
		username, password, ok := request.BasicAuth()
		if !ok || username != "app.key" || password != "secret" {
			t.Errorf("unexpected basic auth: %q %q %t", username, password, ok)
		}
		var messages []struct {
			Name string         `json:"name"`
			Data map[string]any `json:"data"`
		}
		if err := json.NewDecoder(request.Body).Decode(&messages); err != nil {
			t.Fatal(err)
		}
		if len(messages) != 1 || messages[0].Name != "NewTicketNotification" ||
			messages[0].Data["action"] != "new_ticket" ||
			messages[0].Data["socket"] != nil {
			t.Errorf("messages = %#v", messages)
		}
		w.WriteHeader(http.StatusCreated)
	}))
	defer server.Close()
	publisher, err := NewPublisher(config.BroadcastConfig{Driver: "ably", AblyKey: "app.key:secret"}, nil)
	if err != nil {
		t.Fatal(err)
	}
	publisher.httpClient = server.Client()
	publisher.ablyHost = server.URL
	if err := publisher.Publish(context.Background(), Event{
		Name: "NewTicketNotification", UserIDs: []int64{7},
		Payload: map[string]any{"action": "new_ticket"},
	}); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}
}

func TestRedisPublisherUsesLaravelPayloadAndPrefix(t *testing.T) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	host, port, err := net.SplitHostPort(listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}

	received := make(chan []string, 1)
	go func() {
		conn, acceptErr := listener.Accept()
		if acceptErr != nil {
			return
		}
		defer conn.Close()
		reader := bufio.NewReader(conn)
		line, readErr := reader.ReadString('\n')
		if readErr != nil {
			return
		}
		count, parseErr := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "*")))
		if parseErr != nil {
			return
		}
		arguments := make([]string, count)
		for i := range arguments {
			lengthLine, readErr := reader.ReadString('\n')
			if readErr != nil {
				return
			}
			length, parseErr := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(lengthLine, "$")))
			if parseErr != nil {
				return
			}
			value := make([]byte, length+2)
			if _, readErr := io.ReadFull(reader, value); readErr != nil {
				return
			}
			arguments[i] = string(value[:length])
		}
		received <- arguments
		_, _ = fmt.Fprint(conn, ":1\r\n")
	}()

	publisher, err := NewPublisher(config.BroadcastConfig{
		Driver: "redis", RedisHost: host, RedisPort: port, RedisDatabase: "0", RedisPrefix: "helpdesk:",
	}, nil)
	if err != nil {
		t.Fatal(err)
	}
	if err := publisher.Publish(context.Background(), Event{
		Name: "TicketResolvedBroadcastEvent", UserIDs: []int64{7},
		Payload: map[string]any{"type": "ticket_resolved"},
	}); err != nil {
		t.Fatalf("Publish() error = %v", err)
	}
	arguments := <-received
	if len(arguments) != 3 || arguments[0] != "PUBLISH" || arguments[1] != "helpdesk:private-notifications.7" {
		t.Fatalf("redis arguments = %#v", arguments)
	}
	var payload struct {
		Event  string         `json:"event"`
		Data   map[string]any `json:"data"`
		Socket any            `json:"socket"`
	}
	if err := json.Unmarshal([]byte(arguments[2]), &payload); err != nil {
		t.Fatal(err)
	}
	if payload.Event != "TicketResolvedBroadcastEvent" || payload.Data["type"] != "ticket_resolved" || payload.Socket != nil {
		t.Fatalf("redis payload = %#v", payload)
	}
}

func TestPublisherValidatesConfiguredDriverCredentials(t *testing.T) {
	if _, err := NewPublisher(config.BroadcastConfig{Driver: "reverb"}, nil); err == nil {
		t.Fatal("NewPublisher(reverb) error = nil, want missing credential error")
	}
	if _, err := NewPublisher(config.BroadcastConfig{Driver: "unknown"}, nil); err == nil {
		t.Fatal("NewPublisher(unknown) error = nil, want unsupported driver error")
	}
}

func TestPusherSignatureUsesSortedUnescapedValues(t *testing.T) {
	query := url.Values{
		"auth_key":       {"a key"},
		"auth_timestamp": {"123"},
		"auth_version":   {"1.0"},
	}
	got := pusherSignature("secret", "POST", "/apps/1/events", query)
	mac := hmac.New(sha256.New, []byte("secret"))
	_, _ = mac.Write([]byte("POST\n/apps/1/events\nauth_key=a key&auth_timestamp=123&auth_version=1.0"))
	if got != hex.EncodeToString(mac.Sum(nil)) {
		t.Fatalf("signature = %q", got)
	}
}
