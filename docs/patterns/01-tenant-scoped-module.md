# الگوی ۰۱ — ماژول Tenant-Scoped

**کی استفاده کنم:** ساخت یا تغییر هر endpoint/سرویس که به دادهٔ یک مطب دست می‌زند.

## ساختار و مرجع واقعی در کد

الگوی مرجع را از ماژول‌های پیاده‌شده بخوان (مانند `apps/psychology-api/internal/blog/` و `internal/workshops/`):

```text
apps/psychology-api/
├── sqlc.yaml                                    # یک ورودی برای هر ماژول
├── migrations/                                  # الگوی ۰۲
└── internal/
    ├── platform/tenantctx/tenantctx.go          # خواندن/نوشتن tenant_id در context
    ├── platform/db/store.go                     # Store.WithTenantTx (تنها مسیر دادهٔ tenant-scoped)
    └── <module>/
        ├── queries.sql                          # Queryهای پارامتری sqlc
        ├── <module>db/                          # تولیدی sqlc (دستی ویرایش نکن)
        ├── service.go                           # منطق و تراکنش (بدون کد HTTP)
        └── http.go                              # decode، validate، نگاشت خطا به status code
```

## قواعد کلیدی

1. **Tenant فقط از context:** `tenantctx.With` فقط در middlewareهای دامنه (Host تأییدشده) یا عضویت پنل/خریدار صدا زده می‌شود؛ هرگز از body/query/header کاربر نخوان.
2. **همهٔ کوئری‌های tenant-scoped داخل `WithTenantTx`:** مستقیم از `pool` کوئری نزن تا `set_config('app.tenant_id', $1, true)` داخل تراکنش اعمال و RLS فعال بماند.
3. **فیلتر صریح `tenant_id`:** با وجود RLS، شرط `tenant_id = $1` را در Queryهای `sqlc` نیز حفظ کن.
4. **مرز ماژول‌ها:** دسترسی بین ماژول‌ها فقط از طریق interface سرویس است، نه import مستقیم `<other>db` یا JOIN بین جدول‌های ماژول دیگر.
5. **خطاها:** خطای دامنه را با `errors.New` در `service.go` تعریف و در `http.go` به کد HTTP مناسب نگاشت کن؛ جزئیات داخلی/SQL را به کلاینت نفرست.
6. **همگام‌سازی قرارداد:** در تغییر مسیر یا بدنهٔ HTTP، `packages/contracts/psychology/openapi.yaml` و `packages/psychology-api-client` را به‌روز کن.
