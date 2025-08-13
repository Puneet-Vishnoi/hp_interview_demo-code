package connection

import (
	"context"
	"log"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func ConnectPgx()*pgxpool.Pool {
	dsn := "postgres://myUSer:myPassword@localhost:8000/myDb"

	config, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		log.Fatal("error connecting DB")
	}

	config.MaxConns = (10)
	config.MinConns = (5)
	config.MaxConnIdleTime = 5 * time.Minute

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		log.Fatal("error connecting DB")
	}

	err = pool.Ping(context.TODO())
	if err != nil {
		log.Fatal("error pinging DB")
	}
	return pool

}
