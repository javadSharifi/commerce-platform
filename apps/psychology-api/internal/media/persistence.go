package media

import (
	"context"
	"errors"

	"psychology/api/internal/media/mediadb"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

func withMediaTenantTx[T any](ctx context.Context, service *Service, tenantID uuid.UUID,
	run func(MediaQuerier) (T, error)) (T, error) {
	if service.store == nil {
		return run(service.db)
	}
	var result T
	if id, ok := tenantctx.ID(ctx); !ok || id != tenantID {
		return result, db.ErrNoTenant
	}
	err := service.store.WithTenantTx(ctx, func(tx pgx.Tx, _ uuid.UUID) error {
		var err error
		result, err = run(mediadb.New(tx))
		return err
	})
	if err != nil {
		var empty T
		return empty, err
	}
	return result, nil
}

func readAsset(ctx context.Context, q MediaQuerier, tenantID, assetID uuid.UUID) (mediadb.MediaAsset, error) {
	asset, err := q.GetMediaAssetByID(ctx, mediadb.GetMediaAssetByIDParams{
		TenantID: pgtype.UUID{Bytes: tenantID, Valid: true},
		ID:       pgtype.UUID{Bytes: assetID, Valid: true},
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return mediadb.MediaAsset{}, ErrMediaNotFound
	}
	return asset, err
}

// AssetMetadata is the information needed to validate a reference to a media asset.
type AssetMetadata struct {
	ID               uuid.UUID
	TenantID         uuid.UUID
	AccessClass      string
	ValidationStatus string
	MimeType         string
	SizeBytes        int64
}

// ReadAssetMetadata checks ownership inside the caller's tenant transaction.
// Callers use the returned class and status to enforce their use-case rules.
func ReadAssetMetadata(ctx context.Context, tx pgx.Tx, tenantID, assetID uuid.UUID) (AssetMetadata, error) {
	if id, ok := tenantctx.ID(ctx); !ok || id != tenantID {
		return AssetMetadata{}, db.ErrNoTenant
	}
	return readAssetMetadata(ctx, mediadb.New(tx), tenantID, assetID)
}

func (s *Service) GetAssetMetadata(ctx context.Context, tenantID, assetID uuid.UUID) (AssetMetadata, error) {
	return withMediaTenantTx(ctx, s, tenantID, func(q MediaQuerier) (AssetMetadata, error) {
		return readAssetMetadata(ctx, q, tenantID, assetID)
	})
}

func readAssetMetadata(ctx context.Context, q MediaQuerier, tenantID, assetID uuid.UUID) (AssetMetadata, error) {
	asset, err := readAsset(ctx, q, tenantID, assetID)
	if err != nil {
		return AssetMetadata{}, err
	}
	return AssetMetadata{
		ID: uuid.UUID(asset.ID.Bytes), TenantID: uuid.UUID(asset.TenantID.Bytes),
		AccessClass: asset.AccessClass, ValidationStatus: asset.ValidationStatus,
		MimeType: asset.MimeType, SizeBytes: asset.SizeBytes,
	}, nil
}
