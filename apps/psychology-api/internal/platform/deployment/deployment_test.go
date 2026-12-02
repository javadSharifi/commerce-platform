package deployment

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func findInfrastructurePath(t *testing.T) string {
	candidates := []string{
		"../../../../../infrastructure/psychology",
		"../../../../infrastructure/psychology",
		"../../../infrastructure/psychology",
		"../../infrastructure/psychology",
		"infrastructure/psychology",
	}

	for _, c := range candidates {
		abs, err := filepath.Abs(c)
		if err == nil {
			if _, err := os.Stat(filepath.Join(abs, "docker-compose.yml")); err == nil {
				return abs
			}
		}
	}

	t.Fatalf("could not locate infrastructure/psychology directory")
	return ""
}

func TestDockerCompose_StructureAndServices(t *testing.T) {
	infraDir := findInfrastructurePath(t)
	composePath := filepath.Join(infraDir, "docker-compose.yml")

	data, err := os.ReadFile(composePath)
	if err != nil {
		t.Fatalf("failed to read docker-compose.yml: %v", err)
	}

	content := string(data)

	// Check required services
	requiredServices := []string{
		"postgres:",
		"migrate:",
		"api:",
		"admin:",
		"site:",
		"caddy:",
		"backup:",
	}

	for _, svc := range requiredServices {
		if !strings.Contains(content, svc) {
			t.Errorf("docker-compose.yml missing service %s", svc)
		}
	}

	if !strings.Contains(content, `command: ["migrate", "up"]`) {
		t.Errorf("docker-compose.yml migrate service must execute migrate up")
	}
	if !strings.Contains(content, "condition: service_completed_successfully") {
		t.Errorf("docker-compose.yml api service must depend on migrate completion")
	}
	backupSection := strings.SplitN(strings.SplitN(content, "\n  backup:\n", 2)[1], "\nvolumes:\n", 2)[0]
	if !strings.Contains(backupSection, "migrate:") || !strings.Contains(backupSection, "service_completed_successfully") {
		t.Errorf("docker-compose.yml backup service must wait for migrate completion")
	}
	apiSection := strings.SplitN(strings.SplitN(content, "\n  api:\n", 2)[1], "\n  admin:\n", 2)[0]
	for _, forbidden := range []string{"DB_ADMIN_PASSWORD", "PGPASSWORD", "MIGRATION_DATABASE_URL"} {
		if strings.Contains(apiSection, forbidden) {
			t.Errorf("docker-compose.yml api service must not receive release credential %s", forbidden)
		}
	}

	// Check networks and volumes
	if !strings.Contains(content, "psychology_pg_data:") {
		t.Errorf("docker-compose.yml missing persistent postgres volume")
	}
	if !strings.Contains(content, "psychology_net:") {
		t.Errorf("docker-compose.yml missing custom network definition")
	}
}

func TestCaddyfile_CachingAndSecurityHeaders(t *testing.T) {
	infraDir := findInfrastructurePath(t)
	caddyPath := filepath.Join(infraDir, "Caddyfile")

	data, err := os.ReadFile(caddyPath)
	if err != nil {
		t.Fatalf("failed to read Caddyfile: %v", err)
	}

	content := string(data)

	// 1. Static asset immutable CDN caching
	if !strings.Contains(content, "public, max-age=31536000, immutable") {
		t.Errorf("Caddyfile missing immutable cache-control for static assets")
	}

	// 2. Private routes no-store policy
	privateStart := strings.Index(content, "@private {")
	privateEnd := strings.Index(content, "header @private {")
	if privateStart < 0 || privateEnd <= privateStart {
		t.Fatal("Caddyfile missing named private route matcher or header rule")
	}
	privateMatcher := strings.Fields(content[privateStart:privateEnd])
	privateHeader := strings.SplitN(content[privateEnd:], "\n\t}", 2)[0]
	if !strings.Contains(privateHeader, `>Cache-Control "private, no-store"`) {
		t.Errorf("Caddyfile missing no-store cache-control for private/dynamic routes")
	}
	for _, route := range []string{"/account", "/account/*", "/appointments", "/appointments/*", "/preview", "/preview/*"} {
		if !slices.Contains(privateMatcher, route) {
			t.Errorf("Caddyfile @private block missing route: %s", route)
		}
	}

	// 3. Security headers
	requiredHeaders := []string{
		"X-Content-Type-Options nosniff",
		"X-Frame-Options DENY",
		"Referrer-Policy strict-origin-when-cross-origin",
	}
	for _, h := range requiredHeaders {
		if !strings.Contains(content, h) {
			t.Errorf("Caddyfile missing security header: %s", h)
		}
	}

	// 4. All three upstreams share the header policy and rely on Caddy's default Host preservation.
	if strings.Count(content, "import origin_headers") != 3 {
		t.Errorf("Caddyfile must apply the same request header policy to all three upstreams")
	}
	for _, field := range []string{"Host", "+Host", "-Host", "X-Forwarded-Host", "+X-Forwarded-Host"} {
		if strings.Contains(content, "header_up "+field+" ") || strings.Contains(content, "header_up "+field+"\n") {
			t.Errorf("Caddyfile must preserve the request authority without overriding %s", field)
		}
	}

	// 5. API routes coverage
	apiRoutes := []string{
		"/v1/*",
		"/callbacks/*",
		"/public/courses*",
		"/public/therapists*",
		"/public/appointments*",
		"/admin/courses*",
		"/admin/appointments*",
	}
	for _, route := range apiRoutes {
		if !strings.Contains(content, route) {
			t.Errorf("Caddyfile @api block missing route: %s", route)
		}
	}

	// 5b. Account frontend pages must route to Astro site, NOT Go API
	lines := strings.Split(content, "\n")
	for _, line := range lines {
		if strings.Contains(line, "path /v1/*") && strings.Contains(line, "/account/*") {
			t.Errorf("Caddyfile @api block should not include /account/* (must route to Astro)")
		}
	}

	// 6. Admin panel host routing without manual path restriction and with valid Caddy syntax
	if !strings.Contains(content, `{http.request.host}.matches("(?i)^(panel|admin)[.]")`) {
		t.Errorf("Caddyfile missing Host matcher for admin panel")
	}
	if strings.Contains(content, "header Host panel.* admin.*") {
		t.Errorf("Caddyfile contains invalid Caddy header Host matcher syntax")
	}
	if strings.Contains(content, "path /admin /admin/* /blog*") {
		t.Errorf("Caddyfile @admin should not restrict panel paths manually")
	}
}

func TestEnvExample_SeparateCredentials(t *testing.T) {
	infraDir := findInfrastructurePath(t)
	envPath := filepath.Join(infraDir, ".env.example")

	data, err := os.ReadFile(envPath)
	if err != nil {
		t.Fatalf("failed to read .env.example: %v", err)
	}

	content := string(data)

	requiredConfigs := []string{
		"POSTGRES_USER",
		"APP_DB_USER",
		"DATABASE_URL",
		"PARSPACK_S3_ENDPOINT",
		"PARSPACK_S3_BUCKET",
		"PARSPACK_ACCESS_KEY",
		"PARSPACK_SECRET_KEY",
		"ZARINPAL_MERCHANT_ID",
		"SESSION_SECRET",
	}

	for _, cfg := range requiredConfigs {
		if !strings.Contains(content, cfg) {
			t.Errorf(".env.example missing configuration parameter: %s", cfg)
		}
	}
}

func TestBackupAndRestoreScripts_Integrity(t *testing.T) {
	infraDir := findInfrastructurePath(t)

	backupPath := filepath.Join(infraDir, "scripts", "backup.sh")
	dataBkp, err := os.ReadFile(backupPath)
	if err != nil {
		t.Fatalf("failed to read backup.sh: %v", err)
	}
	contentBkp := string(dataBkp)

	if !strings.Contains(contentBkp, "pg_dump") || !strings.Contains(contentBkp, "-Fc") {
		t.Errorf("backup.sh does not execute pg_dump -Fc")
	}
	if !strings.Contains(contentBkp, "pg_restore -l") {
		t.Errorf("backup.sh does not verify archive readability with pg_restore -l")
	}
	for _, marker := range []string{"RETENTION_DAYS", ".sha256", ".manifest", "latest_data_at_utc", "schema_version"} {
		if !strings.Contains(contentBkp, marker) {
			t.Errorf("backup.sh missing manifest/checksum marker %s", marker)
		}
	}

	restorePath := filepath.Join(infraDir, "scripts", "restore.sh")
	dataRst, err := os.ReadFile(restorePath)
	if err != nil {
		t.Fatalf("failed to read restore.sh: %v", err)
	}
	contentRst := string(dataRst)

	if !strings.Contains(contentRst, "pg_restore") || !strings.Contains(contentRst, "--exit-on-error") {
		t.Errorf("restore.sh must execute pg_restore with --exit-on-error")
	}
	if strings.Contains(contentRst, "--no-privileges") {
		t.Errorf("restore.sh must preserve runtime role grants instead of passing --no-privileges")
	}
	for _, line := range strings.Split(contentRst, "\n") {
		if strings.Contains(line, "pg_restore") && strings.Contains(line, "|| true") {
			t.Errorf("restore.sh must not ignore pg_restore failures with || true: %s", line)
		}
	}
	for _, guard := range []string{"RESTORE_TARGET_CONFIRMED", "ALLOW_ACTIVE_RESTORE", "sha256sum", ".manifest"} {
		if !strings.Contains(contentRst, guard) {
			t.Errorf("restore.sh missing safety guard or artifact check %s", guard)
		}
	}
	if !strings.Contains(contentRst, "relrowsecurity = true") || !strings.Contains(contentRst, "relforcerowsecurity = true") {
		t.Errorf("restore.sh does not verify forced RLS enforcement post-restore")
	}
	for _, roleCheck := range []string{"app_user", "worker_user", "lookup_user", "rolbypassrls"} {
		if !strings.Contains(contentRst, roleCheck) {
			t.Errorf("restore.sh missing restored role verification %s", roleCheck)
		}
	}

	requiredTables := []string{
		"'tenants'",
		"'domains'",
		"'site_settings'",
		"'panel_identities'",
		"'memberships'",
		"'panel_sessions'",
		"'password_resets'",
		"'workshops'",
		"'purchases'",
		"'workshop_registrations'",
		"'payment_attempts'",
		"'refunds'",
		"'blog_posts'",
		"'media_assets'",
		"'media_uploads'",
		"'therapists'",
		"'therapist_working_hours'",
		"'therapist_schedule_exceptions'",
		"'appointment_slots'",
		"'appointments'",
		"'appointment_status_history'",
		"'buyer_accounts'",
		"'buyer_sessions'",
		"'buyer_otp_codes'",
		"'courses'",
		"'course_lessons'",
		"'course_entitlements'",
		"'outbox_events'",
		"'schema_migrations'",
	}
	for _, tbl := range requiredTables {
		if !strings.Contains(contentRst, tbl) {
			t.Errorf("restore.sh missing verification for table %s", tbl)
		}
	}
}
