package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"psychology/api/internal/blog"
	"psychology/api/internal/courses"
	"psychology/api/internal/domain"
	"psychology/api/internal/domain/domaindb"
	"psychology/api/internal/education"
	"psychology/api/internal/platform/cache"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"
	"psychology/api/internal/settings"
	"psychology/api/internal/settings/settingsdb"
	"psychology/api/internal/testsupport/dbfixture"
	"psychology/api/internal/workshops"
	"psychology/api/internal/workshops/workshopsdb"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func TestCacheInvalidation_LiveProducersAliasesAndIsolation(t *testing.T) {
	ctx := context.Background()
	adminPool := dbfixture.Connect(t, dbfixture.AdminDSN, "phase1_admin")
	appPool := dbfixture.Connect(t, dbfixture.AppDSN, "app_user")
	workerPool := dbfixture.Connect(t, dbfixture.WorkerDSN, "worker_user")

	appStore := db.NewStore(appPool)
	suffix := uuid.NewString()[:8]

	tenantA := uuid.New()
	tenantB := uuid.New()
	ownerA := uuid.New()
	ownerB := uuid.New()

	hostAPrimary := "clinic-a-" + suffix + ".ir"
	hostAAlias := "www.clinic-a-" + suffix + ".ir"
	hostAUnverified := "pending-a-" + suffix + ".ir"
	hostBPrimary := "clinic-b-" + suffix + ".ir"
	hostBAlias := "www.clinic-b-" + suffix + ".ir"

	if _, err := adminPool.Exec(ctx, `
		INSERT INTO tenants (id, slug, name, status) VALUES
			($1, $3, 'Clinic A', 'active'),
			($2, $4, 'Clinic B', 'active')
	`, tenantA, tenantB, "clinic-a-"+suffix, "clinic-b-"+suffix); err != nil {
		t.Fatalf("seed tenants: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `
		INSERT INTO domains (tenant_id, host, is_primary, is_verified) VALUES
			($1, $3, true,  true),
			($1, $4, false, true),
			($1, $5, false, false),
			($2, $6, true,  true),
			($2, $7, false, true)
	`, tenantA, tenantB, hostAPrimary, hostAAlias, hostAUnverified, hostBPrimary, hostBAlias); err != nil {
		t.Fatalf("seed domains: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `
		INSERT INTO panel_identities (id, email, password_hash, full_name, status) VALUES
			($1, $3, 'hash', 'Owner A', 'active'),
			($2, $4, 'hash', 'Owner B', 'active')
	`, ownerA, ownerB, "owner-a-"+suffix+"@clinic.ir", "owner-b-"+suffix+"@clinic.ir"); err != nil {
		t.Fatalf("seed panel identities: %v", err)
	}
	if _, err := adminPool.Exec(ctx, `
		INSERT INTO memberships (tenant_id, user_id, role) VALUES
			($1, $3, 'owner'),
			($2, $4, 'owner')
	`, tenantA, tenantB, ownerA, ownerB); err != nil {
		t.Fatalf("seed memberships: %v", err)
	}

	t.Cleanup(func() {
		cleanCtx := context.Background()
		for _, tid := range []uuid.UUID{tenantA, tenantB} {
			_, _ = adminPool.Exec(cleanCtx, `DELETE FROM outbox_events WHERE tenant_id = $1`, tid)
			_, _ = adminPool.Exec(cleanCtx, `DELETE FROM workshop_registrations WHERE tenant_id = $1`, tid)
			_, _ = adminPool.Exec(cleanCtx, `DELETE FROM workshops WHERE tenant_id = $1`, tid)
			_, _ = adminPool.Exec(cleanCtx, `DELETE FROM course_lessons WHERE tenant_id = $1`, tid)
			_, _ = adminPool.Exec(cleanCtx, `DELETE FROM courses WHERE tenant_id = $1`, tid)
			_, _ = adminPool.Exec(cleanCtx, `DELETE FROM blog_posts WHERE tenant_id = $1`, tid)
			_, _ = adminPool.Exec(cleanCtx, `DELETE FROM media_assets WHERE tenant_id = $1`, tid)
			_, _ = adminPool.Exec(cleanCtx, `DELETE FROM site_settings WHERE tenant_id = $1`, tid)
			_, _ = adminPool.Exec(cleanCtx, `DELETE FROM memberships WHERE tenant_id = $1`, tid)
			_, _ = adminPool.Exec(cleanCtx, `DELETE FROM domains WHERE tenant_id = $1`, tid)
			_, _ = adminPool.Exec(cleanCtx, `DELETE FROM tenants WHERE id = $1`, tid)
		}
		_, _ = adminPool.Exec(cleanCtx, `DELETE FROM panel_identities WHERE id IN ($1, $2)`, ownerA, ownerB)
	})

	ctxA := tenantctx.With(ctx, tenantA)
	ctxB := tenantctx.With(ctx, tenantB)

	settingsSvc := settings.NewServiceWithStore(appStore)
	blogSvc := blog.NewServiceWithStore(appStore)
	courseSvc := courses.NewAdminCourseServiceWithStore(appStore)
	workshopSvc := workshops.NewService(workshopsdb.New(appPool)).WithCatalogStore(appStore)
	domainResolver := domain.NewResolver(domaindb.New(appPool))

	// Initialize clinic A & B settings.
	if _, err := settingsSvc.UpdateSettings(ctxA, tenantA, settings.UpdateSettingsParams{
		Title: "کلینیک الف", PrimaryColor: "#0284c7", TemplateID: "minimal", ThemeRadius: "md", ThemeScale: "md", PaletteID: "calm-sage",
	}); err != nil {
		t.Fatalf("init settings A: %v", err)
	}
	if _, err := settingsSvc.UpdateSettings(ctxB, tenantB, settings.UpdateSettingsParams{
		Title: "کلینیک ب", PrimaryColor: "#10b981", TemplateID: "minimal", ThemeRadius: "md", ThemeScale: "md", PaletteID: "calm-sage",
	}); err != nil {
		t.Fatalf("init settings B: %v", err)
	}

	// Seed verified private video media asset for A & B courses.
	assetA, assetB := uuid.New(), uuid.New()
	for _, seed := range []struct {
		sctx    context.Context
		assetID uuid.UUID
		ownerID uuid.UUID
	}{
		{ctxA, assetA, ownerA},
		{ctxB, assetB, ownerB},
	} {
		if err := appStore.WithTenantTx(seed.sctx, func(tx pgx.Tx, tid uuid.UUID) error {
			_, err := tx.Exec(ctx, `
				INSERT INTO media_assets (id, tenant_id, uploaded_by, storage_key, original_name, mime_type, size_bytes, access_class, validation_status)
				VALUES ($1, $2, $3, $4, 'lesson.mp4', 'video/mp4', 256, 'course_private', 'verified')
			`, seed.assetID, tid, seed.ownerID, tid.String()+"/"+seed.assetID.String()+".mp4")
			return err
		}); err != nil {
			t.Fatalf("seed course media asset: %v", err)
		}
	}

	// Seed published blog post, published course, and published workshop for A and B via real services.
	postSlugA := "post-a-" + suffix
	postA, err := blogSvc.CreatePost(ctxA, blog.CreatePostParams{
		TenantID: tenantA, Title: "مقاله الف", Slug: postSlugA, SeoDescription: "توضیح",
		ContentBlocks: []blog.ContentBlock{{Type: blog.BlockParagraph, Data: map[string]any{"text": "متن"}}},
		Status:        "published",
	})
	if err != nil {
		t.Fatalf("seed post A: %v", err)
	}
	postSlugB := "post-b-" + suffix
	if _, err := blogSvc.CreatePost(ctxB, blog.CreatePostParams{
		TenantID: tenantB, Title: "مقاله ب", Slug: postSlugB, SeoDescription: "توضیح",
		ContentBlocks: []blog.ContentBlock{{Type: blog.BlockParagraph, Data: map[string]any{"text": "متن"}}},
		Status:        "published",
	}); err != nil {
		t.Fatalf("seed post B: %v", err)
	}

	courseSlugA := "course-a-" + suffix
	courseA, err := courseSvc.CreateCourse(ctxA, tenantA, courses.CreateCourseInput{
		Title: "دوره الف", Slug: courseSlugA, Description: "شرح", InstructorName: "دکتر الف", PriceRials: 100000,
	})
	if err != nil {
		t.Fatalf("create course A: %v", err)
	}
	if _, err := courseSvc.CreateLesson(ctxA, tenantA, courseA.ID, courses.CreateLessonInput{
		Title: "جلسه ۱", MediaAssetID: assetA, DisplayOrder: 1, DurationSeconds: 60, IsFreePreview: true,
	}); err != nil {
		t.Fatalf("create lesson A: %v", err)
	}
	if _, err := courseSvc.PublishCourse(ctxA, tenantA, courseA.ID); err != nil {
		t.Fatalf("publish course A: %v", err)
	}

	courseSlugB := "course-b-" + suffix
	courseB, err := courseSvc.CreateCourse(ctxB, tenantB, courses.CreateCourseInput{
		Title: "دوره ب", Slug: courseSlugB, Description: "شرح", InstructorName: "دکتر ب", PriceRials: 100000,
	})
	if err != nil {
		t.Fatalf("create course B: %v", err)
	}
	if _, err := courseSvc.CreateLesson(ctxB, tenantB, courseB.ID, courses.CreateLessonInput{
		Title: "جلسه ۱", MediaAssetID: assetB, DisplayOrder: 1, DurationSeconds: 60, IsFreePreview: true,
	}); err != nil {
		t.Fatalf("create lesson B: %v", err)
	}
	if _, err := courseSvc.PublishCourse(ctxB, tenantB, courseB.ID); err != nil {
		t.Fatalf("publish course B: %v", err)
	}

	now := time.Now().UTC()
	wsA, err := workshopSvc.CreateWorkshop(ctxA, tenantA, workshops.CreateWorkshopParams{
		Title: "کارگاه الف", Slug: "ws-a-" + suffix, Description: "شرح", InstructorName: "دکتر الف",
		Location: "تهران", StartsAt: now.Add(48 * time.Hour), EndsAt: now.Add(52 * time.Hour),
		RegistrationDeadline: now.Add(24 * time.Hour), Capacity: 10, PriceRials: 50000,
	})
	if err != nil {
		t.Fatalf("create workshop A: %v", err)
	}
	if _, err := workshopSvc.PublishWorkshop(ctxA, tenantA, wsA.ID); err != nil {
		t.Fatalf("publish workshop A: %v", err)
	}
	wsB, err := workshopSvc.CreateWorkshop(ctxB, tenantB, workshops.CreateWorkshopParams{
		Title: "کارگاه ب", Slug: "ws-b-" + suffix, Description: "شرح", InstructorName: "دکتر ب",
		Location: "شیراز", StartsAt: now.Add(48 * time.Hour), EndsAt: now.Add(52 * time.Hour),
		RegistrationDeadline: now.Add(24 * time.Hour), Capacity: 10, PriceRials: 50000,
	})
	if err != nil {
		t.Fatalf("create workshop B: %v", err)
	}
	if _, err := workshopSvc.PublishWorkshop(ctxB, tenantB, wsB.ID); err != nil {
		t.Fatalf("publish workshop B: %v", err)
	}

	drainOutbox := func() {
		if _, err := adminPool.Exec(ctx, `DELETE FROM outbox_events WHERE tenant_id IN ($1, $2)`, tenantA, tenantB); err != nil {
			t.Fatalf("drain outbox: %v", err)
		}
	}
	drainOutbox()

	// Edge cache proxy rendering live PostgreSQL clinic settings per resolved host.
	proxy := cache.NewEdgeCacheProxy(1 * time.Hour)
	var renderMu sync.Mutex
	renders := 0
	upstream := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bypass, _ := cache.ShouldBypassCache(r)
		if bypass {
			w.Header().Set("Cache-Control", "private, no-store")
			_, _ = fmt.Fprintf(w, "private:%s:%s", r.Host, r.URL.Path)
			return
		}
		tid, err := domainResolver.Resolve(r.Context(), r.Host)
		if err != nil {
			http.Error(w, "unknown host", http.StatusNotFound)
			return
		}
		prof, err := settingsSvc.GetPublicProfile(tenantctx.With(r.Context(), tid), tid)
		if err != nil {
			http.Error(w, "profile error", http.StatusInternalServerError)
			return
		}
		renderMu.Lock()
		renders++
		version := renders
		renderMu.Unlock()
		w.Header().Set("Cache-Control", "public, max-age=0, s-maxage=3600")
		_, _ = fmt.Fprintf(w, "host=%s;path=%s;title=%s;palette=%s;v=%d", r.Host, r.URL.Path, prof.Title, prof.PaletteID, version)
	})
	edgeHandler := proxy.Middleware(upstream)

	routesA := []string{
		"/", "/blog", "/blog/" + postSlugA,
		"/courses", "/courses/" + courseSlugA,
		"/workshops", "/workshops/" + wsA.ID.String(),
		"/sitemap.xml",
	}
	routesB := []string{
		"/", "/blog", "/blog/" + postSlugB,
		"/courses", "/courses/" + courseSlugB,
		"/workshops", "/workshops/" + wsB.ID.String(),
		"/sitemap.xml",
	}

	warmAll := func() {
		t.Helper()
		for _, h := range []string{hostAPrimary, hostAAlias} {
			for _, p := range routesA {
				req := httptest.NewRequest(http.MethodGet, "https://"+h+p, nil)
				rec := httptest.NewRecorder()
				edgeHandler.ServeHTTP(rec, req)
				if code := rec.Header().Get("X-Cache"); code != "MISS" && code != "HIT" {
					t.Fatalf("warmup %s%s unexpected X-Cache %q", h, p, code)
				}
				rec2 := httptest.NewRecorder()
				edgeHandler.ServeHTTP(rec2, req)
				if rec2.Header().Get("X-Cache") != "HIT" {
					t.Fatalf("expected %s%s to HIT after warmup, got %q", h, p, rec2.Header().Get("X-Cache"))
				}
			}
		}
		for _, h := range []string{hostBPrimary, hostBAlias} {
			for _, p := range routesB {
				req := httptest.NewRequest(http.MethodGet, "https://"+h+p, nil)
				rec := httptest.NewRecorder()
				edgeHandler.ServeHTTP(rec, req)
				if code := rec.Header().Get("X-Cache"); code != "MISS" && code != "HIT" {
					t.Fatalf("warmup B %s%s unexpected X-Cache %q", h, p, code)
				}
				rec2 := httptest.NewRecorder()
				edgeHandler.ServeHTTP(rec2, req)
				if rec2.Header().Get("X-Cache") != "HIT" {
					t.Fatalf("expected B %s%s to HIT after warmup, got %q", h, p, rec2.Header().Get("X-Cache"))
				}
			}
		}
	}

	assertStatus := func(host string, paths []string, want string) {
		t.Helper()
		for _, p := range paths {
			req := httptest.NewRequest(http.MethodGet, "https://"+host+p, nil)
			rec := httptest.NewRecorder()
			edgeHandler.ServeHTTP(rec, req)
			if got := rec.Header().Get("X-Cache"); got != want {
				t.Fatalf("host %s path %s: expected X-Cache %s, got %s", host, p, want, got)
			}
		}
	}

	type dbEvent struct {
		Host      string
		EventType string
		Paths     []string
	}
	loadPendingEvents := func(tid uuid.UUID) []dbEvent {
		rows, err := workerPool.Query(ctx, `
			SELECT event_type, payload
			FROM outbox_events
			WHERE tenant_id = $1 AND status = 'pending'
			ORDER BY created_at ASC
		`, tid)
		if err != nil {
			t.Fatalf("query pending outbox events: %v", err)
		}
		defer rows.Close()
		var out []dbEvent
		for rows.Next() {
			var evType string
			var raw []byte
			if err := rows.Scan(&evType, &raw); err != nil {
				t.Fatalf("scan outbox row: %v", err)
			}
			var payload cache.OutboxPayload
			if err := json.Unmarshal(raw, &payload); err != nil {
				t.Fatalf("unmarshal payload: %v", err)
			}
			out = append(out, dbEvent{Host: payload.Host, EventType: evType, Paths: payload.Paths})
		}
		return out
	}

	worker := cache.NewOutboxWorker(workerPool, cache.NewProxyPurger(proxy))

	t.Run("settings appearance mutation emits full route family across primary and verified alias", func(t *testing.T) {
		drainOutbox()
		warmAll()

		if _, err := settingsSvc.UpdateAppearance(ctxA, tenantA, settings.UpdateAppearanceParams{
			TemplateID: "clinical", PaletteID: "royal-plum", ThemeRadius: "lg", ThemeScale: "sm",
		}); err != nil {
			t.Fatalf("UpdateAppearance failed: %v", err)
		}

		eventsA := loadPendingEvents(tenantA)
		eventsB := loadPendingEvents(tenantB)
		if len(eventsB) != 0 {
			t.Fatalf("expected 0 outbox events for Tenant B, got %d", len(eventsB))
		}
		if len(eventsA) != 2 {
			t.Fatalf("expected 2 outbox events (primary + verified alias, excluding unverified), got %d: %+v", len(eventsA), eventsA)
		}

		seenHosts := make(map[string]bool)
		for _, ev := range eventsA {
			if ev.EventType != "site.updated" {
				t.Fatalf("unexpected event type: %s", ev.EventType)
			}
			seenHosts[ev.Host] = true
			for _, reqPath := range append(routesA, "/booking", "/therapists") {
				if !slices.Contains(ev.Paths, reqPath) {
					t.Fatalf("outbox host %s missing path %s in %v", ev.Host, reqPath, ev.Paths)
				}
			}
		}
		if !seenHosts[hostAPrimary] || !seenHosts[hostAAlias] || seenHosts[hostAUnverified] {
			t.Fatalf("unexpected verified host set: %+v", seenHosts)
		}

		processed, err := worker.ProcessBatch(ctx, 20)
		if err != nil || processed != 2 {
			t.Fatalf("worker processed %d events (err=%v), want 2", processed, err)
		}

		// Both A primary and A alias routes must now be MISS (evicted), while both B hosts stay HIT.
		assertStatus(hostAPrimary, routesA, "MISS")
		assertStatus(hostAAlias, routesA, "MISS")
		assertStatus(hostBPrimary, routesB, "HIT")
		assertStatus(hostBAlias, routesB, "HIT")
	})

	t.Run("profile update purges all verified aliases without touching tenant B", func(t *testing.T) {
		drainOutbox()
		warmAll()

		if _, err := settingsSvc.UpdateProfile(ctxA, tenantA, settings.UpdateProfileParams{
			Title: "کلینیک الف نسخه جدید", PrimaryColor: "#0f766e",
		}); err != nil {
			t.Fatalf("UpdateProfile failed: %v", err)
		}

		processed, err := worker.ProcessBatch(ctx, 20)
		if err != nil || processed != 2 {
			t.Fatalf("expected 2 processed site.updated events, got %d (err=%v)", processed, err)
		}

		assertStatus(hostAPrimary, routesA, "MISS")
		assertStatus(hostAAlias, routesA, "MISS")
		assertStatus(hostBPrimary, routesB, "HIT")
		assertStatus(hostBAlias, routesB, "HIT")
	})

	t.Run("blog slug update invalidates home, list, sitemap, old and new slugs on all verified aliases", func(t *testing.T) {
		drainOutbox()
		warmAll()

		newPostSlugA := "post-a-renamed-" + suffix
		if _, err := blogSvc.UpdatePost(ctxA, blog.UpdatePostParams{
			TenantID: tenantA, ID: postA.ID, Title: "مقاله ویرایش‌شده الف", Slug: newPostSlugA,
			ContentBlocks: []blog.ContentBlock{{Type: blog.BlockParagraph, Data: map[string]any{"text": "ویرایش"}}},
		}); err != nil {
			t.Fatalf("UpdatePost failed: %v", err)
		}

		eventsA := loadPendingEvents(tenantA)
		if len(eventsA) != 2 {
			t.Fatalf("expected 2 blog.updated events, got %d", len(eventsA))
		}
		for _, ev := range eventsA {
			for _, want := range []string{"/", "/blog", "/sitemap.xml", "/blog/" + postSlugA, "/blog/" + newPostSlugA} {
				if !slices.Contains(ev.Paths, want) {
					t.Fatalf("blog.updated for %s missing %s in %v", ev.Host, want, ev.Paths)
				}
			}
		}

		processed, err := worker.ProcessBatch(ctx, 20)
		if err != nil || processed != 2 {
			t.Fatalf("worker processed %d blog events (err=%v)", processed, err)
		}

		purgedBlogPaths := []string{"/", "/blog", "/blog/" + postSlugA, "/sitemap.xml"}
		untouchedBlogNeighbor := []string{"/courses/" + courseSlugA}
		assertStatus(hostAPrimary, purgedBlogPaths, "MISS")
		assertStatus(hostAAlias, purgedBlogPaths, "MISS")
		assertStatus(hostAPrimary, untouchedBlogNeighbor, "HIT")
		assertStatus(hostBPrimary, routesB, "HIT")
		assertStatus(hostBAlias, routesB, "HIT")
		postSlugA = newPostSlugA
		routesA[2] = "/blog/" + postSlugA
	})

	t.Run("course rename and workshop mutation invalidate detail, list, home, sitemap across aliases", func(t *testing.T) {
		drainOutbox()
		warmAll()

		newCourseSlugA := "course-a-renamed-" + suffix
		if _, err := courseSvc.UpdateCourse(ctxA, tenantA, courseA.ID, courses.UpdateCourseInput{
			Title: "دوره الف جدید", Slug: newCourseSlugA,
		}); err != nil {
			t.Fatalf("UpdateCourse failed: %v", err)
		}
		if _, err := workshopSvc.UpdateWorkshop(ctxA, tenantA, wsA.ID, workshops.UpdateWorkshopParams{
			Title: ptrString("کارگاه الف جدید"),
		}); err != nil {
			t.Fatalf("UpdateWorkshop failed: %v", err)
		}

		eventsA := loadPendingEvents(tenantA)
		if len(eventsA) != 4 {
			t.Fatalf("expected 4 education.updated events (2 mutations x 2 verified domains), got %d", len(eventsA))
		}
		allEvPaths := make([]string, 0)
		for _, ev := range eventsA {
			allEvPaths = append(allEvPaths, ev.Paths...)
		}
		for _, want := range []string{
			"/", "/courses", "/workshops", "/sitemap.xml",
			"/courses/" + courseSlugA, "/courses/" + newCourseSlugA,
			"/workshops/" + wsA.ID.String(),
		} {
			if !slices.Contains(allEvPaths, want) {
				t.Fatalf("missing expected education invalidation path %s in %v", want, allEvPaths)
			}
		}

		processed, err := worker.ProcessBatch(ctx, 20)
		if err != nil || processed != 4 {
			t.Fatalf("worker processed %d education events (err=%v)", processed, err)
		}

		purgedEduPaths := []string{
			"/", "/courses", "/courses/" + courseSlugA,
			"/workshops", "/workshops/" + wsA.ID.String(), "/sitemap.xml",
		}
		assertStatus(hostAPrimary, purgedEduPaths, "MISS")
		assertStatus(hostAAlias, purgedEduPaths, "MISS")
		assertStatus(hostBPrimary, routesB, "HIT")
		assertStatus(hostBAlias, routesB, "HIT")
		courseSlugA = newCourseSlugA
		routesA[4] = "/courses/" + courseSlugA
	})

	t.Run("ArvanCloudPurger dispatches purge URLs for each verified alias host", func(t *testing.T) {
		drainOutbox()
		var reqMu sync.Mutex
		purgedURLsByHost := make(map[string][]string)
		arvanClient := &http.Client{
			Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
				var body struct {
					Purge string   `json:"purge"`
					URLs  []string `json:"urls"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					rec := httptest.NewRecorder()
					rec.WriteHeader(http.StatusBadRequest)
					return rec.Result(), nil
				}
				reqMu.Lock()
				for _, u := range body.URLs {
					if strings.Contains(u, hostAAlias) {
						purgedURLsByHost[hostAAlias] = append(purgedURLsByHost[hostAAlias], u)
					} else if strings.Contains(u, hostAPrimary) {
						purgedURLsByHost[hostAPrimary] = append(purgedURLsByHost[hostAPrimary], u)
					}
				}
				reqMu.Unlock()
				rec := httptest.NewRecorder()
				rec.WriteHeader(http.StatusOK)
				return rec.Result(), nil
			}),
		}

		arvanPurger := cache.NewArvanCloudPurger("Apikey test-secret", arvanClient)
		arvanWorker := cache.NewOutboxWorker(workerPool, arvanPurger)

		if _, err := settingsSvc.UpdateAppearance(ctxA, tenantA, settings.UpdateAppearanceParams{
			TemplateID: "minimal", PaletteID: "calm-sage", ThemeRadius: "md", ThemeScale: "md",
		}); err != nil {
			t.Fatalf("UpdateAppearance for Arvan test failed: %v", err)
		}
		processed, err := arvanWorker.ProcessBatch(ctx, 20)
		if err != nil || processed != 2 {
			t.Fatalf("arvanWorker processed %d events (err=%v)", processed, err)
		}
		if len(purgedURLsByHost[hostAPrimary]) == 0 || len(purgedURLsByHost[hostAAlias]) == 0 {
			t.Fatalf("expected ArvanCloudPurger requests for both verified hosts, got %+v", purgedURLsByHost)
		}
	})

	t.Run("rolled back transaction and failed mutations emit zero outbox events", func(t *testing.T) {
		drainOutbox()
		warmAll()

		beforeSettings, err := settingsSvc.GetSettings(ctxA, tenantA)
		if err != nil {
			t.Fatalf("GetSettings before rollback test: %v", err)
		}

		errBoom := errors.New("intentional rollback")
		txErr := appStore.WithTenantTx(ctxA, func(tx pgx.Tx, tid uuid.UUID) error {
			if _, err := settingsdb.New(tx).UpsertSiteAppearance(ctx, settingsdb.UpsertSiteAppearanceParams{
				TenantID:        pgtype.UUID{Bytes: tid, Valid: true},
				TemplateID:      "clinical",
				TemplateVersion: "1.0.0",
				PaletteID:       "ocean-trust",
				ThemeRadius:     "sm",
				ThemeScale:      "sm",
			}); err != nil {
				return err
			}
			if err := education.InvalidateCatalog(ctx, tx, tid, "/", "/courses", "/sitemap.xml"); err != nil {
				return err
			}
			return errBoom
		})
		if !errors.Is(txErr, errBoom) {
			t.Fatalf("expected intentional rollback error, got %v", txErr)
		}

		afterSettings, err := settingsSvc.GetSettings(ctxA, tenantA)
		if err != nil {
			t.Fatalf("GetSettings after rollback test: %v", err)
		}
		if afterSettings.TemplateID != beforeSettings.TemplateID || afterSettings.PaletteID != beforeSettings.PaletteID {
			t.Fatalf("expected settings unchanged on rollback: got (%s,%s) want (%s,%s)",
				afterSettings.TemplateID, afterSettings.PaletteID, beforeSettings.TemplateID, beforeSettings.PaletteID)
		}

		// Direct validation failures on services must also produce zero outbox events.
		_, _ = settingsSvc.UpdateAppearance(ctxA, tenantA, settings.UpdateAppearanceParams{
			TemplateID: "invalid-template", PaletteID: "calm-sage",
		})
		_, _ = blogSvc.UpdatePost(ctxA, blog.UpdatePostParams{
			TenantID: tenantA, ID: uuid.New(), Title: "Missing", Slug: "missing",
		})
		invalidPrice := int64(-100)
		_, _ = courseSvc.UpdateCourse(ctxA, tenantA, courseA.ID, courses.UpdateCourseInput{
			PriceRials: &invalidPrice,
		})
		zeroCap := 0
		_, _ = workshopSvc.UpdateWorkshop(ctxA, tenantA, wsA.ID, workshops.UpdateWorkshopParams{
			Capacity: &zeroCap,
		})

		if events := loadPendingEvents(tenantA); len(events) != 0 {
			t.Fatalf("expected 0 outbox events after rollbacks/failures, got %+v", events)
		}
		assertStatus(hostAPrimary, routesA, "HIT")
		assertStatus(hostAAlias, routesA, "HIT")
	})

	t.Run("private routes always bypass edge cache even on verified domains", func(t *testing.T) {
		for _, priv := range []string{
			"/admin/site",
			"/account/courses",
			"/appointments/apt-123",
			"/workshops/registrations/reg-123",
			"/preview?template=clinical",
			"/blog?search=anxiety",
		} {
			req := httptest.NewRequest(http.MethodGet, "https://"+hostAPrimary+priv, nil)
			rec := httptest.NewRecorder()
			edgeHandler.ServeHTTP(rec, req)
			if rec.Header().Get("X-Cache") != "BYPASS" {
				t.Fatalf("expected private route %s to BYPASS, got %s", priv, rec.Header().Get("X-Cache"))
			}
		}
	})
}

func ptrString(s string) *string {
	return &s
}
