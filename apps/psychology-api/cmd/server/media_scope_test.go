package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"psychology/api/internal/media"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func checkMediaScope(t *testing.T, store *db.Store, clinicA, clinicB, ownerA, ownerB uuid.UUID,
	hostA, hostB, tokenA string, serve func(http.ResponseWriter, *http.Request)) {
	t.Helper()
	ctx := context.Background()
	seedAsset := func(clinic, owner uuid.UUID, access, status string, size int64) uuid.UUID {
		t.Helper()
		id := uuid.New()
		err := store.WithTenantTx(tenantctx.With(ctx, clinic), func(tx pgx.Tx, tid uuid.UUID) error {
			_, err := tx.Exec(ctx, `INSERT INTO media_assets
				(id, tenant_id, uploaded_by, storage_key, original_name, mime_type, size_bytes, access_class, validation_status)
				VALUES ($1, $2, $3, $4, 'fixture.mp4', 'video/mp4', $5, $6, $7)`,
				id, tid, owner, "assets/"+id.String(), size, access, status)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return id
	}
	private := seedAsset(clinicA, ownerA, "course_private", "verified", 128)
	pending := seedAsset(clinicA, ownerA, "public", "pending", 64)
	foreign := seedAsset(clinicB, ownerB, "public", "verified", 256)
	foreignUpload := uuid.New()
	if err := store.WithTenantTx(tenantctx.With(ctx, clinicB), func(tx pgx.Tx, tid uuid.UUID) error {
		_, err := tx.Exec(ctx, `INSERT INTO media_uploads (id, tenant_id, staging_key, initiated_by, expected_mime_type,
			expected_size_bytes, expires_at) VALUES ($1, $2, $3, $4, 'image/png', 256, now() + interval '10 minutes')`,
			foreignUpload, tid, "staging/"+foreignUpload.String(), ownerB)
		return err
	}); err != nil {
		t.Fatal(err)
	}

	request := func(method, host, path, body string, clinic uuid.UUID) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Host = host
		if strings.HasPrefix(path, "/v1/admin/") {
			req.AddCookie(&http.Cookie{Name: "session_token", Value: tokenA})
			req.Header.Set("X-Tenant-ID", clinic.String())
			req.Header.Set("Content-Type", "application/json")
		}
		response := httptest.NewRecorder()
		serve(response, req)
		return response
	}
	t.Run("media listing uses authenticated clinic scope", func(t *testing.T) {
		response := request(http.MethodGet, hostA, "/v1/admin/media", "", clinicA)
		var report media.MediaListOutput
		if err := json.Unmarshal(response.Body.Bytes(), &report); err != nil || response.Code != http.StatusOK {
			t.Fatalf("media list: %d %s (%v)", response.Code, response.Body, err)
		}
		if report.QuotaUsedBytes != 128 || report.QuotaTotalBytes != media.TenantQuotaLimit || len(report.Items) != 2 {
			t.Errorf("media list and quota: %+v", report)
		}
		for _, asset := range report.Items {
			if asset.ID != private && asset.ID != pending {
				t.Errorf("media list contains unexpected asset %s", asset.ID)
			}
		}
		if response.Header().Get("Cache-Control") != "private, no-store" {
			t.Errorf("media list cache control: %q", response.Header().Get("Cache-Control"))
		}
		if res := request(http.MethodGet, hostB, "/v1/admin/media", "", clinicB); res.Code != http.StatusForbidden {
			t.Errorf("media list with foreign clinic: %d %s", res.Code, res.Body)
		}
	})
	t.Run("private pending and foreign assets cannot be streamed publicly", func(t *testing.T) {
		for _, test := range []struct {
			id   uuid.UUID
			want int
		}{{private, http.StatusForbidden}, {pending, http.StatusForbidden}, {foreign, http.StatusNotFound}} {
			path := "/v1/public/media/" + test.id.String() + "/stream-url"
			if res := request(http.MethodGet, hostA, path, "", uuid.Nil); res.Code != test.want {
				t.Errorf("%s: got %d, want %d", path, res.Code, test.want)
			}
		}
	})
	t.Run("upload metadata persists only in the authenticated clinic", func(t *testing.T) {
		foreignBody := `{"upload_id":"` + foreignUpload.String() + `"}`
		if res := request(http.MethodPost, hostA, "/v1/admin/media/finalize", foreignBody, clinicA); res.Code != http.StatusNotFound {
			t.Errorf("foreign upload finalization: %d %s", res.Code, res.Body)
		}
		requestBody := `{"original_name":"scope.png","mime_type":"image/png","size_bytes":64,"access_class":"public"}`
		res := request(http.MethodPost, hostA, "/v1/admin/media/upload-url", requestBody, clinicA)
		var upload media.RequestUploadOutput
		if err := json.Unmarshal(res.Body.Bytes(), &upload); err != nil || res.Code != http.StatusCreated ||
			upload.UploadID == uuid.Nil || upload.UploadURL == "" {
			t.Fatalf("reserve upload: %d %s (%v)", res.Code, res.Body, err)
		}
		for _, clinic := range []uuid.UUID{clinicA, clinicB} {
			err := store.WithTenantTx(tenantctx.With(ctx, clinic), func(tx pgx.Tx, tid uuid.UUID) error {
				var visible bool
				if err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM media_uploads WHERE id=$1 AND status='reserved')",
					upload.UploadID).Scan(&visible); err != nil {
					return err
				}
				if visible != (tid == clinicA) {
					t.Errorf("upload visibility from clinic %s = %v", tid, visible)
				}
				return nil
			})
			if err != nil {
				t.Fatal(err)
			}
		}
	})
	t.Run("media references share the caller transaction", func(t *testing.T) {
		scope := tenantctx.With(ctx, clinicA)
		rollback := errors.New("roll back fixture change")
		err := store.WithTenantTx(scope, func(tx pgx.Tx, tid uuid.UUID) error {
			if _, err := tx.Exec(ctx, "UPDATE media_assets SET validation_status='verified' WHERE tenant_id=$1 AND id=$2", tid, pending); err != nil {
				return err
			}
			info, err := media.ReadAssetMetadata(scope, tx, tid, pending)
			if err != nil || info.ID != pending || info.TenantID != clinicA ||
				info.ValidationStatus != "verified" || info.AccessClass != "public" || info.SizeBytes != 64 {
				t.Errorf("media metadata inside transaction: %+v (%v)", info, err)
			}
			if _, err := media.ReadAssetMetadata(scope, tx, tid, foreign); !errors.Is(err, media.ErrMediaNotFound) {
				t.Errorf("foreign asset lookup: %v", err)
			}
			return rollback
		})
		if !errors.Is(err, rollback) {
			t.Fatalf("rollback media lookup fixture: %v", err)
		}
		service := media.NewServiceWithStore(store, media.NewMockStorageProvider())
		if info, err := service.GetAssetMetadata(scope, clinicA, pending); err != nil || info.ValidationStatus != "pending" {
			t.Errorf("media metadata after rollback: %+v (%v)", info, err)
		}
		if _, err := service.GetAssetMetadata(scope, clinicA, foreign); !errors.Is(err, media.ErrMediaNotFound) {
			t.Errorf("foreign metadata lookup: %v", err)
		}
		if _, err := service.GetAssetMetadata(ctx, clinicA, pending); !errors.Is(err, db.ErrNoTenant) {
			t.Errorf("metadata lookup without authenticated scope: %v", err)
		}
	})
	t.Run("finalization commits reservation and asset together", func(t *testing.T) {
		scope := tenantctx.With(ctx, clinicA)
		storage := media.NewMockStorageProvider()
		service := media.NewServiceWithStore(store, storage)
		upload, err := service.RequestStagingUpload(scope, clinicA, ownerA, media.RequestUploadInput{
			OriginalName: "private-scope.mp4", MimeType: "video/mp4", SizeBytes: 256, AccessClass: "course_private",
		})
		if err != nil {
			t.Fatal(err)
		}
		storage.PutMockObject(upload.StagingKey, &media.ObjectMeta{
			Key: upload.StagingKey, Size: 256, ContentType: "video/mp4",
			Data: []byte{0x00, 0x00, 0x00, 0x18, 'f', 't', 'y', 'p', 'i', 's', 'o', 'm', 0x00, 0x00, 0x02, 0x00, 'i', 's', 'o', 'm', 'm', 'p', '4', '2'},
		})
		input := media.FinalizeUploadInput{UploadID: upload.UploadID}
		// A missing uploader forces the asset insert to fail after the reservation update.
		if _, err := service.FinalizeUpload(scope, clinicA, uuid.New(), input); err == nil {
			t.Fatal("expected media insert to fail on missing uploader")
		}
		if _, found := storage.GetMockObject(upload.StagingKey); !found {
			t.Fatal("failed finalization removed the staging object")
		}
		asset, err := service.FinalizeUpload(scope, clinicA, ownerA, input)
		if err != nil {
			t.Fatalf("retry after metadata rollback: %v", err)
		}
		if _, found := storage.GetMockObject(upload.StagingKey); found {
			t.Error("successful finalization left the staging object")
		}
		if stream, err := service.GetCoursePrivateStreamURL(scope, clinicA, asset.ID); err != nil ||
			stream.StreamURL == "" || stream.SizeBytes != 256 {
			t.Errorf("verified private media stream: %+v (%v)", stream, err)
		}
		if _, err := service.GetCoursePrivateStreamURL(tenantctx.With(ctx, clinicB), clinicB, asset.ID); !errors.Is(err, media.ErrMediaNotFound) {
			t.Errorf("foreign private media stream: %v", err)
		}
		if _, err := service.GetCoursePrivateStreamURL(scope, clinicA, pending); !errors.Is(err, media.ErrMediaNotVerified) {
			t.Errorf("unverified private media stream: %v", err)
		}
	})

	t.Run("finalization persists observed metadata and rejects spoofed content on live PostgreSQL", func(t *testing.T) {
		scope := tenantctx.With(ctx, clinicA)
		storage := media.NewMockStorageProvider()
		service := media.NewServiceWithStore(store, storage)

		// 1. Spoofed HTML payload in an image/png reservation must fail without creating a media_assets row.
		spoofed, err := service.RequestStagingUpload(scope, clinicA, ownerA, media.RequestUploadInput{
			OriginalName: "spoof.png", MimeType: "image/png", SizeBytes: 64, AccessClass: "public",
		})
		if err != nil {
			t.Fatalf("reserve spoofed upload: %v", err)
		}
		storage.PutMockObject(spoofed.StagingKey, &media.ObjectMeta{
			Key: spoofed.StagingKey, Size: 38, ContentType: "image/png",
			Data: []byte("<html><script>alert(1)</script></html>"),
		})
		if _, err := service.FinalizeUpload(scope, clinicA, ownerA, media.FinalizeUploadInput{UploadID: spoofed.UploadID}); !errors.Is(err, media.ErrInvalidMimeType) {
			t.Fatalf("expected ErrInvalidMimeType for HTML disguised as PNG, got %v", err)
		}

		// 2. Innocuous inconsistent metadata (image/jpeg reservation + octet-stream storage header + valid PNG bytes) persists observed image/png.
		pngBytes := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n', 0x00, 0x00, 0x00, 0x0D, 'I', 'H', 'D', 'R'}
		inconsistent, err := service.RequestStagingUpload(scope, clinicA, ownerA, media.RequestUploadInput{
			OriginalName: "cover.jpg", MimeType: "image/jpeg", SizeBytes: 128, AccessClass: "public",
		})
		if err != nil {
			t.Fatalf("reserve inconsistent upload: %v", err)
		}
		storage.PutMockObject(inconsistent.StagingKey, &media.ObjectMeta{
			Key: inconsistent.StagingKey, Size: int64(len(pngBytes)), ContentType: "application/octet-stream",
			Data: pngBytes,
		})
		asset, err := service.FinalizeUpload(scope, clinicA, ownerA, media.FinalizeUploadInput{UploadID: inconsistent.UploadID})
		if err != nil {
			t.Fatalf("finalize inconsistent valid image: %v", err)
		}
		if asset.MimeType != "image/png" || asset.SizeBytes != int64(len(pngBytes)) {
			t.Fatalf("expected observed metadata image/png (%d bytes), got %+v", len(pngBytes), asset)
		}
		meta, err := service.GetAssetMetadata(scope, clinicA, asset.ID)
		if err != nil || meta.MimeType != "image/png" || meta.SizeBytes != int64(len(pngBytes)) {
			t.Fatalf("expected DB to persist observed metadata, got %+v (%v)", meta, err)
		}
	})

	t.Run("recoverable finalization, duplicate retries, persisted failures, and concurrent cleanup on live PostgreSQL", func(t *testing.T) {
		scopeA := tenantctx.With(ctx, clinicA)
		scopeB := tenantctx.With(ctx, clinicB)
		storage := &liveFaultStorage{MockStorageProvider: media.NewMockStorageProvider()}
		svc := media.NewServiceWithStore(store, storage)

		// 1. Seed a valid upload, fail DB commit via unknown userID after CopyObject, then retry with ownerA.
		// Both attempts must target the exact same stable final_storage_key and yield 1 verified asset,
		// and repeat finalization must return the exact same verified asset without re-copying.
		up, err := svc.RequestStagingUpload(scopeA, clinicA, ownerA, media.RequestUploadInput{
			OriginalName: "live-recover.png", MimeType: "image/png", SizeBytes: 128, AccessClass: "public",
		})
		if err != nil {
			t.Fatalf("RequestStagingUpload: %v", err)
		}
		pngBytes := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n', 0x00, 0x00, 0x00, 0x0D, 'I', 'H', 'D', 'R'}
		storage.PutMockObject(up.StagingKey, &media.ObjectMeta{
			Key: up.StagingKey, Size: int64(len(pngBytes)), ContentType: "image/png", Data: pngBytes,
		})

		if _, err := svc.FinalizeUpload(scopeA, clinicA, uuid.New(), media.FinalizeUploadInput{UploadID: up.UploadID}); err == nil {
			t.Fatal("expected DB failure on missing uploader")
		}
		// Simulate server restart / failed staging delete on the succeeding retry.
		storage.failDeleteOnce = true
		asset, err := svc.FinalizeUpload(scopeA, clinicA, ownerA, media.FinalizeUploadInput{UploadID: up.UploadID})
		if err != nil {
			t.Fatalf("retry FinalizeUpload: %v", err)
		}
		if len(storage.copyDsts) != 2 || storage.copyDsts[0] != storage.copyDsts[1] || asset.StorageKey != storage.copyDsts[0] {
			t.Fatalf("expected identical stable final key across retries, got %v (asset=%s)", storage.copyDsts, asset.StorageKey)
		}
		repeat, err := svc.FinalizeUpload(scopeA, clinicA, ownerA, media.FinalizeUploadInput{UploadID: up.UploadID})
		if err != nil || repeat.ID != asset.ID || repeat.StorageKey != asset.StorageKey {
			t.Fatalf("expected repeat FinalizeUpload to return existing asset, got %+v (%v)", repeat, err)
		}
		if len(storage.copyDsts) != 2 {
			t.Fatalf("repeat FinalizeUpload should not copy again, got %d copy calls", len(storage.copyDsts))
		}
		// Verify staging_cleaned_at is now cleaned because repeat FinalizeUpload opportunistically deleted staging!
		if _, found := storage.GetMockObject(up.StagingKey); found {
			t.Fatal("expected repeat FinalizeUpload to finish opportunistic staging cleanup")
		}

		// 2. Restart before staging deletion: failed delete leaves staging_cleaned_at NULL, recovered by PurgeExpiredUploads
		// without deleting the verified final asset.
		upCrash, err := svc.RequestStagingUpload(scopeA, clinicA, ownerA, media.RequestUploadInput{
			OriginalName: "live-crash-clean.png", MimeType: "image/png", SizeBytes: 128, AccessClass: "public",
		})
		if err != nil {
			t.Fatalf("RequestStagingUpload crash case: %v", err)
		}
		storage.PutMockObject(upCrash.StagingKey, &media.ObjectMeta{
			Key: upCrash.StagingKey, Size: int64(len(pngBytes)), ContentType: "image/png", Data: pngBytes,
		})
		storage.failDeleteOnce = true
		crashedAsset, err := svc.FinalizeUpload(scopeA, clinicA, ownerA, media.FinalizeUploadInput{UploadID: upCrash.UploadID})
		if err != nil {
			t.Fatalf("FinalizeUpload crash case: %v", err)
		}
		if _, found := storage.GetMockObject(upCrash.StagingKey); !found {
			t.Fatal("expected staging to remain after failed delete")
		}

		// 3. Repeat finalization on a permanent validation failure returns persisted error and releases quota.
		upBad, err := svc.RequestStagingUpload(scopeB, clinicB, ownerB, media.RequestUploadInput{
			OriginalName: "bad.png", MimeType: "image/png", SizeBytes: 100, AccessClass: "public",
		})
		if err != nil {
			t.Fatalf("RequestStagingUpload bad case: %v", err)
		}
		storage.PutMockObject(upBad.StagingKey, &media.ObjectMeta{
			Key: upBad.StagingKey, Size: 38, ContentType: "image/png", Data: []byte("<html><script>alert(1)</script></html>"),
		})
		if _, err := svc.FinalizeUpload(scopeB, clinicB, ownerB, media.FinalizeUploadInput{UploadID: upBad.UploadID}); !errors.Is(err, media.ErrInvalidMimeType) {
			t.Fatalf("expected ErrInvalidMimeType, got %v", err)
		}
		if _, err := svc.FinalizeUpload(scopeB, clinicB, ownerB, media.FinalizeUploadInput{UploadID: upBad.UploadID}); !errors.Is(err, media.ErrInvalidMimeType) {
			t.Fatalf("expected repeat FinalizeUpload to return persisted ErrInvalidMimeType, got %v", err)
		}

		// 4. Concurrent cleanup in clinicA cleans upCrash staging (leaving crashedAsset intact) and cannot touch clinicB.
		var wg sync.WaitGroup
		purgedCh := make(chan int, 2)
		errCh := make(chan error, 2)
		for i := 0; i < 2; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				n, err := svc.PurgeExpiredUploads(scopeA, 20)
				purgedCh <- n
				errCh <- err
			}()
		}
		wg.Wait()
		close(purgedCh)
		close(errCh)
		for err := range errCh {
			if err != nil {
				t.Fatalf("concurrent live PurgeExpiredUploads error: %v", err)
			}
		}
		totalPurgedA := 0
		for n := range purgedCh {
			totalPurgedA += n
		}
		if totalPurgedA < 1 {
			t.Fatalf("expected at least 1 cleaned upload in clinicA, got %d", totalPurgedA)
		}
		if _, found := storage.GetMockObject(upCrash.StagingKey); found {
			t.Fatal("expected upCrash staging deleted by live cleanup")
		}
		if _, found := storage.GetMockObject(crashedAsset.StorageKey); !found {
			t.Fatal("expected verified final asset preserved by live cleanup")
		}
		// Clinic B's failed staging upload must still exist until Clinic B cleanup runs (RLS isolation).
		if _, found := storage.GetMockObject(upBad.StagingKey); !found {
			t.Fatal("clinicA cleanup touched clinicB staging object")
		}
		purgedB, err := svc.PurgeExpiredUploads(scopeB, 20)
		if err != nil || purgedB < 1 {
			t.Fatalf("expected clinicB cleanup to remove failed staging object, got purged=%d err=%v", purgedB, err)
		}
		if _, found := storage.GetMockObject(upBad.StagingKey); found {
			t.Fatal("expected clinicB failed staging object deleted")
		}
	})

	t.Run("quota reservations are atomic around the tenant limit", func(t *testing.T) {
		// Current verified usage on clinicA from earlier subtests is 128 + 256 = 384 bytes.
		// Fill clinicA to exactly 500 bytes below TenantQuotaLimit.
		var currentVerified int64
		if err := store.WithTenantTx(tenantctx.With(ctx, clinicA), func(tx pgx.Tx, tid uuid.UUID) error {
			return tx.QueryRow(ctx, `
				SELECT COALESCE(SUM(size_bytes), 0)::bigint
				FROM media_assets
				WHERE tenant_id = $1 AND validation_status = 'verified'
			`, tid).Scan(&currentVerified)
		}); err != nil {
			t.Fatal(err)
		}
		// Account for active non-expired reserved uploads on clinicA as well.
		var currentReserved int64
		if err := store.WithTenantTx(tenantctx.With(ctx, clinicA), func(tx pgx.Tx, tid uuid.UUID) error {
			return tx.QueryRow(ctx, `
				SELECT COALESCE(SUM(expected_size_bytes), 0)::bigint
				FROM media_uploads
				WHERE tenant_id = $1 AND status = 'reserved' AND expires_at > now()
			`, tid).Scan(&currentReserved)
		}); err != nil {
			t.Fatal(err)
		}
		fillerSize := media.TenantQuotaLimit - currentVerified - currentReserved - 500
		if fillerSize <= 0 {
			t.Fatalf("unexpectedly small remaining quota: %d", fillerSize)
		}
		seedAsset(clinicA, ownerA, "public", "verified", fillerSize)

		// Race two simultaneous 300-byte reservations: only one can fit in the remaining 500 bytes.
		const workers = 2
		start := make(chan struct{})
		type raceResult struct {
			code int
			body string
		}
		results := make(chan raceResult, workers)
		var wg sync.WaitGroup
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				<-start
				body := `{"original_name":"race-` + string(rune('a'+idx)) + `.png","mime_type":"image/png","size_bytes":300,"access_class":"public"}`
				res := request(http.MethodPost, hostA, "/v1/admin/media/upload-url", body, clinicA)
				results <- raceResult{code: res.Code, body: res.Body.String()}
			}(i)
		}
		close(start)
		wg.Wait()
		close(results)

		createdCount, rejectedCount := 0, 0
		for res := range results {
			switch res.code {
			case http.StatusCreated:
				createdCount++
			case http.StatusForbidden:
				if !strings.Contains(res.body, `"QUOTA_EXCEEDED"`) {
					t.Fatalf("unexpected 403 body: %s", res.body)
				}
				rejectedCount++
			default:
				t.Fatalf("unexpected concurrent quota status %d: %s", res.code, res.body)
			}
		}
		if createdCount != 1 || rejectedCount != 1 {
			t.Fatalf("expected 1 created and 1 rejected reservation, got created=%d rejected=%d", createdCount, rejectedCount)
		}

		// Verify total usage never exceeded TenantQuotaLimit and only 1 new reservation exists.
		var totalUsed int64
		var raceRows int
		if err := store.WithTenantTx(tenantctx.With(ctx, clinicA), func(tx pgx.Tx, tid uuid.UUID) error {
			if err := tx.QueryRow(ctx, `
				SELECT (
					COALESCE((SELECT SUM(size_bytes) FROM media_assets WHERE tenant_id = $1 AND validation_status = 'verified'), 0) +
					COALESCE((SELECT SUM(expected_size_bytes) FROM media_uploads WHERE tenant_id = $1 AND status = 'reserved' AND expires_at > now()), 0)
				)::bigint
			`, tid).Scan(&totalUsed); err != nil {
				return err
			}
			return tx.QueryRow(ctx, `
				SELECT count(*) FROM media_uploads
				WHERE tenant_id = $1 AND status = 'reserved' AND original_name LIKE 'race-%'
			`, tid).Scan(&raceRows)
		}); err != nil {
			t.Fatal(err)
		}
		if totalUsed > media.TenantQuotaLimit || raceRows != 1 {
			t.Fatalf("quota invariant violated: totalUsed=%d limit=%d raceRows=%d", totalUsed, media.TenantQuotaLimit, raceRows)
		}

		// Clinic B quota remains independent while Clinic A has only 200 bytes left.
		serviceB := media.NewServiceWithStore(store, media.NewMockStorageProvider())
		if _, err := serviceB.RequestStagingUpload(tenantctx.With(ctx, clinicB), clinicB, ownerB, media.RequestUploadInput{
			OriginalName: "clinic-b.png", MimeType: "image/png", SizeBytes: 500, AccessClass: "public",
		}); err != nil {
			t.Fatalf("clinic B reservation failed despite independent quota: %v", err)
		}

		// Expire the winning race reservation and confirm the 300-byte slot becomes available again.
		if err := store.WithTenantTx(tenantctx.With(ctx, clinicA), func(tx pgx.Tx, tid uuid.UUID) error {
			_, err := tx.Exec(ctx, `
				UPDATE media_uploads
				SET expires_at = now() - interval '1 minute'
				WHERE tenant_id = $1 AND status = 'reserved' AND original_name LIKE 'race-%'
			`, tid)
			return err
		}); err != nil {
			t.Fatal(err)
		}
		storageA := media.NewMockStorageProvider()
		serviceA := media.NewServiceWithStore(store, storageA)
		reclaimed, err := serviceA.RequestStagingUpload(tenantctx.With(ctx, clinicA), clinicA, ownerA, media.RequestUploadInput{
			OriginalName: "reclaimed.png", MimeType: "image/png", SizeBytes: 300, AccessClass: "public",
		})
		if err != nil {
			t.Fatalf("expected expired reservation quota to be reclaimed, got %v", err)
		}

		// Finalizing a 300-byte reservation with an actual 100-byte file frees 200 bytes (leaving 400 bytes free).
		storageA.PutMockObject(reclaimed.StagingKey, &media.ObjectMeta{
			Key: reclaimed.StagingKey, Size: 100, ContentType: "image/png",
			Data: []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1A, '\n', 0x00, 0x00, 0x00, 0x0D},
		})
		if _, err := serviceA.FinalizeUpload(tenantctx.With(ctx, clinicA), clinicA, ownerA, media.FinalizeUploadInput{
			UploadID: reclaimed.UploadID,
		}); err != nil {
			t.Fatalf("finalize reclaimed upload: %v", err)
		}
		if _, err := serviceA.RequestStagingUpload(tenantctx.With(ctx, clinicA), clinicA, ownerA, media.RequestUploadInput{
			OriginalName: "after-finalize.png", MimeType: "image/png", SizeBytes: 350, AccessClass: "public",
		}); err != nil {
			t.Fatalf("expected finalize headroom release to allow 350-byte upload, got %v", err)
		}
	})
}

type liveFaultStorage struct {
	*media.MockStorageProvider
	mu             sync.Mutex
	failDeleteOnce bool
	copyDsts       []string
}

func (l *liveFaultStorage) CopyObject(ctx context.Context, srcKey, dstKey string) error {
	l.mu.Lock()
	l.copyDsts = append(l.copyDsts, dstKey)
	l.mu.Unlock()
	return l.MockStorageProvider.CopyObject(ctx, srcKey, dstKey)
}

func (l *liveFaultStorage) DeleteObject(ctx context.Context, key string) error {
	l.mu.Lock()
	fail := l.failDeleteOnce
	l.failDeleteOnce = false
	l.mu.Unlock()
	if fail {
		return errors.New("injected staging delete failure")
	}
	return l.MockStorageProvider.DeleteObject(ctx, key)
}
