package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"psychology/api/internal/blog"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func checkBlogCatalog(t *testing.T, store *db.Store, tenant, otherTenant, owner uuid.UUID, host, otherHost, token string, foreignCover uuid.UUID,
	serve func(http.ResponseWriter, *http.Request)) {
	t.Helper()
	ctx := context.Background()
	var cover uuid.UUID
	if err := store.WithTenantTx(tenantctx.With(ctx, tenant), func(tx pgx.Tx, tid uuid.UUID) error {
		return tx.QueryRow(ctx, `INSERT INTO media_assets
			(tenant_id,storage_key,original_name,mime_type,size_bytes,access_class,validation_status,uploaded_by)
			VALUES ($1,$2,'article.png','image/png',128,'public','verified',$3) RETURNING id`,
			tid, tid.String()+"/test-article.png", owner).Scan(&cover)
	}); err != nil {
		t.Fatal(err)
	}

	requestForTenant := func(method, requestHost, path, body string, selected uuid.UUID) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Host = requestHost
		r.Header.Set("X-Forwarded-Host", host)
		if strings.HasPrefix(path, "/v1/admin/") {
			r.Header.Set("Authorization", "Bearer "+token)
			r.Header.Set("X-Tenant-ID", selected.String())
			r.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		serve(rec, r)
		return rec
	}
	request := func(method, requestHost, path, body string) *httptest.ResponseRecorder {
		return requestForTenant(method, requestHost, path, body, tenant)
	}
	admin := "/v1/admin/blog"
	list := "/v1/public/blog"
	detail := list + "/blog-catalog-a"
	image := "/v1/public/media/" + cover.String() + "/image"
	stream := "/v1/public/media/" + cover.String() + "/stream-url"
	body := func(coverID uuid.UUID) string {
		return `{"title":"مقالهٔ مطب الف","slug":"blog-catalog-a","author_name":"  نویسندهٔ   مطب الف ",` +
			`"category":"روابط","is_featured":true,"content_blocks":[{"type":"paragraph","data":{"text":"متن مقاله"}}],"cover_media_id":"` + coverID.String() + `"}`
	}
	t.Run("blog metadata can only be published by its clinic with verified media", func(t *testing.T) {
		if res := request(http.MethodPost, host, admin, body(foreignCover)); res.Code != http.StatusBadRequest {
			t.Errorf("foreign cover must be rejected: %d %s", res.Code, res.Body.String())
		}
		for _, path := range []string{image, stream} {
			if res := request(http.MethodGet, host, path, ""); res.Code != http.StatusNotFound {
				t.Errorf("unpublished cover URL issued: %d", res.Code)
			}
		}
		res := request(http.MethodPost, host, admin, body(cover))
		var article struct {
			ID uuid.UUID `json:"id"`
		}
		if err := json.Unmarshal(res.Body.Bytes(), &article); err != nil || res.Code != http.StatusCreated || article.ID == uuid.Nil {
			t.Fatalf("create blog draft: %d %s, %v", res.Code, res.Body.String(), err)
		}
		if res := request(http.MethodGet, host, detail, ""); res.Code != http.StatusNotFound {
			t.Fatalf("draft detail is accessible: %d %s", res.Code, res.Body.String())
		}
		if res := request(http.MethodGet, host, list, ""); res.Code != http.StatusOK ||
			strings.Contains(res.Body.String(), "blog-catalog-a") {
			t.Fatalf("draft visibility in public list: %d %s", res.Code, res.Body.String())
		}
		adminPost := admin + "/" + article.ID.String()
		t.Run("admin reads require verified scope", func(t *testing.T) {
			service := blog.NewServiceWithStore(store)
			for _, invalid := range []context.Context{ctx, tenantctx.With(ctx, otherTenant)} {
				if _, err := service.GetAdminPost(invalid, tenant, article.ID); !errors.Is(err, db.ErrNoTenant) {
					t.Errorf("admin detail without matching scope: %v", err)
				}
				if _, err := service.ListAdminPosts(invalid, tenant, nil); !errors.Is(err, db.ErrNoTenant) {
					t.Errorf("admin list without matching scope: %v", err)
				}
			}
			scopeB := tenantctx.With(ctx, otherTenant)
			if _, err := service.GetAdminPost(scopeB, otherTenant, article.ID); !errors.Is(err, blog.ErrPostNotFound) {
				t.Errorf("admin detail with another clinic's article ID: %v", err)
			}
			if err := store.WithTenantTx(scopeB, func(tx pgx.Tx, _ uuid.UUID) error {
				var visible bool
				err := tx.QueryRow(ctx, "SELECT EXISTS (SELECT 1 FROM blog_posts WHERE id=$1)", article.ID).Scan(&visible)
				if err == nil && visible {
					t.Error("RLS exposed clinic A's draft under clinic B's database scope")
				}
				return err
			}); err != nil {
				t.Fatal(err)
			}
		})
		t.Run("private draft paths enforce tenant membership", func(t *testing.T) {
			for _, path := range []string{admin + "?status=draft", adminPost} {
				res := request(http.MethodGet, host, path, "")
				if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), article.ID.String()) ||
					!strings.Contains(res.Body.String(), `"status":"draft"`) || res.Header().Get("Cache-Control") != "private, no-store" {
					t.Errorf("owner draft read %s: %d %v %s", path, res.Code, res.Header(), res.Body.String())
				}
				res = requestForTenant(http.MethodGet, otherHost, path, "", otherTenant)
				if res.Code != http.StatusForbidden || strings.Contains(res.Body.String(), article.ID.String()) ||
					res.Header().Get("Cache-Control") != "private, no-store" {
					t.Errorf("foreign draft read %s: %d %v %s", path, res.Code, res.Header(), res.Body.String())
				}
			}
			res := requestForTenant(http.MethodPost, otherHost, adminPost+"/publish", "", otherTenant)
			if res.Code != http.StatusForbidden {
				t.Errorf("foreign draft publication: %d %s", res.Code, res.Body.String())
			}
		})
		if res := request(http.MethodPut, host, adminPost, `{"category":"  روابط "}`); res.Code != http.StatusOK ||
			!strings.Contains(res.Body.String(), `"slug":"blog-catalog-a"`) ||
			!strings.Contains(res.Body.String(), "متن مقاله") || !strings.Contains(res.Body.String(), cover.String()) {
			t.Fatalf("metadata edit changed existing article content: %d %s", res.Code, res.Body.String())
		}
		if res := request(http.MethodPut, host, adminPost, `{"category":"`+strings.Repeat("ا", 81)+`"}`); res.Code != http.StatusBadRequest {
			t.Fatalf("long category was accepted: %d %s", res.Code, res.Body.String())
		}
		if res := request(http.MethodGet, host, image, ""); res.Code != http.StatusNotFound {
			t.Errorf("draft cover URL issued: %d", res.Code)
		}

		if res := request(http.MethodPost, host, adminPost+"/publish", ""); res.Code != http.StatusOK {
			t.Fatalf("publish blog post: %d %s", res.Code, res.Body.String())
		}
		for _, path := range []string{list, detail} {
			res := request(http.MethodGet, host, path, "")
			for _, field := range []string{`"author_name":"نویسندهٔ مطب الف"`, `"category":"روابط"`, `"is_featured":true`, cover.String()} {
				if res.Code != http.StatusOK || !strings.Contains(res.Body.String(), field) {
					t.Errorf("%s omitted %s: %d %s", path, field, res.Code, res.Body.String())
				}
			}
			if strings.Contains(res.Body.String(), `"tenant_id"`) || (path == list && !strings.HasPrefix(res.Body.String(), "[")) {
				t.Errorf("wrong public response shape: %s", res.Body.String())
			}
		}
		if res := request(http.MethodGet, otherHost, list, ""); strings.Contains(res.Body.String(), "blog-catalog-a") {
			t.Errorf("foreign blog item listed: %s", res.Body.String())
		}
		for _, path := range []string{detail, image, stream} {
			if res := request(http.MethodGet, otherHost, path, ""); res.Code != http.StatusNotFound {
				t.Errorf("foreign path %s: %d %s", path, res.Code, res.Body.String())
			}
		}
		if res := request(http.MethodGet, host, image, ""); res.Code != http.StatusFound || !strings.Contains(res.Header().Get("Cache-Control"), "no-store") {
			t.Errorf("public blog cover: %d %v", res.Code, res.Header())
		}
		if res := request(http.MethodPost, host, adminPost+"/unpublish", ""); res.Code != http.StatusOK {
			t.Fatalf("unpublish: %d %s", res.Code, res.Body.String())
		}
		for _, path := range []string{detail, image, stream} {
			if res := request(http.MethodGet, host, path, ""); res.Code != http.StatusNotFound {
				t.Errorf("unpublished path %s: %d %s", path, res.Code, res.Body.String())
			}
		}
		t.Run("outbox failure rolls back publication", func(t *testing.T) {
			before := request(http.MethodGet, host, adminPost, "")
			if before.Code != http.StatusOK || !strings.Contains(before.Body.String(), `"status":"draft"`) {
				t.Fatalf("expected draft before failed publication: %d %s", before.Code, before.Body.String())
			}
			// The primary host is processed first. This second verified domain
			// makes the outbox producer fail after attempting the first insert.
			aliasID := uuid.New()
			scope := tenantctx.With(ctx, tenant)
			if err := store.WithTenantTx(scope, func(tx pgx.Tx, tid uuid.UUID) error {
				_, err := tx.Exec(ctx, `INSERT INTO domains (id, tenant_id, host, is_verified)
					VALUES ($1, $2, '', true)`, aliasID, tid)
				return err
			}); err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() {
				if err := store.WithTenantTx(scope, func(tx pgx.Tx, tid uuid.UUID) error {
					_, err := tx.Exec(ctx, "DELETE FROM domains WHERE tenant_id=$1 AND id=$2", tid, aliasID)
					return err
				}); err != nil {
					t.Error(err)
				}
			})
			if res := request(http.MethodPost, host, adminPost+"/publish", ""); res.Code != http.StatusInternalServerError {
				t.Fatalf("outbox failure must abort publication: %d %s", res.Code, res.Body.String())
			}
			if res := request(http.MethodGet, host, adminPost, ""); res.Code != http.StatusOK || res.Body.String() != before.Body.String() {
				t.Errorf("draft changed after failed publication: %d %s", res.Code, res.Body.String())
			}
			if res := request(http.MethodGet, host, detail, ""); res.Code != http.StatusNotFound {
				t.Errorf("failed publication exposed public detail: %d %s", res.Code, res.Body.String())
			}
		})
		var invalidations int
		if err := store.WithTenantTx(tenantctx.With(ctx, tenant), func(tx pgx.Tx, tid uuid.UUID) error {
			return tx.QueryRow(ctx, `SELECT count(*) FROM outbox_events WHERE tenant_id=$1 AND event_type='blog.updated'
				AND payload->>'host'=$2 AND (payload->'paths') ? '/blog/blog-catalog-a'`, tid, host).Scan(&invalidations)
		}); err != nil || invalidations != 2 {
			t.Errorf("expected cache invalidations on publish and unpublish: %d, %v", invalidations, err)
		}
	})
}
