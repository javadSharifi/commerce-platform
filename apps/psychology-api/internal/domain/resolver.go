package domain

import (
	"context"
	"errors"
	"regexp"
	"strconv"
	"strings"

	"psychology/api/internal/domain/domaindb"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

var (
	ErrDomainNotFound    = errors.New("domain: host not found")
	ErrDomainNotVerified = errors.New("domain: host is not verified")
	ErrInvalidHost       = errors.New("domain: invalid host format")
)

type DomainQuerier interface {
	GetDomainByHost(ctx context.Context, host string) (domaindb.Domain, error)
}

type Resolver struct {
	queries DomainQuerier
}

func NewResolver(q DomainQuerier) *Resolver {
	return &Resolver{queries: q}
}

var hostAuthority = regexp.MustCompile(`^([a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)*)\.?(?::([0-9]{1,5}))?$`)

// CleanHost produces a DNS lookup key from the request authority, keeping aliases distinct.
func CleanHost(rawHost string) (string, error) {
	parts := hostAuthority.FindStringSubmatch(strings.ToLower(rawHost))
	if parts == nil || len(parts[1]) > 253 {
		return "", ErrInvalidHost
	}
	if parts[2] != "" {
		port, err := strconv.ParseUint(parts[2], 10, 16)
		if err != nil || port == 0 {
			return "", ErrInvalidHost
		}
	}
	return parts[1], nil
}

// Resolve resolves a host to its corresponding verified tenantID.
func (r *Resolver) Resolve(ctx context.Context, rawHost string) (uuid.UUID, error) {
	host, err := CleanHost(rawHost)
	if err != nil {
		return uuid.Nil, err
	}

	domain, err := r.queries.GetDomainByHost(ctx, host)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, ErrDomainNotFound
		}
		return uuid.Nil, err
	}

	if !domain.IsVerified {
		return uuid.Nil, ErrDomainNotVerified
	}

	tenantUUID, err := uuid.FromBytes(domain.TenantID.Bytes[:])
	if err != nil {
		return uuid.Nil, err
	}

	return tenantUUID, nil
}
