package tenantctx

import (
	"context"

	"github.com/google/uuid"
)

type key struct{}

// With attaches a tenant ID already validated by tenant resolution:
// - Domain Resolver for public site (from verified Host)
// - Membership middleware for admin panel
// An invalid or conflicting scope stays invalid in all derived contexts.
func With(ctx context.Context, id uuid.UUID) context.Context {
	if current, scoped := ctx.Value(key{}).(uuid.UUID); scoped {
		if current == id {
			return ctx
		}
		id = uuid.Nil
	}
	return context.WithValue(ctx, key{}, id)
}

// ID returns the tenant ID from context if present and valid.
func ID(ctx context.Context) (uuid.UUID, bool) {
	id, ok := ctx.Value(key{}).(uuid.UUID)
	return id, ok && id != uuid.Nil
}
