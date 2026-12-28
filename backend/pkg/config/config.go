package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Address                    string
	APIKey                     string
	SessionDirectory           string
	SessionLifetime            time.Duration
	RememberSessionLifetime    time.Duration
	SessionCookieSecure        bool
	PasswordMinimumLength      int
	RequireComplexPassword     bool
	CheckUncompromisedPassword bool
	TicketLockMinutes          int
	TicketProofDirectory       string
	TicketProofMaxBytes        int64
	Broadcast                  BroadcastConfig
	Mail                       MailConfig
	ReadHeaderTimeout          time.Duration
	ReadTimeout                time.Duration
	WriteTimeout               time.Duration
	IdleTimeout                time.Duration
	ShutdownTimeout            time.Duration
	Database                   DatabaseConfig
}

type MailConfig struct {
	Host        string
	Port        string
	Username    string
	Password    string
	Encryption  string
	FromAddress string
	FromName    string
	Timeout     time.Duration
	AppURL      string
}

type BroadcastConfig struct {
	Driver        string
	PusherAppID   string
	PusherKey     string
	PusherSecret  string
	PusherHost    string
	PusherPort    string
	PusherScheme  string
	PusherCluster string
	AblyKey       string
	RedisURL      string
	RedisHost     string
	RedisUsername string
	RedisPassword string
	RedisPort     string
	RedisDatabase string
	RedisPrefix   string
}

type DatabaseConfig struct {
	Host           string
	Port           string
	Name           string
	User           string
	Password       string
	ConnectTimeout time.Duration
}

func Load() (Config, error) {
	passwordMinimumLength := 8
	requireComplexPassword := false
	checkUncompromisedPassword := false
	if strings.EqualFold(getEnv("APP_ENV", "local"), "production") {
		passwordMinimumLength = 12
		requireComplexPassword = true
		checkUncompromisedPassword = true
	}
	cfg := Config{
		Address:                    getEnv("HTTP_ADDR", "127.0.0.1:6060"),
		APIKey:                     getEnv("GO_BACKEND_API_KEY", ""),
		SessionDirectory:           getEnv("AUTH_SESSION_DIR", "./storage/sessions"),
		SessionLifetime:            2 * time.Hour,
		RememberSessionLifetime:    30 * 24 * time.Hour,
		PasswordMinimumLength:      passwordMinimumLength,
		RequireComplexPassword:     requireComplexPassword,
		CheckUncompromisedPassword: checkUncompromisedPassword,
		TicketLockMinutes:          30,
		TicketProofDirectory:       getEnv("TICKET_PROOF_DIRECTORY", "../storage/app/private"),
		Broadcast:                  loadBroadcastConfig(),
		Mail:                       loadMailConfig(),
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "127.0.0.1"),
			Port:     getEnv("DB_PORT", "3306"),
			Name:     getEnv("DB_DATABASE", ""),
			User:     getEnv("DB_USERNAME", ""),
			Password: getEnv("DB_PASSWORD", ""),
		},
	}

	var err error
	if cfg.ReadHeaderTimeout, err = durationEnv("HTTP_READ_HEADER_TIMEOUT", 5*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.ReadTimeout, err = durationEnv("HTTP_READ_TIMEOUT", 15*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.WriteTimeout, err = durationEnv("HTTP_WRITE_TIMEOUT", 30*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.IdleTimeout, err = durationEnv("HTTP_IDLE_TIMEOUT", 60*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.ShutdownTimeout, err = durationEnv("HTTP_SHUTDOWN_TIMEOUT", 10*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.Database.ConnectTimeout, err = durationEnv("DB_CONNECT_TIMEOUT", 5*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.Mail.Timeout, err = durationEnv("MAIL_TIMEOUT", 10*time.Second); err != nil {
		return Config{}, err
	}
	if cfg.SessionLifetime, err = durationEnv("AUTH_SESSION_LIFETIME", cfg.SessionLifetime); err != nil {
		return Config{}, err
	}
	if cfg.RememberSessionLifetime, err = durationEnv("AUTH_REMEMBER_SESSION_LIFETIME", cfg.RememberSessionLifetime); err != nil {
		return Config{}, err
	}
	cfg.SessionCookieSecure, err = boolEnv("AUTH_COOKIE_SECURE", strings.EqualFold(getEnv("APP_ENV", "local"), "production"))
	if err != nil {
		return Config{}, err
	}
	if cfg.TicketLockMinutes, err = intEnv("TICKET_LOCK_MINUTES", 30, 1, 240); err != nil {
		return Config{}, err
	}
	proofMaxKB, err := intEnv("TICKET_PROOF_MAX_KB", 5120, 1, 51200)
	if err != nil {
		return Config{}, err
	}
	cfg.TicketProofMaxBytes = int64(proofMaxKB) * 1024

	return cfg, nil
}

func loadMailConfig() MailConfig {
	encryption := getEnv("MAIL_ENCRYPTION", "")
	if encryption == "" {
		if strings.EqualFold(getEnv("MAIL_SCHEME", "smtp"), "smtps") {
			encryption = "tls"
		} else {
			encryption = "starttls"
		}
	}
	return MailConfig{
		Host:        getEnv("MAIL_HOST", ""),
		Port:        getEnv("MAIL_PORT", "2525"),
		Username:    getEnv("MAIL_USERNAME", ""),
		Password:    getEnv("MAIL_PASSWORD", ""),
		Encryption:  encryption,
		FromAddress: getEnv("MAIL_FROM_ADDRESS", ""),
		FromName:    getEnv("MAIL_FROM_NAME", getEnv("APP_NAME", "Laravel")),
		AppURL:      getEnv("APP_URL", "http://localhost"),
	}
}

func loadBroadcastConfig() BroadcastConfig {
	driver := getEnv("BROADCAST_CONNECTION", getEnv("BROADCAST_DRIVER", "reverb"))
	pusherAppID := getEnv("PUSHER_APP_ID", "")
	pusherKey := getEnv("PUSHER_APP_KEY", "")
	pusherSecret := getEnv("PUSHER_APP_SECRET", "")
	pusherHost := getEnv("PUSHER_HOST", "127.0.0.1")
	pusherPort := getEnv("PUSHER_PORT", "443")
	pusherScheme := getEnv("PUSHER_SCHEME", "https")
	if driver == "reverb" {
		pusherAppID = getEnv("REVERB_APP_ID", "")
		pusherKey = getEnv("REVERB_APP_KEY", "")
		pusherSecret = getEnv("REVERB_APP_SECRET", "")
		pusherHost = getEnv("REVERB_HOST", "127.0.0.1")
		pusherPort = getEnv("REVERB_PORT", "8080")
		pusherScheme = getEnv("REVERB_SCHEME", "http")
	}
	redisPrefix, configured := os.LookupEnv("REDIS_PREFIX")
	if !configured {
		redisPrefix = slug(getEnv("APP_NAME", "Laravel")) + "-database-"
	}
	redisDatabase := getEnv("REDIS_DB", "0")
	if getEnv("REDIS_CONNECTION", "default") == "cache" {
		redisDatabase = getEnv("REDIS_CACHE_DB", "1")
	}

	return BroadcastConfig{
		Driver:        driver,
		PusherAppID:   pusherAppID,
		PusherKey:     pusherKey,
		PusherSecret:  pusherSecret,
		PusherHost:    pusherHost,
		PusherPort:    pusherPort,
		PusherScheme:  pusherScheme,
		PusherCluster: getEnv("PUSHER_APP_CLUSTER", ""),
		AblyKey:       getEnv("ABLY_KEY", ""),
		RedisURL:      getEnv("REDIS_URL", ""),
		RedisHost:     getEnv("REDIS_HOST", "127.0.0.1"),
		RedisUsername: getEnv("REDIS_USERNAME", ""),
		RedisPassword: getEnv("REDIS_PASSWORD", ""),
		RedisPort:     getEnv("REDIS_PORT", "6379"),
		RedisDatabase: redisDatabase,
		RedisPrefix:   redisPrefix,
	}
}

func slug(value string) string {
	var result strings.Builder
	lastHyphen := false
	for _, char := range strings.ToLower(value) {
		if char >= 'a' && char <= 'z' || char >= '0' && char <= '9' {
			result.WriteRune(char)
			lastHyphen = false
			continue
		}
		if result.Len() > 0 && !lastHyphen {
			result.WriteByte('-')
			lastHyphen = true
		}
	}
	return strings.Trim(result.String(), "-")
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok && value != "" {
		return value
	}
	return fallback
}

func durationEnv(key string, fallback time.Duration) (time.Duration, error) {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return fallback, nil
	}

	duration, err := time.ParseDuration(value)
	if err != nil {
		return 0, fmt.Errorf("invalid %s: %w", key, err)
	}
	if duration <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", key)
	}
	return duration, nil
}

func boolEnv(key string, fallback bool) (bool, error) {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return fallback, nil
	}

	enabled, err := strconv.ParseBool(value)
	if err != nil {
		return false, fmt.Errorf("invalid %s: %w", key, err)
	}
	return enabled, nil
}

func intEnv(key string, fallback, min, max int) (int, error) {
	value, ok := os.LookupEnv(key)
	if !ok || value == "" {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil || parsed < min || parsed > max {
		return 0, fmt.Errorf("%s must be between %d and %d", key, min, max)
	}
	return parsed, nil
}
