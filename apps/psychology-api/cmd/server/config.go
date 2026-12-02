package main

import (
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"psychology/api/internal/media"
	"psychology/api/internal/payments"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5/pgxpool"
)

type serverConfig struct {
	database, worker                          *pgxpool.Config
	outboxKey, outboxMode                     string
	paymentMode, merchantID, tenantMerchants  string
	otpMode, storageMode                      string
	storage                                   media.S3Config
	appearanceOwner                           uuid.UUID
	jobsInterval, jobsTimeout                 time.Duration
	jobsDisabled                              bool
}

func loadServerConfig(env func(string) string) (serverConfig, error) {
	get := func(key string) string { return strings.TrimSpace(env(key)) }
	var cfg serverConfig
	var err error
	if cfg.database, err = parseDatabaseConfig(get, "DATABASE_URL"); err != nil {
		return cfg, err
	}
	if cfg.worker, err = parseDatabaseConfig(get, "WORKER_DATABASE_URL"); err != nil {
		return cfg, err
	}
	cfg.outboxKey = get("ARVANCLOUD_API_KEY")
	cfg.outboxMode = get("OUTBOX_MODE")
	if cfg.outboxMode == "" {
		cfg.outboxMode = "disabled"
		if cfg.outboxKey != "" {
			cfg.outboxMode = "arvan"
		}
	}
	switch cfg.outboxMode {
	case "disabled", "mock":
		if cfg.outboxKey != "" {
			return cfg, errors.New("ARVANCLOUD_API_KEY requires OUTBOX_MODE=arvan")
		}
	case "arvan":
		if cfg.outboxKey == "" {
			return cfg, errors.New("OUTBOX_MODE=arvan requires ARVANCLOUD_API_KEY")
		}
	default:
		return cfg, errors.New("OUTBOX_MODE must be disabled, mock, or arvan")
	}
	if cfg.worker != nil && cfg.worker.ConnConfig.User != "worker_user" {
		return cfg, errors.New("WORKER_DATABASE_URL must use worker_user")
	}
	if cfg.outboxMode != "disabled" && (cfg.database == nil || cfg.worker == nil) {
		return cfg, errors.New("enabled outbox requires DATABASE_URL and WORKER_DATABASE_URL")
	}

	if owner := get("APPEARANCE_OWNER_USER_ID"); owner != "" {
		cfg.appearanceOwner, err = uuid.Parse(owner)
		if err != nil || cfg.appearanceOwner == uuid.Nil {
			return cfg, errors.New("APPEARANCE_OWNER_USER_ID must identify a user")
		}
	}

	fixture := false
	switch get("ENV") {
	case "test", "development", "dev":
		fixture = true
	case "", "production", "prod":
	default:
		return cfg, errors.New("ENV must be production, development, or test")
	}
	if cfg.database != nil {
		dbUser := cfg.database.ConnConfig.User
		if !fixture && dbUser != "app_user" {
			return cfg, errors.New("DATABASE_URL must use app_user in production")
		}
		if dbUser == "worker_user" || dbUser == "lookup_user" || dbUser == "psychology_admin" || dbUser == "phase1_admin" || dbUser == "postgres" {
			return cfg, fmt.Errorf("DATABASE_URL must use a least-privilege runtime role, not %q", dbUser)
		}
	}
	cfg.paymentMode = mode(get("PAYMENT_MODE"), "disabled")
	cfg.merchantID = get("ZARINPAL_MERCHANT_ID")
	cfg.tenantMerchants = get("ZARINPAL_TENANT_MERCHANTS")
	switch cfg.paymentMode {
	case "disabled", "mock":
		if cfg.merchantID != "" || cfg.tenantMerchants != "" {
			return cfg, errors.New("ZARINPAL_MERCHANT_ID and ZARINPAL_TENANT_MERCHANTS require PAYMENT_MODE=sandbox")
		}
	case "sandbox":
		if cfg.merchantID != "" && cfg.tenantMerchants != "" {
			return cfg, errors.New("ZARINPAL_TENANT_MERCHANTS conflicts with ZARINPAL_MERCHANT_ID")
		}
		if cfg.tenantMerchants != "" {
			if _, err := payments.ParseTenantMerchantConfigs(cfg.tenantMerchants); err != nil {
				return cfg, err
			}
		} else {
			id, err := uuid.Parse(cfg.merchantID)
			if err != nil || id == uuid.Nil {
				return cfg, errors.New("PAYMENT_MODE=sandbox requires a nonzero ZARINPAL_MERCHANT_ID or ZARINPAL_TENANT_MERCHANTS")
			}
		}
	default:
		return cfg, errors.New("PAYMENT_MODE must be disabled, mock, or sandbox")
	}
	if legacy := get("ZARINPAL_SANDBOX"); legacy != "" &&
		(legacy != "true" && legacy != "false" || (legacy == "true") != (cfg.paymentMode == "sandbox")) {
		return cfg, errors.New("ZARINPAL_SANDBOX conflicts with PAYMENT_MODE")
	}
	cfg.otpMode = mode(get("BUYER_OTP_MODE"), "disabled")
	if cfg.otpMode != "disabled" && cfg.otpMode != "mock" {
		return cfg, errors.New("BUYER_OTP_MODE must be disabled or mock")
	}
	cfg.storageMode, cfg.storage, err = loadStorageConfig(get)
	if err != nil {
		return cfg, err
	}
	if !fixture && (cfg.paymentMode != "disabled" || cfg.otpMode == "mock" || cfg.storageMode == "mock" || cfg.outboxMode == "mock") {
		return cfg, errors.New("mock providers and payment sandbox require a test or development environment")
	}
	cfg.jobsInterval = time.Minute
	if raw := get("JOBS_INTERVAL"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d < 10*time.Millisecond {
			return cfg, errors.New("JOBS_INTERVAL must be a duration >= 10ms")
		}
		cfg.jobsInterval = d
	}
	cfg.jobsTimeout = 30 * time.Second
	if raw := get("JOBS_TIMEOUT"); raw != "" {
		d, err := time.ParseDuration(raw)
		if err != nil || d <= 0 {
			return cfg, errors.New("JOBS_TIMEOUT must be a positive duration")
		}
		cfg.jobsTimeout = d
	}
	switch get("JOBS_DISABLED") {
	case "", "false":
		cfg.jobsDisabled = false
	case "true":
		cfg.jobsDisabled = true
	default:
		return cfg, errors.New("JOBS_DISABLED must be true or false")
	}
	return cfg, nil
}

func mode(value, fallback string) string {
	if value == "" {
		return fallback
	}
	return value
}

func parseDatabaseConfig(get func(string) string, key string) (*pgxpool.Config, error) {
	value := get(key)
	if value == "" {
		return nil, nil
	}
	cfg, err := pgxpool.ParseConfig(value)
	if err != nil {
		return nil, fmt.Errorf("%s is invalid", key)
	}
	return cfg, nil
}

func loadStorageConfig(get func(string) string) (string, media.S3Config, error) {
	var cfg media.S3Config
	fields := []struct {
		canonical, legacy string
		target            *string
	}{
		{"PARSPACK_S3_ENDPOINT", "S3_ENDPOINT", &cfg.Endpoint},
		{"PARSPACK_S3_BUCKET", "S3_BUCKET", &cfg.Bucket},
		{"PARSPACK_REGION", "S3_REGION", &cfg.Region},
		{"PARSPACK_ACCESS_KEY", "S3_ACCESS_KEY", &cfg.AccessKeyID},
		{"PARSPACK_SECRET_KEY", "S3_SECRET_KEY", &cfg.SecretAccessKey},
	}
	configured := 0
	for _, field := range fields {
		canonical, legacy := get(field.canonical), get(field.legacy)
		if canonical != "" && legacy != "" && canonical != legacy {
			return "", cfg, fmt.Errorf("%s conflicts with %s", field.canonical, field.legacy)
		}
		*field.target = mode(canonical, legacy)
		if *field.target != "" {
			configured++
		}
	}
	storageMode := get("STORAGE_MODE")
	if storageMode == "" {
		storageMode = "disabled"
		if configured > 0 {
			storageMode = "s3"
		}
	}
	switch storageMode {
	case "disabled", "mock":
		if configured != 0 {
			return "", cfg, errors.New("S3 settings require STORAGE_MODE=s3")
		}
	case "s3":
		if configured != len(fields) {
			return "", cfg, errors.New("STORAGE_MODE=s3 requires endpoint, region, bucket and both access keys")
		}
		endpoint, err := url.Parse(cfg.Endpoint)
		if err != nil || endpoint.Scheme != "https" || endpoint.Hostname() == "" || endpoint.User != nil ||
			endpoint.RawQuery != "" || endpoint.Fragment != "" || (endpoint.Path != "" && endpoint.Path != "/") {
			return "", cfg, errors.New("PARSPACK_S3_ENDPOINT must be an HTTPS origin")
		}
		cfg.Endpoint = strings.TrimRight(cfg.Endpoint, "/")
	default:
		return "", cfg, errors.New("STORAGE_MODE must be disabled, mock, or s3")
	}
	return storageMode, cfg, nil
}
