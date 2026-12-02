package db

import (
	"context"
	"errors"
	"fmt"

	"psychology/api/internal/platform/tenantctx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// ErrNoTenant indicates a missing, zero or conflicting tenant scope.
var ErrNoTenant = errors.New("db: no tenant in context")

// TenantTransactor is the entry point for tenant-scoped repositories.
// Bind all sqlc queries for a use case to the callback's transaction so
// reads, writes and outbox entries share the same scope and commit boundary.
type TenantTransactor interface {
	WithTenantTx(ctx context.Context, fn func(tx pgx.Tx, tenantID uuid.UUID) error) error
}

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// WithTenantTx opens a transaction, sets app.tenant_id for RLS using set_config(..., true),
// and executes fn. If fn fails, the transaction is rolled back; otherwise committed.
func (s *Store) WithTenantTx(ctx context.Context, fn func(tx pgx.Tx, tenantID uuid.UUID) error) error {
	return s.withTenantTx(ctx, pgx.TxOptions{}, fn)
}

// WithTenantReadSnapshot runs all reads against one read-only PostgreSQL snapshot.
func (s *Store) WithTenantReadSnapshot(ctx context.Context, fn func(tx pgx.Tx, tenantID uuid.UUID) error) error {
	return s.withTenantTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}, fn)
}

func (s *Store) withTenantTx(ctx context.Context, options pgx.TxOptions, fn func(tx pgx.Tx, tenantID uuid.UUID) error) error {
	tenantID, ok := tenantctx.ID(ctx)
	if !ok {
		return ErrNoTenant
	}
	return pgx.BeginTxFunc(ctx, s.pool, options, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "SELECT set_config('app.tenant_id', $1, true)", tenantID.String()); err != nil {
			return fmt.Errorf("set tenant: %w", err)
		}
		return fn(tx, tenantID)
	})
}

// Pool returns the underlying pgxpool.Pool.
func (s *Store) Pool() *pgxpool.Pool {
	return s.pool
}

// ReadTenant binds a production public read to its resolved tenant in one
// transaction. A direct querier is retained for in-memory service tests.
func ReadTenant[Q, T any](ctx context.Context, store *Store, tenantID uuid.UUID, queries Q,
	bind func(pgx.Tx) Q, read func(Q) (T, error)) (T, error) {
	ctx = tenantctx.With(ctx, tenantID)
	if _, ok := tenantctx.ID(ctx); !ok {
		var empty T
		return empty, ErrNoTenant
	}
	if store == nil {
		return read(queries)
	}
	var result T
	err := store.WithTenantTx(ctx, func(tx pgx.Tx, _ uuid.UUID) error {
		var err error
		result, err = read(bind(tx))
		return err
	})
	return result, err
}
