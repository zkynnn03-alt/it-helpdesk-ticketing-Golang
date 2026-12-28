package repository

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"it-helpdesk-ticketing-golang/backend/pkg/config"

	"github.com/go-sql-driver/mysql"
)

func NewMySQLConnection(cfg config.DatabaseConfig) (*sql.DB, error) {
	if strings.TrimSpace(cfg.Name) == "" {
		return nil, fmt.Errorf("DB_DATABASE must be set")
	}
	if strings.TrimSpace(cfg.User) == "" {
		return nil, fmt.Errorf("DB_USERNAME must be set")
	}
	if strings.TrimSpace(cfg.Host) == "" {
		return nil, fmt.Errorf("DB_HOST must be set")
	}

	port, err := strconv.Atoi(cfg.Port)
	if err != nil || port < 1 || port > 65535 {
		return nil, fmt.Errorf("DB_PORT must be a valid port number")
	}
	if cfg.ConnectTimeout <= 0 {
		return nil, fmt.Errorf("DB_CONNECT_TIMEOUT must be greater than zero")
	}
	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return nil, fmt.Errorf("load application timezone: %w", err)
	}

	driverConfig := mysql.NewConfig()
	driverConfig.User = cfg.User
	driverConfig.Passwd = cfg.Password
	driverConfig.Net = "tcp"
	driverConfig.Addr = net.JoinHostPort(cfg.Host, strconv.Itoa(port))
	driverConfig.DBName = cfg.Name
	driverConfig.ParseTime = true
	driverConfig.Loc = location
	driverConfig.Timeout = cfg.ConnectTimeout

	db, err := sql.Open("mysql", driverConfig.FormatDSN())
	if err != nil {
		return nil, fmt.Errorf("error opening database: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ConnectTimeout)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("error connecting to database: %w", err)
	}

	return db, nil
}
