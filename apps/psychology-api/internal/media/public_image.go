package media

import (
	"context"

	"psychology/api/internal/media/mediadb"
	"psychology/api/internal/platform/db"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func readPublicAsset(ctx context.Context, q MediaQuerier, tenantID, assetID uuid.UUID) (mediadb.MediaAsset, error) {
	asset, err := readAsset(ctx, q, tenantID, assetID)
	if err != nil {
		return mediadb.MediaAsset{}, err
	}
	if asset.AccessClass != "public" {
		return mediadb.MediaAsset{}, ErrMediaNotPublic
	}
	if asset.ValidationStatus != "verified" {
		return mediadb.MediaAsset{}, ErrMediaNotVerified
	}
	return asset, nil
}

func (s *Service) publicAsset(ctx context.Context, tenantID, assetID uuid.UUID) (mediadb.MediaAsset, error) {
	if s.store == nil {
		return readPublicAsset(ctx, s.db, tenantID, assetID)
	}
	return db.ReadTenant(ctx, s.store, tenantID, nil, func(tx pgx.Tx) *mediadb.Queries { return mediadb.New(tx) },
		func(q *mediadb.Queries) (mediadb.MediaAsset, error) {
			asset, err := readPublicAsset(ctx, q, tenantID, assetID)
			if err != nil {
				return mediadb.MediaAsset{}, err
			}
			linked, err := q.HasPublicMediaReference(ctx, mediadb.HasPublicMediaReferenceParams{
				TenantID: asset.TenantID, MediaID: asset.ID,
			})
			if err != nil {
				return mediadb.MediaAsset{}, err
			}
			if !linked.Bool {
				return mediadb.MediaAsset{}, ErrMediaNotFound
			}
			return asset, nil
		},
	)
}

func validatePublicImage(asset mediadb.MediaAsset) error {
	switch asset.MimeType {
	case "image/jpeg", "image/png", "image/webp":
	default:
		return ErrInvalidMimeType
	}
	if asset.SizeBytes <= 0 || asset.SizeBytes > MaxPublicImageBytes {
		return ErrFileSizeExceeded
	}
	return nil
}

func validatePublicPlayback(asset mediadb.MediaAsset) error {
	switch asset.MimeType {
	case "audio/mpeg":
		if asset.SizeBytes <= 0 || asset.SizeBytes > MaxBlogAudioBytes {
			return ErrFileSizeExceeded
		}
	case "video/mp4":
		if asset.SizeBytes <= 0 || asset.SizeBytes > MaxBlogVideoBytes {
			return ErrFileSizeExceeded
		}
	default:
		return ErrInvalidMimeType
	}
	return nil
}

// ValidatePublicImage checks the reference inside the caller's tenant transaction.
func ValidatePublicImage(ctx context.Context, tx pgx.Tx, tenantID, assetID uuid.UUID) error {
	asset, err := readPublicAsset(ctx, mediadb.New(tx), tenantID, assetID)
	if err != nil {
		return err
	}
	return validatePublicImage(asset)
}

func (s *Service) presignPublicAsset(ctx context.Context, tenantID, assetID uuid.UUID, validate func(mediadb.MediaAsset) error) (string, error) {
	asset, err := s.publicAsset(ctx, tenantID, assetID)
	if err != nil {
		return "", err
	}
	if err := validate(asset); err != nil {
		return "", err
	}
	return s.storage.PresignGetURL(ctx, asset.StorageKey, StreamURLTTL)
}

// GetPublicImageURL verifies a tenant-owned public image and returns a short-lived presigned URL.
func (s *Service) GetPublicImageURL(ctx context.Context, tenantID, assetID uuid.UUID) (string, error) {
	return s.presignPublicAsset(ctx, tenantID, assetID, validatePublicImage)
}

// GetPublicPlaybackURL verifies a tenant-owned public audio/video attachment and returns a short-lived presigned URL on demand.
func (s *Service) GetPublicPlaybackURL(ctx context.Context, tenantID, assetID uuid.UUID) (string, error) {
	return s.presignPublicAsset(ctx, tenantID, assetID, validatePublicPlayback)
}
