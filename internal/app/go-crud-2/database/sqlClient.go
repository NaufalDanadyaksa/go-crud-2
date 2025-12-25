package database

import (
	"context"
 	"database/sql"
 	"fmt"
 	"time"
)

type Config struct {
	DBDriver string
	DBSource string
	MaxOpenCons int
	MaxIdleCons int
	ConnMaxIdleTime time.Duration
	ConnectionTimeout time.Duration
}

type SQLClient struct {
	DB *sql.DB
}

func NewSQLCLient(cfg Config) (*SQLClient, error){
	db, err := sql.Open(cfg.DBDriver, cfg.DBSource)
	if err != nil{
		return nil, fmt.Errorf("database connection failed: %w", err)
	}

	db.SetMaxOpenConns(cfg.MaxOpenCons)
	db.SetMaxIdleConns(cfg.MaxIdleCons)
	db.SetConnMaxIdleTime(cfg.ConnMaxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), cfg.ConnectionTimeout)
	defer cancel()

	if err := db.PingContext(ctx); err != nil{
		return nil, fmt.Errorf("database ping failed: %w", err)
	}

	return &SQLClient{DB: db}, nil
}

func (client *SQLClient) Close() error {
	if client.DB != nil {
		return client.DB.Close()
	}

	return nil
}
