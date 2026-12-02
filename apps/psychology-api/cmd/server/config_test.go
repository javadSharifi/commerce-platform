package main

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func TestRuntimeConfiguration(t *testing.T) {
	for _, tc := range []struct {
		name                           string
		env                            map[string]string
		payment, storage, otp, wantErr string
	}{
		{name: "pilot defaults", payment: "disabled", storage: "disabled", otp: "disabled"},
		{name: "explicit test providers", env: map[string]string{"ENV": "test", "STORAGE_MODE": "mock", "PAYMENT_MODE": "mock", "BUYER_OTP_MODE": "mock"}, payment: "mock", storage: "mock", otp: "mock"},
		{name: "sandbox", env: map[string]string{"ENV": "development", "PAYMENT_MODE": "sandbox", "ZARINPAL_MERCHANT_ID": "9d64f9ce-e97d-4e81-a282-77cf13ff0b7b"}, payment: "sandbox", storage: "disabled", otp: "disabled"},
		{name: "sandbox tenant merchants", env: map[string]string{"ENV": "development", "PAYMENT_MODE": "sandbox", "ZARINPAL_TENANT_MERCHANTS": `{"11111111-1111-1111-1111-111111111111":{"active":"9d64f9ce-e97d-4e81-a282-77cf13ff0b7b","retired":["aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa"]}}`}, payment: "sandbox", storage: "disabled", otp: "disabled"},
		{name: "conflicting tenant merchants", env: map[string]string{"ENV": "development", "PAYMENT_MODE": "sandbox", "ZARINPAL_MERCHANT_ID": "9d64f9ce-e97d-4e81-a282-77cf13ff0b7b", "ZARINPAL_TENANT_MERCHANTS": `{"11111111-1111-1111-1111-111111111111":"9d64f9ce-e97d-4e81-a282-77cf13ff0b7b"}`}, wantErr: "conflicts"},
		{name: "invalid tenant merchants secret omitted", env: map[string]string{"ENV": "development", "PAYMENT_MODE": "sandbox", "ZARINPAL_TENANT_MERCHANTS": `{"11111111-1111-1111-1111-111111111111":"fixture-sensitive"}`}, wantErr: "ZARINPAL_TENANT_MERCHANTS"},
		{name: "production mock", env: map[string]string{"PAYMENT_MODE": "mock"}, wantErr: "test or development"},
		{name: "production sms mock", env: map[string]string{"BUYER_OTP_MODE": "mock"}, wantErr: "test or development"},
		{name: "sandbox missing merchant", env: map[string]string{"ENV": "test", "PAYMENT_MODE": "sandbox"}, wantErr: "ZARINPAL_MERCHANT_ID"},
		{name: "implicit gateway", env: map[string]string{"ZARINPAL_MERCHANT_ID": "fixture"}, wantErr: "PAYMENT_MODE=sandbox"},
		{name: "missing worker connection", env: map[string]string{"ARVANCLOUD_API_KEY": "fixture-sensitive"}, wantErr: "WORKER_DATABASE_URL"},
		{name: "malformed worker connection", env: map[string]string{"WORKER_DATABASE_URL": "postgres://fixture-sensitive@%/"}, wantErr: "WORKER_DATABASE_URL"},
		{name: "malformed database connection", env: map[string]string{"DATABASE_URL": "postgres://fixture-sensitive@%/"}, wantErr: "DATABASE_URL"},
		{name: "invalid appearance owner", env: map[string]string{"APPEARANCE_OWNER_USER_ID": "fixture-sensitive"}, wantErr: "APPEARANCE_OWNER_USER_ID"},
		{name: "partial S3", env: map[string]string{"PARSPACK_S3_BUCKET": "fixture"}, wantErr: "requires endpoint"},
		{name: "conflicting S3 aliases", env: map[string]string{"S3_BUCKET": "old", "PARSPACK_S3_BUCKET": "new"}, wantErr: "conflicts"},
		{name: "canonical S3", env: map[string]string{"PARSPACK_S3_ENDPOINT": "https://media.example.test", "PARSPACK_S3_BUCKET": "fixture", "PARSPACK_REGION": "region", "PARSPACK_ACCESS_KEY": "key", "PARSPACK_SECRET_KEY": "secret"}, payment: "disabled", storage: "s3", otp: "disabled"},
		{name: "legacy S3", env: map[string]string{"S3_ENDPOINT": "https://media.example.test", "S3_BUCKET": "fixture", "S3_REGION": "region", "S3_ACCESS_KEY": "key", "S3_SECRET_KEY": "secret"}, payment: "disabled", storage: "s3", otp: "disabled"},
		{name: "production database rejects admin role", env: map[string]string{"DATABASE_URL": "postgres://psychology_admin:fixture-sensitive@postgres:5432/psychology_prod"}, wantErr: "app_user"},
		{name: "production database rejects worker role", env: map[string]string{"DATABASE_URL": "postgres://worker_user:fixture-sensitive@postgres:5432/psychology_prod"}, wantErr: "app_user"},
		{name: "test database rejects admin role", env: map[string]string{"ENV": "test", "DATABASE_URL": "postgres://psychology_admin:fixture-sensitive@127.0.0.1:5432/fixture"}, wantErr: "runtime role"},
		{name: "worker connection requires worker_user even when outbox disabled", env: map[string]string{"WORKER_DATABASE_URL": "postgres://app_user:fixture-sensitive@postgres:5432/psychology_prod"}, wantErr: "worker_user"},
		{name: "production valid separated roles", env: map[string]string{"DATABASE_URL": "postgres://app_user:secret@postgres:5432/psychology_prod", "WORKER_DATABASE_URL": "postgres://worker_user:secret@postgres:5432/psychology_prod"}, payment: "disabled", storage: "disabled", otp: "disabled"},
		{name: "invalid jobs interval", env: map[string]string{"JOBS_INTERVAL": "5ms"}, wantErr: "JOBS_INTERVAL"},
		{name: "invalid jobs timeout", env: map[string]string{"JOBS_TIMEOUT": "0s"}, wantErr: "JOBS_TIMEOUT"},
		{name: "invalid jobs disabled", env: map[string]string{"JOBS_DISABLED": "maybe"}, wantErr: "JOBS_DISABLED"},
		{name: "custom jobs schedule", env: map[string]string{"JOBS_INTERVAL": "250ms", "JOBS_TIMEOUT": "5s", "JOBS_DISABLED": "true"}, payment: "disabled", storage: "disabled", otp: "disabled"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cfg, err := loadServerConfig(func(key string) string { return tc.env[key] })
			if tc.wantErr != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantErr) || strings.Contains(err.Error(), "fixture-sensitive") {
					t.Errorf("expected redacted configuration error naming %q, got %v", tc.wantErr, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if cfg.paymentMode != tc.payment || cfg.storageMode != tc.storage || cfg.otpMode != tc.otp {
				t.Errorf("wrong capabilities: %s/%s/%s", cfg.paymentMode, cfg.storageMode, cfg.otpMode)
			}
		})
	}
}

func TestCheckDatabaseReportsFailedConnection(t *testing.T) {
	state := checkDatabase(context.Background(), func(context.Context) error { return errors.New("connection refused") },
		func(context.Context) (bool, error) {
			t.Fatal("schema query ran after connection failure")
			return false, nil
		})
	if state != "unavailable" {
		t.Errorf("database state: %s", state)
	}
}

func TestMigrationDatabaseConfiguration(t *testing.T) {
	if _, err := loadMigrationDBConfig(func(string) string { return "" }); err == nil {
		t.Fatal("expected missing migration credentials to fail")
	}
	if _, err := loadMigrationDBConfig(func(key string) string {
		if key == "MIGRATION_DATABASE_URL" {
			return "postgres://app_user:secret@postgres:5432/psychology_prod"
		}
		return ""
	}); err == nil {
		t.Fatal("expected runtime app_user role to be rejected for migrations")
	}
	if _, err := loadMigrationDBConfig(func(key string) string {
		if key == "MIGRATION_DATABASE_URL" {
			return "postgres://worker_user:secret@postgres:5432/psychology_prod"
		}
		return ""
	}); err == nil {
		t.Fatal("expected runtime worker_user role to be rejected for migrations")
	}
	cfg, err := loadMigrationDBConfig(func(key string) string {
		return map[string]string{
			"POSTGRES_DB":   "psychology_prod",
			"POSTGRES_USER": "psychology_admin",
			"PGPASSWORD":    "admin-secret",
		}[key]
	})
	if err != nil {
		t.Fatalf("expected valid release credentials, got %v", err)
	}
	if cfg.ConnConfig.User != "psychology_admin" || cfg.ConnConfig.Host != "postgres" || cfg.ConnConfig.Database != "psychology_prod" {
		t.Fatalf("unexpected migration config: %+v", cfg.ConnConfig)
	}
}
