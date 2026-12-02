package payments

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"

	"github.com/google/uuid"
)

var (
	ErrMerchantUnavailable          = errors.New("payments: merchant is not configured for tenant")
	ErrLegacyMerchantBindingMissing = errors.New("payments: legacy payment attempt lacks tenant merchant binding")
	ErrMerchantBindingMismatch      = errors.New("payments: attempt merchant binding does not match tenant configuration")
)

// MerchantResolver resolves the active or historical gateway adapter strictly within verified tenant scope.
type MerchantResolver interface {
	ResolveForInitiate(ctx context.Context, tenantID uuid.UUID) (provider PaymentProvider, binding string, err error)
	ResolveForVerify(ctx context.Context, tenantID uuid.UUID, providerName, merchantBinding string) (PaymentProvider, error)
}

// TenantMerchantConfig defines env-backed merchant IDs for one tenant, allowing safe active rotation while
// keeping retired merchants available to verify in-flight attempts.
type TenantMerchantConfig struct {
	Active  string   `json:"active"`
	Retired []string `json:"retired,omitempty"`
}

// ComputeMerchantBinding derives a deterministic, non-secret binding scoped to (tenantID, providerName, merchantID)
// so historical ownership is verifiable without storing raw merchant credentials in payment_attempts.
func ComputeMerchantBinding(tenantID uuid.UUID, providerName, merchantID string) string {
	sum := sha256.Sum256([]byte("psy-merchant-v1|" + tenantID.String() + "|" + providerName + "|" + merchantID))
	return providerName + ":" + hex.EncodeToString(sum[:12])
}

// ParseTenantMerchantConfigs parses ZARINPAL_TENANT_MERCHANTS JSON mapping tenant UUIDs to either
// a single active merchant UUID string or {"active":"<uuid>","retired":["<uuid>",...]}.
// Errors deliberately omit secret merchant values.
func ParseTenantMerchantConfigs(raw string) (map[uuid.UUID]TenantMerchantConfig, error) {
	if strings.TrimSpace(raw) == "" {
		return nil, errors.New("ZARINPAL_TENANT_MERCHANTS cannot be empty")
	}

	var decoded map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil || len(decoded) == 0 {
		return nil, errors.New("ZARINPAL_TENANT_MERCHANTS must be a non-empty JSON object")
	}

	result := make(map[uuid.UUID]TenantMerchantConfig, len(decoded))
	for rawTenant, rawEntry := range decoded {
		tid, err := uuid.Parse(strings.TrimSpace(rawTenant))
		if err != nil || tid == uuid.Nil {
			return nil, fmt.Errorf("ZARINPAL_TENANT_MERCHANTS contains invalid tenant id %q", rawTenant)
		}

		var entry TenantMerchantConfig
		var single string
		if err := json.Unmarshal(rawEntry, &single); err == nil {
			entry.Active = single
		} else if err := json.Unmarshal(rawEntry, &entry); err != nil {
			return nil, fmt.Errorf("ZARINPAL_TENANT_MERCHANTS entry for tenant %s is invalid", tid)
		}

		activeID, err := uuid.Parse(strings.TrimSpace(entry.Active))
		if err != nil || activeID == uuid.Nil {
			return nil, fmt.Errorf("ZARINPAL_TENANT_MERCHANTS active merchant for tenant %s must be a nonzero UUID", tid)
		}
		entry.Active = activeID.String()

		retiredClean := make([]string, 0, len(entry.Retired))
		for _, r := range entry.Retired {
			rid, err := uuid.Parse(strings.TrimSpace(r))
			if err != nil || rid == uuid.Nil {
				return nil, fmt.Errorf("ZARINPAL_TENANT_MERCHANTS retired merchant for tenant %s must be a nonzero UUID", tid)
			}
			retiredClean = append(retiredClean, rid.String())
		}
		entry.Retired = retiredClean
		result[tid] = entry
	}
	return result, nil
}

type tenantBindingEntry struct {
	provider PaymentProvider
	binding  string
}

type tenantProviders struct {
	active    tenantBindingEntry
	byBinding map[string]PaymentProvider
}

// TenantMerchantRegistry maps each verified tenant to its enrolled active and retired payment adapters.
type TenantMerchantRegistry struct {
	mu              sync.RWMutex
	tenants         map[uuid.UUID]*tenantProviders
	defaultProvider func(tenantID uuid.UUID) (PaymentProvider, string)
}

func NewTenantMerchantRegistry() *TenantMerchantRegistry {
	return &TenantMerchantRegistry{
		tenants: make(map[uuid.UUID]*tenantProviders),
	}
}

// NewSingleMerchantRegistry creates a compatibility registry for single-merchant ZARINPAL_MERCHANT_ID mode
// while still binding every persisted attempt to its verified tenant.
func NewSingleMerchantRegistry(merchantID string, isSandbox bool, client *http.Client, opts ...ZarinPalOption) *TenantMerchantRegistry {
	r := NewTenantMerchantRegistry()
	p := NewZarinPalProvider(merchantID, isSandbox, client, opts...)
	r.defaultProvider = func(tenantID uuid.UUID) (PaymentProvider, string) {
		return p, ComputeMerchantBinding(tenantID, p.Name(), merchantID)
	}
	return r
}

// NewTenantMerchantRegistryFromJSON constructs a strict per-tenant ZarinPal registry from ZARINPAL_TENANT_MERCHANTS.
// Tenants absent from the JSON map fail closed with ErrMerchantUnavailable.
func NewTenantMerchantRegistryFromJSON(raw string, isSandbox bool, client *http.Client, opts ...ZarinPalOption) (*TenantMerchantRegistry, error) {
	configs, err := ParseTenantMerchantConfigs(raw)
	if err != nil {
		return nil, err
	}
	r := NewTenantMerchantRegistry()
	for tid, cfg := range configs {
		activeProvider := NewZarinPalProvider(cfg.Active, isSandbox, client, opts...)
		activeBinding := ComputeMerchantBinding(tid, activeProvider.Name(), cfg.Active)

		tp := &tenantProviders{
			active:    tenantBindingEntry{provider: activeProvider, binding: activeBinding},
			byBinding: map[string]PaymentProvider{activeBinding: activeProvider},
		}
		for _, retiredID := range cfg.Retired {
			retiredProvider := NewZarinPalProvider(retiredID, isSandbox, client, opts...)
			retiredBinding := ComputeMerchantBinding(tid, retiredProvider.Name(), retiredID)
			tp.byBinding[retiredBinding] = retiredProvider
		}
		r.tenants[tid] = tp
	}
	return r, nil
}

// EnrollTenant registers or rotates a tenant's active merchant while retaining prior bindings for in-flight verification.
func (r *TenantMerchantRegistry) EnrollTenant(tenantID uuid.UUID, provider PaymentProvider, merchantKey string) string {
	binding := ComputeMerchantBinding(tenantID, provider.Name(), merchantKey)
	r.mu.Lock()
	defer r.mu.Unlock()

	tp, ok := r.tenants[tenantID]
	if !ok {
		tp = &tenantProviders{byBinding: make(map[string]PaymentProvider)}
		r.tenants[tenantID] = tp
	}
	tp.active = tenantBindingEntry{provider: provider, binding: binding}
	tp.byBinding[binding] = provider
	return binding
}

func (r *TenantMerchantRegistry) ResolveForInitiate(_ context.Context, tenantID uuid.UUID) (PaymentProvider, string, error) {
	if tenantID == uuid.Nil {
		return nil, "", ErrMerchantUnavailable
	}
	r.mu.RLock()
	tp, ok := r.tenants[tenantID]
	defaultFn := r.defaultProvider
	r.mu.RUnlock()

	if ok && tp.active.provider != nil {
		return tp.active.provider, tp.active.binding, nil
	}
	if defaultFn != nil {
		prov, binding := defaultFn(tenantID)
		return prov, binding, nil
	}
	return nil, "", ErrMerchantUnavailable
}

func (r *TenantMerchantRegistry) ResolveForVerify(_ context.Context, tenantID uuid.UUID, providerName, merchantBinding string) (PaymentProvider, error) {
	if tenantID == uuid.Nil {
		return nil, ErrMerchantUnavailable
	}
	binding := strings.TrimSpace(merchantBinding)
	if binding == "" {
		return nil, ErrLegacyMerchantBindingMissing
	}

	r.mu.RLock()
	tp, ok := r.tenants[tenantID]
	defaultFn := r.defaultProvider
	r.mu.RUnlock()

	if ok {
		prov, found := tp.byBinding[binding]
		if !found || prov == nil {
			return nil, ErrMerchantBindingMismatch
		}
		if providerName != "" && prov.Name() != providerName {
			return nil, ErrMerchantBindingMismatch
		}
		return prov, nil
	}
	if defaultFn != nil {
		prov, expectedBinding := defaultFn(tenantID)
		if binding != expectedBinding {
			return nil, ErrMerchantBindingMismatch
		}
		if providerName != "" && prov.Name() != providerName {
			return nil, ErrMerchantBindingMismatch
		}
		return prov, nil
	}
	return nil, ErrMerchantUnavailable
}
