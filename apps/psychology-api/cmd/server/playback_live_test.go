package main

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"psychology/api/internal/auth"
	"psychology/api/internal/auth/authdb"
	"psychology/api/internal/blog"
	"psychology/api/internal/courses"
	"psychology/api/internal/domain"
	"psychology/api/internal/domain/domaindb"
	"psychology/api/internal/media"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"
	"psychology/api/internal/testsupport/dbfixture"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func TestPublicMedia_LivePlaybackExpiryRefreshAndIsolation(t *testing.T) {
	ctx := context.Background()
	appPool := dbfixture.Connect(t, dbfixture.AppDSN, "app_user")
	store := db.NewStore(appPool)

	clinicA, clinicB := uuid.New(), uuid.New()
	ownerA := uuid.New()
	buyerA := uuid.New()
	hostA := clinicA.String() + ".playback.test"
	hostB := clinicB.String() + ".playback.test"

	t.Cleanup(func() {
		cleanCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		_, _ = appPool.Exec(cleanCtx, "DELETE FROM tenants WHERE id IN ($1, $2)", clinicA, clinicB)
		_, _ = appPool.Exec(cleanCtx, "DELETE FROM panel_identities WHERE id = $1", ownerA)
	})

	for _, clinic := range []uuid.UUID{clinicA, clinicB} {
		if _, err := appPool.Exec(ctx, "INSERT INTO tenants (id, name, slug) VALUES ($1, 'Playback Fixture', $2)", clinic, clinic.String()); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := appPool.Exec(ctx,
		"INSERT INTO panel_identities (id, email, password_hash, full_name) VALUES ($1, $2, 'hash', 'Playback Owner')",
		ownerA, ownerA.String()+"@clinic.test",
	); err != nil {
		t.Fatal(err)
	}

	var videoID, coverID, courseVideoID, postID, courseID, privateLessonID uuid.UUID
	videoKey := clinicA.String() + "/article-video.mp4"
	coverKey := clinicA.String() + "/article-cover.png"
	courseKey := clinicA.String() + "/course-lesson.mp4"

	if err := store.WithTenantTx(tenantctx.With(ctx, clinicA), func(tx pgx.Tx, tid uuid.UUID) error {
		if _, err := tx.Exec(ctx, "INSERT INTO domains (tenant_id, host, is_primary, is_verified, verified_at) VALUES ($1, $2, true, true, now())", tid, hostA); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO media_assets
			(tenant_id, storage_key, original_name, mime_type, size_bytes, access_class, validation_status, uploaded_by)
			VALUES ($1, $2, 'talk.mp4', 'video/mp4', 4096, 'public', 'verified', $3) RETURNING id`,
			tid, videoKey, ownerA).Scan(&videoID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO media_assets
			(tenant_id, storage_key, original_name, mime_type, size_bytes, access_class, validation_status, uploaded_by)
			VALUES ($1, $2, 'cover.png', 'image/png', 1024, 'public', 'verified', $3) RETURNING id`,
			tid, coverKey, ownerA).Scan(&coverID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO media_assets
			(tenant_id, storage_key, original_name, mime_type, size_bytes, access_class, validation_status, uploaded_by)
			VALUES ($1, $2, 'lesson.mp4', 'video/mp4', 8192, 'course_private', 'verified', $3) RETURNING id`,
			tid, courseKey, ownerA).Scan(&courseVideoID); err != nil {
			return err
		}
		blocksJSON := `[{"type":"video","data":{"media_id":"` + videoID.String() + `","caption":"ویدیو مقاله"}}]`
		if err := tx.QueryRow(ctx, `INSERT INTO blog_posts
			(tenant_id, title, slug, status, published_at, cover_media_id, content_blocks)
			VALUES ($1, 'مقاله ویدیویی', 'video-article', 'published', now(), $2, $3::jsonb) RETURNING id`,
			tid, coverID, blocksJSON).Scan(&postID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO courses
			(tenant_id, title, slug, instructor_name, price_rials, status)
			VALUES ($1, 'دوره خصوصی', 'private-course', 'دکتر الف', 500000, 'published') RETURNING id`,
			tid).Scan(&courseID); err != nil {
			return err
		}
		if err := tx.QueryRow(ctx, `INSERT INTO course_lessons
			(tenant_id, course_id, title, display_order, is_free_preview, media_asset_id)
			VALUES ($1, $2, 'جلسه پولی', 1, false, $3) RETURNING id`,
			tid, courseID, courseVideoID).Scan(&privateLessonID); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "INSERT INTO buyer_accounts (id, tenant_id, phone) VALUES ($1, $2, '09129998877')", buyerA, tid); err != nil {
			return err
		}
		return nil
	}); err != nil {
		t.Fatalf("seed clinic A: %v", err)
	}

	if err := store.WithTenantTx(tenantctx.With(ctx, clinicB), func(tx pgx.Tx, tid uuid.UUID) error {
		_, err := tx.Exec(ctx, "INSERT INTO domains (tenant_id, host, is_primary, is_verified, verified_at) VALUES ($1, $2, true, true, now())", tid, hostB)
		return err
	}); err != nil {
		t.Fatalf("seed clinic B: %v", err)
	}

	baseTime := time.Date(2026, 11, 28, 10, 0, 0, 0, time.UTC)
	var unixClock atomic.Int64
	unixClock.Store(baseTime.Unix())

	storage := media.NewMockStorageProvider()
	storage.SetClock(func() time.Time { return time.Unix(unixClock.Load(), 0).UTC() })
	storage.PutMockObject(videoKey, &media.ObjectMeta{Key: videoKey, Size: 4096, ContentType: "video/mp4"})
	storage.PutMockObject(coverKey, &media.ObjectMeta{Key: coverKey, Size: 1024, ContentType: "image/png"})
	storage.PutMockObject(courseKey, &media.ObjectMeta{Key: courseKey, Size: 8192, ContentType: "video/mp4"})

	domainResolver := domain.NewResolver(domaindb.New(appPool))
	authService := auth.NewServiceWithStore(authdb.New(appPool), store)
	mediaService := media.NewServiceWithStore(store, storage)
	mediaHandler := media.NewHandler(mediaService, domainResolver, authService)
	blogHandler := blog.NewHandler(blog.NewServiceWithStore(store), domainResolver, authService)
	buyerSvc := courses.NewBuyerServiceWithStore(store, courses.NewMockOTPSender(), mediaService)

	r := chi.NewRouter()
	r.Route("/v1", func(v1 chi.Router) {
		mediaHandler.MountRoutes(v1)
		blogHandler.MountRoutes(v1)
	})

	doGet := func(host, path string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodGet, path, nil)
		req.Host = host
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		return rec
	}

	playbackPath := "/v1/public/media/" + videoID.String() + "/playback"

	// 1. Initial on-demand playback redirect issues 5-min grant with private, no-store.
	rec1 := doGet(hostA, playbackPath)
	if rec1.Code != http.StatusFound || rec1.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("initial playback redirect: code=%d cache=%q body=%s", rec1.Code, rec1.Header().Get("Cache-Control"), rec1.Body.String())
	}
	u1, err := url.Parse(rec1.Header().Get("Location"))
	if err != nil {
		t.Fatalf("parse first location: %v", err)
	}
	exp1, _ := strconv.ParseInt(u1.Query().Get("expires_at"), 10, 64)
	if exp1 != baseTime.Add(media.StreamURLTTL).Unix() {
		t.Fatalf("expected expires_at=%d, got %d (%s)", baseTime.Add(media.StreamURLTTL).Unix(), exp1, u1.String())
	}

	// 2. Advance fixture time past the 5-minute TTL (+6m) and replay the exact same un-signed playback path from cached HTML.
	later := baseTime.Add(6 * time.Minute)
	unixClock.Store(later.Unix())
	rec2 := doGet(hostA, playbackPath)
	if rec2.Code != http.StatusFound || rec2.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("refreshed playback redirect: code=%d cache=%q", rec2.Code, rec2.Header().Get("Cache-Control"))
	}
	u2, err := url.Parse(rec2.Header().Get("Location"))
	if err != nil {
		t.Fatalf("parse refreshed location: %v", err)
	}
	signed2, _ := strconv.ParseInt(u2.Query().Get("signed_at"), 10, 64)
	exp2, _ := strconv.ParseInt(u2.Query().Get("expires_at"), 10, 64)
	if signed2 != later.Unix() || exp2 <= exp1 {
		t.Fatalf("expected refreshed grant after 5m expiry: signed2=%d exp2=%d (old exp1=%d)", signed2, exp2, exp1)
	}

	// 3. Cross-tenant (Tenant B) denial, course_private denial, and image-on-playback denial.
	for _, tc := range []struct {
		name string
		host string
		path string
		want int
	}{
		{"tenant B host denied", hostB, playbackPath, http.StatusNotFound},
		{"course_private denied on /playback", hostA, "/v1/public/media/" + courseVideoID.String() + "/playback", http.StatusForbidden},
		{"course_private denied on /stream-url", hostA, "/v1/public/media/" + courseVideoID.String() + "/stream-url", http.StatusForbidden},
		{"image asset denied on /playback", hostA, "/v1/public/media/" + coverID.String() + "/playback", http.StatusNotFound},
	} {
		res := doGet(tc.host, tc.path)
		if res.Code != tc.want || !strings.Contains(res.Header().Get("Cache-Control"), "no-store") {
			t.Errorf("%s: got status=%d cache=%q, want=%d (no-store)", tc.name, res.Code, res.Header().Get("Cache-Control"), tc.want)
		}
	}

	// Course private video still requires active buyer entitlement on courses boundary.
	if _, err := buyerSvc.GetMyCourseDetail(tenantctx.With(ctx, clinicA), clinicA, buyerA, courseID); err == nil {
		t.Fatalf("expected un-entitled buyer denied course detail, got nil error")
	}
	if _, err := buyerSvc.GetPrivateLessonStreamURL(tenantctx.With(ctx, clinicA), clinicA, buyerA, courseID, privateLessonID); err == nil {
		t.Fatalf("expected un-entitled buyer denied private lesson stream, got nil error")
	}

	// 4. Unpublishing the article revokes playback immediately even when stale HTML still embeds /playback.
	if err := store.WithTenantTx(tenantctx.With(ctx, clinicA), func(tx pgx.Tx, tid uuid.UUID) error {
		_, err := tx.Exec(ctx, "UPDATE blog_posts SET status = 'draft' WHERE tenant_id = $1 AND id = $2", tid, postID)
		return err
	}); err != nil {
		t.Fatal(err)
	}
	resAfterUnpublish := doGet(hostA, playbackPath)
	if resAfterUnpublish.Code != http.StatusNotFound || resAfterUnpublish.Header().Get("Cache-Control") != "private, no-store" {
		t.Fatalf("unpublished article playback must be denied 404 no-store, got %d %q", resAfterUnpublish.Code, resAfterUnpublish.Header().Get("Cache-Control"))
	}
}
