package db

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func Connect(databaseURL string) (*pgxpool.Pool, error) {

	config, err := pgxpool.ParseConfig(databaseURL)

	if err != nil {
		log.Printf("warning: unable to parse databaseURL %v", err)
		return nil, err
	}

	var pool *pgxpool.Pool
	pool, err = pgxpool.NewWithConfig(context.Background(), config)

	if err != nil {
		log.Printf("Unable to create the connection pool %v", err)
		return nil, err
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel() // cleans up a context to prevent leaks

	err = pool.Ping(ctx)

	if err != nil {
		log.Printf("unable to ping the database %v", err)
		pool.Close() //shuts down the database connection pool
		return nil, err
	}
	log.Println("Successfully connected to postgres database")
	return pool, nil
}
