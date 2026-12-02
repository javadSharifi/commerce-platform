package media

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"psychology/api/internal/auth"
	"psychology/api/internal/auth/authdb"
	"psychology/api/internal/domain"
	"psychology/api/internal/domain/domaindb"
	"psychology/api/internal/media/mediadb"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func toPgUUID(u uuid.UUID) pgtype.UUID {
	var pu pgtype.UUID
	_ = pu.Scan(u.String())
	return pu
}

func fromPgUUID(pu pgtype.UUID) uuid.UUID {
	var u uuid.UUID
	copy(u[:], pu.Bytes[:])
	return u
}

type mockMediaQuerier struct {
	mu      sync.Mutex
	uploads map[string]mediadb.MediaUpload
	assets  map[string]mediadb.MediaAsset
}

func newMockMediaQuerier() *mockMediaQuerier {
	return &mockMediaQuerier{
		uploads: make(map[string]mediadb.MediaUpload),
		assets:  make(map[string]mediadb.MediaAsset),
	}
}

func (m *mockMediaQuerier) CreateMediaUpload(ctx context.Context, arg mediadb.CreateMediaUploadParams) (mediadb.MediaUpload, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	id := fromPgUUID(arg.ID)
	if id == uuid.Nil {
		id = uuid.New()
	}
	tID := fromPgUUID(arg.TenantID)
	uID := fromPgUUID(arg.InitiatedBy)

	upload := mediadb.MediaUpload{
		ID:                toPgUUID(id),
		TenantID:          arg.TenantID,
		StagingKey:        arg.StagingKey,
		OriginalName:      arg.OriginalName,
		AccessClass:       arg.AccessClass,
		ExpectedMimeType:  arg.ExpectedMimeType,
		ExpectedSizeBytes: arg.ExpectedSizeBytes,
		ExpiresAt:         arg.ExpiresAt,
		Status:            "reserved",
		InitiatedBy:       toPgUUID(uID),
		CreatedAt:         pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
		FinalAssetID:      arg.FinalAssetID,
		FinalStorageKey:   arg.FinalStorageKey,
		UpdatedAt:         pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
	}

	key := fmt.Sprintf("%s:%s", tID.String(), id.String())
	m.uploads[key] = upload
	return upload, nil
}

func (m *mockMediaQuerier) GetMediaUploadByID(ctx context.Context, arg mediadb.GetMediaUploadByIDParams) (mediadb.MediaUpload, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	tID := fromPgUUID(arg.TenantID)
	uID := fromPgUUID(arg.ID)
	key := fmt.Sprintf("%s:%s", tID.String(), uID.String())

	upload, ok := m.uploads[key]
	if !ok {
		return mediadb.MediaUpload{}, pgx.ErrNoRows
	}
	return upload, nil
}

func (m *mockMediaQuerier) GetMediaUploadForFinalization(ctx context.Context, arg mediadb.GetMediaUploadForFinalizationParams) (mediadb.GetMediaUploadForFinalizationRow, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	tID := fromPgUUID(arg.TenantID)
	uID := fromPgUUID(arg.ID)
	key := fmt.Sprintf("%s:%s", tID.String(), uID.String())

	u, ok := m.uploads[key]
	if !ok {
		return mediadb.GetMediaUploadForFinalizationRow{}, pgx.ErrNoRows
	}
	now := time.Now().UTC()
	return mediadb.GetMediaUploadForFinalizationRow{
		ID:                u.ID,
		TenantID:          u.TenantID,
		StagingKey:        u.StagingKey,
		OriginalName:      u.OriginalName,
		AccessClass:       u.AccessClass,
		ExpectedMimeType:  u.ExpectedMimeType,
		ExpectedSizeBytes: u.ExpectedSizeBytes,
		ExpiresAt:         u.ExpiresAt,
		Status:            u.Status,
		InitiatedBy:       u.InitiatedBy,
		CreatedAt:         u.CreatedAt,
		FinalAssetID:      u.FinalAssetID,
		FinalStorageKey:   u.FinalStorageKey,
		ClaimToken:        u.ClaimToken,
		ClaimExpiresAt:    u.ClaimExpiresAt,
		StagingCleanedAt:  u.StagingCleanedAt,
		FailureCode:       u.FailureCode,
		FailureMessage:    u.FailureMessage,
		UpdatedAt:         u.UpdatedAt,
		IsExpired:         !u.ExpiresAt.Time.After(now),
		IsClaimActive:     u.ClaimExpiresAt.Valid && u.ClaimExpiresAt.Time.After(now),
	}, nil
}

func (m *mockMediaQuerier) GetMediaUploadByStagingKey(ctx context.Context, arg mediadb.GetMediaUploadByStagingKeyParams) (mediadb.MediaUpload, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	tID := fromPgUUID(arg.TenantID)
	for _, u := range m.uploads {
		if fromPgUUID(u.TenantID) == tID && u.StagingKey == arg.StagingKey {
			return u, nil
		}
	}
	return mediadb.MediaUpload{}, pgx.ErrNoRows
}

func (m *mockMediaQuerier) ClaimMediaUploadForFinalization(ctx context.Context, arg mediadb.ClaimMediaUploadForFinalizationParams) (mediadb.MediaUpload, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	tID := fromPgUUID(arg.TenantID)
	uID := fromPgUUID(arg.ID)
	key := fmt.Sprintf("%s:%s", tID.String(), uID.String())

	u, ok := m.uploads[key]
	if !ok {
		return mediadb.MediaUpload{}, pgx.ErrNoRows
	}
	now := time.Now().UTC()
	if !u.ExpiresAt.Time.After(now) {
		return mediadb.MediaUpload{}, pgx.ErrNoRows
	}
	canClaim := u.Status == "reserved" || (u.Status == "finalizing" && (!u.ClaimExpiresAt.Valid || !u.ClaimExpiresAt.Time.After(now)))
	if !canClaim {
		return mediadb.MediaUpload{}, pgx.ErrNoRows
	}
	u.Status = "finalizing"
	u.ClaimToken = arg.ClaimToken
	u.ClaimExpiresAt = pgtype.Timestamptz{Time: now.Add(time.Duration(arg.ClaimTtlSeconds) * time.Second), Valid: true}
	if !u.FinalAssetID.Valid {
		u.FinalAssetID = arg.FallbackAssetID
	}
	if !u.FinalStorageKey.Valid || u.FinalStorageKey.String == "" {
		u.FinalStorageKey = pgtype.Text{String: arg.FallbackStorageKey, Valid: true}
	}
	u.UpdatedAt = pgtype.Timestamptz{Time: now, Valid: true}
	m.uploads[key] = u
	return u, nil
}

func (m *mockMediaQuerier) ReleaseMediaUploadFinalizationClaim(ctx context.Context, arg mediadb.ReleaseMediaUploadFinalizationClaimParams) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	tID := fromPgUUID(arg.TenantID)
	uID := fromPgUUID(arg.ID)
	key := fmt.Sprintf("%s:%s", tID.String(), uID.String())

	u, ok := m.uploads[key]
	if !ok || u.Status != "finalizing" || fromPgUUID(u.ClaimToken) != fromPgUUID(arg.ClaimToken) {
		return nil
	}
	u.Status = "reserved"
	u.ClaimToken = pgtype.UUID{}
	u.ClaimExpiresAt = pgtype.Timestamptz{}
	u.UpdatedAt = pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	m.uploads[key] = u
	return nil
}

func (m *mockMediaQuerier) MarkMediaUploadFailed(ctx context.Context, arg mediadb.MarkMediaUploadFailedParams) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	tID := fromPgUUID(arg.TenantID)
	uID := fromPgUUID(arg.ID)
	key := fmt.Sprintf("%s:%s", tID.String(), uID.String())

	u, ok := m.uploads[key]
	if !ok || u.Status != "finalizing" || fromPgUUID(u.ClaimToken) != fromPgUUID(arg.ClaimToken) {
		return nil
	}
	u.Status = "failed"
	u.ClaimToken = pgtype.UUID{}
	u.ClaimExpiresAt = pgtype.Timestamptz{}
	u.FailureCode = arg.FailureCode
	u.FailureMessage = arg.FailureMessage
	u.UpdatedAt = pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	m.uploads[key] = u
	return nil
}

func (m *mockMediaQuerier) MarkMediaUploadCompleted(ctx context.Context, arg mediadb.MarkMediaUploadCompletedParams) (mediadb.MediaUpload, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	tID := fromPgUUID(arg.TenantID)
	uID := fromPgUUID(arg.ID)
	key := fmt.Sprintf("%s:%s", tID.String(), uID.String())

	upload, ok := m.uploads[key]
	if !ok || upload.Status != "finalizing" || fromPgUUID(upload.ClaimToken) != fromPgUUID(arg.ClaimToken) {
		return mediadb.MediaUpload{}, pgx.ErrNoRows
	}

	upload.Status = "completed"
	upload.ClaimToken = pgtype.UUID{}
	upload.ClaimExpiresAt = pgtype.Timestamptz{}
	upload.UpdatedAt = pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	m.uploads[key] = upload
	return upload, nil
}

func (m *mockMediaQuerier) MarkMediaUploadStagingCleaned(ctx context.Context, arg mediadb.MarkMediaUploadStagingCleanedParams) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	tID := fromPgUUID(arg.TenantID)
	uID := fromPgUUID(arg.ID)
	key := fmt.Sprintf("%s:%s", tID.String(), uID.String())

	u, ok := m.uploads[key]
	if !ok || u.StagingCleanedAt.Valid {
		return 0, nil
	}
	if u.Status != "completed" && u.Status != "failed" && u.Status != "expired" {
		return 0, nil
	}
	now := time.Now().UTC()
	u.StagingCleanedAt = pgtype.Timestamptz{Time: now, Valid: true}
	u.UpdatedAt = pgtype.Timestamptz{Time: now, Valid: true}
	m.uploads[key] = u
	return 1, nil
}

func (m *mockMediaQuerier) ClaimMediaUploadsForCleanup(ctx context.Context, arg mediadb.ClaimMediaUploadsForCleanupParams) ([]mediadb.MediaUpload, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	now := arg.ExpiresAt.Time
	var result []mediadb.MediaUpload
	for key, u := range m.uploads {
		if u.StagingCleanedAt.Valid {
			continue
		}
		claimExpired := !u.ClaimToken.Valid || !u.ClaimExpiresAt.Valid || !u.ClaimExpiresAt.Time.After(now)
		if !claimExpired {
			continue
		}
		eligible := (u.Status == "reserved" && u.ExpiresAt.Time.Before(now)) ||
			(u.Status == "finalizing" && u.ExpiresAt.Time.Before(now) && (!u.ClaimExpiresAt.Valid || !u.ClaimExpiresAt.Time.After(now))) ||
			u.Status == "completed" || u.Status == "failed" || u.Status == "expired"
		if !eligible {
			continue
		}
		u.ClaimToken = arg.ClaimToken
		u.ClaimExpiresAt = arg.ClaimExpiresAt
		u.UpdatedAt = pgtype.Timestamptz{Time: now, Valid: true}
		m.uploads[key] = u
		result = append(result, u)
		if int32(len(result)) >= arg.Limit {
			break
		}
	}
	return result, nil
}

func (m *mockMediaQuerier) ClaimMediaUploadsForCleanupByTenant(ctx context.Context, arg mediadb.ClaimMediaUploadsForCleanupByTenantParams) ([]mediadb.MediaUpload, error) {
	return m.ClaimMediaUploadsForCleanup(ctx, mediadb.ClaimMediaUploadsForCleanupParams{
		ExpiresAt:      pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
		Limit:          arg.Limit,
		ClaimToken:     arg.ClaimToken,
		ClaimExpiresAt: pgtype.Timestamptz{Time: time.Now().UTC().Add(time.Duration(arg.Column4) * time.Second), Valid: true},
	})
}

func (m *mockMediaQuerier) CompleteMediaUploadCleanup(ctx context.Context, arg mediadb.CompleteMediaUploadCleanupParams) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	tID := fromPgUUID(arg.TenantID)
	uID := fromPgUUID(arg.ID)
	key := fmt.Sprintf("%s:%s", tID.String(), uID.String())

	u, ok := m.uploads[key]
	if !ok || u.StagingCleanedAt.Valid || fromPgUUID(u.ClaimToken) != fromPgUUID(arg.ClaimToken) {
		return 0, nil
	}
	if u.Status == "reserved" || u.Status == "finalizing" {
		u.Status = "expired"
	}
	now := time.Now().UTC()
	u.StagingCleanedAt = pgtype.Timestamptz{Time: now, Valid: true}
	u.ClaimToken = pgtype.UUID{}
	u.ClaimExpiresAt = pgtype.Timestamptz{}
	u.UpdatedAt = pgtype.Timestamptz{Time: now, Valid: true}
	m.uploads[key] = u
	return 1, nil
}

func (m *mockMediaQuerier) ReleaseMediaUploadCleanupClaim(ctx context.Context, arg mediadb.ReleaseMediaUploadCleanupClaimParams) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	tID := fromPgUUID(arg.TenantID)
	uID := fromPgUUID(arg.ID)
	key := fmt.Sprintf("%s:%s", tID.String(), uID.String())

	u, ok := m.uploads[key]
	if !ok || fromPgUUID(u.ClaimToken) != fromPgUUID(arg.ClaimToken) {
		return nil
	}
	u.ClaimToken = pgtype.UUID{}
	u.ClaimExpiresAt = pgtype.Timestamptz{}
	u.UpdatedAt = pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}
	m.uploads[key] = u
	return nil
}

func (m *mockMediaQuerier) GetTotalMediaUsageBytes(ctx context.Context, arg mediadb.GetTotalMediaUsageBytesParams) (int64, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	tID := fromPgUUID(arg.TenantID)
	var total int64

	for _, a := range m.assets {
		if fromPgUUID(a.TenantID) == tID && a.ValidationStatus == "verified" {
			total += a.SizeBytes
		}
	}

	for _, u := range m.uploads {
		if fromPgUUID(u.TenantID) != tID {
			continue
		}
		if (u.Status == "reserved" && u.ExpiresAt.Time.After(arg.ExpiresAt.Time)) ||
			(u.Status == "finalizing" && (u.ExpiresAt.Time.After(arg.ExpiresAt.Time) || (u.ClaimExpiresAt.Valid && u.ClaimExpiresAt.Time.After(arg.ExpiresAt.Time)))) {
			total += u.ExpectedSizeBytes
		}
	}

	return total, nil
}

func (m *mockMediaQuerier) CreateMediaAsset(ctx context.Context, arg mediadb.CreateMediaAssetParams) (mediadb.MediaAsset, error) {
	return m.CreateMediaAssetWithID(ctx, mediadb.CreateMediaAssetWithIDParams{
		ID:               toPgUUID(uuid.New()),
		TenantID:         arg.TenantID,
		StorageKey:       arg.StorageKey,
		OriginalName:     arg.OriginalName,
		MimeType:         arg.MimeType,
		SizeBytes:        arg.SizeBytes,
		AccessClass:      arg.AccessClass,
		ValidationStatus: arg.ValidationStatus,
		UploadedBy:       arg.UploadedBy,
		VerifiedAt:       arg.VerifiedAt,
	})
}

func (m *mockMediaQuerier) CreateMediaAssetWithID(ctx context.Context, arg mediadb.CreateMediaAssetWithIDParams) (mediadb.MediaAsset, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	id := fromPgUUID(arg.ID)
	if id == uuid.Nil {
		id = uuid.New()
	}
	tID := fromPgUUID(arg.TenantID)

	for _, a := range m.assets {
		if a.StorageKey == arg.StorageKey {
			return mediadb.MediaAsset{}, errors.New("unique violation: storage_key exists")
		}
	}

	asset := mediadb.MediaAsset{
		ID:               toPgUUID(id),
		TenantID:         arg.TenantID,
		StorageKey:       arg.StorageKey,
		OriginalName:     arg.OriginalName,
		MimeType:         arg.MimeType,
		SizeBytes:        arg.SizeBytes,
		AccessClass:      arg.AccessClass,
		ValidationStatus: arg.ValidationStatus,
		UploadedBy:       arg.UploadedBy,
		VerifiedAt:       arg.VerifiedAt,
		CreatedAt:        pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
		UpdatedAt:        pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true},
	}

	key := fmt.Sprintf("%s:%s", tID.String(), id.String())
	m.assets[key] = asset
	return asset, nil
}

func (m *mockMediaQuerier) GetMediaAssetByID(ctx context.Context, arg mediadb.GetMediaAssetByIDParams) (mediadb.MediaAsset, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	tID := fromPgUUID(arg.TenantID)
	aID := fromPgUUID(arg.ID)
	key := fmt.Sprintf("%s:%s", tID.String(), aID.String())

	asset, ok := m.assets[key]
	if !ok {
		return mediadb.MediaAsset{}, pgx.ErrNoRows
	}
	return asset, nil
}

func (m *mockMediaQuerier) GetMediaAssetByStorageKey(ctx context.Context, arg mediadb.GetMediaAssetByStorageKeyParams) (mediadb.MediaAsset, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	tID := fromPgUUID(arg.TenantID)
	for _, a := range m.assets {
		if fromPgUUID(a.TenantID) == tID && a.StorageKey == arg.StorageKey {
			return a, nil
		}
	}
	return mediadb.MediaAsset{}, pgx.ErrNoRows
}

func (m *mockMediaQuerier) ListMediaAssetsByTenant(ctx context.Context, tenantID pgtype.UUID) ([]mediadb.MediaAsset, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	tID := fromPgUUID(tenantID)
	var list []mediadb.MediaAsset
	for _, a := range m.assets {
		if fromPgUUID(a.TenantID) == tID {
			list = append(list, a)
		}
	}
	return list, nil
}

type mockDomainQuerier struct {
	domains map[string]domaindb.Domain
}

func (m *mockDomainQuerier) GetDomainByHost(ctx context.Context, domainName string) (domaindb.Domain, error) {
	d, ok := m.domains[domainName]
	if !ok {
		return domaindb.Domain{}, pgx.ErrNoRows
	}
	return d, nil
}

type mockAuthQuerier struct {
	sessions    map[string]authdb.PanelSession
	users       map[string]authdb.PanelIdentity
	memberships map[string]authdb.Membership
}

func newMockAuthQuerier() *mockAuthQuerier {
	return &mockAuthQuerier{
		sessions:    make(map[string]authdb.PanelSession),
		users:       make(map[string]authdb.PanelIdentity),
		memberships: make(map[string]authdb.Membership),
	}
}

func (m *mockAuthQuerier) GetPanelSessionByTokenHash(ctx context.Context, tokenHash string) (authdb.PanelSession, error) {
	s, ok := m.sessions[tokenHash]
	if !ok {
		return authdb.PanelSession{}, pgx.ErrNoRows
	}
	return s, nil
}

func (m *mockAuthQuerier) GetPanelIdentityByID(ctx context.Context, id pgtype.UUID) (authdb.PanelIdentity, error) {
	var u uuid.UUID
	copy(u[:], id.Bytes[:])
	ident, ok := m.users[u.String()]
	if !ok {
		return authdb.PanelIdentity{}, pgx.ErrNoRows
	}
	return ident, nil
}

func (m *mockAuthQuerier) GetPanelIdentityByEmail(ctx context.Context, email string) (authdb.PanelIdentity, error) {
	return authdb.PanelIdentity{}, pgx.ErrNoRows
}
func (m *mockAuthQuerier) CreatePanelIdentity(ctx context.Context, arg authdb.CreatePanelIdentityParams) (authdb.PanelIdentity, error) {
	return authdb.PanelIdentity{}, nil
}
func (m *mockAuthQuerier) CreatePanelSession(ctx context.Context, arg authdb.CreatePanelSessionParams) (authdb.PanelSession, error) {
	return authdb.PanelSession{}, nil
}
func (m *mockAuthQuerier) DeletePanelSession(ctx context.Context, tokenHash string) error {
	delete(m.sessions, tokenHash)
	return nil
}
func (m *mockAuthQuerier) ListMembershipsByUserID(ctx context.Context, userID pgtype.UUID) ([]authdb.ListMembershipsByUserIDRow, error) {
	return nil, nil
}
func (m *mockAuthQuerier) GetMembershipByUserAndTenant(ctx context.Context, arg authdb.GetMembershipByUserAndTenantParams) (authdb.Membership, error) {
	var u, t uuid.UUID
	copy(u[:], arg.UserID.Bytes[:])
	copy(t[:], arg.TenantID.Bytes[:])
	key := u.String() + ":" + t.String()
	mem, ok := m.memberships[key]
	if !ok {
		return authdb.Membership{}, pgx.ErrNoRows
	}
	return mem, nil
}
func (m *mockAuthQuerier) CreateMembership(ctx context.Context, arg authdb.CreateMembershipParams) (authdb.Membership, error) {
	return authdb.Membership{}, nil
}

// ----------------- TESTS -----------------

func TestValidateFileSpecs(t *testing.T) {
	tests := []struct {
		name        string
		accessClass string
		mimeType    string
		sizeBytes   int64
		wantErr     error
	}{
		{"Valid JPEG image", "public", "image/jpeg", 2 * 1024 * 1024, nil},
		{"Valid PNG image", "public", "image/png", 5 * 1024 * 1024, nil},
		{"Valid WebP image", "public", "image/webp", 4 * 1024 * 1024, nil},
		{"Image exceeding 5 MiB", "public", "image/png", 5*1024*1024 + 1, ErrFileSizeExceeded},
		{"Disallowed executable image", "public", "image/svg+xml", 1024, ErrInvalidMimeType},

		{"Valid Blog MP3", "public", "audio/mpeg", 20 * 1024 * 1024, nil},
		{"Blog MP3 exceeding 32 MiB", "public", "audio/mpeg", 32*1024*1024 + 1, ErrFileSizeExceeded},

		{"Valid Blog Video MP4", "public", "video/mp4", 100 * 1024 * 1024, nil},
		{"Blog Video MP4 exceeding 128 MiB", "public", "video/mp4", 128*1024*1024 + 1, ErrFileSizeExceeded},

		{"Valid Course Audio MP3", "course_private", "audio/mpeg", 100 * 1024 * 1024, nil},
		{"Course Audio MP3 exceeding 128 MiB", "course_private", "audio/mpeg", 128*1024*1024 + 1, ErrFileSizeExceeded},

		{"Valid Course Video MP4", "course_private", "video/mp4", 450 * 1024 * 1024, nil},
		{"Course Video MP4 exceeding 512 MiB", "course_private", "video/mp4", 512*1024*1024 + 1, ErrFileSizeExceeded},

		{"Disallowed image in course_private", "course_private", "image/png", 1024, ErrInvalidMimeType},
		{"Zero byte file", "public", "image/png", 0, ErrInvalidFileSize},
		{"Negative byte file", "public", "image/png", -10, ErrInvalidFileSize},
		{"Unknown access class", "confidential", "image/png", 1024, ErrInvalidAccessClass},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateFileSpecs(tt.accessClass, tt.mimeType, tt.sizeBytes)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestStorageQuotaEnforcement(t *testing.T) {
	db := newMockMediaQuerier()
	storage := NewMockStorageProvider()
	svc := NewService(db, storage)

	tenantID := uuid.New()
	userID := uuid.New()

	// Seed existing assets totaling 9.95 GiB (50 MiB remaining)
	db.assets["asset-1"] = mediadb.MediaAsset{
		ID:               toPgUUID(uuid.New()),
		TenantID:         toPgUUID(tenantID),
		StorageKey:       "assets/tenant/bigfile.mp4",
		SizeBytes:        10*1024*1024*1024 - 50*1024*1024, // 50 MiB remaining
		ValidationStatus: "verified",
	}

	// 1. Requesting 30 MiB should succeed
	res, err := svc.RequestStagingUpload(context.Background(), tenantID, userID, RequestUploadInput{
		OriginalName: "sample.mp3",
		MimeType:     "audio/mpeg",
		SizeBytes:    30 * 1024 * 1024, // 30 MiB
		AccessClass:  "public",
	})
	if err != nil {
		t.Fatalf("expected upload reservation to succeed, got: %v", err)
	}
	if res.UploadID == uuid.Nil || res.UploadURL == "" {
		t.Fatalf("expected valid upload output")
	}

	// 2. Requesting another 30 MiB should fail because 9.95 GiB + 30 MiB (reserved) + 30 MiB > 10 GiB
	_, err = svc.RequestStagingUpload(context.Background(), tenantID, userID, RequestUploadInput{
		OriginalName: "podcast.mp3",
		MimeType:     "audio/mpeg",
		SizeBytes:    30 * 1024 * 1024,
		AccessClass:  "public",
	})
	if !errors.Is(err, ErrQuotaExceeded) {
		t.Fatalf("expected ErrQuotaExceeded, got: %v", err)
	}
}

func TestConcurrentQuotaReservation_MockMode(t *testing.T) {
	db := newMockMediaQuerier()
	storage := NewMockStorageProvider()
	svc := NewService(db, storage)

	tenantID := uuid.New()
	userID := uuid.New()
	db.assets[fmt.Sprintf("%s:%s", tenantID, uuid.New())] = mediadb.MediaAsset{
		ID:               toPgUUID(uuid.New()),
		TenantID:         toPgUUID(tenantID),
		SizeBytes:        TenantQuotaLimit - 500,
		AccessClass:      "public",
		ValidationStatus: "verified",
	}

	const workers = 4
	start := make(chan struct{})
	errs := make(chan error, workers)
	var wg sync.WaitGroup
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			<-start
			_, err := svc.RequestStagingUpload(context.Background(), tenantID, userID, RequestUploadInput{
				OriginalName: fmt.Sprintf("img-%d.png", idx),
				MimeType:     "image/png",
				SizeBytes:    300,
				AccessClass:  "public",
			})
			errs <- err
		}(i)
	}
	close(start)
	wg.Wait()
	close(errs)

	okCount, quotaErrCount := 0, 0
	for err := range errs {
		if err == nil {
			okCount++
		} else if errors.Is(err, ErrQuotaExceeded) {
			quotaErrCount++
		} else {
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if okCount != 1 || quotaErrCount != workers-1 {
		t.Fatalf("expected 1 success and %d quota errors, got ok=%d quotaErr=%d", workers-1, okCount, quotaErrCount)
	}
}

func TestStagingUploadAndFinalization(t *testing.T) {
	db := newMockMediaQuerier()
	storage := NewMockStorageProvider()
	svc := NewService(db, storage)

	tenantA := uuid.New()
	userA := uuid.New()

	// 1. Request staging upload
	reqRes, err := svc.RequestStagingUpload(context.Background(), tenantA, userA, RequestUploadInput{
		OriginalName: "dr_speech.mp4",
		MimeType:     "video/mp4",
		SizeBytes:    50 * 1024 * 1024,
		AccessClass:  "public",
	})
	if err != nil {
		t.Fatalf("failed to request staging upload: %v", err)
	}

	// Simulate browser PUT into storage
	storage.PutMockObject(reqRes.StagingKey, &ObjectMeta{
		Key:         reqRes.StagingKey,
		Size:        50 * 1024 * 1024,
		ContentType: "video/mp4",
		Data:        sampleMP4Bytes("isom"),
	})

	// 2. Finalize upload
	asset, err := svc.FinalizeUpload(context.Background(), tenantA, userA, FinalizeUploadInput{
		UploadID: reqRes.UploadID,
	})
	if err != nil {
		t.Fatalf("failed to finalize upload: %v", err)
	}

	if asset.ValidationStatus != "verified" {
		t.Errorf("expected validation_status 'verified', got '%s'", asset.ValidationStatus)
	}
	if asset.OriginalName != "dr_speech.mp4" {
		t.Errorf("expected original name 'dr_speech.mp4', got '%s'", asset.OriginalName)
	}

	// Staging object must be deleted from storage
	if _, exists := storage.GetMockObject(reqRes.StagingKey); exists {
		t.Errorf("expected staging object to be deleted after finalization")
	}

	// Final asset must exist in storage
	if _, exists := storage.GetMockObject(asset.StorageKey); !exists {
		t.Errorf("expected final asset to exist in storage at %s", asset.StorageKey)
	}

	// Repeat finalization must return the existing authorized asset idempotently
	repeatAsset, err := svc.FinalizeUpload(context.Background(), tenantA, userA, FinalizeUploadInput{
		UploadID: reqRes.UploadID,
	})
	if err != nil {
		t.Fatalf("expected repeat finalization to succeed idempotently, got: %v", err)
	}
	if repeatAsset.ID != asset.ID || repeatAsset.StorageKey != asset.StorageKey {
		t.Errorf("expected same asset on repeat finalization: first=%+v repeat=%+v", asset, repeatAsset)
	}
}

func TestFileOverwritePreventionAndImmutability(t *testing.T) {
	db := newMockMediaQuerier()
	storage := NewMockStorageProvider()
	svc := NewService(db, storage)

	tenantA := uuid.New()
	userA := uuid.New()

	// Upload first file with name "profile.png"
	req1, _ := svc.RequestStagingUpload(context.Background(), tenantA, userA, RequestUploadInput{
		OriginalName: "profile.png",
		MimeType:     "image/png",
		SizeBytes:    1024,
		AccessClass:  "public",
	})
	storage.PutMockObject(req1.StagingKey, &ObjectMeta{
		Key:         req1.StagingKey,
		Size:        1024,
		ContentType: "image/png",
		Data:        samplePNGBytes(),
	})
	asset1, err := svc.FinalizeUpload(context.Background(), tenantA, userA, FinalizeUploadInput{
		UploadID: req1.UploadID,
	})
	if err != nil {
		t.Fatalf("finalize 1 failed: %v", err)
	}

	// Upload second file with the exact SAME name "profile.png"
	req2, _ := svc.RequestStagingUpload(context.Background(), tenantA, userA, RequestUploadInput{
		OriginalName: "profile.png",
		MimeType:     "image/png",
		SizeBytes:    2048,
		AccessClass:  "public",
	})
	storage.PutMockObject(req2.StagingKey, &ObjectMeta{
		Key:         req2.StagingKey,
		Size:        2048,
		ContentType: "image/png",
		Data:        samplePNGBytes(),
	})
	asset2, err := svc.FinalizeUpload(context.Background(), tenantA, userA, FinalizeUploadInput{
		UploadID: req2.UploadID,
	})
	if err != nil {
		t.Fatalf("finalize 2 failed: %v", err)
	}

	// The two assets MUST have distinct storage keys and IDs (immutable storage)
	if asset1.ID == asset2.ID {
		t.Errorf("expected different asset IDs")
	}
	if asset1.StorageKey == asset2.StorageKey {
		t.Errorf("expected immutable separate storage keys, got same key %s", asset1.StorageKey)
	}

	// Both must exist independently in storage
	obj1, ok1 := storage.GetMockObject(asset1.StorageKey)
	obj2, ok2 := storage.GetMockObject(asset2.StorageKey)
	if !ok1 || !ok2 || obj1.Size != 1024 || obj2.Size != 2048 {
		t.Errorf("storage corruption or overwrite detected")
	}
}

func TestCrossTenantIsolation(t *testing.T) {
	db := newMockMediaQuerier()
	storage := NewMockStorageProvider()
	svc := NewService(db, storage)

	tenantA := uuid.New()
	tenantB := uuid.New()
	userA := uuid.New()
	userB := uuid.New()

	// Tenant A starts upload
	reqA, err := svc.RequestStagingUpload(context.Background(), tenantA, userA, RequestUploadInput{
		OriginalName: "confidential_interview.mp4",
		MimeType:     "video/mp4",
		SizeBytes:    30 * 1024 * 1024,
		AccessClass:  "course_private",
	})
	if err != nil {
		t.Fatalf("tenant A upload reservation failed: %v", err)
	}

	storage.PutMockObject(reqA.StagingKey, &ObjectMeta{
		Key:         reqA.StagingKey,
		Size:        30 * 1024 * 1024,
		ContentType: "video/mp4",
		Data:        sampleMP4Bytes("isom"),
	})

	// 1. Tenant B tries to finalize Tenant A's upload -> MUST fail
	_, err = svc.FinalizeUpload(context.Background(), tenantB, userB, FinalizeUploadInput{
		UploadID: reqA.UploadID,
	})
	if !errors.Is(err, ErrUploadNotFound) {
		t.Errorf("expected ErrUploadNotFound when tenant B tries to finalize tenant A's upload, got: %v", err)
	}

	// Tenant A finalizes its own upload
	assetA, err := svc.FinalizeUpload(context.Background(), tenantA, userA, FinalizeUploadInput{
		UploadID: reqA.UploadID,
	})
	if err != nil {
		t.Fatalf("tenant A finalize failed: %v", err)
	}

	// 2. Tenant B tries to get stream URL for Tenant A's asset -> MUST fail
	_, err = svc.GetPublicStreamURL(context.Background(), tenantB, assetA.ID)
	if !errors.Is(err, ErrMediaNotFound) {
		t.Errorf("expected ErrMediaNotFound when tenant B requests tenant A's media, got: %v", err)
	}

	// 3. Tenant B lists media -> Tenant A's asset MUST NOT be present
	listB, err := svc.ListMedia(context.Background(), tenantB)
	if err != nil {
		t.Fatalf("tenant B list failed: %v", err)
	}
	if len(listB.Items) != 0 {
		t.Errorf("tenant B should see 0 items, found %d", len(listB.Items))
	}
}

func TestExpiredStagingCleanup(t *testing.T) {
	db := newMockMediaQuerier()
	storage := NewMockStorageProvider()
	svc := NewService(db, storage)

	tenantID := uuid.New()
	userID := uuid.New()

	// Insert an expired reserved upload in DB
	expiredID := uuid.New()
	stagingKey := fmt.Sprintf("staging/%s/%s_old.mp3", tenantID, expiredID)
	storage.PutMockObject(stagingKey, &ObjectMeta{
		Key:         stagingKey,
		Size:        10 * 1024 * 1024,
		ContentType: "audio/mpeg",
	})

	db.uploads[fmt.Sprintf("%s:%s", tenantID, expiredID)] = mediadb.MediaUpload{
		ID:                  toPgUUID(expiredID),
		TenantID:            toPgUUID(tenantID),
		StagingKey:          stagingKey,
		ExpectedSizeBytes:   10 * 1024 * 1024,
		ExpiresAt:           pgtype.Timestamptz{Time: time.Now().UTC().Add(-1 * time.Hour), Valid: true},
		Status:              "reserved",
		InitiatedBy:         toPgUUID(userID),
	}

	// Try to finalize expired upload -> fails
	_, err := svc.FinalizeUpload(context.Background(), tenantID, userID, FinalizeUploadInput{
		UploadID: expiredID,
	})
	if !errors.Is(err, ErrUploadExpired) {
		t.Errorf("expected ErrUploadExpired, got %v", err)
	}

	// Run purge worker
	purged, err := svc.PurgeExpiredUploads(context.Background(), 10)
	if err != nil {
		t.Fatalf("purge failed: %v", err)
	}
	if purged != 1 {
		t.Errorf("expected 1 purged item, got %d", purged)
	}

	// Storage object should be deleted
	if _, ok := storage.GetMockObject(stagingKey); ok {
		t.Errorf("expected staging file in storage to be purged")
	}

	// Database record should be marked expired
	up := db.uploads[fmt.Sprintf("%s:%s", tenantID, expiredID)]
	if up.Status != "expired" {
		t.Errorf("expected status 'expired', got %s", up.Status)
	}
}

func TestPublicMediaStreamingEndpoint(t *testing.T) {
	db := newMockMediaQuerier()
	storage := NewMockStorageProvider()
	svc := NewService(db, storage)

	tenantID := uuid.New()
	domainResolver := domain.NewResolver(&mockDomainQuerier{
		domains: map[string]domaindb.Domain{
			"clinic.ir": {
				ID:         toPgUUID(uuid.New()),
				TenantID:   toPgUUID(tenantID),
				Host:       "clinic.ir",
				IsVerified: true,
			},
		},
	})

	handler := NewHandler(svc, domainResolver, nil)
	r := chi.NewRouter()
	handler.MountRoutes(r)

	// Seed public verified media
	publicAssetID := uuid.New()
	storageKey := fmt.Sprintf("assets/%s/%s_intro.mp4", tenantID, publicAssetID)
	storage.PutMockObject(storageKey, &ObjectMeta{
		Key:         storageKey,
		Size:        5 * 1024 * 1024,
		ContentType: "video/mp4",
	})
	db.assets[fmt.Sprintf("%s:%s", tenantID, publicAssetID)] = mediadb.MediaAsset{
		ID:               toPgUUID(publicAssetID),
		TenantID:         toPgUUID(tenantID),
		StorageKey:       storageKey,
		OriginalName:     "intro.mp4",
		MimeType:         "video/mp4",
		SizeBytes:        5 * 1024 * 1024,
		AccessClass:      "public",
		ValidationStatus: "verified",
	}

	// Seed course_private verified media
	privateAssetID := uuid.New()
	privKey := fmt.Sprintf("assets/%s/%s_lesson.mp4", tenantID, privateAssetID)
	storage.PutMockObject(privKey, &ObjectMeta{
		Key:         privKey,
		Size:        50 * 1024 * 1024,
		ContentType: "video/mp4",
	})
	db.assets[fmt.Sprintf("%s:%s", tenantID, privateAssetID)] = mediadb.MediaAsset{
		ID:               toPgUUID(privateAssetID),
		TenantID:         toPgUUID(tenantID),
		StorageKey:       privKey,
		OriginalName:     "lesson.mp4",
		MimeType:         "video/mp4",
		SizeBytes:        50 * 1024 * 1024,
		AccessClass:      "course_private",
		ValidationStatus: "verified",
	}

	// 1. Request public stream URL
	req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/public/media/%s/stream-url", publicAssetID), nil)
	req.Host = "clinic.ir"
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for public media stream, got %d: %s", rec.Code, rec.Body.String())
	}

	var streamRes StreamURLOutput
	if err := json.Unmarshal(rec.Body.Bytes(), &streamRes); err != nil {
		t.Fatalf("failed to decode response: %v", err)
	}
	if streamRes.StreamURL == "" || streamRes.ExpiresInSeconds != 300 {
		t.Errorf("unexpected stream response: %+v", streamRes)
	}

	// 2. Request course_private media stream from public endpoint -> must be 403 Forbidden
	reqPriv := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/public/media/%s/stream-url", privateAssetID), nil)
	reqPriv.Host = "clinic.ir"
	recPriv := httptest.NewRecorder()
	r.ServeHTTP(recPriv, reqPriv)

	if recPriv.Code != http.StatusForbidden {
		t.Errorf("expected 403 Forbidden for course_private media from public endpoint, got %d", recPriv.Code)
	}

	// 3. Request unknown media ID -> 404
	reqUnknown := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/public/media/%s/stream-url", uuid.New()), nil)
	reqUnknown.Host = "clinic.ir"
	recUnknown := httptest.NewRecorder()
	r.ServeHTTP(recUnknown, reqUnknown)

	if recUnknown.Code != http.StatusNotFound {
		t.Errorf("expected 404 Not Found for non-existent media, got %d", recUnknown.Code)
	}
}

func TestPublicMediaPlayback_RefreshPastGrantAndDenials(t *testing.T) {
	db := newMockMediaQuerier()
	s3Prov := NewS3StorageProvider(S3Config{
		Endpoint:        "https://s3.parspack.test",
		Bucket:          "psychology-bucket",
		Region:          "ir-thr-at1",
		AccessKeyID:     "test-access",
		SecretAccessKey: "test-secret",
	})
	now := time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC)
	s3Prov.SetClock(func() time.Time { return now })
	svc := NewService(db, s3Prov)

	tenantA, tenantB := uuid.New(), uuid.New()
	domainResolver := domain.NewResolver(&mockDomainQuerier{
		domains: map[string]domaindb.Domain{
			"clinic-a.ir": {ID: toPgUUID(uuid.New()), TenantID: toPgUUID(tenantA), Host: "clinic-a.ir", IsVerified: true},
			"clinic-b.ir": {ID: toPgUUID(uuid.New()), TenantID: toPgUUID(tenantB), Host: "clinic-b.ir", IsVerified: true},
		},
	})

	handler := NewHandler(svc, domainResolver, nil)
	r := chi.NewRouter()
	handler.MountRoutes(r)

	videoID, audioID, imageID, privateID := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	db.assets[fmt.Sprintf("%s:%s", tenantA, videoID)] = mediadb.MediaAsset{
		ID: toPgUUID(videoID), TenantID: toPgUUID(tenantA), StorageKey: "tenants/a/talk.mp4",
		OriginalName: "talk.mp4", MimeType: "video/mp4", SizeBytes: 4 * 1024 * 1024,
		AccessClass: "public", ValidationStatus: "verified",
	}
	db.assets[fmt.Sprintf("%s:%s", tenantA, audioID)] = mediadb.MediaAsset{
		ID: toPgUUID(audioID), TenantID: toPgUUID(tenantA), StorageKey: "tenants/a/pod.mp3",
		OriginalName: "pod.mp3", MimeType: "audio/mpeg", SizeBytes: 2 * 1024 * 1024,
		AccessClass: "public", ValidationStatus: "verified",
	}
	db.assets[fmt.Sprintf("%s:%s", tenantA, imageID)] = mediadb.MediaAsset{
		ID: toPgUUID(imageID), TenantID: toPgUUID(tenantA), StorageKey: "tenants/a/pic.png",
		OriginalName: "pic.png", MimeType: "image/png", SizeBytes: 128 * 1024,
		AccessClass: "public", ValidationStatus: "verified",
	}
	db.assets[fmt.Sprintf("%s:%s", tenantA, privateID)] = mediadb.MediaAsset{
		ID: toPgUUID(privateID), TenantID: toPgUUID(tenantA), StorageKey: "tenants/a/course.mp4",
		OriginalName: "course.mp4", MimeType: "video/mp4", SizeBytes: 10 * 1024 * 1024,
		AccessClass: "course_private", ValidationStatus: "verified",
	}

	reqPlayback := func(host string, id uuid.UUID) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/public/media/%s/playback", id), nil)
		req.Host = host
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	// 1. Initial video playback returns 302 with private, no-store and 300s SigV4 expiry at T0.
	rec1 := reqPlayback("clinic-a.ir", videoID)
	if rec1.Code != http.StatusFound || rec1.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("expected 302 no-store for public video playback, got %d cache=%q", rec1.Code, rec1.Header().Get("Cache-Control"))
	}
	u1, err := url.Parse(rec1.Header().Get("Location"))
	if err != nil {
		t.Fatalf("parse initial SigV4 URL: %v", err)
	}
	if u1.Query().Get("X-Amz-Date") != "20261128T120000Z" || u1.Query().Get("X-Amz-Expires") != "300" {
		t.Fatalf("unexpected initial SigV4 params: %s", u1.RawQuery)
	}

	// 2. Advance time past the 5-minute grant (+6m) and hit the same un-signed /playback URL again.
	now = now.Add(6 * time.Minute)
	rec2 := reqPlayback("clinic-a.ir", videoID)
	if rec2.Code != http.StatusFound || rec2.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("expected 302 no-store after 5m expiry, got %d cache=%q", rec2.Code, rec2.Header().Get("Cache-Control"))
	}
	u2, err := url.Parse(rec2.Header().Get("Location"))
	if err != nil {
		t.Fatalf("parse refreshed SigV4 URL: %v", err)
	}
	if u2.Query().Get("X-Amz-Date") != "20261128T120600Z" || u2.Query().Get("X-Amz-Signature") == u1.Query().Get("X-Amz-Signature") {
		t.Fatalf("expected refreshed SigV4 signature at +6m, got %s vs %s", u2.RawQuery, u1.RawQuery)
	}

	// Verified public audio also refreshes on demand.
	if recAudio := reqPlayback("clinic-a.ir", audioID); recAudio.Code != http.StatusFound {
		t.Fatalf("expected 302 for public audio playback, got %d", recAudio.Code)
	}

	// 3. Cross-tenant B, course_private, and image-on-playback denials all preserve no-store.
	if recB := reqPlayback("clinic-b.ir", videoID); recB.Code != http.StatusNotFound || recB.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("expected 404 no-store for tenant B playback request, got %d cache=%q", recB.Code, recB.Header().Get("Cache-Control"))
	}
	if recPriv := reqPlayback("clinic-a.ir", privateID); recPriv.Code != http.StatusForbidden || recPriv.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("expected 403 no-store for course_private playback request, got %d cache=%q", recPriv.Code, recPriv.Header().Get("Cache-Control"))
	}
	if recImg := reqPlayback("clinic-a.ir", imageID); recImg.Code != http.StatusNotFound || recImg.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("expected 404 no-store for image asset on playback endpoint, got %d cache=%q", recImg.Code, recImg.Header().Get("Cache-Control"))
	}
}

func TestAdminMediaEndpointsAndRoles(t *testing.T) {
	db := newMockMediaQuerier()
	storage := NewMockStorageProvider()
	svc := NewService(db, storage)

	tenantID := uuid.New()
	ownerUserID := uuid.New()
	receptionistUserID := uuid.New()

	authQ := newMockAuthQuerier()
	authSvc := auth.NewService(authQ)

	// Owner session
	ownerToken := "session_owner_token"
	authQ.sessions[auth.HashToken(ownerToken)] = authdb.PanelSession{
		UserID:    toPgUUID(ownerUserID),
		TokenHash: auth.HashToken(ownerToken),
		ExpiresAt: pgtype.Timestamptz{Time: time.Now().UTC().Add(time.Hour), Valid: true},
	}
	authQ.users[ownerUserID.String()] = authdb.PanelIdentity{
		ID:       toPgUUID(ownerUserID),
		FullName: "Dr Owner",
		Email:    "owner@clinic.ir",
		Status:   "active",
	}
	authQ.memberships[ownerUserID.String()+":"+tenantID.String()] = authdb.Membership{
		TenantID: toPgUUID(tenantID),
		UserID:   toPgUUID(ownerUserID),
		Role:     "owner",
	}

	// Receptionist session
	recepToken := "session_receptionist_token"
	authQ.sessions[auth.HashToken(recepToken)] = authdb.PanelSession{
		UserID:    toPgUUID(receptionistUserID),
		TokenHash: auth.HashToken(recepToken),
		ExpiresAt: pgtype.Timestamptz{Time: time.Now().UTC().Add(time.Hour), Valid: true},
	}
	authQ.users[receptionistUserID.String()] = authdb.PanelIdentity{
		ID:       toPgUUID(receptionistUserID),
		FullName: "Receptionist",
		Email:    "recep@clinic.ir",
		Status:   "active",
	}
	authQ.memberships[receptionistUserID.String()+":"+tenantID.String()] = authdb.Membership{
		TenantID: toPgUUID(tenantID),
		UserID:   toPgUUID(receptionistUserID),
		Role:     "receptionist",
	}

	handler := NewHandler(svc, nil, authSvc)
	r := chi.NewRouter()
	handler.MountRoutes(r)

	// 1. Receptionist tries to request upload URL -> 403 Forbidden
	payload := map[string]any{
		"original_name": "poster.png",
		"mime_type":     "image/png",
		"size_bytes":    1024 * 1024,
		"access_class":  "public",
	}
	bodyBytes, _ := json.Marshal(payload)

	reqRecep := httptest.NewRequest(http.MethodPost, "/admin/media/upload-url", bytes.NewReader(bodyBytes))
	reqRecep.Header.Set("Content-Type", "application/json")
	reqRecep.Header.Set("Authorization", "Bearer "+recepToken)
	reqRecep.Header.Set("X-Tenant-ID", tenantID.String())
	reqRecep.Header.Set("X-Requested-With", "XMLHttpRequest")
	recRecep := httptest.NewRecorder()
	r.ServeHTTP(recRecep, reqRecep)

	if recRecep.Code != http.StatusForbidden {
		t.Errorf("expected 403 Forbidden for receptionist, got %d", recRecep.Code)
	}

	// 2. Owner requests upload URL with cross-site header -> 403 Forbidden
	reqCsrf := httptest.NewRequest(http.MethodPost, "/admin/media/upload-url", bytes.NewReader(bodyBytes))
	reqCsrf.Header.Set("Content-Type", "application/json")
	reqCsrf.Header.Set("Authorization", "Bearer "+ownerToken)
	reqCsrf.Header.Set("X-Tenant-ID", tenantID.String())
	reqCsrf.Header.Set("Sec-Fetch-Site", "cross-site")
	recCsrf := httptest.NewRecorder()
	r.ServeHTTP(recCsrf, reqCsrf)

	if recCsrf.Code != http.StatusForbidden {
		t.Errorf("expected 403 Forbidden with Sec-Fetch-Site cross-site, got %d", recCsrf.Code)
	}

	// 3. Owner requests upload URL with CSRF header -> 201 Created
	reqOwner := httptest.NewRequest(http.MethodPost, "/admin/media/upload-url", bytes.NewReader(bodyBytes))
	reqOwner.Header.Set("Content-Type", "application/json")
	reqOwner.Header.Set("Authorization", "Bearer "+ownerToken)
	reqOwner.Header.Set("X-Tenant-ID", tenantID.String())
	reqOwner.Header.Set("X-Requested-With", "XMLHttpRequest")
	recOwner := httptest.NewRecorder()
	r.ServeHTTP(recOwner, reqOwner)

	if recOwner.Code != http.StatusCreated {
		t.Fatalf("expected 201 Created for owner, got %d: %s", recOwner.Code, recOwner.Body.String())
	}

	var uploadRes RequestUploadOutput
	_ = json.Unmarshal(recOwner.Body.Bytes(), &uploadRes)

	// Simulate upload
	storage.PutMockObject(uploadRes.StagingKey, &ObjectMeta{
		Key:         uploadRes.StagingKey,
		Size:        1024 * 1024,
		ContentType: "image/png",
		Data:        samplePNGBytes(),
	})

	// 4. Owner finalizes upload -> 200 OK
	finPayload := map[string]any{
		"upload_id": uploadRes.UploadID.String(),
	}
	finBytes, _ := json.Marshal(finPayload)
	reqFin := httptest.NewRequest(http.MethodPost, "/admin/media/finalize", bytes.NewReader(finBytes))
	reqFin.Header.Set("Content-Type", "application/json")
	reqFin.Header.Set("Authorization", "Bearer "+ownerToken)
	reqFin.Header.Set("X-Tenant-ID", tenantID.String())
	reqFin.Header.Set("X-Requested-With", "XMLHttpRequest")
	recFin := httptest.NewRecorder()
	r.ServeHTTP(recFin, reqFin)

	if recFin.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for finalize, got %d: %s", recFin.Code, recFin.Body.String())
	}

	// 5. Owner lists media -> 200 OK
	reqList := httptest.NewRequest(http.MethodGet, "/admin/media", nil)
	reqList.Header.Set("Authorization", "Bearer "+ownerToken)
	reqList.Header.Set("X-Tenant-ID", tenantID.String())
	recList := httptest.NewRecorder()
	r.ServeHTTP(recList, reqList)

	if recList.Code != http.StatusOK {
		t.Fatalf("expected 200 OK for list media, got %d", recList.Code)
	}

	var listRes MediaListOutput
	_ = json.Unmarshal(recList.Body.Bytes(), &listRes)
	if len(listRes.Items) != 1 {
		t.Errorf("expected 1 media item, got %d", len(listRes.Items))
	}
	if listRes.QuotaUsedBytes != 1024*1024 {
		t.Errorf("expected 1048576 used bytes, got %d", listRes.QuotaUsedBytes)
	}
}

// PSY-3.6: Test rejection of playlists (m3u8, mpd, pls) and incompatible video/audio containers
func TestPlaylistAndIncompatibleContainerRejection(t *testing.T) {
	tests := []struct {
		name         string
		accessClass  string
		originalName string
		mimeType     string
		sizeBytes    int64
		wantErr      error
	}{
		{
			name:         "Reject HLS m3u8 playlist extension",
			accessClass:  "course_private",
			originalName: "lesson_stream.m3u8",
			mimeType:     "video/mp4",
			sizeBytes:    1024 * 1024,
			wantErr:      ErrDisallowedPlaylist,
		},
		{
			name:         "Reject DASH mpd manifest",
			accessClass:  "course_private",
			originalName: "manifest.mpd",
			mimeType:     "video/mp4",
			sizeBytes:    1024 * 1024,
			wantErr:      ErrDisallowedPlaylist,
		},
		{
			name:         "Reject M3U audio playlist",
			accessClass:  "course_private",
			originalName: "playlist.m3u",
			mimeType:     "audio/mpeg",
			sizeBytes:    512 * 1024,
			wantErr:      ErrDisallowedPlaylist,
		},
		{
			name:         "Reject PLS audio playlist",
			accessClass:  "course_private",
			originalName: "radio.pls",
			mimeType:     "audio/mpeg",
			sizeBytes:    512 * 1024,
			wantErr:      ErrDisallowedPlaylist,
		},
		{
			name:         "Reject Transport Stream segment",
			accessClass:  "course_private",
			originalName: "segment_001.ts",
			mimeType:     "video/mp4",
			sizeBytes:    1024 * 1024,
			wantErr:      ErrDisallowedPlaylist,
		},
		{
			name:         "Reject playlist mime type x-mpegurl",
			accessClass:  "course_private",
			originalName: "stream.bin",
			mimeType:     "application/x-mpegURL",
			sizeBytes:    1024 * 1024,
			wantErr:      ErrDisallowedPlaylist,
		},
		{
			name:         "Reject playlist mime type vnd.apple.mpegurl",
			accessClass:  "course_private",
			originalName: "stream.bin",
			mimeType:     "application/vnd.apple.mpegurl",
			sizeBytes:    1024 * 1024,
			wantErr:      ErrDisallowedPlaylist,
		},
		{
			name:         "Reject incompatible MKV video container",
			accessClass:  "course_private",
			originalName: "recorded_session.mkv",
			mimeType:     "video/mp4",
			sizeBytes:    50 * 1024 * 1024,
			wantErr:      ErrIncompatibleMediaContainer,
		},
		{
			name:         "Reject incompatible AVI video container",
			accessClass:  "course_private",
			originalName: "lecture.avi",
			mimeType:     "video/mp4",
			sizeBytes:    50 * 1024 * 1024,
			wantErr:      ErrIncompatibleMediaContainer,
		},
		{
			name:         "Reject incompatible FLV video container",
			accessClass:  "course_private",
			originalName: "video.flv",
			mimeType:     "video/mp4",
			sizeBytes:    20 * 1024 * 1024,
			wantErr:      ErrIncompatibleMediaContainer,
		},
		{
			name:         "Reject incompatible WMV video container",
			accessClass:  "course_private",
			originalName: "clip.wmv",
			mimeType:     "video/mp4",
			sizeBytes:    20 * 1024 * 1024,
			wantErr:      ErrIncompatibleMediaContainer,
		},
		{
			name:         "Reject incompatible WAV audio container (only MP3 allowed)",
			accessClass:  "course_private",
			originalName: "voice_note.wav",
			mimeType:     "audio/mpeg",
			sizeBytes:    10 * 1024 * 1024,
			wantErr:      ErrIncompatibleMediaContainer,
		},
		{
			name:         "Reject incompatible OGG audio container",
			accessClass:  "course_private",
			originalName: "audio.ogg",
			mimeType:     "audio/mpeg",
			sizeBytes:    10 * 1024 * 1024,
			wantErr:      ErrIncompatibleMediaContainer,
		},
		{
			name:         "Reject executable extension",
			accessClass:  "public",
			originalName: "malicious.exe",
			mimeType:     "image/png",
			sizeBytes:    1024,
			wantErr:      ErrInvalidMimeType,
		},
		{
			name:         "Accept valid MP4 video for course",
			accessClass:  "course_private",
			originalName: "session_01_cbt.mp4",
			mimeType:     "video/mp4",
			sizeBytes:    150 * 1024 * 1024,
			wantErr:      nil,
		},
		{
			name:         "Accept valid MP3 audio for course voice",
			accessClass:  "course_private",
			originalName: "guided_meditation.mp3",
			mimeType:     "audio/mpeg",
			sizeBytes:    25 * 1024 * 1024,
			wantErr:      nil,
		},
		{
			name:         "Accept valid JPEG image for public blog",
			accessClass:  "public",
			originalName: "cover_art.jpg",
			mimeType:     "image/jpeg",
			sizeBytes:    2 * 1024 * 1024,
			wantErr:      nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := ValidateMediaFile(tt.accessClass, tt.originalName, tt.mimeType, tt.sizeBytes)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected error %v, got %v", tt.wantErr, err)
			}
		})
	}
}

// PSY-3.6: Test HTTP Range request handling and seek support on target bucket storage
func TestPresignedGetURL_RangeAndSeekSupport(t *testing.T) {
	// 1. Verify S3StorageProvider sets SignedHeaders to 'host' only
	// (so that browser Range headers during seeking do not invalidate AWS SigV4)
	s3Provider := NewS3StorageProvider(S3Config{
		Endpoint:        "https://s3.ir-tbz-sh1.arvanstorage.ir",
		Bucket:          "psychology-media",
		Region:          "ir-tbz-sh1",
		AccessKeyID:     "test-access-key",
		SecretAccessKey: "test-secret-key",
	})

	presignedURL, err := s3Provider.PresignGetURL(context.Background(), "assets/tenant1/lesson.mp4", 300*time.Second)
	if err != nil {
		t.Fatalf("PresignGetURL failed: %v", err)
	}

	parsed, err := url.Parse(presignedURL)
	if err != nil {
		t.Fatalf("failed to parse presigned url: %v", err)
	}

	signedHeaders := parsed.Query().Get("X-Amz-SignedHeaders")
	if signedHeaders != "host" {
		t.Fatalf("expected X-Amz-SignedHeaders='host', got '%s'", signedHeaders)
	}

	// 2. Simulate S3 target bucket handling Range requests (as in Parspack / S3 bucket)
	const totalSize = 100000 // 100 KB test media content
	fileData := make([]byte, totalSize)
	for i := range fileData {
		fileData[i] = byte(i % 256)
	}

	// Create a mock S3 server that implements standard RFC 7233 HTTP Range requests
	s3Server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Type", "video/mp4")

		rangeHeader := r.Header.Get("Range")
		if rangeHeader == "" {
			// Full content request
			w.Header().Set("Content-Length", strconv.Itoa(totalSize))
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(fileData)
			return
		}

		// Parse Range: bytes=start-end
		if !strings.HasPrefix(rangeHeader, "bytes=") {
			http.Error(w, "invalid range", http.StatusBadRequest)
			return
		}

		rangeSpec := strings.TrimPrefix(rangeHeader, "bytes=")
		parts := strings.Split(rangeSpec, "-")
		if len(parts) != 2 {
			http.Error(w, "invalid range", http.StatusBadRequest)
			return
		}

		start, err := strconv.ParseInt(parts[0], 10, 64)
		if err != nil || start < 0 || start >= totalSize {
			w.Header().Set("Content-Range", fmt.Sprintf("bytes */%d", totalSize))
			w.WriteHeader(http.StatusRequestedRangeNotSatisfiable)
			return
		}

		end := int64(totalSize - 1)
		if parts[1] != "" {
			parsedEnd, err := strconv.ParseInt(parts[1], 10, 64)
			if err == nil && parsedEnd >= start && parsedEnd < totalSize {
				end = parsedEnd
			}
		}

		contentLength := end - start + 1
		w.Header().Set("Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, totalSize))
		w.Header().Set("Content-Length", strconv.FormatInt(contentLength, 10))
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write(fileData[start : end+1])
	}))
	defer s3Server.Close()

	// Test A: Full request without Range
	resFull, err := http.Get(s3Server.URL + "/assets/test.mp4")
	if err != nil {
		t.Fatalf("full request failed: %v", err)
	}
	defer resFull.Body.Close()
	if resFull.StatusCode != http.StatusOK {
		t.Errorf("expected 200 OK for full request, got %d", resFull.StatusCode)
	}
	if resFull.Header.Get("Accept-Ranges") != "bytes" {
		t.Errorf("expected Accept-Ranges: bytes, got %s", resFull.Header.Get("Accept-Ranges"))
	}

	// Test B: Initial mobile playback chunk (Range: bytes=0-1023)
	reqChunk, _ := http.NewRequest(http.MethodGet, s3Server.URL+"/assets/test.mp4", nil)
	reqChunk.Header.Set("Range", "bytes=0-1023")
	resChunk, err := http.DefaultClient.Do(reqChunk)
	if err != nil {
		t.Fatalf("chunk request failed: %v", err)
	}
	defer resChunk.Body.Close()

	if resChunk.StatusCode != http.StatusPartialContent {
		t.Fatalf("expected 206 Partial Content, got %d", resChunk.StatusCode)
	}
	if resChunk.Header.Get("Content-Range") != "bytes 0-1023/100000" {
		t.Errorf("expected Content-Range 'bytes 0-1023/100000', got '%s'", resChunk.Header.Get("Content-Range"))
	}
	bodyChunk := make([]byte, 1024)
	n, _ := resChunk.Body.Read(bodyChunk)
	if n != 1024 {
		t.Errorf("expected 1024 bytes read, got %d", n)
	}

	// Test C: Seek request (Range: bytes=50000-74999) - user seeks to 50%
	reqSeek, _ := http.NewRequest(http.MethodGet, s3Server.URL+"/assets/test.mp4", nil)
	reqSeek.Header.Set("Range", "bytes=50000-74999")
	resSeek, err := http.DefaultClient.Do(reqSeek)
	if err != nil {
		t.Fatalf("seek request failed: %v", err)
	}
	defer resSeek.Body.Close()

	if resSeek.StatusCode != http.StatusPartialContent {
		t.Fatalf("expected 206 Partial Content on seek, got %d", resSeek.StatusCode)
	}
	if resSeek.Header.Get("Content-Range") != "bytes 50000-74999/100000" {
		t.Errorf("expected Content-Range 'bytes 50000-74999/100000', got '%s'", resSeek.Header.Get("Content-Range"))
	}
	if resSeek.Header.Get("Content-Length") != "25000" {
		t.Errorf("expected Content-Length '25000', got '%s'", resSeek.Header.Get("Content-Length"))
	}

	// Test D: Invalid Range beyond file bounds -> 416 Range Not Satisfiable
	reqInvalid, _ := http.NewRequest(http.MethodGet, s3Server.URL+"/assets/test.mp4", nil)
	reqInvalid.Header.Set("Range", "bytes=200000-300000")
	resInvalid, err := http.DefaultClient.Do(reqInvalid)
	if err != nil {
		t.Fatalf("invalid range request failed: %v", err)
	}
	defer resInvalid.Body.Close()

	if resInvalid.StatusCode != http.StatusRequestedRangeNotSatisfiable {
		t.Fatalf("expected 416 Requested Range Not Satisfiable, got %d", resInvalid.StatusCode)
	}
}

// PSY-3.6: Test stream output includes MIME type and size bytes for mobile audio/video player mode selection
func TestMediaStreamingOutputMimeAndSize(t *testing.T) {
	db := newMockMediaQuerier()
	storage := NewMockStorageProvider()
	svc := NewService(db, storage)

	tenantID := uuid.New()
	assetID := uuid.New()
	storageKey := fmt.Sprintf("assets/%s/%s_lesson.mp3", tenantID.String(), assetID.String())

	var tid pgtype.UUID
	_ = tid.Scan(tenantID.String())
	var aid pgtype.UUID
	_ = aid.Scan(assetID.String())

	key := fmt.Sprintf("%s:%s", tenantID.String(), assetID.String())
	db.assets[key] = mediadb.MediaAsset{
		ID:               aid,
		TenantID:         tid,
		StorageKey:       storageKey,
		OriginalName:     "guided_meditation.mp3",
		MimeType:         "audio/mpeg",
		SizeBytes:        15 * 1024 * 1024,
		AccessClass:      "course_private",
		ValidationStatus: "verified",
	}

	storage.PutMockObject(storageKey, &ObjectMeta{
		Key:         storageKey,
		Size:        15 * 1024 * 1024,
		ContentType: "audio/mpeg",
	})

	out, err := svc.GetCoursePrivateStreamURL(context.Background(), tenantID, assetID)
	if err != nil {
		t.Fatalf("GetCoursePrivateStreamURL failed: %v", err)
	}

	if out.MimeType != "audio/mpeg" {
		t.Errorf("expected MimeType 'audio/mpeg', got '%s'", out.MimeType)
	}
	if out.SizeBytes != 15*1024*1024 {
		t.Errorf("expected SizeBytes 15728640, got %d", out.SizeBytes)
	}
	if out.ExpiresInSeconds != 300 {
		t.Errorf("expected ExpiresInSeconds 300, got %d", out.ExpiresInSeconds)
	}
	if !strings.Contains(out.StreamURL, "ttl=300") {
		t.Errorf("expected stream url to include ttl=300, got %s", out.StreamURL)
	}
}

func samplePNGBytes() []byte {
	return append([]byte{0x89, 0x50, 0x4E, 0x47, 0x0D, 0x0A, 0x1A, 0x0A}, bytes.Repeat([]byte{0x00}, 64)...)
}

func sampleJPEGBytes() []byte {
	return append([]byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 'J', 'F', 'I', 'F', 0x00}, bytes.Repeat([]byte{0x11}, 64)...)
}

func sampleWebPBytes() []byte {
	return append([]byte{'R', 'I', 'F', 'F', 0x40, 0x00, 0x00, 0x00, 'W', 'E', 'B', 'P', 'V', 'P', '8', ' '}, bytes.Repeat([]byte{0x22}, 56)...)
}

func sampleMP3ID3Bytes() []byte {
	return append([]byte{'I', 'D', '3', 0x04, 0x00, 0x00, 0x00, 0x00, 0x00, 0x10}, bytes.Repeat([]byte{0x33}, 64)...)
}

func sampleMP3RawFrameBytes() []byte {
	return append([]byte{0xFF, 0xFB, 0x90, 0x64}, bytes.Repeat([]byte{0x44}, 64)...)
}

func sampleMP4Bytes(brand string) []byte {
	b := []byte{
		0x00, 0x00, 0x00, 0x18,
		'f', 't', 'y', 'p',
		brand[0], brand[1], brand[2], brand[3],
		0x00, 0x00, 0x02, 0x00,
		'i', 's', 'o', 'm',
		'm', 'p', '4', '2',
	}
	return append(b, bytes.Repeat([]byte{0x55}, 64)...)
}

func TestP4T02_PresignPutURL_BindsContentTypeAndLength(t *testing.T) {
	var mu sync.Mutex
	objects := make(map[string]struct {
		body        []byte
		contentType string
	})

	const bucket = "psychology-media"
	const accessKey = "test-access-key"
	const secretKey = "test-secret-key"
	const region = "ir-tbz-sh1"

	s3Server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		prefix := "/" + bucket + "/"
		if !strings.HasPrefix(r.URL.Path, prefix) {
			http.Error(w, "invalid bucket", http.StatusNotFound)
			return
		}
		key := strings.TrimPrefix(r.URL.Path, prefix)

		switch r.Method {
		case http.MethodPut:
			if copySrc := r.Header.Get("x-amz-copy-source"); copySrc != "" {
				srcKey := strings.TrimPrefix(copySrc, prefix)
				mu.Lock()
				src, ok := objects[srcKey]
				if ok {
					objects[key] = src
				}
				mu.Unlock()
				if !ok {
					http.NotFound(w, r)
					return
				}
				w.WriteHeader(http.StatusOK)
				return
			}

			q := r.URL.Query()
			if q.Get("X-Amz-SignedHeaders") != "content-length;content-type;host" {
				http.Error(w, "presigned PUT must bind content-length, content-type, and host", http.StatusForbidden)
				return
			}
			body, _ := io.ReadAll(r.Body)
			if r.ContentLength <= 0 || int64(len(body)) != r.ContentLength {
				http.Error(w, "content-length mismatch", http.StatusBadRequest)
				return
			}
			// Recompute expected signature with the actual incoming Content-Length, Content-Type, and Host.
			amzDate := q.Get("X-Amz-Date")
			if len(amzDate) < 8 {
				http.Error(w, "missing date", http.StatusForbidden)
				return
			}
			dateStamp := amzDate[:8]
			credScope := fmt.Sprintf("%s/%s/s3/aws4_request", dateStamp, region)
			signedCopy := url.Values{}
			for k, v := range q {
				if k != "X-Amz-Signature" {
					signedCopy[k] = v
				}
			}
			canonicalHeaders := fmt.Sprintf("content-length:%d\ncontent-type:%s\nhost:%s\n",
				r.ContentLength, strings.ToLower(strings.TrimSpace(r.Header.Get("Content-Type"))), r.Host)
			canonicalRequest := fmt.Sprintf("PUT\n%s\n%s\n%s\n%s\nUNSIGNED-PAYLOAD",
				r.URL.EscapedPath(), signedCopy.Encode(), canonicalHeaders, "content-length;content-type;host")
			stringToSign := fmt.Sprintf("AWS4-HMAC-SHA256\n%s\n%s\n%s",
				amzDate, credScope, sha256Hex([]byte(canonicalRequest)))
			expectedSig := fmt.Sprintf("%x", hmacSHA256(getSignatureKey(secretKey, dateStamp, region, "s3"), []byte(stringToSign)))
			if q.Get("X-Amz-Signature") != expectedSig {
				http.Error(w, "SignatureDoesNotMatch", http.StatusForbidden)
				return
			}

			mu.Lock()
			objects[key] = struct {
				body        []byte
				contentType string
			}{body: body, contentType: r.Header.Get("Content-Type")}
			mu.Unlock()
			w.WriteHeader(http.StatusOK)

		case http.MethodHead:
			mu.Lock()
			obj, ok := objects[key]
			mu.Unlock()
			if !ok {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", obj.contentType)
			w.Header().Set("Content-Length", strconv.Itoa(len(obj.body)))
			w.WriteHeader(http.StatusOK)

		case http.MethodGet:
			mu.Lock()
			obj, ok := objects[key]
			mu.Unlock()
			if !ok {
				http.NotFound(w, r)
				return
			}
			rangeHeader := r.Header.Get("Range")
			if strings.HasPrefix(rangeHeader, "bytes=0-") {
				endStr := strings.TrimPrefix(rangeHeader, "bytes=0-")
				end, _ := strconv.Atoi(endStr)
				if end >= len(obj.body) {
					end = len(obj.body) - 1
				}
				slice := obj.body[:end+1]
				w.Header().Set("Content-Range", fmt.Sprintf("bytes 0-%d/%d", end, len(obj.body)))
				w.Header().Set("Content-Length", strconv.Itoa(len(slice)))
				w.WriteHeader(http.StatusPartialContent)
				_, _ = w.Write(slice)
				return
			}
			w.Header().Set("Content-Length", strconv.Itoa(len(obj.body)))
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(obj.body)

		case http.MethodDelete:
			mu.Lock()
			delete(objects, key)
			mu.Unlock()
			w.WriteHeader(http.StatusNoContent)
		}
	}))
	defer s3Server.Close()

	s3Provider := NewS3StorageProvider(S3Config{
		Endpoint:        s3Server.URL,
		Bucket:          bucket,
		Region:          region,
		AccessKeyID:     accessKey,
		SecretAccessKey: secretKey,
	})

	png := samplePNGBytes()
	presignedURL, err := s3Provider.PresignPutURL(context.Background(), "staging/t1/img.png", "image/png", int64(len(png)), StagingTTL)
	if err != nil {
		t.Fatalf("PresignPutURL failed: %v", err)
	}

	// 1. Mismatched Content-Type must be rejected by S3 signature check (403)
	badTypeReq, _ := http.NewRequest(http.MethodPut, presignedURL, bytes.NewReader(png))
	badTypeReq.Header.Set("Content-Type", "text/html")
	badTypeResp, err := http.DefaultClient.Do(badTypeReq)
	if err != nil {
		t.Fatalf("bad type PUT failed: %v", err)
	}
	badTypeResp.Body.Close()
	if badTypeResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for mismatched Content-Type on presigned PUT, got %d", badTypeResp.StatusCode)
	}

	// 2. Mismatched Content-Length must be rejected by S3 signature check (403)
	badLenReq, _ := http.NewRequest(http.MethodPut, presignedURL, bytes.NewReader(append(png, 0x01, 0x02)))
	badLenReq.Header.Set("Content-Type", "image/png")
	badLenResp, err := http.DefaultClient.Do(badLenReq)
	if err != nil {
		t.Fatalf("bad length PUT failed: %v", err)
	}
	badLenResp.Body.Close()
	if badLenResp.StatusCode != http.StatusForbidden {
		t.Fatalf("expected 403 for mismatched Content-Length on presigned PUT, got %d", badLenResp.StatusCode)
	}

	// 3. Exact matching Content-Type and Content-Length succeeds and can be finalized end-to-end
	okReq, _ := http.NewRequest(http.MethodPut, presignedURL, bytes.NewReader(png))
	okReq.Header.Set("Content-Type", "image/png")
	okResp, err := http.DefaultClient.Do(okReq)
	if err != nil {
		t.Fatalf("valid PUT failed: %v", err)
	}
	okResp.Body.Close()
	if okResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 for valid presigned PUT, got %d", okResp.StatusCode)
	}

	db := newMockMediaQuerier()
	svc := NewService(db, s3Provider)
	tenantID := uuid.New()
	userID := uuid.New()

	up, err := svc.RequestStagingUpload(context.Background(), tenantID, userID, RequestUploadInput{
		OriginalName: "avatar.png",
		MimeType:     "image/png",
		SizeBytes:    int64(len(png)),
		AccessClass:  "public",
	})
	if err != nil {
		t.Fatalf("RequestStagingUpload failed: %v", err)
	}
	putReq, _ := http.NewRequest(http.MethodPut, up.UploadURL, bytes.NewReader(png))
	putReq.Header.Set("Content-Type", "image/png")
	putResp, err := http.DefaultClient.Do(putReq)
	if err != nil {
		t.Fatalf("PUT to UploadURL failed: %v", err)
	}
	putResp.Body.Close()
	if putResp.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 on UploadURL PUT, got %d", putResp.StatusCode)
	}

	asset, err := svc.FinalizeUpload(context.Background(), tenantID, userID, FinalizeUploadInput{UploadID: up.UploadID})
	if err != nil {
		t.Fatalf("FinalizeUpload via S3 failed: %v", err)
	}
	if asset.MimeType != "image/png" || asset.SizeBytes != int64(len(png)) {
		t.Fatalf("unexpected finalized asset metadata: %+v", asset)
	}
}

func TestP4T02_FinalizeValidation_ActualContentAndObservedMetadata(t *testing.T) {
	ctx := context.Background()
	tenantA := uuid.New()
	tenantB := uuid.New()
	userA := uuid.New()
	userB := uuid.New()

	t.Run("validates all supported formats from bounded header bytes", func(t *testing.T) {
		cases := []struct {
			name        string
			accessClass string
			fileName    string
			mime        string
			payload     []byte
		}{
			{"jpeg", "public", "p.jpg", "image/jpeg", sampleJPEGBytes()},
			{"png", "public", "p.png", "image/png", samplePNGBytes()},
			{"webp", "public", "p.webp", "image/webp", sampleWebPBytes()},
			{"mp3 id3", "public", "a.mp3", "audio/mpeg", sampleMP3ID3Bytes()},
			{"mp3 raw frame", "course_private", "l.mp3", "audio/mpeg", sampleMP3RawFrameBytes()},
			{"mp4 isom", "course_private", "v.mp4", "video/mp4", sampleMP4Bytes("isom")},
			{"mp4 mp42", "public", "v.mp4", "video/mp4", sampleMP4Bytes("mp42")},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				db := newMockMediaQuerier()
				storage := NewMockStorageProvider()
				svc := NewService(db, storage)

				up, err := svc.RequestStagingUpload(ctx, tenantA, userA, RequestUploadInput{
					OriginalName: tc.fileName,
					MimeType:     tc.mime,
					SizeBytes:    int64(len(tc.payload)),
					AccessClass:  tc.accessClass,
				})
				if err != nil {
					t.Fatalf("RequestStagingUpload: %v", err)
				}
				storage.PutMockObject(up.StagingKey, &ObjectMeta{
					Key:         up.StagingKey,
					Size:        int64(len(tc.payload)),
					ContentType: tc.mime,
					Data:        tc.payload,
				})

				asset, err := svc.FinalizeUpload(ctx, tenantA, userA, FinalizeUploadInput{UploadID: up.UploadID})
				if err != nil {
					t.Fatalf("FinalizeUpload: %v", err)
				}
				if asset.MimeType != tc.mime {
					t.Fatalf("expected observed mime %s, got %s", tc.mime, asset.MimeType)
				}
			})
		}
	})

	t.Run("innocuous inconsistent metadata persists observed mime and actual size", func(t *testing.T) {
		db := newMockMediaQuerier()
		storage := NewMockStorageProvider()
		svc := NewService(db, storage)

		actualPNG := samplePNGBytes()
		up, err := svc.RequestStagingUpload(ctx, tenantA, userA, RequestUploadInput{
			OriginalName: "cover.jpg",
			MimeType:     "image/jpeg",
			SizeBytes:    int64(len(actualPNG)) + 512,
			AccessClass:  "public",
		})
		if err != nil {
			t.Fatalf("RequestStagingUpload: %v", err)
		}
		// Storage reports generic octet-stream and actual size is smaller than reserved, while bytes are valid PNG.
		storage.PutMockObject(up.StagingKey, &ObjectMeta{
			Key:         up.StagingKey,
			Size:        int64(len(actualPNG)),
			ContentType: "application/octet-stream",
			Data:        actualPNG,
		})

		asset, err := svc.FinalizeUpload(ctx, tenantA, userA, FinalizeUploadInput{UploadID: up.UploadID})
		if err != nil {
			t.Fatalf("FinalizeUpload should accept innocuous inconsistent image metadata, got: %v", err)
		}
		if asset.MimeType != "image/png" {
			t.Fatalf("expected persisted observed mime 'image/png', got %q", asset.MimeType)
		}
		if asset.SizeBytes != int64(len(actualPNG)) {
			t.Fatalf("expected persisted actual size %d, got %d", len(actualPNG), asset.SizeBytes)
		}
		persisted, err := db.GetMediaAssetByID(ctx, mediadb.GetMediaAssetByIDParams{
			TenantID: toPgUUID(tenantA),
			ID:       toPgUUID(asset.ID),
		})
		if err != nil {
			t.Fatalf("GetMediaAssetByID: %v", err)
		}
		if persisted.MimeType != "image/png" || persisted.SizeBytes != int64(len(actualPNG)) {
			t.Fatalf("persisted DB row mismatch: %+v", persisted)
		}
	})

	t.Run("rejects spoofed payloads, incompatible containers, oversize, and foreign staging IDs", func(t *testing.T) {
		db := newMockMediaQuerier()
		storage := NewMockStorageProvider()
		svc := NewService(db, storage)

		badPayloads := []struct {
			name        string
			accessClass string
			fileName    string
			mime        string
			headType    string
			size        int64
			payload     []byte
			wantErr     error
		}{
			{
				name: "html disguised as png", accessClass: "public", fileName: "x.png", mime: "image/png",
				headType: "image/png", payload: []byte("<html><script>alert(1)</script></html>"), wantErr: ErrInvalidMimeType,
			},
			{
				name: "svg disguised as png", accessClass: "public", fileName: "x.png", mime: "image/png",
				headType: "image/png", payload: []byte(`<svg xmlns="http://www.w3.org/2000/svg"></svg>`), wantErr: ErrInvalidMimeType,
			},
			{
				name: "mkv disguised as mp4", accessClass: "course_private", fileName: "v.mp4", mime: "video/mp4",
				headType: "video/mp4", payload: append([]byte{0x1A, 0x45, 0xDF, 0xA3}, bytes.Repeat([]byte{0x00}, 60)...), wantErr: ErrIncompatibleMediaContainer,
			},
			{
				name: "quicktime mov disguised as mp4", accessClass: "course_private", fileName: "v.mp4", mime: "video/mp4",
				headType: "video/mp4", payload: sampleMP4Bytes("qt  "), wantErr: ErrIncompatibleMediaContainer,
			},
			{
				name: "avi disguised as mp4", accessClass: "public", fileName: "v.mp4", mime: "video/mp4",
				headType: "video/mp4", payload: append([]byte("RIFF\x20\x00\x00\x00AVI "), bytes.Repeat([]byte{0x00}, 52)...), wantErr: ErrIncompatibleMediaContainer,
			},
			{
				name: "hls m3u8 playlist disguised as mp4", accessClass: "course_private", fileName: "v.mp4", mime: "video/mp4",
				headType: "video/mp4", payload: []byte("#EXTM3U\n#EXT-X-TARGETDURATION:10\n"), wantErr: ErrDisallowedPlaylist,
			},
			{
				name: "dash mpd disguised as mp4", accessClass: "course_private", fileName: "v.mp4", mime: "video/mp4",
				headType: "video/mp4", payload: []byte(`<?xml version="1.0"?><MPD></MPD>`), wantErr: ErrDisallowedPlaylist,
			},
			{
				name: "mp3 uploaded to video reservation", accessClass: "course_private", fileName: "v.mp4", mime: "video/mp4",
				headType: "audio/mpeg", payload: sampleMP3ID3Bytes(), wantErr: ErrStorageMimeMismatch,
			},
			{
				name: "dangerous head content-type on valid png", accessClass: "public", fileName: "x.png", mime: "image/png",
				headType: "text/html", payload: samplePNGBytes(), wantErr: ErrStorageMimeMismatch,
			},
			{
				name: "oversize object exceeding reservation", accessClass: "public", fileName: "x.png", mime: "image/png",
				headType: "image/png", size: 128, payload: samplePNGBytes(), wantErr: ErrStorageSizeMismatch,
			},
		}

		for _, tc := range badPayloads {
			t.Run(tc.name, func(t *testing.T) {
				up, err := svc.RequestStagingUpload(ctx, tenantA, userA, RequestUploadInput{
					OriginalName: tc.fileName,
					MimeType:     tc.mime,
					SizeBytes:    int64(len(tc.payload)),
					AccessClass:  tc.accessClass,
				})
				if err != nil {
					t.Fatalf("RequestStagingUpload: %v", err)
				}
				actualSize := tc.size
				if actualSize == 0 {
					actualSize = int64(len(tc.payload))
				}
				storage.PutMockObject(up.StagingKey, &ObjectMeta{
					Key:         up.StagingKey,
					Size:        actualSize,
					ContentType: tc.headType,
					Data:        tc.payload,
				})
				_, err = svc.FinalizeUpload(ctx, tenantA, userA, FinalizeUploadInput{UploadID: up.UploadID})
				if !errors.Is(err, tc.wantErr) {
					t.Fatalf("expected error %v, got %v", tc.wantErr, err)
				}
			})
		}

		// Another tenant's staging ID must fail with ErrUploadNotFound
		upB, err := svc.RequestStagingUpload(ctx, tenantB, userB, RequestUploadInput{
			OriginalName: "b.png",
			MimeType:     "image/png",
			SizeBytes:    int64(len(samplePNGBytes())),
			AccessClass:  "public",
		})
		if err != nil {
			t.Fatalf("tenantB RequestStagingUpload: %v", err)
		}
		storage.PutMockObject(upB.StagingKey, &ObjectMeta{
			Key:         upB.StagingKey,
			Size:        int64(len(samplePNGBytes())),
			ContentType: "image/png",
			Data:        samplePNGBytes(),
		})
		if _, err := svc.FinalizeUpload(ctx, tenantA, userA, FinalizeUploadInput{UploadID: upB.UploadID}); !errors.Is(err, ErrUploadNotFound) {
			t.Fatalf("expected ErrUploadNotFound for foreign staging ID, got %v", err)
		}
	})

	t.Run("ReadObjectPrefix bounds bytes read even when S3 ignores Range", func(t *testing.T) {
		oversizedBody := append(samplePNGBytes(), bytes.Repeat([]byte{0xAA}, 32*1024)...)
		server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.Header.Get("Range") != fmt.Sprintf("bytes=0-%d", HeaderInspectBytes-1) {
				t.Errorf("unexpected Range header: %q", r.Header.Get("Range"))
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(oversizedBody)
		}))
		defer server.Close()

		p := NewS3StorageProvider(S3Config{
			Endpoint:        server.URL,
			Bucket:          "psychology-media",
			Region:          "ir-tbz-sh1",
			AccessKeyID:     "k",
			SecretAccessKey: "s",
		})
		prefix, err := p.ReadObjectPrefix(ctx, "staging/t/big.png", HeaderInspectBytes)
		if err != nil {
			t.Fatalf("ReadObjectPrefix failed: %v", err)
		}
		if int64(len(prefix)) != HeaderInspectBytes {
			t.Fatalf("expected bounded prefix of %d bytes, got %d", HeaderInspectBytes, len(prefix))
		}
	})

	t.Run("HTTP finalize maps missing staging object and validation rejections to 400", func(t *testing.T) {
		db := newMockMediaQuerier()
		storage := NewMockStorageProvider()
		svc := NewService(db, storage)
		authQ := newMockAuthQuerier()
		authSvc := auth.NewService(authQ)

		token := "session_p4t02_owner"
		authQ.sessions[auth.HashToken(token)] = authdb.PanelSession{
			UserID: toPgUUID(userA), TokenHash: auth.HashToken(token),
			ExpiresAt: pgtype.Timestamptz{Time: time.Now().UTC().Add(time.Hour), Valid: true},
		}
		authQ.users[userA.String()] = authdb.PanelIdentity{
			ID: toPgUUID(userA), FullName: "Owner", Email: "o@c.ir", Status: "active",
		}
		authQ.memberships[userA.String()+":"+tenantA.String()] = authdb.Membership{
			TenantID: toPgUUID(tenantA), UserID: toPgUUID(userA), Role: "owner",
		}

		handler := NewHandler(svc, nil, authSvc)
		r := chi.NewRouter()
		handler.MountRoutes(r)

		up, err := svc.RequestStagingUpload(ctx, tenantA, userA, RequestUploadInput{
			OriginalName: "clip.mp4", MimeType: "video/mp4", SizeBytes: 1024, AccessClass: "course_private",
		})
		if err != nil {
			t.Fatalf("RequestStagingUpload: %v", err)
		}

		postFinalize := func(uploadID uuid.UUID) *httptest.ResponseRecorder {
			body, _ := json.Marshal(map[string]any{"upload_id": uploadID.String()})
			req := httptest.NewRequest(http.MethodPost, "/admin/media/finalize", bytes.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer "+token)
			req.Header.Set("X-Tenant-ID", tenantA.String())
			req.Header.Set("X-Requested-With", "XMLHttpRequest")
			rec := httptest.NewRecorder()
			r.ServeHTTP(rec, req)
			return rec
		}

		// Missing staging object -> 400 STAGING_OBJECT_NOT_FOUND
		if rec := postFinalize(up.UploadID); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "STAGING_OBJECT_NOT_FOUND") {
			t.Fatalf("expected 400 STAGING_OBJECT_NOT_FOUND, got %d: %s", rec.Code, rec.Body.String())
		}

		// Disguised MKV -> 400 INCOMPATIBLE_MEDIA_CONTAINER
		storage.PutMockObject(up.StagingKey, &ObjectMeta{
			Key: up.StagingKey, Size: 64, ContentType: "video/mp4",
			Data: append([]byte{0x1A, 0x45, 0xDF, 0xA3}, bytes.Repeat([]byte{0x00}, 60)...),
		})
		if rec := postFinalize(up.UploadID); rec.Code != http.StatusBadRequest || !strings.Contains(rec.Body.String(), "INCOMPATIBLE_MEDIA_CONTAINER") {
			t.Fatalf("expected 400 INCOMPATIBLE_MEDIA_CONTAINER, got %d: %s", rec.Code, rec.Body.String())
		}
	})
}

type faultStorageProvider struct {
	*MockStorageProvider
	mu            sync.Mutex
	onCopy        func(srcKey, dstKey string) error
	onDelete      func(key string) error
	copyCalls     int
	copyDstKeys   []string
	deleteTargets []string
}

func newFaultStorageProvider() *faultStorageProvider {
	return &faultStorageProvider{MockStorageProvider: NewMockStorageProvider()}
}

func (f *faultStorageProvider) CopyObject(ctx context.Context, srcKey, dstKey string) error {
	f.mu.Lock()
	f.copyCalls++
	f.copyDstKeys = append(f.copyDstKeys, dstKey)
	hook := f.onCopy
	f.mu.Unlock()
	if hook != nil {
		if err := hook(srcKey, dstKey); err != nil {
			return err
		}
	}
	return f.MockStorageProvider.CopyObject(ctx, srcKey, dstKey)
}

func (f *faultStorageProvider) DeleteObject(ctx context.Context, key string) error {
	f.mu.Lock()
	f.deleteTargets = append(f.deleteTargets, key)
	hook := f.onDelete
	f.mu.Unlock()
	if hook != nil {
		if err := hook(key); err != nil {
			return err
		}
	}
	return f.MockStorageProvider.DeleteObject(ctx, key)
}

type faultMediaQuerier struct {
	*mockMediaQuerier
	mu                   sync.Mutex
	failCreateAssetOnce  bool
	createAssetCallCount int
	lastClaimToken       pgtype.UUID
}

func (f *faultMediaQuerier) ClaimMediaUploadForFinalization(ctx context.Context, arg mediadb.ClaimMediaUploadForFinalizationParams) (mediadb.MediaUpload, error) {
	f.mu.Lock()
	f.lastClaimToken = arg.ClaimToken
	f.mu.Unlock()
	return f.mockMediaQuerier.ClaimMediaUploadForFinalization(ctx, arg)
}

func (f *faultMediaQuerier) CreateMediaAsset(ctx context.Context, arg mediadb.CreateMediaAssetParams) (mediadb.MediaAsset, error) {
	f.mu.Lock()
	f.createAssetCallCount++
	shouldFail := f.failCreateAssetOnce
	f.failCreateAssetOnce = false
	f.mu.Unlock()
	if shouldFail {
		return mediadb.MediaAsset{}, errors.New("injected DB failure after copy")
	}
	return f.mockMediaQuerier.CreateMediaAsset(ctx, arg)
}

func (f *faultMediaQuerier) CreateMediaAssetWithID(ctx context.Context, arg mediadb.CreateMediaAssetWithIDParams) (mediadb.MediaAsset, error) {
	f.mu.Lock()
	f.createAssetCallCount++
	shouldFail := f.failCreateAssetOnce
	f.failCreateAssetOnce = false
	f.mu.Unlock()
	if shouldFail {
		// Simulate PostgreSQL transaction rollback of MarkMediaUploadCompleted when asset insert fails.
		f.mockMediaQuerier.mu.Lock()
		for k, u := range f.mockMediaQuerier.uploads {
			if fromPgUUID(u.TenantID) == fromPgUUID(arg.TenantID) && fromPgUUID(u.FinalAssetID) == fromPgUUID(arg.ID) {
				u.Status = "finalizing"
				if f.lastClaimToken.Valid {
					u.ClaimToken = f.lastClaimToken
					u.ClaimExpiresAt = pgtype.Timestamptz{Time: time.Now().UTC().Add(FinalizationClaimTTL), Valid: true}
				}
				f.mockMediaQuerier.uploads[k] = u
			}
		}
		f.mockMediaQuerier.mu.Unlock()
		return mediadb.MediaAsset{}, errors.New("injected DB failure after copy")
	}
	return f.mockMediaQuerier.CreateMediaAssetWithID(ctx, arg)
}

func TestP4T04_RecoverableFinalizationAndCleanup(t *testing.T) {
	ctx := context.Background()
	tenantID := uuid.New()
	userID := uuid.New()

	t.Run("duplicate finalization returns existing verified asset without copying again", func(t *testing.T) {
		db := newMockMediaQuerier()
		storage := newFaultStorageProvider()
		svc := NewService(db, storage)

		up, err := svc.RequestStagingUpload(ctx, tenantID, userID, RequestUploadInput{
			OriginalName: "course-clip.mp4",
			MimeType:     "video/mp4",
			SizeBytes:    256,
			AccessClass:  "course_private",
		})
		if err != nil {
			t.Fatalf("RequestStagingUpload: %v", err)
		}
		payload := sampleMP4Bytes("isom")
		storage.PutMockObject(up.StagingKey, &ObjectMeta{
			Key: up.StagingKey, Size: int64(len(payload)), ContentType: "video/mp4", Data: payload,
		})

		first, err := svc.FinalizeUpload(ctx, tenantID, userID, FinalizeUploadInput{UploadID: up.UploadID})
		if err != nil {
			t.Fatalf("first FinalizeUpload: %v", err)
		}
		second, err := svc.FinalizeUpload(ctx, tenantID, userID, FinalizeUploadInput{UploadID: up.UploadID})
		if err != nil {
			t.Fatalf("repeat FinalizeUpload should return existing asset, got: %v", err)
		}
		if second.ID != first.ID || second.StorageKey != first.StorageKey || second.MimeType != first.MimeType || second.SizeBytes != first.SizeBytes {
			t.Fatalf("repeat FinalizeUpload mismatch: first=%+v second=%+v", first, second)
		}
		if storage.copyCalls != 1 {
			t.Fatalf("expected 1 CopyObject call across duplicate finalization, got %d", storage.copyCalls)
		}
		list, err := svc.ListMedia(ctx, tenantID)
		if err != nil || len(list.Items) != 1 {
			t.Fatalf("expected exactly 1 asset in tenant list, got %+v (%v)", list, err)
		}
	})

	t.Run("repeat finalization returns persisted failure state and frees quota", func(t *testing.T) {
		db := newMockMediaQuerier()
		storage := newFaultStorageProvider()
		svc := NewService(db, storage)

		up, err := svc.RequestStagingUpload(ctx, tenantID, userID, RequestUploadInput{
			OriginalName: "bad.png",
			MimeType:     "image/png",
			SizeBytes:    128,
			AccessClass:  "public",
		})
		if err != nil {
			t.Fatalf("RequestStagingUpload: %v", err)
		}
		storage.PutMockObject(up.StagingKey, &ObjectMeta{
			Key: up.StagingKey, Size: 38, ContentType: "image/png", Data: []byte("<html><script>alert(1)</script></html>"),
		})

		if _, err := svc.FinalizeUpload(ctx, tenantID, userID, FinalizeUploadInput{UploadID: up.UploadID}); !errors.Is(err, ErrInvalidMimeType) {
			t.Fatalf("first FinalizeUpload expected ErrInvalidMimeType, got %v", err)
		}
		// Remove staging object or simulate second finalize call; persisted failure must still return ErrInvalidMimeType.
		if _, err := svc.FinalizeUpload(ctx, tenantID, userID, FinalizeUploadInput{UploadID: up.UploadID}); !errors.Is(err, ErrInvalidMimeType) {
			t.Fatalf("repeat FinalizeUpload expected persisted ErrInvalidMimeType, got %v", err)
		}
		// Quota reserved by failed upload must be released immediately.
		list, err := svc.ListMedia(ctx, tenantID)
		if err != nil || list.QuotaUsedBytes != 0 {
			t.Fatalf("expected 0 quota used after failed upload, got %d (%v)", list.QuotaUsedBytes, err)
		}
		// Cleanup must delete rejected staging object.
		purged, err := svc.PurgeExpiredUploads(ctx, 10)
		if err != nil || purged != 1 {
			t.Fatalf("expected PurgeExpiredUploads to clean 1 failed staging object, got purged=%d err=%v", purged, err)
		}
		if _, ok := storage.GetMockObject(up.StagingKey); ok {
			t.Fatalf("expected rejected staging object %s to be deleted", up.StagingKey)
		}
	})

	t.Run("copy failure and DB failure after copy reuse same stable final identity on retry", func(t *testing.T) {
		db := &faultMediaQuerier{mockMediaQuerier: newMockMediaQuerier()}
		storage := newFaultStorageProvider()
		svc := NewService(db, storage)

		up, err := svc.RequestStagingUpload(ctx, tenantID, userID, RequestUploadInput{
			OriginalName: "resilient.png",
			MimeType:     "image/png",
			SizeBytes:    256,
			AccessClass:  "public",
		})
		if err != nil {
			t.Fatalf("RequestStagingUpload: %v", err)
		}
		payload := samplePNGBytes()
		storage.PutMockObject(up.StagingKey, &ObjectMeta{
			Key: up.StagingKey, Size: int64(len(payload)), ContentType: "image/png", Data: payload,
		})

		// 1. Copy failure on attempt 1
		storage.onCopy = func(srcKey, dstKey string) error {
			storage.onCopy = nil
			return errors.New("transient s3 copy failure")
		}
		if _, err := svc.FinalizeUpload(ctx, tenantID, userID, FinalizeUploadInput{UploadID: up.UploadID}); err == nil {
			t.Fatal("expected error on transient CopyObject failure")
		}
		if _, ok := storage.GetMockObject(up.StagingKey); !ok {
			t.Fatal("staging object must remain intact after CopyObject failure")
		}

		// 2. DB failure after CopyObject succeeds on attempt 2
		db.failCreateAssetOnce = true
		if _, err := svc.FinalizeUpload(ctx, tenantID, userID, FinalizeUploadInput{UploadID: up.UploadID}); err == nil {
			t.Fatal("expected error on injected DB failure after copy")
		}
		if _, ok := storage.GetMockObject(up.StagingKey); !ok {
			t.Fatal("staging object must remain intact after DB failure")
		}

		// 3. Retry succeeds using the exact same stable final key and produces 1 asset
		asset, err := svc.FinalizeUpload(ctx, tenantID, userID, FinalizeUploadInput{UploadID: up.UploadID})
		if err != nil {
			t.Fatalf("retry FinalizeUpload failed: %v", err)
		}
		if len(storage.copyDstKeys) != 3 {
			t.Fatalf("expected 3 copy attempts, got %d", len(storage.copyDstKeys))
		}
		if storage.copyDstKeys[0] != storage.copyDstKeys[1] || storage.copyDstKeys[1] != storage.copyDstKeys[2] || asset.StorageKey != storage.copyDstKeys[0] {
			t.Fatalf("expected stable final destination key across retries, got %v (asset=%s)", storage.copyDstKeys, asset.StorageKey)
		}
		// Ensure no orphan objects exist in mock storage other than the single verified final asset.
		storage.MockStorageProvider.mu.RLock()
		objCount := len(storage.MockStorageProvider.objects)
		storage.MockStorageProvider.mu.RUnlock()
		if objCount != 1 {
			t.Fatalf("expected exactly 1 object in storage (the final asset), got %d", objCount)
		}
	})

	t.Run("restart before staging deletion is recovered by retryable cleanup without deleting final asset", func(t *testing.T) {
		db := newMockMediaQuerier()
		storage := newFaultStorageProvider()
		svc := NewService(db, storage)

		up, err := svc.RequestStagingUpload(ctx, tenantID, userID, RequestUploadInput{
			OriginalName: "crash-cleanup.png",
			MimeType:     "image/png",
			SizeBytes:    256,
			AccessClass:  "public",
		})
		if err != nil {
			t.Fatalf("RequestStagingUpload: %v", err)
		}
		payload := samplePNGBytes()
		storage.PutMockObject(up.StagingKey, &ObjectMeta{
			Key: up.StagingKey, Size: int64(len(payload)), ContentType: "image/png", Data: payload,
		})

		// Simulate staging delete failing / server restarting right after DB commit.
		storage.onDelete = func(key string) error {
			storage.onDelete = nil
			return errors.New("process interrupted before staging delete")
		}
		asset, err := svc.FinalizeUpload(ctx, tenantID, userID, FinalizeUploadInput{UploadID: up.UploadID})
		if err != nil {
			t.Fatalf("FinalizeUpload should commit asset even when staging delete fails: %v", err)
		}
		if _, ok := storage.GetMockObject(up.StagingKey); !ok {
			t.Fatal("expected staging object to still exist after simulated delete failure")
		}

		// New service instance after restart runs cleanup; staging is deleted and final asset remains intact.
		restartedSvc := NewService(db, storage)
		purged, err := restartedSvc.PurgeExpiredUploads(ctx, 10)
		if err != nil {
			t.Fatalf("PurgeExpiredUploads after restart failed: %v", err)
		}
		if purged != 1 {
			t.Fatalf("expected 1 post-commit uncleaned staging object purged, got %d", purged)
		}
		if _, ok := storage.GetMockObject(up.StagingKey); ok {
			t.Fatal("expected staging object to be deleted by cleanup")
		}
		if _, ok := storage.GetMockObject(asset.StorageKey); !ok {
			t.Fatal("expected final asset object to remain intact in storage")
		}
		// Second cleanup run should find 0 items.
		purgedAgain, err := restartedSvc.PurgeExpiredUploads(ctx, 10)
		if err != nil || purgedAgain != 0 {
			t.Fatalf("expected 0 items on second cleanup, got purged=%d err=%v", purgedAgain, err)
		}
	})

	t.Run("concurrent cleanup claims distinct items without double counting", func(t *testing.T) {
		db := newMockMediaQuerier()
		storage := newFaultStorageProvider()
		storage.onDelete = func(key string) error {
			time.Sleep(5 * time.Millisecond)
			return nil
		}
		svc := NewService(db, storage)

		for i := 0; i < 6; i++ {
			id := uuid.New()
			key := fmt.Sprintf("staging/%s/%s_exp_%d.png", tenantID, id, i)
			storage.PutMockObject(key, &ObjectMeta{Key: key, Size: 64, ContentType: "image/png"})
			db.uploads[fmt.Sprintf("%s:%s", tenantID, id)] = mediadb.MediaUpload{
				ID:                toPgUUID(id),
				TenantID:          toPgUUID(tenantID),
				StagingKey:        key,
				OriginalName:      fmt.Sprintf("exp_%d.png", i),
				AccessClass:       "public",
				ExpectedMimeType:  "image/png",
				ExpectedSizeBytes: 64,
				ExpiresAt:         pgtype.Timestamptz{Time: time.Now().UTC().Add(-10 * time.Minute), Valid: true},
				Status:            "reserved",
				InitiatedBy:       toPgUUID(userID),
			}
		}

		start := make(chan struct{})
		counts := make(chan int, 2)
		errs := make(chan error, 2)
		var wg sync.WaitGroup
		for w := 0; w < 2; w++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				<-start
				n, err := svc.PurgeExpiredUploads(ctx, 10)
				counts <- n
				errs <- err
			}()
		}
		close(start)
		wg.Wait()
		close(counts)
		close(errs)

		for err := range errs {
			if err != nil {
				t.Fatalf("concurrent PurgeExpiredUploads failed: %v", err)
			}
		}
		total := 0
		for n := range counts {
			total += n
		}
		if total != 6 {
			t.Fatalf("expected total purged across concurrent workers to equal 6, got %d", total)
		}
		if len(storage.deleteTargets) != 6 {
			t.Fatalf("expected exactly 6 DeleteObject calls without duplicate deletes, got %d", len(storage.deleteTargets))
		}
	})

	t.Run("concurrent in-flight finalization rejects second caller with 409 and allows repeat result", func(t *testing.T) {
		db := newMockMediaQuerier()
		storage := newFaultStorageProvider()
		svc := NewService(db, storage)

		up, err := svc.RequestStagingUpload(ctx, tenantID, userID, RequestUploadInput{
			OriginalName: "concurrent.png",
			MimeType:     "image/png",
			SizeBytes:    256,
			AccessClass:  "public",
		})
		if err != nil {
			t.Fatalf("RequestStagingUpload: %v", err)
		}
		payload := samplePNGBytes()
		storage.PutMockObject(up.StagingKey, &ObjectMeta{
			Key: up.StagingKey, Size: int64(len(payload)), ContentType: "image/png", Data: payload,
		})

		copyStarted := make(chan struct{})
		releaseCopy := make(chan struct{})
		storage.onCopy = func(srcKey, dstKey string) error {
			close(copyStarted)
			<-releaseCopy
			return nil
		}

		type res struct {
			asset *MediaAssetOutput
			err   error
		}
		firstCh := make(chan res, 1)
		go func() {
			a, err := svc.FinalizeUpload(ctx, tenantID, userID, FinalizeUploadInput{UploadID: up.UploadID})
			firstCh <- res{asset: a, err: err}
		}()

		<-copyStarted
		_, secondErr := svc.FinalizeUpload(ctx, tenantID, userID, FinalizeUploadInput{UploadID: up.UploadID})
		if !errors.Is(secondErr, ErrUploadFinalizationInProgress) {
			t.Fatalf("expected ErrUploadFinalizationInProgress while copy is in-flight, got %v", secondErr)
		}

		close(releaseCopy)
		first := <-firstCh
		if first.err != nil {
			t.Fatalf("first FinalizeUpload failed: %v", first.err)
		}

		third, err := svc.FinalizeUpload(ctx, tenantID, userID, FinalizeUploadInput{UploadID: up.UploadID})
		if err != nil || third.ID != first.asset.ID || third.StorageKey != first.asset.StorageKey {
			t.Fatalf("expected retry after completion to return first asset, got %+v (%v)", third, err)
		}
	})

	t.Run("expired stale finalizing upload cleans up uncommitted final copy and staging object", func(t *testing.T) {
		db := newMockMediaQuerier()
		storage := newFaultStorageProvider()
		svc := NewService(db, storage)

		id := uuid.New()
		assetID := uuid.New()
		stagingKey := fmt.Sprintf("staging/%s/%s_stale.png", tenantID, id)
		finalKey := fmt.Sprintf("assets/%s/%s_stale.png", tenantID, assetID)
		storage.PutMockObject(stagingKey, &ObjectMeta{Key: stagingKey, Size: 64, ContentType: "image/png"})
		storage.PutMockObject(finalKey, &ObjectMeta{Key: finalKey, Size: 64, ContentType: "image/png"})

		past := time.Now().UTC().Add(-10 * time.Minute)
		db.uploads[fmt.Sprintf("%s:%s", tenantID, id)] = mediadb.MediaUpload{
			ID:                toPgUUID(id),
			TenantID:          toPgUUID(tenantID),
			StagingKey:        stagingKey,
			OriginalName:      "stale.png",
			AccessClass:       "public",
			ExpectedMimeType:  "image/png",
			ExpectedSizeBytes: 64,
			ExpiresAt:         pgtype.Timestamptz{Time: past, Valid: true},
			Status:            "finalizing",
			InitiatedBy:       toPgUUID(userID),
			FinalAssetID:      toPgUUID(assetID),
			FinalStorageKey:   pgtype.Text{String: finalKey, Valid: true},
			ClaimToken:        toPgUUID(uuid.New()),
			ClaimExpiresAt:    pgtype.Timestamptz{Time: past, Valid: true},
		}

		purged, err := svc.PurgeExpiredUploads(ctx, 10)
		if err != nil || purged != 1 {
			t.Fatalf("expected 1 stale finalizing upload cleaned, got purged=%d err=%v", purged, err)
		}
		if _, ok := storage.GetMockObject(stagingKey); ok {
			t.Fatal("expected staging object deleted")
		}
		if _, ok := storage.GetMockObject(finalKey); ok {
			t.Fatal("expected uncommitted orphan final object deleted")
		}
	})
}




