package db

import (
    "context"
    "github.com/jackc/pgx/v5/pgxpool"
    "time"
)

var Pool *pgxpool.Pool

func Connect() error {
    dsn := "postgres://ahmadd:ahmad123@127.0.0.1:5432/projectchand"
    ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
    defer cancel()

    var err error
    Pool, err = pgxpool.New(ctx, dsn)
    if err != nil {
        return err
    }

    return Pool.Ping(ctx)
}

func Close() {
    if Pool != nil {
        Pool.Close()
    }
}
