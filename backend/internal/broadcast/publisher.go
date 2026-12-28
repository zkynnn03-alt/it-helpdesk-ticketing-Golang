package broadcast

import (
	"bufio"
	"bytes"
	"context"
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha256"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"it-helpdesk-ticketing-golang/backend/pkg/config"
)

type Event struct {
	Name    string
	UserIDs []int64
	Payload map[string]any
}

type Publisher struct {
	config     config.BroadcastConfig
	httpClient *http.Client
	logger     *slog.Logger
	ablyHost   string
}

func NewPublisher(cfg config.BroadcastConfig, logger *slog.Logger) (*Publisher, error) {
	switch cfg.Driver {
	case "log", "null", "pusher", "reverb", "ably", "redis":
	default:
		return nil, fmt.Errorf("unsupported broadcast driver %q", cfg.Driver)
	}
	if logger == nil {
		logger = slog.Default()
	}
	if cfg.Driver == "pusher" || cfg.Driver == "reverb" {
		if cfg.PusherAppID == "" || cfg.PusherKey == "" || cfg.PusherSecret == "" {
			return nil, errors.New("pusher/reverb broadcasting requires app ID, key, and secret")
		}
	}
	if cfg.Driver == "ably" {
		keyName, keySecret, ok := strings.Cut(cfg.AblyKey, ":")
		if !ok || keyName == "" || keySecret == "" {
			return nil, errors.New("ably broadcasting requires an ABLY_KEY in name:secret format")
		}
	}

	publisher := &Publisher{
		config: cfg,
		httpClient: &http.Client{
			Timeout: 5 * time.Second,
		},
		logger:   logger,
		ablyHost: "https://rest.ably.io",
	}
	if cfg.Driver == "pusher" || cfg.Driver == "reverb" {
		if _, err := publisher.pusherEndpoint(); err != nil {
			return nil, err
		}
	}
	if cfg.Driver == "redis" {
		if _, _, _, _, _, err := redisSettings(cfg); err != nil {
			return nil, err
		}
	}
	return publisher, nil
}

func (p *Publisher) Publish(ctx context.Context, event Event) error {
	if p == nil || len(event.UserIDs) == 0 || p.config.Driver == "null" {
		return nil
	}

	channels := make([]string, 0, len(event.UserIDs))
	for _, userID := range event.UserIDs {
		if userID < 1 {
			return fmt.Errorf("invalid broadcast recipient ID %d", userID)
		}
		channels = append(channels, fmt.Sprintf("private-notifications.%d", userID))
	}

	switch p.config.Driver {
	case "log":
		p.logger.Info("Broadcasting ticket event",
			"event", event.Name,
			"channels", channels,
			"payload", payloadWithSocket(event.Payload),
		)
		return nil
	case "pusher", "reverb":
		return p.publishPusher(ctx, event, channels)
	case "ably":
		return p.publishAbly(ctx, event, channels)
	case "redis":
		return p.publishRedis(ctx, event, channels)
	default:
		return fmt.Errorf("unsupported broadcast driver %q", p.config.Driver)
	}
}

func (p *Publisher) publishPusher(ctx context.Context, event Event, channels []string) error {
	endpoint, err := p.pusherEndpoint()
	if err != nil {
		return err
	}
	for start := 0; start < len(channels); start += 100 {
		end := start + 100
		if end > len(channels) {
			end = len(channels)
		}
		data, err := json.Marshal(event.Payload)
		if err != nil {
			return fmt.Errorf("encode pusher event data: %w", err)
		}
		body, err := json.Marshal(struct {
			Name     string   `json:"name"`
			Data     string   `json:"data"`
			Channels []string `json:"channels"`
		}{
			Name: event.Name, Data: string(data), Channels: channels[start:end],
		})
		if err != nil {
			return fmt.Errorf("encode pusher event: %w", err)
		}
		path := "/apps/" + url.PathEscape(p.config.PusherAppID) + "/events"
		query := url.Values{
			"auth_key":       {p.config.PusherKey},
			"auth_timestamp": {strconv.FormatInt(time.Now().Unix(), 10)},
			"auth_version":   {"1.0"},
			"body_md5":       {md5String(body)},
		}
		signature := pusherSignature(p.config.PusherSecret, "POST", path, query)
		query.Set("auth_signature", signature)
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint+path+"?"+query.Encode(), bytes.NewReader(body))
		if err != nil {
			return fmt.Errorf("create pusher request: %w", err)
		}
		request.Header.Set("Content-Type", "application/json")
		response, err := p.httpClient.Do(request)
		if err != nil {
			return fmt.Errorf("send pusher event: %w", err)
		}
		responseBody, readErr := io.ReadAll(io.LimitReader(response.Body, 4096))
		closeErr := response.Body.Close()
		if readErr != nil {
			return fmt.Errorf("read pusher response: %w", readErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close pusher response: %w", closeErr)
		}
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			return fmt.Errorf("pusher returned HTTP %d: %s", response.StatusCode, strings.TrimSpace(string(responseBody)))
		}
	}
	return nil
}

func (p *Publisher) pusherEndpoint() (string, error) {
	host := p.config.PusherHost
	if host == "" && p.config.PusherCluster != "" {
		host = "api-" + p.config.PusherCluster + ".pusher.com"
	}
	if host == "" {
		return "", errors.New("pusher/reverb broadcasting requires a host")
	}
	scheme := p.config.PusherScheme
	if scheme != "http" && scheme != "https" {
		return "", fmt.Errorf("invalid pusher/reverb scheme %q", scheme)
	}
	if strings.Contains(host, "://") {
		parsed, err := url.Parse(host)
		if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
			return "", fmt.Errorf("invalid pusher/reverb host %q", host)
		}
		return strings.TrimRight(parsed.String(), "/"), nil
	}
	if _, _, err := net.SplitHostPort(host); err != nil {
		if p.config.PusherPort == "" {
			return "", fmt.Errorf("pusher/reverb port is not configured")
		}
		host = net.JoinHostPort(host, p.config.PusherPort)
	}
	return scheme + "://" + host, nil
}

func (p *Publisher) publishAbly(ctx context.Context, event Event, channels []string) error {
	for _, channel := range channels {
		message, err := json.Marshal([]any{map[string]any{
			"name": event.Name,
			"data": payloadWithSocket(event.Payload),
		}})
		if err != nil {
			return fmt.Errorf("encode ably event: %w", err)
		}
		channel = ablyChannel(channel)
		endpoint := strings.TrimRight(p.ablyHost, "/") + "/channels/" + url.PathEscape(channel) + "/messages"
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(message))
		if err != nil {
			return fmt.Errorf("create ably request: %w", err)
		}
		keyName, keySecret, _ := strings.Cut(p.config.AblyKey, ":")
		request.SetBasicAuth(keyName, keySecret)
		request.Header.Set("Content-Type", "application/json")
		response, err := p.httpClient.Do(request)
		if err != nil {
			return fmt.Errorf("send ably event: %w", err)
		}
		responseBody, readErr := io.ReadAll(io.LimitReader(response.Body, 4096))
		closeErr := response.Body.Close()
		if readErr != nil {
			return fmt.Errorf("read ably response: %w", readErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close ably response: %w", closeErr)
		}
		if response.StatusCode < 200 || response.StatusCode >= 300 {
			return fmt.Errorf("ably returned HTTP %d: %s", response.StatusCode, strings.TrimSpace(string(responseBody)))
		}
	}
	return nil
}

func (p *Publisher) publishRedis(ctx context.Context, event Event, channels []string) error {
	connection, err := openRedis(ctx, p.config)
	if err != nil {
		return err
	}
	defer connection.Close()

	payload, err := json.Marshal(struct {
		Event  string         `json:"event"`
		Data   map[string]any `json:"data"`
		Socket any            `json:"socket"`
	}{Event: event.Name, Data: payloadWithSocket(event.Payload)})
	if err != nil {
		return fmt.Errorf("encode redis broadcast: %w", err)
	}
	for _, channel := range channels {
		if err := connection.command("PUBLISH", p.config.RedisPrefix+channel, string(payload)); err != nil {
			return fmt.Errorf("publish redis channel %q: %w", channel, err)
		}
	}
	return nil
}

type redisConnection struct {
	conn net.Conn
	read *bufio.Reader
}

func openRedis(ctx context.Context, cfg config.BroadcastConfig) (*redisConnection, error) {
	address, username, password, database, useTLS, err := redisSettings(cfg)
	if err != nil {
		return nil, err
	}
	dialer := net.Dialer{Timeout: 5 * time.Second}
	var conn net.Conn
	if useTLS {
		host, _, splitErr := net.SplitHostPort(address)
		if splitErr != nil {
			return nil, fmt.Errorf("invalid redis address: %w", splitErr)
		}
		tlsDialer := &tls.Dialer{
			NetDialer: &dialer,
			Config:    &tls.Config{ServerName: host, MinVersion: tls.VersionTLS12},
		}
		conn, err = tlsDialer.DialContext(ctx, "tcp", address)
	} else {
		conn, err = dialer.DialContext(ctx, "tcp", address)
	}
	if err != nil {
		return nil, fmt.Errorf("connect to redis: %w", err)
	}
	if deadline, ok := ctx.Deadline(); ok {
		_ = conn.SetDeadline(deadline)
	} else {
		_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	}
	connection := &redisConnection{conn: conn, read: bufio.NewReader(conn)}
	if password != "" {
		if username != "" {
			err = connection.command("AUTH", username, password)
		} else {
			err = connection.command("AUTH", password)
		}
		if err != nil {
			conn.Close()
			return nil, fmt.Errorf("authenticate redis connection: %w", err)
		}
	}
	if database != "0" {
		if err := connection.command("SELECT", database); err != nil {
			conn.Close()
			return nil, fmt.Errorf("select redis database: %w", err)
		}
	}
	return connection, nil
}

func (r *redisConnection) command(arguments ...string) error {
	var request bytes.Buffer
	fmt.Fprintf(&request, "*%d\r\n", len(arguments))
	for _, argument := range arguments {
		fmt.Fprintf(&request, "$%d\r\n%s\r\n", len(argument), argument)
	}
	remaining := request.Bytes()
	for len(remaining) > 0 {
		written, err := r.conn.Write(remaining)
		if err != nil {
			return err
		}
		if written == 0 {
			return io.ErrShortWrite
		}
		remaining = remaining[written:]
	}
	response, err := r.read.ReadString('\n')
	if err != nil {
		return err
	}
	if len(response) > 4096 {
		return errors.New("redis response line is too large")
	}
	response = strings.TrimSuffix(strings.TrimSuffix(response, "\n"), "\r")
	if len(response) == 0 {
		return errors.New("empty redis response")
	}
	if response[0] == '-' {
		return errors.New(strings.TrimSpace(response[1:]))
	}
	if response[0] != '+' && response[0] != ':' {
		return fmt.Errorf("unexpected redis response %q", response)
	}
	return nil
}

func redisSettings(cfg config.BroadcastConfig) (string, string, string, string, bool, error) {
	address := net.JoinHostPort(cfg.RedisHost, cfg.RedisPort)
	username, password, database := cfg.RedisUsername, cfg.RedisPassword, cfg.RedisDatabase
	useTLS := false
	if cfg.RedisURL != "" {
		parsed, err := url.Parse(cfg.RedisURL)
		if err != nil || (parsed.Scheme != "redis" && parsed.Scheme != "rediss") || parsed.Host == "" {
			return "", "", "", "", false, errors.New("invalid REDIS_URL")
		}
		address = parsed.Host
		if parsed.Port() == "" {
			address = net.JoinHostPort(parsed.Hostname(), "6379")
		}
		if parsed.User != nil {
			username = parsed.User.Username()
			if secret, ok := parsed.User.Password(); ok {
				password = secret
			}
		}
		if parsed.Path != "" && parsed.Path != "/" {
			database = strings.TrimPrefix(parsed.Path, "/")
		}
		useTLS = parsed.Scheme == "rediss"
	}
	if _, err := strconv.Atoi(database); err != nil {
		return "", "", "", "", false, fmt.Errorf("invalid redis database %q", database)
	}
	return address, username, password, database, useTLS, nil
}

func (r *redisConnection) Close() error {
	return r.conn.Close()
}

func pusherSignature(secret, method, path string, query url.Values) string {
	keys := make([]string, 0, len(query))
	for key := range query {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	values := make([]string, 0, len(keys))
	for _, key := range keys {
		for _, value := range query[key] {
			values = append(values, key+"="+value)
		}
	}
	canonical := method + "\n" + path + "\n" + strings.Join(values, "&")
	mac := hmac.New(sha256.New, []byte(secret))
	_, _ = mac.Write([]byte(canonical))
	return hex.EncodeToString(mac.Sum(nil))
}

func md5String(value []byte) string {
	sum := md5.Sum(value)
	return hex.EncodeToString(sum[:])
}

func ablyChannel(channel string) string {
	if strings.HasPrefix(channel, "private-") {
		return strings.Replace(channel, "private-", "private:", 1)
	}
	if strings.HasPrefix(channel, "presence-") {
		return strings.Replace(channel, "presence-", "presence:", 1)
	}
	return "public:" + channel
}

func payloadWithSocket(payload map[string]any) map[string]any {
	withSocket := make(map[string]any, len(payload)+1)
	for key, value := range payload {
		withSocket[key] = value
	}
	withSocket["socket"] = nil
	return withSocket
}
