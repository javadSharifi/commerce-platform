package media

import (
	"bytes"
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"log/slog"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"psychology/api/internal/media/mediadb"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

const (
	MaxPublicImageBytes  int64 = 5 * 1024 * 1024         // 5 MiB
	MaxBlogAudioBytes    int64 = 32 * 1024 * 1024        // 32 MiB
	MaxBlogVideoBytes    int64 = 128 * 1024 * 1024       // 128 MiB
	MaxCourseAudioBytes  int64 = 128 * 1024 * 1024       // 128 MiB
	MaxCourseVideoBytes  int64 = 512 * 1024 * 1024       // 512 MiB
	TenantQuotaLimit     int64 = 10 * 1024 * 1024 * 1024 // 10 GiB
	HeaderInspectBytes   int64 = 8192                    // Bounded prefix read for container/magic verification
	StagingTTL                 = 15 * time.Minute
	FinalizationClaimTTL       = 2 * time.Minute
	CleanupClaimTTL            = 2 * time.Minute
	StreamURLTTL               = 5 * time.Minute
)

var (
	mediaAssetFallbackNamespace = uuid.MustParse("c34f6712-90ab-48c5-8b1e-1d2e3f4a5b6c")

	ErrQuotaExceeded                = errors.New("storage quota exceeded (10 GiB limit)")
	ErrInvalidAccessClass           = errors.New("invalid access class (must be public or course_private)")
	ErrInvalidMimeType              = errors.New("unsupported or disallowed MIME type")
	ErrFileSizeExceeded             = errors.New("file size exceeds maximum allowed for this media type")
	ErrInvalidFileSize              = errors.New("file size must be greater than zero")
	ErrUploadNotFound               = errors.New("media upload reservation not found")
	ErrUploadExpired                = errors.New("media upload reservation has expired")
	ErrUploadNotReserved            = errors.New("media upload is not in reserved state")
	ErrUploadFinalizationInProgress = errors.New("media upload finalization is already in progress")
	ErrUploadClaimLost              = errors.New("media upload finalization claim was lost")
	ErrMediaNotFound                = errors.New("media asset not found")
	ErrMediaNotPublic               = errors.New("media asset is not public")
	ErrMediaNotCoursePrivate        = errors.New("media asset is not course_private")
	ErrMediaNotVerified             = errors.New("media asset is not verified")
	ErrStorageMimeMismatch          = errors.New("uploaded file MIME type does not match reservation")
	ErrStorageSizeMismatch          = errors.New("uploaded file size exceeds reservation")
	ErrDisallowedPlaylist           = errors.New("playlists (m3u8, mpd, pls, ts) are not allowed; upload standalone MP4 or MP3")
	ErrIncompatibleMediaContainer   = errors.New("incompatible media container; only MP4 (H.264/AAC) and MP3 are supported")
)

type MediaQuerier interface {
	CreateMediaUpload(ctx context.Context, arg mediadb.CreateMediaUploadParams) (mediadb.MediaUpload, error)
	GetMediaUploadByID(ctx context.Context, arg mediadb.GetMediaUploadByIDParams) (mediadb.MediaUpload, error)
	GetMediaUploadForFinalization(ctx context.Context, arg mediadb.GetMediaUploadForFinalizationParams) (mediadb.GetMediaUploadForFinalizationRow, error)
	GetMediaUploadByStagingKey(ctx context.Context, arg mediadb.GetMediaUploadByStagingKeyParams) (mediadb.MediaUpload, error)
	ClaimMediaUploadForFinalization(ctx context.Context, arg mediadb.ClaimMediaUploadForFinalizationParams) (mediadb.MediaUpload, error)
	ReleaseMediaUploadFinalizationClaim(ctx context.Context, arg mediadb.ReleaseMediaUploadFinalizationClaimParams) error
	MarkMediaUploadFailed(ctx context.Context, arg mediadb.MarkMediaUploadFailedParams) error
	MarkMediaUploadCompleted(ctx context.Context, arg mediadb.MarkMediaUploadCompletedParams) (mediadb.MediaUpload, error)
	MarkMediaUploadStagingCleaned(ctx context.Context, arg mediadb.MarkMediaUploadStagingCleanedParams) (int64, error)
	ClaimMediaUploadsForCleanup(ctx context.Context, arg mediadb.ClaimMediaUploadsForCleanupParams) ([]mediadb.MediaUpload, error)
	ClaimMediaUploadsForCleanupByTenant(ctx context.Context, arg mediadb.ClaimMediaUploadsForCleanupByTenantParams) ([]mediadb.MediaUpload, error)
	CompleteMediaUploadCleanup(ctx context.Context, arg mediadb.CompleteMediaUploadCleanupParams) (int64, error)
	ReleaseMediaUploadCleanupClaim(ctx context.Context, arg mediadb.ReleaseMediaUploadCleanupClaimParams) error
	GetTotalMediaUsageBytes(ctx context.Context, arg mediadb.GetTotalMediaUsageBytesParams) (int64, error)
	CreateMediaAsset(ctx context.Context, arg mediadb.CreateMediaAssetParams) (mediadb.MediaAsset, error)
	CreateMediaAssetWithID(ctx context.Context, arg mediadb.CreateMediaAssetWithIDParams) (mediadb.MediaAsset, error)
	GetMediaAssetByID(ctx context.Context, arg mediadb.GetMediaAssetByIDParams) (mediadb.MediaAsset, error)
	GetMediaAssetByStorageKey(ctx context.Context, arg mediadb.GetMediaAssetByStorageKeyParams) (mediadb.MediaAsset, error)
	ListMediaAssetsByTenant(ctx context.Context, tenantID pgtype.UUID) ([]mediadb.MediaAsset, error)
}

type Service struct {
	db      MediaQuerier
	storage StorageProvider
	store   *db.Store
	quotaMu sync.Mutex
}

func NewService(db MediaQuerier, storage StorageProvider) *Service {
	return &Service{
		db:      db,
		storage: storage,
	}
}

func NewServiceWithStore(store *db.Store, storage StorageProvider) *Service {
	return &Service{store: store, storage: storage}
}

type RequestUploadInput struct {
	OriginalName string
	MimeType     string
	SizeBytes    int64
	AccessClass  string
}

type RequestUploadOutput struct {
	UploadID   uuid.UUID
	UploadURL  string
	StagingKey string
	ExpiresAt  time.Time
}

type FinalizeUploadInput struct {
	UploadID uuid.UUID
}

type MediaAssetOutput struct {
	ID               uuid.UUID `json:"id"`
	StorageKey       string    `json:"storage_key"`
	OriginalName     string    `json:"original_name"`
	MimeType         string    `json:"mime_type"`
	SizeBytes        int64     `json:"size_bytes"`
	AccessClass      string    `json:"access_class"`
	ValidationStatus string    `json:"validation_status"`
	CreatedAt        time.Time `json:"created_at"`
}

type MediaListOutput struct {
	Items           []MediaAssetOutput `json:"items"`
	QuotaUsedBytes  int64              `json:"quota_used_bytes"`
	QuotaTotalBytes int64              `json:"quota_total_bytes"`
}

type StreamURLOutput struct {
	StreamURL        string `json:"stream_url"`
	ExpiresInSeconds int    `json:"expires_in_seconds"`
	MimeType         string `json:"mime_type,omitempty"`
	SizeBytes        int64  `json:"size_bytes,omitempty"`
}

// ValidateMediaFile validates original filename, extension, MIME type, and file size against the access class and type limits,
// and rejects playlists (.m3u8, .mpd) or incompatible containers (.mkv, .avi, etc.).
func ValidateMediaFile(accessClass string, originalName string, mimeType string, sizeBytes int64) error {
	ext := strings.ToLower(filepath.Ext(strings.TrimSpace(originalName)))

	// Explicit rejection of playlists and segmented streaming manifests
	switch ext {
	case ".m3u8", ".m3u", ".pls", ".mpd", ".ts":
		return ErrDisallowedPlaylist
	}

	mimeLower := strings.ToLower(strings.TrimSpace(mimeType))
	if strings.Contains(mimeLower, "mpegurl") || strings.Contains(mimeLower, "dash") || strings.Contains(mimeLower, "playlist") {
		return ErrDisallowedPlaylist
	}

	// Explicit rejection of incompatible video/audio containers
	switch ext {
	case ".mkv", ".avi", ".flv", ".wmv", ".mov", ".webm", ".rmvb", ".vob", ".mpg", ".mpeg", ".3gp", ".wav", ".aac", ".ogg", ".flac", ".wma":
		return ErrIncompatibleMediaContainer
	case ".exe", ".sh", ".bat", ".php", ".py", ".js", ".html", ".htm", ".zip", ".tar", ".gz", ".rar":
		return ErrInvalidMimeType
	}

	if err := ValidateFileSpecs(accessClass, mimeType, sizeBytes); err != nil {
		return err
	}

	// Verify extension matches approved mime types
	switch mimeLower {
	case "video/mp4":
		if ext != "" && ext != ".mp4" && ext != ".m4v" {
			return ErrIncompatibleMediaContainer
		}
	case "audio/mpeg":
		if ext != "" && ext != ".mp3" {
			return ErrIncompatibleMediaContainer
		}
	case "image/jpeg":
		if ext != "" && ext != ".jpg" && ext != ".jpeg" {
			return ErrInvalidMimeType
		}
	case "image/png":
		if ext != "" && ext != ".png" {
			return ErrInvalidMimeType
		}
	case "image/webp":
		if ext != "" && ext != ".webp" {
			return ErrInvalidMimeType
		}
	}

	return nil
}

// ValidateFileSpecs validates the MIME type and file size against the access class and type limits.
func ValidateFileSpecs(accessClass string, mimeType string, sizeBytes int64) error {
	if sizeBytes <= 0 {
		return ErrInvalidFileSize
	}

	mimeType = strings.ToLower(strings.TrimSpace(mimeType))
	switch accessClass {
	case "public":
		switch mimeType {
		case "image/jpeg", "image/png", "image/webp":
			if sizeBytes > MaxPublicImageBytes {
				return ErrFileSizeExceeded
			}
		case "audio/mpeg":
			if sizeBytes > MaxBlogAudioBytes {
				return ErrFileSizeExceeded
			}
		case "video/mp4":
			if sizeBytes > MaxBlogVideoBytes {
				return ErrFileSizeExceeded
			}
		default:
			return ErrInvalidMimeType
		}
	case "course_private":
		switch mimeType {
		case "audio/mpeg":
			if sizeBytes > MaxCourseAudioBytes {
				return ErrFileSizeExceeded
			}
		case "video/mp4":
			if sizeBytes > MaxCourseVideoBytes {
				return ErrFileSizeExceeded
			}
		default:
			return ErrInvalidMimeType
		}
	default:
		return ErrInvalidAccessClass
	}

	return nil
}

func sanitizeFilename(name string) string {
	base := filepath.Base(filepath.Clean(name))
	base = strings.ReplaceAll(base, " ", "_")
	base = strings.ReplaceAll(base, "/", "")
	base = strings.ReplaceAll(base, "\\", "")
	base = strings.ReplaceAll(base, "\x00", "")
	if base == "" || base == "." {
		return "file"
	}
	return base
}

func (s *Service) RequestStagingUpload(ctx context.Context, tenantID, userID uuid.UUID, input RequestUploadInput) (*RequestUploadOutput, error) {
	expectedMime := strings.ToLower(strings.TrimSpace(input.MimeType))
	if err := ValidateMediaFile(input.AccessClass, input.OriginalName, expectedMime, input.SizeBytes); err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	uploadID := uuid.New()
	finalAssetID := uuid.New()
	safeFilename := sanitizeFilename(input.OriginalName)
	stagingKey := fmt.Sprintf("staging/%s/%s_%s", tenantID.String(), uploadID.String(), safeFilename)
	finalStorageKey := fmt.Sprintf("assets/%s/%s_%s", tenantID.String(), finalAssetID.String(), safeFilename)
	expiresAt := now.Add(StagingTTL)

	// Presign outside the database transaction so no storage call runs while holding the quota lock.
	uploadURL, err := s.storage.PresignPutURL(ctx, stagingKey, expectedMime, input.SizeBytes, StagingTTL)
	if err != nil {
		return nil, fmt.Errorf("failed to generate presigned upload url: %w", err)
	}

	var tid pgtype.UUID
	_ = tid.Scan(tenantID.String())

	var uid pgtype.UUID
	_ = uid.Scan(userID.String())

	var upID pgtype.UUID
	_ = upID.Scan(uploadID.String())

	var finalAID pgtype.UUID
	_ = finalAID.Scan(finalAssetID.String())

	var expPg pgtype.Timestamptz
	_ = expPg.Scan(expiresAt)

	createParams := mediadb.CreateMediaUploadParams{
		ID:                upID,
		TenantID:          tid,
		StagingKey:        stagingKey,
		OriginalName:      safeFilename,
		AccessClass:       input.AccessClass,
		ExpectedMimeType:  expectedMime,
		ExpectedSizeBytes: input.SizeBytes,
		ExpiresAt:         expPg,
		InitiatedBy:       uid,
		FinalAssetID:      finalAID,
		FinalStorageKey:   pgtype.Text{String: finalStorageKey, Valid: true},
	}

	if s.store != nil {
		if id, ok := tenantctx.ID(ctx); !ok || id != tenantID {
			return nil, db.ErrNoTenant
		}
		err := s.store.WithTenantTx(ctx, func(tx pgx.Tx, _ uuid.UUID) error {
			q := mediadb.New(tx)
			if err := q.AcquireMediaQuotaLock(ctx, tid); err != nil {
				return fmt.Errorf("failed to lock tenant media quota: %w", err)
			}
			totalUsed, err := q.GetTotalMediaUsageBytesNow(ctx, tid)
			if err != nil {
				return fmt.Errorf("failed to check media usage: %w", err)
			}
			if totalUsed >= TenantQuotaLimit || input.SizeBytes > TenantQuotaLimit-totalUsed {
				return ErrQuotaExceeded
			}
			created, err := q.CreateMediaUpload(ctx, createParams)
			if err != nil {
				return fmt.Errorf("failed to reserve media upload: %w", err)
			}
			if created.ExpiresAt.Valid {
				expiresAt = created.ExpiresAt.Time
			}
			return nil
		})
		if err != nil {
			return nil, err
		}
	} else {
		var nowPg pgtype.Timestamptz
		_ = nowPg.Scan(now)

		s.quotaMu.Lock()
		defer s.quotaMu.Unlock()

		totalUsed, err := s.db.GetTotalMediaUsageBytes(ctx, mediadb.GetTotalMediaUsageBytesParams{
			TenantID:  tid,
			ExpiresAt: nowPg,
		})
		if err != nil {
			return nil, fmt.Errorf("failed to check media usage: %w", err)
		}
		if totalUsed >= TenantQuotaLimit || input.SizeBytes > TenantQuotaLimit-totalUsed {
			return nil, ErrQuotaExceeded
		}
		if _, err := s.db.CreateMediaUpload(ctx, createParams); err != nil {
			return nil, fmt.Errorf("failed to reserve media upload: %w", err)
		}
	}

	return &RequestUploadOutput{
		UploadID:   uploadID,
		UploadURL:  uploadURL,
		StagingKey: stagingKey,
		ExpiresAt:  expiresAt,
	}, nil
}

func (s *Service) FinalizeUpload(ctx context.Context, tenantID, userID uuid.UUID, input FinalizeUploadInput) (*MediaAssetOutput, error) {
	tid := pgtype.UUID{Bytes: tenantID, Valid: true}
	upID := pgtype.UUID{Bytes: input.UploadID, Valid: true}
	claimToken := uuid.New()
	claimPg := pgtype.UUID{Bytes: claimToken, Valid: true}

	type claimOutcome struct {
		claimed          mediadb.MediaUpload
		existingAsset    *mediadb.MediaAsset
		stagingKey       string
		needsCleanup     bool
		persistedFailure error
	}

	outcome, err := withMediaTenantTx(ctx, s, tenantID, func(q MediaQuerier) (claimOutcome, error) {
		row, err := q.GetMediaUploadForFinalization(ctx, mediadb.GetMediaUploadForFinalizationParams{
			TenantID: tid,
			ID:       upID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return claimOutcome{}, ErrUploadNotFound
		}
		if err != nil {
			return claimOutcome{}, err
		}

		switch row.Status {
		case "completed":
			asset, err := lookupCompletedAsset(ctx, q, tid, row.FinalAssetID, row.FinalStorageKey)
			if err != nil {
				return claimOutcome{}, err
			}
			return claimOutcome{
				existingAsset: &asset,
				stagingKey:    row.StagingKey,
				needsCleanup:  !row.StagingCleanedAt.Valid,
			}, nil
		case "failed":
			return claimOutcome{
				persistedFailure: errorForFailureCode(row.FailureCode.String, row.FailureMessage.String),
			}, nil
		case "expired":
			return claimOutcome{}, ErrUploadExpired
		case "finalizing":
			if row.IsClaimActive {
				return claimOutcome{}, ErrUploadFinalizationInProgress
			}
			if row.IsExpired {
				return claimOutcome{}, ErrUploadExpired
			}
		case "reserved":
			if row.IsExpired {
				return claimOutcome{}, ErrUploadExpired
			}
		default:
			return claimOutcome{}, ErrUploadNotReserved
		}

		fallbackAssetID, fallbackFinalKey := stableFallbackIdentity(tenantID, input.UploadID, row.OriginalName, row.FinalAssetID, row.FinalStorageKey)
		claimed, err := q.ClaimMediaUploadForFinalization(ctx, mediadb.ClaimMediaUploadForFinalizationParams{
			ClaimToken:         claimPg,
			ClaimTtlSeconds:    FinalizationClaimTTL.Seconds(),
			FallbackAssetID:    pgtype.UUID{Bytes: fallbackAssetID, Valid: true},
			FallbackStorageKey: fallbackFinalKey,
			TenantID:           tid,
			ID:                 upID,
		})
		if errors.Is(err, pgx.ErrNoRows) {
			return claimOutcome{}, ErrUploadFinalizationInProgress
		}
		if err != nil {
			return claimOutcome{}, fmt.Errorf("failed to claim upload for finalization: %w", err)
		}
		return claimOutcome{claimed: claimed}, nil
	})
	if err != nil {
		return nil, err
	}

	if outcome.existingAsset != nil {
		if outcome.needsCleanup {
			s.cleanupCompletedStaging(ctx, tenantID, input.UploadID, outcome.stagingKey, tid, upID)
		}
		return toMediaAssetOutput(*outcome.existingAsset), nil
	}
	if outcome.persistedFailure != nil {
		return nil, outcome.persistedFailure
	}

	upload := outcome.claimed
	finalAssetID, finalKey := stableFallbackIdentity(tenantID, input.UploadID, upload.OriginalName, upload.FinalAssetID, upload.FinalStorageKey)

	// Run storage inspection and copy outside database locks.
	head, err := s.storage.HeadObject(ctx, upload.StagingKey)
	if err != nil {
		s.releaseFinalizationClaim(ctx, tenantID, tid, upID, claimPg)
		return nil, fmt.Errorf("failed to inspect staging object: %w", err)
	}

	prefix, err := s.storage.ReadObjectPrefix(ctx, upload.StagingKey, HeaderInspectBytes)
	if err != nil {
		s.releaseFinalizationClaim(ctx, tenantID, tid, upID, claimPg)
		return nil, fmt.Errorf("failed to read staging object prefix: %w", err)
	}

	observedMime, err := validateObservedStorageObject(upload, head, prefix)
	if err != nil {
		if code, permanent := failureCodeForError(err); permanent {
			s.persistFinalizationFailure(ctx, tenantID, tid, upID, claimPg, code, err.Error())
		} else {
			s.releaseFinalizationClaim(ctx, tenantID, tid, upID, claimPg)
		}
		return nil, err
	}

	if err := s.storage.CopyObject(ctx, upload.StagingKey, finalKey); err != nil {
		s.releaseFinalizationClaim(ctx, tenantID, tid, upID, claimPg)
		return nil, fmt.Errorf("failed to copy object to final key: %w", err)
	}

	uid := pgtype.UUID{Bytes: userID, Valid: true}
	verifiedAtPg := pgtype.Timestamptz{Time: time.Now().UTC(), Valid: true}

	asset, err := withMediaTenantTx(ctx, s, tenantID, func(q MediaQuerier) (mediadb.MediaAsset, error) {
		if _, err := q.MarkMediaUploadCompleted(ctx, mediadb.MarkMediaUploadCompletedParams{
			TenantID:   tid,
			ID:         upID,
			ClaimToken: claimPg,
		}); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return mediadb.MediaAsset{}, ErrUploadClaimLost
			}
			return mediadb.MediaAsset{}, fmt.Errorf("failed to complete upload reservation: %w", err)
		}
		return q.CreateMediaAssetWithID(ctx, mediadb.CreateMediaAssetWithIDParams{
			ID:               pgtype.UUID{Bytes: finalAssetID, Valid: true},
			TenantID:         tid,
			StorageKey:       finalKey,
			OriginalName:     upload.OriginalName,
			MimeType:         observedMime,
			SizeBytes:        head.Size,
			AccessClass:      upload.AccessClass,
			ValidationStatus: "verified",
			UploadedBy:       uid,
			VerifiedAt:       verifiedAtPg,
		})
	})
	if err != nil {
		if !errors.Is(err, ErrUploadClaimLost) {
			s.releaseFinalizationClaim(ctx, tenantID, tid, upID, claimPg)
		}
		return nil, fmt.Errorf("failed to record media asset: %w", err)
	}

	// Delete staging outside DB locks; if deletion fails or the process restarts,
	// staging_cleaned_at remains NULL so cleanup or repeat finalization retries it.
	s.cleanupCompletedStaging(ctx, tenantID, input.UploadID, upload.StagingKey, tid, upID)

	return toMediaAssetOutput(asset), nil
}

func lookupCompletedAsset(ctx context.Context, q MediaQuerier, tid, finalAssetID pgtype.UUID, finalStorageKey pgtype.Text) (mediadb.MediaAsset, error) {
	if finalAssetID.Valid {
		asset, err := q.GetMediaAssetByID(ctx, mediadb.GetMediaAssetByIDParams{
			TenantID: tid,
			ID:       finalAssetID,
		})
		if err == nil {
			return asset, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return mediadb.MediaAsset{}, err
		}
	}
	if finalStorageKey.Valid && finalStorageKey.String != "" {
		asset, err := q.GetMediaAssetByStorageKey(ctx, mediadb.GetMediaAssetByStorageKeyParams{
			TenantID:   tid,
			StorageKey: finalStorageKey.String,
		})
		if err == nil {
			return asset, nil
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return mediadb.MediaAsset{}, err
		}
	}
	return mediadb.MediaAsset{}, ErrMediaNotFound
}

func stableFallbackIdentity(tenantID, uploadID uuid.UUID, originalName string, existingID pgtype.UUID, existingKey pgtype.Text) (uuid.UUID, string) {
	assetID := uuid.UUID(existingID.Bytes)
	if !existingID.Valid || assetID == uuid.Nil {
		assetID = uuid.NewSHA1(mediaAssetFallbackNamespace, uploadID[:])
	}
	key := existingKey.String
	if !existingKey.Valid || key == "" {
		name := sanitizeFilename(originalName)
		key = fmt.Sprintf("assets/%s/%s_%s", tenantID.String(), assetID.String(), name)
	}
	return assetID, key
}

func toMediaAssetOutput(asset mediadb.MediaAsset) *MediaAssetOutput {
	var parsedAssetID uuid.UUID
	copy(parsedAssetID[:], asset.ID.Bytes[:])
	return &MediaAssetOutput{
		ID:               parsedAssetID,
		StorageKey:       asset.StorageKey,
		OriginalName:     asset.OriginalName,
		MimeType:         asset.MimeType,
		SizeBytes:        asset.SizeBytes,
		AccessClass:      asset.AccessClass,
		ValidationStatus: asset.ValidationStatus,
		CreatedAt:        asset.CreatedAt.Time,
	}
}

func failureCodeForError(err error) (string, bool) {
	switch {
	case errors.Is(err, ErrInvalidFileSize):
		return "INVALID_FILE_SIZE", true
	case errors.Is(err, ErrFileSizeExceeded):
		return "FILE_TOO_LARGE", true
	case errors.Is(err, ErrStorageSizeMismatch):
		return "SIZE_MISMATCH", true
	case errors.Is(err, ErrStorageMimeMismatch):
		return "MIME_MISMATCH", true
	case errors.Is(err, ErrDisallowedPlaylist):
		return "DISALLOWED_PLAYLIST", true
	case errors.Is(err, ErrIncompatibleMediaContainer):
		return "INCOMPATIBLE_MEDIA_CONTAINER", true
	case errors.Is(err, ErrInvalidMimeType):
		return "INVALID_MIME_TYPE", true
	default:
		return "", false
	}
}

func errorForFailureCode(code, message string) error {
	switch code {
	case "INVALID_FILE_SIZE":
		return ErrInvalidFileSize
	case "FILE_TOO_LARGE":
		return ErrFileSizeExceeded
	case "SIZE_MISMATCH":
		return ErrStorageSizeMismatch
	case "MIME_MISMATCH":
		return ErrStorageMimeMismatch
	case "DISALLOWED_PLAYLIST":
		return ErrDisallowedPlaylist
	case "INCOMPATIBLE_MEDIA_CONTAINER":
		return ErrIncompatibleMediaContainer
	case "INVALID_MIME_TYPE":
		return ErrInvalidMimeType
	default:
		if message != "" {
			return errors.New(message)
		}
		return ErrInvalidMimeType
	}
}

func (s *Service) releaseFinalizationClaim(ctx context.Context, tenantID uuid.UUID, tid, upID, claimPg pgtype.UUID) {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if _, err := withMediaTenantTx(cleanupCtx, s, tenantID, func(q MediaQuerier) (struct{}, error) {
		return struct{}{}, q.ReleaseMediaUploadFinalizationClaim(cleanupCtx, mediadb.ReleaseMediaUploadFinalizationClaimParams{
			TenantID:   tid,
			ID:         upID,
			ClaimToken: claimPg,
		})
	}); err != nil {
		slog.WarnContext(cleanupCtx, "failed to release media finalization claim", "upload_id", uuid.UUID(upID.Bytes), "error", err)
	}
}

func (s *Service) persistFinalizationFailure(ctx context.Context, tenantID uuid.UUID, tid, upID, claimPg pgtype.UUID, code, message string) {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if _, err := withMediaTenantTx(cleanupCtx, s, tenantID, func(q MediaQuerier) (struct{}, error) {
		return struct{}{}, q.MarkMediaUploadFailed(cleanupCtx, mediadb.MarkMediaUploadFailedParams{
			TenantID:       tid,
			ID:             upID,
			ClaimToken:     claimPg,
			FailureCode:    pgtype.Text{String: code, Valid: true},
			FailureMessage: pgtype.Text{String: message, Valid: true},
		})
	}); err != nil {
		slog.WarnContext(cleanupCtx, "failed to persist media finalization failure", "upload_id", uuid.UUID(upID.Bytes), "error", err)
	}
}

func (s *Service) cleanupCompletedStaging(ctx context.Context, tenantID, uploadID uuid.UUID, stagingKey string, tid, upID pgtype.UUID) {
	if stagingKey == "" {
		return
	}
	if err := s.storage.DeleteObject(ctx, stagingKey); err != nil {
		slog.WarnContext(ctx, "failed to delete completed media staging object", "upload_id", uploadID, "error", err)
		return
	}
	if _, err := withMediaTenantTx(ctx, s, tenantID, func(q MediaQuerier) (int64, error) {
		return q.MarkMediaUploadStagingCleaned(ctx, mediadb.MarkMediaUploadStagingCleanedParams{
			TenantID: tid,
			ID:       upID,
		})
	}); err != nil {
		slog.WarnContext(ctx, "failed to mark media staging object cleaned", "upload_id", uploadID, "error", err)
	}
}

func (s *Service) GetPublicStreamURL(ctx context.Context, tenantID, assetID uuid.UUID) (*StreamURLOutput, error) {
	asset, err := s.publicAsset(ctx, tenantID, assetID)
	if err != nil {
		return nil, err
	}
	streamURL, err := s.storage.PresignGetURL(ctx, asset.StorageKey, StreamURLTTL)
	if err != nil {
		return nil, fmt.Errorf("failed to generate stream url: %w", err)
	}

	return &StreamURLOutput{
		StreamURL:        streamURL,
		ExpiresInSeconds: int(StreamURLTTL.Seconds()),
		MimeType:         asset.MimeType,
		SizeBytes:        asset.SizeBytes,
	}, nil
}

func (s *Service) GetCoursePrivateStreamURL(ctx context.Context, tenantID, assetID uuid.UUID) (*StreamURLOutput, error) {
	// Both buyer and preview callers resolve the tenant before authorizing a lesson.
	ctx = tenantctx.With(ctx, tenantID)
	asset, err := withMediaTenantTx(ctx, s, tenantID, func(q MediaQuerier) (mediadb.MediaAsset, error) {
		return readAsset(ctx, q, tenantID, assetID)
	})
	if err != nil {
		return nil, err
	}

	if asset.ValidationStatus != "verified" {
		return nil, ErrMediaNotVerified
	}

	if asset.AccessClass != "course_private" {
		return nil, ErrMediaNotCoursePrivate
	}

	streamURL, err := s.storage.PresignGetURL(ctx, asset.StorageKey, StreamURLTTL)
	if err != nil {
		return nil, fmt.Errorf("failed to generate course stream url: %w", err)
	}

	return &StreamURLOutput{
		StreamURL:        streamURL,
		ExpiresInSeconds: int(StreamURLTTL.Seconds()),
		MimeType:         asset.MimeType,
		SizeBytes:        asset.SizeBytes,
	}, nil
}

func (s *Service) ListMedia(ctx context.Context, tenantID uuid.UUID) (*MediaListOutput, error) {
	return withMediaTenantTx(ctx, s, tenantID, func(q MediaQuerier) (*MediaListOutput, error) {
		return listMedia(ctx, q, tenantID)
	})
}

func listMedia(ctx context.Context, q MediaQuerier, tenantID uuid.UUID) (*MediaListOutput, error) {
	var tid pgtype.UUID
	_ = tid.Scan(tenantID.String())

	assets, err := q.ListMediaAssetsByTenant(ctx, tid)
	if err != nil {
		return nil, fmt.Errorf("failed to list media assets: %w", err)
	}

	now := time.Now().UTC()
	var nowPg pgtype.Timestamptz
	_ = nowPg.Scan(now)

	totalUsed, err := q.GetTotalMediaUsageBytes(ctx, mediadb.GetTotalMediaUsageBytesParams{
		TenantID:  tid,
		ExpiresAt: nowPg,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to calculate quota: %w", err)
	}

	items := make([]MediaAssetOutput, len(assets))
	for i, a := range assets {
		var id uuid.UUID
		copy(id[:], a.ID.Bytes[:])
		items[i] = MediaAssetOutput{
			ID:               id,
			StorageKey:       a.StorageKey,
			OriginalName:     a.OriginalName,
			MimeType:         a.MimeType,
			SizeBytes:        a.SizeBytes,
			AccessClass:      a.AccessClass,
			ValidationStatus: a.ValidationStatus,
			CreatedAt:        a.CreatedAt.Time,
		}
	}

	return &MediaListOutput{
		Items:           items,
		QuotaUsedBytes:  totalUsed,
		QuotaTotalBytes: TenantQuotaLimit,
	}, nil
}

func (s *Service) PurgeExpiredUploads(ctx context.Context, limit int32) (int, error) {
	now := time.Now().UTC()
	nowPg := pgtype.Timestamptz{Time: now, Valid: true}
	claimToken := uuid.New()
	claimPg := pgtype.UUID{Bytes: claimToken, Valid: true}
	claimExpPg := pgtype.Timestamptz{Time: now.Add(CleanupClaimTTL), Valid: true}

	var candidates []mediadb.MediaUpload
	var err error
	if s.store == nil {
		candidates, err = s.db.ClaimMediaUploadsForCleanup(ctx, mediadb.ClaimMediaUploadsForCleanupParams{
			ExpiresAt:      nowPg,
			Limit:          limit,
			ClaimToken:     claimPg,
			ClaimExpiresAt: claimExpPg,
		})
	} else {
		err = s.store.WithTenantTx(ctx, func(tx pgx.Tx, tenantID uuid.UUID) error {
			candidates, err = mediadb.New(tx).ClaimMediaUploadsForCleanupByTenant(ctx, mediadb.ClaimMediaUploadsForCleanupByTenantParams{
				TenantID:   pgtype.UUID{Bytes: tenantID, Valid: true},
				Limit:      limit,
				ClaimToken: claimPg,
				Column4:    CleanupClaimTTL.Seconds(),
			})
			return err
		})
	}
	if err != nil {
		return 0, fmt.Errorf("failed to claim uploads for cleanup: %w", err)
	}

	purged := 0
	for _, up := range candidates {
		upTenantID := uuid.UUID(up.TenantID.Bytes)

		// Delete any uncommitted final copy left by a crashed/failed finalization before deleting staging.
		if up.Status != "completed" && up.FinalStorageKey.Valid && up.FinalStorageKey.String != "" {
			assetExists, checkErr := s.assetExistsByStorageKey(ctx, upTenantID, up.TenantID, up.FinalStorageKey.String)
			if checkErr != nil {
				s.releaseCleanupClaim(ctx, upTenantID, up.TenantID, up.ID, claimPg)
				return purged, fmt.Errorf("failed to check final asset before cleanup: %w", checkErr)
			}
			if !assetExists {
				if err := s.storage.DeleteObject(ctx, up.FinalStorageKey.String); err != nil {
					s.releaseCleanupClaim(ctx, upTenantID, up.TenantID, up.ID, claimPg)
					return purged, fmt.Errorf("failed to delete orphaned final object: %w", err)
				}
			}
		}

		if up.StagingKey != "" {
			if err := s.storage.DeleteObject(ctx, up.StagingKey); err != nil {
				s.releaseCleanupClaim(ctx, upTenantID, up.TenantID, up.ID, claimPg)
				return purged, fmt.Errorf("failed to delete staging object: %w", err)
			}
		}

		affected, err := withMediaTenantTx(ctx, s, upTenantID, func(q MediaQuerier) (int64, error) {
			return q.CompleteMediaUploadCleanup(ctx, mediadb.CompleteMediaUploadCleanupParams{
				TenantID:   up.TenantID,
				ID:         up.ID,
				ClaimToken: claimPg,
			})
		})
		if err != nil {
			s.releaseCleanupClaim(ctx, upTenantID, up.TenantID, up.ID, claimPg)
			return purged, fmt.Errorf("failed to complete upload cleanup: %w", err)
		}
		if affected > 0 {
			purged++
		}
	}

	return purged, nil
}

func (s *Service) assetExistsByStorageKey(ctx context.Context, tenantID uuid.UUID, tid pgtype.UUID, storageKey string) (bool, error) {
	_, err := withMediaTenantTx(ctx, s, tenantID, func(q MediaQuerier) (mediadb.MediaAsset, error) {
		return q.GetMediaAssetByStorageKey(ctx, mediadb.GetMediaAssetByStorageKeyParams{
			TenantID:   tid,
			StorageKey: storageKey,
		})
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

func (s *Service) releaseCleanupClaim(ctx context.Context, tenantID uuid.UUID, tid, upID, claimPg pgtype.UUID) {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
	defer cancel()
	if _, err := withMediaTenantTx(cleanupCtx, s, tenantID, func(q MediaQuerier) (struct{}, error) {
		return struct{}{}, q.ReleaseMediaUploadCleanupClaim(cleanupCtx, mediadb.ReleaseMediaUploadCleanupClaimParams{
			TenantID:   tid,
			ID:         upID,
			ClaimToken: claimPg,
		})
	}); err != nil {
		slog.WarnContext(cleanupCtx, "failed to release media cleanup claim", "upload_id", uuid.UUID(upID.Bytes), "error", err)
	}
}

func validateObservedStorageObject(upload mediadb.MediaUpload, head *ObjectMeta, prefix []byte) (string, error) {
	if head == nil || head.Size <= 0 || len(prefix) == 0 {
		return "", ErrInvalidFileSize
	}
	if head.Size > upload.ExpectedSizeBytes {
		return "", ErrStorageSizeMismatch
	}

	observedMime, err := DetectMediaType(prefix)
	if err != nil {
		return "", err
	}

	if err := ValidateFileSpecs(upload.AccessClass, observedMime, head.Size); err != nil {
		return "", err
	}

	expectedCat := mediaCategory(upload.ExpectedMimeType)
	observedCat := mediaCategory(observedMime)
	if expectedCat == "" || expectedCat != observedCat {
		return "", ErrStorageMimeMismatch
	}

	if !isCompatibleStorageContentType(head.ContentType, observedCat) {
		return "", ErrStorageMimeMismatch
	}

	return observedMime, nil
}

func mediaCategory(mimeType string) string {
	base := normalizeContentType(mimeType)
	switch base {
	case "image/jpeg", "image/jpg", "image/png", "image/webp":
		return "image"
	case "audio/mpeg", "audio/mp3":
		return "audio"
	case "video/mp4":
		return "video"
	default:
		return ""
	}
}

func normalizeContentType(raw string) string {
	if idx := strings.IndexByte(raw, ';'); idx >= 0 {
		raw = raw[:idx]
	}
	return strings.ToLower(strings.TrimSpace(raw))
}

func isCompatibleStorageContentType(rawHeadType, expectedCategory string) bool {
	headType := normalizeContentType(rawHeadType)
	switch headType {
	case "", "application/octet-stream", "binary/octet-stream":
		// Generic binary storage headers are innocuous when the actual bytes verify cleanly.
		return true
	default:
		return mediaCategory(headType) == expectedCategory
	}
}

// DetectMediaType inspects a bounded header prefix and returns the canonical MIME type
// for approved formats (JPEG, PNG, WebP, MP3, MP4) or rejects playlists and unsupported containers.
func DetectMediaType(header []byte) (string, error) {
	if len(header) == 0 {
		return "", ErrInvalidFileSize
	}

	if isDisallowedPlaylistBytes(header) {
		return "", ErrDisallowedPlaylist
	}

	// PNG
	if len(header) >= 8 && bytes.Equal(header[0:8], []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n'}) {
		return "image/png", nil
	}
	// JPEG
	if len(header) >= 3 && header[0] == 0xFF && header[1] == 0xD8 && header[2] == 0xFF {
		return "image/jpeg", nil
	}
	// RIFF family: allow WebP, reject AVI/WAV/other RIFF containers
	if len(header) >= 12 && bytes.Equal(header[0:4], []byte("RIFF")) {
		if bytes.Equal(header[8:12], []byte("WEBP")) {
			return "image/webp", nil
		}
		return "", ErrIncompatibleMediaContainer
	}

	// Reject known incompatible media containers before checking MP4/MP3
	if isIncompatibleContainerBytes(header) {
		return "", ErrIncompatibleMediaContainer
	}

	// ISO-BMFF MP4 (ftyp box)
	if len(header) >= 16 && bytes.Equal(header[4:8], []byte("ftyp")) {
		return detectMP4Brand(header)
	}

	// MP3 (ID3v2 tag or MPEG Layer III frame sync)
	if isMP3Bytes(header) {
		return "audio/mpeg", nil
	}

	return "", ErrInvalidMimeType
}

func isDisallowedPlaylistBytes(header []byte) bool {
	if len(header) >= 377 && header[0] == 0x47 && header[188] == 0x47 && header[376] == 0x47 {
		return true
	}
	sample := header
	if len(sample) > 1024 {
		sample = sample[:1024]
	}
	sample = bytes.TrimPrefix(sample, []byte{0xEF, 0xBB, 0xBF})
	trimmed := bytes.TrimSpace(sample)
	if len(trimmed) == 0 {
		return false
	}
	lower := bytes.ToLower(trimmed)
	if bytes.HasPrefix(lower, []byte("#extm3u")) || bytes.HasPrefix(lower, []byte("[playlist]")) {
		return true
	}
	if (bytes.HasPrefix(lower, []byte("<?xml")) || bytes.HasPrefix(lower, []byte("<mpd"))) &&
		bytes.Contains(lower, []byte("<mpd")) {
		return true
	}
	return false
}

func isIncompatibleContainerBytes(header []byte) bool {
	// EBML (MKV / WebM)
	if len(header) >= 4 && header[0] == 0x1A && header[1] == 0x45 && header[2] == 0xDF && header[3] == 0xA3 {
		return true
	}
	// FLV, Ogg, FLAC
	if len(header) >= 4 && (bytes.Equal(header[0:4], []byte("FLV\x01")) ||
		bytes.Equal(header[0:4], []byte("OggS")) ||
		bytes.Equal(header[0:4], []byte("fLaC"))) {
		return true
	}
	// ASF (WMV / WMA)
	asfGUID := []byte{0x30, 0x26, 0xB2, 0x75, 0x8E, 0x66, 0xCF, 0x11, 0xA6, 0xD9, 0x00, 0xAA, 0x00, 0x62, 0xCE, 0x6C}
	if len(header) >= 16 && bytes.Equal(header[0:16], asfGUID) {
		return true
	}
	// ADTS AAC frame sync (Layer bits == 00, unlike MP3 Layer III == 01)
	if len(header) >= 2 && header[0] == 0xFF && (header[1]&0xF6) == 0xF0 {
		return true
	}
	return false
}

func detectMP4Brand(header []byte) (string, error) {
	boxSize := binary.BigEndian.Uint32(header[0:4])
	if boxSize < 16 || boxSize > 1024 {
		return "", ErrIncompatibleMediaContainer
	}
	majorBrand := string(header[8:12])
	switch majorBrand {
	case "qt  ", "3gp4", "3gp5", "3gp6", "3gp7", "3g2a", "3g2b", "3g2c", "M4A ", "M4B ", "M4P ":
		return "", ErrIncompatibleMediaContainer
	}
	if isAllowedMP4Brand(majorBrand) {
		return "video/mp4", nil
	}
	limit := int(boxSize)
	if limit > len(header) {
		limit = len(header)
	}
	for off := 16; off+4 <= limit; off += 4 {
		if isAllowedMP4Brand(string(header[off : off+4])) {
			return "video/mp4", nil
		}
	}
	return "", ErrIncompatibleMediaContainer
}

func isAllowedMP4Brand(brand string) bool {
	switch brand {
	case "isom", "iso2", "iso3", "iso4", "iso5", "iso6", "mp41", "mp42", "avc1", "M4V ", "m4v ", "f4v ":
		return true
	default:
		return false
	}
}

func isMP3Bytes(header []byte) bool {
	if len(header) >= 10 && bytes.Equal(header[0:3], []byte("ID3")) &&
		header[3] < 0xFF && header[4] < 0xFF &&
		header[6] < 0x80 && header[7] < 0x80 && header[8] < 0x80 && header[9] < 0x80 {
		return true
	}
	if len(header) >= 4 && header[0] == 0xFF && (header[1]&0xE0) == 0xE0 {
		versionBits := (header[1] >> 3) & 0x03
		layerBits := (header[1] >> 1) & 0x03
		bitrateIdx := (header[2] >> 4) & 0x0F
		sampleRateIdx := (header[2] >> 2) & 0x03
		return versionBits != 0x01 && layerBits == 0x01 && bitrateIdx != 0x00 && bitrateIdx != 0x0F && sampleRateIdx != 0x03
	}
	return false
}
