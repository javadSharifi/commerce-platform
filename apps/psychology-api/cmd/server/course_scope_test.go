package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"psychology/api/internal/testsupport/dbfixture"
	"strings"
	"testing"

	"psychology/api/internal/courses"
	"psychology/api/internal/platform/db"
	"psychology/api/internal/platform/tenantctx"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
)

func checkCourseScope(t *testing.T, store *db.Store, clinicA, clinicB, ownerA, ownerB uuid.UUID,
	hostA, hostB, adminToken string, serve func(http.ResponseWriter, *http.Request)) {
	t.Helper()
	ctx := context.Background()
	assetA, publicAsset, pendingAsset, assetB := uuid.New(), uuid.New(), uuid.New(), uuid.New()
	published, preview, paid := uuid.New(), uuid.New(), uuid.New()
	buyer, otherBuyer := uuid.New(), uuid.New()
	buyerToken, otherToken := uuid.NewString(), uuid.NewString()
	adminTokenB := uuid.NewString()
	if _, err := store.Pool().Exec(ctx, `INSERT INTO panel_sessions (user_id, token_hash, expires_at)
		VALUES ($1,$2,now()+interval '1 hour')`, ownerB, courses.HashToken(adminTokenB)); err != nil {
		t.Fatal(err)
	}

	seed := func(clinic uuid.UUID, run func(pgx.Tx, uuid.UUID) error) {
		t.Helper()
		if err := store.WithTenantTx(tenantctx.With(ctx, clinic), run); err != nil {
			t.Fatal(err)
		}
	}
	seed(clinicA, func(tx pgx.Tx, tid uuid.UUID) error {
		if _, err := tx.Exec(ctx, `INSERT INTO media_assets (id, tenant_id, uploaded_by, storage_key,
			original_name, mime_type, size_bytes, access_class, validation_status)
			VALUES ($1,$4,$5,$6,'lesson.mp4','video/mp4',128,'course_private','verified'),
			       ($2,$4,$5,$7,'public.mp4','video/mp4',128,'public','verified'),
			       ($3,$4,$5,$8,'pending.mp4','video/mp4',128,'course_private','pending')`,
			assetA, publicAsset, pendingAsset, tid, ownerA, "assets/"+assetA.String(), "assets/"+publicAsset.String(), "assets/"+pendingAsset.String()); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO courses (id,tenant_id,title,slug,instructor_name,price_rials,status)
			VALUES ($1,$2,'Scope course','scope-course','Fixture',4000001,'published')`, published, tid); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO course_lessons (id,tenant_id,course_id,media_asset_id,title,is_free_preview)
			VALUES ($1,$4,$5,$3,'Preview',true),($2,$4,$5,$3,'Private',false)`, preview, paid, assetA, tid, published); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO buyer_accounts (id,tenant_id,phone)
			VALUES ($1,$3,'09120001172'),($2,$3,'09120001173')`, buyer, otherBuyer, tid); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO buyer_sessions (tenant_id,buyer_id,token_hash,expires_at)
			VALUES ($1,$2,$4,now()+interval '1 hour'),($1,$3,$5,now()+interval '1 hour')`,
			tid, buyer, otherBuyer, courses.HashToken(buyerToken), courses.HashToken(otherToken)); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `INSERT INTO course_entitlements (tenant_id,buyer_id,course_id,status,course_title_snapshot,price_rials_snapshot,granted_at)
			VALUES ($1,$2,$3,'active','Scope course',4000001,now())`, tid, buyer, published); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `INSERT INTO buyer_otp_codes (tenant_id,phone,code_hash,expires_at)
			VALUES ($1,'09120001174',$2,now()+interval '10 minutes')`, tid, courses.HashToken("280471"))
		return err
	})
	seed(clinicB, func(tx pgx.Tx, tid uuid.UUID) error {
		_, err := tx.Exec(ctx, `INSERT INTO media_assets (id,tenant_id,uploaded_by,storage_key,original_name,mime_type,size_bytes,access_class,validation_status)
			VALUES ($1,$2,$3,$4,'foreign.mp4','video/mp4',128,'course_private','verified')`, assetB, tid, ownerB, "assets/"+assetB.String())
		return err
	})

	request := func(method, host, path, body, token string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(body))
		req.Host = host
		req.Header.Set("Content-Type", "application/json")
		if strings.HasPrefix(path, "/v1/admin/") {
			clinic, session := clinicA, adminToken
			if host == hostB {
				clinic, session = clinicB, adminTokenB
			}
			req.Header.Set("X-Tenant-ID", clinic.String())
			req.AddCookie(&http.Cookie{Name: "session_token", Value: session})
		} else if token != "" {
			req.AddCookie(&http.Cookie{Name: "buyer_session_token", Value: token})
		}
		res := httptest.NewRecorder()
		serve(res, req)
		return res
	}
	t.Run("live checkout persists pending purchase and initiated attempt", func(t *testing.T) {
		courseID := uuid.New()
		seed(clinicA, func(tx pgx.Tx, tenant uuid.UUID) error {
			_, err := tx.Exec(ctx, `INSERT INTO courses (id,tenant_id,title,slug,instructor_name,price_rials,status)
				VALUES ($1,$2,'Checkout snapshot','checkout-scope','Fixture',4567001,'published')`, courseID, tenant)
			return err
		})
		admin := dbfixture.Connect(t, dbfixture.AdminDSN, "phase1_admin")
		if _, err := admin.Exec(ctx, `CREATE FUNCTION fixture_checkout_rollback() RETURNS trigger LANGUAGE plpgsql AS $$
			BEGIN
				IF NEW.status='pending' AND NEW.course_title_snapshot='Checkout snapshot' THEN RAISE check_violation; END IF;
				RETURN NEW;
			END $$;
			CREATE TRIGGER fixture_checkout_rollback BEFORE INSERT ON course_entitlements
			FOR EACH ROW EXECUTE FUNCTION fixture_checkout_rollback();`); err != nil {
			t.Fatal(err)
		}
		clear := func() {
			if _, err := admin.Exec(ctx, `DROP TRIGGER IF EXISTS fixture_checkout_rollback ON course_entitlements;
				DROP FUNCTION IF EXISTS fixture_checkout_rollback();`); err != nil {
				t.Fatal(err)
			}
		}
		t.Cleanup(clear)
		path := "/v1/public/courses/checkout-scope/checkout"
		body := `{"idempotency_key":"` + uuid.NewString() + `","price_rials":1}`
		broken := request(http.MethodPost, hostA, path, body, buyerToken)
		if broken.Code >= 200 && broken.Code < 300 {
			t.Error("checkout succeeded despite entitlement failure")
		}
		var count int
		if err := admin.QueryRow(ctx, "SELECT count(*) FROM purchases WHERE tenant_id=$1 AND item_id=$2", clinicA, courseID).Scan(&count); err != nil || count != 0 {
			t.Fatalf("failed checkout left %d purchases (%v)", count, err)
		}
		clear()
		if res := request(http.MethodPost, hostB, path, body, buyerToken); res.Code != http.StatusUnauthorized {
			t.Errorf("foreign session: %d", res.Code)
		}
		ok := request(http.MethodPost, hostA, path, body, buyerToken)
		if ok.Code != http.StatusOK || ok.Header().Get("Cache-Control") != "private, no-store" {
			t.Fatalf("live checkout: %d; cache=%q", ok.Code, ok.Header().Get("Cache-Control"))
		}
		retry := request(http.MethodPost, hostA, path, body, buyerToken)
		var initial, replay struct {
			PurchaseID string `json:"purchase_id"`
			AttemptID  string `json:"payment_attempt_id"`
		}
		if err := json.Unmarshal(ok.Body.Bytes(), &initial); err != nil {
			t.Fatal(err)
		}
		if err := json.Unmarshal(retry.Body.Bytes(), &replay); err != nil || retry.Code != http.StatusOK || initial.PurchaseID == "" || initial.AttemptID == "" || initial != replay {
			t.Fatalf("checkout retry did not preserve the purchase and attempt (HTTP %d, decode %v)", retry.Code, err)
		}
		var purchase, attempt, entitlement, title string
		var amount, attemptedAmount int64
		if err := admin.QueryRow(ctx, `SELECT p.status,a.status,e.status,p.title_snapshot,p.amount_rials,a.amount_rials
			FROM purchases p JOIN payment_attempts a ON a.tenant_id=p.tenant_id AND a.purchase_id=p.id
			JOIN course_entitlements e ON e.tenant_id=p.tenant_id AND e.purchase_id=p.id
			WHERE p.tenant_id=$1 AND p.item_id=$2 AND e.buyer_id=$3`, clinicA, courseID, buyer).
			Scan(&purchase, &attempt, &entitlement, &title, &amount, &attemptedAmount); err != nil {
			t.Fatal(err)
		}
		if purchase != "pending" || attempt != "initiated" || entitlement != "pending" || title != "Checkout snapshot" || amount != 4567001 || attemptedAmount != amount {
			t.Errorf("unexpected checkout states or snapshots: %s/%s/%s %q %d/%d", purchase, attempt, entitlement, title, amount, attemptedAmount)
		}
		if res := request(http.MethodPost, hostA, path, body, otherToken); res.Code < 400 {
			t.Error("another buyer replayed the checkout")
		}
	})

	const admin = "/v1/admin/courses"
	t.Run("course and lesson CRUD enforce media ownership", func(t *testing.T) {
		created := request(http.MethodPost, hostA, admin, `{"title":"New scope course","slug":"new-scope-course","price_rials":701,"instructor_name":"Fixture"}`, "")
		var course courses.AdminCourseItem
		if err := json.Unmarshal(created.Body.Bytes(), &course); err != nil || created.Code != http.StatusCreated || course.ID == uuid.Nil {
			t.Fatalf("course creation: %d %s (%v)", created.Code, created.Body, err)
		}
		base := admin + "/" + course.ID.String()
		body := func(asset uuid.UUID) string {
			return `{"title":"Scoped lesson","duration_seconds":4,"media_asset_id":"` + asset.String() + `"}`
		}
		for _, test := range []struct {
			asset  uuid.UUID
			status int
		}{
			{assetB, http.StatusForbidden}, {publicAsset, http.StatusBadRequest}, {pendingAsset, http.StatusBadRequest},
		} {
			res := request(http.MethodPost, hostA, base+"/lessons", body(test.asset), "")
			if res.Code != test.status {
				t.Errorf("lesson with invalid media: got %d want %d: %s", res.Code, test.status, res.Body)
			}
		}
		res := request(http.MethodPost, hostA, base+"/lessons", body(assetA), "")
		var lesson courses.AdminLessonItem
		if err := json.Unmarshal(res.Body.Bytes(), &lesson); err != nil || res.Code != http.StatusCreated || lesson.MediaAssetID != assetA {
			t.Fatalf("lesson creation: %d %s (%v)", res.Code, res.Body, err)
		}
		detail := base + "/lessons/" + lesson.ID.String()
		if res := request(http.MethodPut, hostB, detail, body(assetB), ""); res.Code != http.StatusNotFound {
			t.Errorf("clinic B modified clinic A lesson: %d %s", res.Code, res.Body)
		}
		for _, check := range []struct{ method, path, body string }{
			{http.MethodGet, base + "/lessons", ""}, {http.MethodGet, detail, ""},
			{http.MethodPut, detail, body(assetA)}, {http.MethodPost, base + "/publish", ""},
		} {
			if res := request(check.method, hostA, check.path, check.body, ""); res.Code != http.StatusOK {
				t.Errorf("%s %s: %d %s", check.method, check.path, res.Code, res.Body)
			}
		}
		if res := request(http.MethodGet, hostB, "/v1/public/courses/new-scope-course", "", ""); res.Code != http.StatusNotFound {
			t.Errorf("foreign published course access: %d", res.Code)
		}
		for _, check := range []struct{ method, path string }{
			{http.MethodPost, base + "/archive"}, {http.MethodDelete, detail}, {http.MethodDelete, base},
		} {
			if res := request(check.method, hostA, check.path, "", ""); res.Code != http.StatusOK {
				t.Errorf("%s %s: %d %s", check.method, check.path, res.Code, res.Body)
			}
		}
		if res := request(http.MethodGet, hostA, base, "", ""); res.Code != http.StatusNotFound {
			t.Errorf("deleted course returned %d", res.Code)
		}
		seed(clinicA, func(tx pgx.Tx, tid uuid.UUID) error {
			var count int
			err := tx.QueryRow(ctx, `SELECT count(*) FROM outbox_events WHERE tenant_id=$1 AND event_type='education.updated'
				AND payload->>'host'=$2 AND (payload->'paths') ? '/courses/new-scope-course'`, tid, hostA).Scan(&count)
			if err == nil && count != 2 {
				t.Errorf("expected course publish and archive invalidations, got %d", count)
			}
			return err
		})
	})

	t.Run("buyer sessions and lesson authorization are clinic scoped", func(t *testing.T) {
		privatePath := "/v1/account/courses/" + published.String() + "/lessons/" + paid.String() + "/stream"
		previewPath := func(id uuid.UUID) string {
			return "/v1/public/courses/scope-course/lessons/" + id.String() + "/preview-stream"
		}
		for _, test := range []struct {
			host, path, token string
			status            int
		}{
			{hostA, "/v1/account/auth/me", buyerToken, http.StatusOK},
			{hostB, "/v1/account/auth/me", buyerToken, http.StatusUnauthorized},
			{hostA, "/v1/account/courses/my", buyerToken, http.StatusOK},
			{hostA, privatePath, buyerToken, http.StatusOK},
			{hostA, privatePath, otherToken, http.StatusForbidden},
			{hostA, privatePath, "", http.StatusUnauthorized},
			{hostA, previewPath(preview), "", http.StatusOK},
			{hostA, previewPath(paid), "", http.StatusForbidden},
			{hostB, previewPath(preview), "", http.StatusNotFound},
		} {
			res := request(http.MethodGet, test.host, test.path, "", test.token)
			if res.Code != test.status || !strings.Contains(res.Header().Get("Cache-Control"), "no-store") {
				t.Errorf("%s %s: got %d want %d; cache %q", test.host, test.path, res.Code, test.status, res.Header().Get("Cache-Control"))
			}
			if res.Code == http.StatusOK && (test.path == privatePath || test.path == previewPath(preview)) &&
				!strings.Contains(res.Body.String(), "stream_url") {
				t.Error("media grant missing from successful stream response")
			}
		}
		if res := request(http.MethodPost, hostA, admin+"/"+published.String()+"/archive", "", ""); res.Code != http.StatusOK {
			t.Errorf("archive entitled course: %d", res.Code)
		}
		if res := request(http.MethodGet, hostA, privatePath, "", buyerToken); res.Code != http.StatusOK {
			t.Errorf("archived entitled course stream: %d", res.Code)
		}
		detailPath := "/v1/account/courses/" + published.String()
		if res := request(http.MethodGet, hostA, detailPath, "", buyerToken); res.Code != http.StatusOK ||
			!strings.Contains(res.Header().Get("Cache-Control"), "no-store") ||
			!strings.Contains(res.Body.String(), `"status":"archived"`) ||
			!strings.Contains(res.Body.String(), `"entitlement_status":"active"`) ||
			!strings.Contains(res.Body.String(), `"lessons"`) ||
			strings.Contains(res.Body.String(), `"media_asset_id"`) {
			t.Errorf("archived entitled course detail: %d cache=%q body=%s", res.Code, res.Header().Get("Cache-Control"), res.Body.String())
		}
		if res := request(http.MethodGet, hostA, "/v1/public/courses/scope-course", "", ""); res.Code != http.StatusNotFound {
			t.Errorf("public archived course should remain 404: %d", res.Code)
		}
		if res := request(http.MethodGet, hostA, detailPath, "", otherToken); res.Code != http.StatusForbidden ||
			!strings.Contains(res.Header().Get("Cache-Control"), "no-store") {
			t.Errorf("other buyer archived detail: %d", res.Code)
		}
		if res := request(http.MethodGet, hostB, detailPath, "", buyerToken); res.Code != http.StatusUnauthorized ||
			!strings.Contains(res.Header().Get("Cache-Control"), "no-store") {
			t.Errorf("cross tenant archived detail: %d", res.Code)
		}
		var entitlementID uuid.UUID
		seed(clinicA, func(tx pgx.Tx, tid uuid.UUID) error {
			return tx.QueryRow(ctx, "SELECT id FROM course_entitlements WHERE tenant_id=$1 AND buyer_id=$2 AND course_id=$3",
				tid, buyer, published).Scan(&entitlementID)
		})
		if res := request(http.MethodGet, hostA, "/v1/account/courses/"+entitlementID.String(), "", buyerToken); res.Code != http.StatusForbidden {
			t.Errorf("entitlement ID passed as courseId should be denied: %d %s", res.Code, res.Body.String())
		}
		seed(clinicA, func(tx pgx.Tx, tid uuid.UUID) error {
			_, err := tx.Exec(ctx, "UPDATE course_entitlements SET status='revoked' WHERE tenant_id=$1 AND buyer_id=$2 AND course_id=$3",
				tid, buyer, published)
			return err
		})
		if res := request(http.MethodGet, hostA, privatePath, "", buyerToken); res.Code != http.StatusForbidden ||
			!strings.Contains(res.Body.String(), "ENTITLEMENT_REVOKED") {
			t.Errorf("revoked archived course stream: %d %s", res.Code, res.Body)
		}
		if res := request(http.MethodGet, hostA, detailPath, "", buyerToken); res.Code != http.StatusForbidden ||
			!strings.Contains(res.Header().Get("Cache-Control"), "no-store") ||
			!strings.Contains(res.Body.String(), "ENTITLEMENT_REVOKED") {
			t.Errorf("revoked archived course detail: %d cache=%q body=%s", res.Code, res.Header().Get("Cache-Control"), res.Body.String())
		}
	})

	t.Run("buyer OTP and logout persist in the resolved clinic", func(t *testing.T) {
		if res := request(http.MethodPost, hostA, "/v1/account/auth/otp/send", `{"phone":"09120001175"}`, ""); res.Code != http.StatusOK {
			t.Errorf("buyer OTP send: %d", res.Code)
		}
		verify := func(host, otp string) *httptest.ResponseRecorder {
			return request(http.MethodPost, host, "/v1/account/auth/otp/verify", `{"phone":"09120001174","code":"`+otp+`"}`, "")
		}
		if res := verify(hostB, "280471"); res.Code != http.StatusBadRequest {
			t.Errorf("foreign buyer OTP: %d", res.Code)
		}
		if res := verify(hostA, "280470"); res.Code != http.StatusBadRequest || !strings.Contains(res.Body.String(), "INVALID_CODE") {
			t.Errorf("invalid OTP: %d %s", res.Code, res.Body)
		}
		seed(clinicA, func(tx pgx.Tx, tid uuid.UUID) error {
			var attempts int
			err := tx.QueryRow(ctx, "SELECT attempts FROM buyer_otp_codes WHERE tenant_id=$1 AND phone='09120001174'", tid).Scan(&attempts)
			if err == nil && attempts != 1 {
				t.Errorf("invalid OTP attempts: %d", attempts)
			}
			return err
		})
		if res := verify(hostA, "280471"); res.Code != http.StatusOK || len(res.Result().Cookies()) != 1 {
			t.Errorf("valid buyer OTP did not issue session: %d", res.Code)
		}
		if res := request(http.MethodPost, hostA, "/v1/account/auth/logout", "", buyerToken); res.Code != http.StatusOK {
			t.Errorf("buyer logout: %d", res.Code)
		}
		if res := request(http.MethodGet, hostA, "/v1/account/auth/me", "", buyerToken); res.Code != http.StatusUnauthorized {
			t.Errorf("revoked session returned %d", res.Code)
		}
	})
}
