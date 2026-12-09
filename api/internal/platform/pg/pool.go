package pg

import (
	"context"
	"fmt"
	"strconv"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	pingTimeout    = 5 * time.Second
	connectTimeout = 5 * time.Second
)

// statementTimeout stops queries that outlive a cancelled request. It must
// stay above the request deadline in cmd/server.
const statementTimeout = 15 * time.Second

// Pool holds the connections to one database. Callers never see the pgx pool,
// so no other package needs to import pgx to pass it around.
type Pool struct {
	pool *pgxpool.Pool
}

func (p *Pool) Close() {
	p.pool.Close()
}

// NewPool connects to PostgreSQL with connect and statement timeouts
// set, and checks the connection with a ping.
func NewPool(ctx context.Context, url string) (*Pool, error) {
	cfg, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, fmt.Errorf("parse database url: %w", err)
	}
	cfg.ConnConfig.ConnectTimeout = connectTimeout
	cfg.ConnConfig.RuntimeParams["statement_timeout"] = strconv.FormatInt(statementTimeout.Milliseconds(), 10)

	pool, err := pgxpool.NewWithConfig(ctx, cfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, pingTimeout)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		pool.Close()

		return nil, fmt.Errorf("ping database: %w", err)
	}

	return &Pool{pool: pool}, nil
}
