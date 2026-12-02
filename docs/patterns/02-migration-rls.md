# الگوی ۰۲ — Migration با `tenant_id` + RLS

**کی استفاده کنم:** ساخت جدول جدید یا تغییر Schema در `apps/psychology-api/migrations/`.

## نقش‌های دیتابیس (`infrastructure/psychology/initdb/01-roles.sql`)

- `migrator`: مالک جدول‌ها؛ فقط برای اجرای Migration (`NOBYPASSRLS`).
- `app_user`: نقش runtime API (`NOSUPERUSER NOBYPASSRLS`).
- `worker_user` / `lookup_user`: نقش‌های محدود با حداقل دسترسی لازم طبق تصمیم‌های پروژه.

## الگوی جدول tenant-scoped

```sql
CREATE TABLE example_items (
    id         uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    tenant_id  uuid        NOT NULL REFERENCES tenants(id),
    slug       text        NOT NULL,
    amount     bigint      NOT NULL CHECK (amount >= 0), -- مبالغ همیشه ریال صحیح
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz
);

-- یکتایی و ایندکس همیشه با tenant_id شروع می‌شوند
CREATE UNIQUE INDEX example_items_tenant_slug_uq
    ON example_items (tenant_id, slug) WHERE deleted_at IS NULL;

-- RLS فعال و اجباری (حتی مالک جدول دور نزند)
ALTER TABLE example_items ENABLE ROW LEVEL SECURITY;
ALTER TABLE example_items FORCE  ROW LEVEL SECURITY;

CREATE POLICY tenant_isolation ON example_items
    USING      (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid)
    WITH CHECK (tenant_id = NULLIF(current_setting('app.tenant_id', true), '')::uuid);
```

## جدول فرزند و Composite FK

کنترل‌های FK در دیتابیس RLS را دور می‌زنند؛ بنابراین هر جدول فرزند علاوه بر `tenant_id` و policy مستقل، با کلید ترکیبی به والد وصل می‌شود:

```sql
ALTER TABLE parents ADD CONSTRAINT parents_tenant_id_id_uq UNIQUE (tenant_id, id);
-- در جدول فرزند:
FOREIGN KEY (tenant_id, parent_id) REFERENCES parents (tenant_id, id)
```

## قواعد تغییر Schema

- Migration اعمال‌شده را **هرگز ویرایش نکن**؛ تغییر = Migration جدید با فایل‌های `.up.sql` و `.down.sql`.
- تغییرات مخرب (حذف ستون/جدول، تغییر نوع) و ایندکس‌های `CONCURRENTLY` پیش از اجرا هماهنگ شوند.
- جدول دارای `tenant_id` بدون RLS فقط در موارد مصوب (`tenants`، `users`) و با ثبت در تست نگهبان (`migrations/migration_test.go`) مجاز است.
- تأیید: اجرای `up`، `down`، `up`، `sqlc generate` (در صورت تغییر کوئری) و `make test-db`.
