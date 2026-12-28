package repository

import (
	"strings"
	"testing"
	"time"

	"it-helpdesk-ticketing-golang/backend/pkg/config"
)

func TestNewMySQLConnectionValidatesRequiredSettings(t *testing.T) {
	tests := []struct {
		name string
		cfg  config.DatabaseConfig
		want string
	}{
		{
			name: "missing database name",
			cfg: config.DatabaseConfig{
				Host:           "127.0.0.1",
				Port:           "3306",
				User:           "root",
				ConnectTimeout: time.Second,
			},
			want: "DB_DATABASE",
		},
		{
			name: "missing username",
			cfg: config.DatabaseConfig{
				Host:           "127.0.0.1",
				Port:           "3306",
				Name:           "helpdesk",
				ConnectTimeout: time.Second,
			},
			want: "DB_USERNAME",
		},
		{
			name: "invalid port",
			cfg: config.DatabaseConfig{
				Host:           "127.0.0.1",
				Port:           "not-a-port",
				Name:           "helpdesk",
				User:           "root",
				ConnectTimeout: time.Second,
			},
			want: "DB_PORT",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NewMySQLConnection(tt.cfg)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("NewMySQLConnection() error = %v, want error containing %q", err, tt.want)
			}
		})
	}
}
