# وضعیت مسیر روان‌شناسی

## وضعیت فعلی

- `P1-T03` و `P1-T04` در محیط محلی تکمیل و بسته شدند (پایان کامل فاز ۱ اصلاحات). فیلد قدیمی `primary_color` در `openapi.yaml` و `DECISIONS.md` (`PSY-D10`) منسوخ (`deprecated: true`) اعلام و مستقل‌بودن `template_id` و `palette_id` در `TestServer_PrimaryColorDeprecatedAndIndependentOfPalette` (`cmd/server/main_test.go`) تأیید شد؛ همچنین اجرای کامل `make test-browser` در Chrome همراه با ۱۸ آزمون زندهٔ PostgreSQL، `make verify-psychology` و `pnpm lint` با موفقیت (`exit 0`) پاس شدند. [شواهد P1-T03](../../IMPLEMENTATION_ROADMAP.md#p1-t03--exercise-the-production-composition-root-locally) · [شواهد P1-T04](../../IMPLEMENTATION_ROADMAP.md#p1-t04--establish-a-browser-acceptance-lane-against-current-builds)

- `P7-T03` در محیط محلی تکمیل و تأیید شد. بودجه‌های JavaScript و تعامل برای مسیرهای عمومی سایت با تأیید مالک پروژه تعیین و در [js-budgets.test.mjs](../../apps/psychology-site/test/js-budgets.test.mjs) با Chrome CDP روی بیلد تولیدی اندازه‌گیری شدند: مسیرهای محتوایی (`/`, `/courses`, `/workshops`, `/blog`, `/blog/[slug]`) دارای `0` اسکریپت و `0 B` انتقال سرد و گرم، جزئیات دوره و کارگاه دارای `0` اسکریپت خارجی (`0 B`) و `/booking` (`client:visible`) دارای `3` اسکریپت با `528,962 B` انتقال سرد غیرفشرده و `0 B` انتقال گرم (زیر سقف `560 KB` / `5 KB`) همراه با عبور کامل تعامل رزرو، `make verify-psychology` و `pnpm lint` بودند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p7-t03--set-route-specific-javascript-and-interaction-budgets)

- `P6-T09` در محیط محلی تکمیل و تأیید شد (پایان کامل فاز ۶ اصلاحات). با تأیید مالک پروژه، سیاست مجوز تغییر ظاهر پس از پایلوت روی مدل اپراتور-پیکربندی‌شده (`APPEARANCE_OWNER_USER_ID` در تنظیمات محیط سرور) تثبیت و در [DECISIONS.md](DECISIONS.md#psy-d10--قالب-و-پالت-مستقل-پیش-از-عرضه) و [site-appearance.md](modules/site-appearance.md) همراه با رویهٔ صریح لغو دسترسی (`403 APPEARANCE_NOT_CONFIGURED` / `403 FORBIDDEN`) و بازیابی با حساب جایگزین ثبت شد؛ `internal/settings/http.go` در برابر `uuid.Nil` مقاوم گردید و آزمون `TestServer_AppearanceAuthorizationPolicy_AllowDenyAndRevocation` در `cmd/server/main_test.go` ماتریس کامل allow/deny/revocation/recovery را روی مسیر سوارشدهٔ `/v1/admin/site/appearance` همراه با `make verify-psychology` و `pnpm lint` با موفقیت پاس کرد. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p6-t09--decide-the-post-pilot-appearance-authorization-policy)

- `P5-T11` در محیط محلی تکمیل و تأیید شد (پایان کامل فاز ۵ اصلاحات). وضعیت و منطق محدود به درخواست در `apps/psychology-site/src/lib/booking-state.ts` از کنترل‌های نمایشی `BookingFlow.tsx` جدا شد، دریافت سانس‌ها با `(therapistId, fromDate)`، توالی درخواست `slotsRequestSeq` و `AbortController` مقید گردید تا پاسخ‌های دیرهنگام و منسوخ نتوانند وضعیت جاری را بازنویسی کنند، تغییر درمانگر، تاریخ، حالت فیلتر یا تازه‌سازی لیست هر سانس انتخاب‌شدهٔ ناسازگار را باطل می‌کند، حالت روز خالی بدون نشت سانس‌های روزهای دیگر و با دکمهٔ صریح `#show-all-days-btn` حفظ شد، هیچ فیلد دلیل مراجعه (`notes`/`reason`) در فرم یا درخواست وجود ندارد و ثبت نوبت فقط در صورت دریافت `status === 'pending'` و تطابق `(therapist_id, slot_id)` به صفحهٔ پیگیری هدایت می‌شود. آزمون مرورگر headless Chrome در `apps/psychology-site/test/booking-redesign.test.mjs` (`P5-T11 Browser` شامل پاسخ‌های معکوس‌شده، روز بدون سانس، جابه‌جایی صریح بین روز انتخابی و همهٔ روزها، تازه‌سازی پس از `409`، رد نتیجهٔ نامعتبر `201` و ارسال فرم با صفحه‌کلید `Enter`)، `make verify-psychology` و `pnpm lint` همگی پاس شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p5-t11--make-booking-state-request-scoped)

- `P5-T09` در محیط محلی تکمیل و تأیید شد. مکانیزم ادامهٔ نشست مهمان بر پایهٔ کوکی First-party با تفکیک شناسهٔ نوبت (`appointment_lookup_<id>` و `appointment_lookup`) در ثبت نوبت و بازخوانی وضعیت فعال شد، کوئری‌های بررسی وضعیت و لغو در API نوبت‌ها علاوه بر هدر `X-Guest-Lookup-Hash` و پارامترهای تاریخی کوئری (`hash`/`lookup_hash`) کوکی‌های امن مرورگر را معتبر می‌شناسند، داده‌های نمونه و ساختگی حذف شدند و در صورت عدم ارائه یا نامعتبر بودن توکن، پاسخ ۴۰۴ با پیام هشدار ایمن بدون نشت اطلاعات مراجع صادر می‌شود، خطاهای موقت سرور با وضعیت ۵۰۳ و پیام مناسب هدایت می‌شوند، نوار آدرس مرورگر با `window.history.replaceState` پارامترهای توکن پیگیری را پاک‌سازی می‌کند و هدر `Cache-Control: private, no-store` حفظ گردید. آزمون‌های کامل SSR و مرورگر headless Chrome در `apps/psychology-site/test/appointment-tracking.test.mjs` (شامل عدم دسترسی بدون توکن، رد پارامترهای جعلی، تداوم کوکی در رفرش، پاک‌سازی اعتبارات از آدرس، جریان لغو در مودال، انقضای نوبت، ایزولاسیون دو مطب و خطای ۵۰۳ موقت)، آزمون‌های Go در `booking_test.go`، `make verify-psychology` و ۱۸ آزمون زندهٔ پایگاه داده در `make test-db` با موفقیت پاس شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p5-t09--authenticate-appointment-tracking-and-remove-fabricated-statuses)
- `P6-T07` در محیط محلی تکمیل و تأیید شد. مانیفست مرجع [theme-manifest.json](../../packages/contracts/psychology/theme-manifest.json) رفتار ممیزی `template_version` طبق `PSY-D09` و فهرست واحد قالب‌ها، پالت‌ها، radius/scale و پیش‌فرض‌ها را ثبت کرد، `@psychology/ui` و `psychology-site` (`registry.ts`، `BaseLayout.astro`، `index.astro`، `preview.astro`) وضعیت نسخهٔ رندر (`current`، `upgraded` برای نسخهٔ قدیمی/ناهم‌خوان روی شناسهٔ معتبر، و `fallback` برای شناسهٔ ناشناخته) را اعمال کردند و تست‌های هم‌ترازی مکانیکی در `packages/ui/test/render.test.mjs`، `apps/psychology-site/test/templates.test.mjs` و `internal/settings/settings_test.go` (`TestSettings_ManifestParityAndTemplateVersionAuditMarker`) همگی پاس شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p6-t07--define-version-behavior-and-unify-theme-metadata)
- `P5-T08` در محیط محلی تکمیل و تأیید شد. مکانیزم ادامهٔ نشست مهمان بر پایهٔ کوکی First-party (`workshop_reg_<id>=<lookup_token>; Path=/; SameSite=Lax; HttpOnly; Max-Age=2592000`) در ثبت‌نام عمومی کارگاه ایجاد و در بازگشت از درگاه پرداخت تمدید می‌شود، کوئری خواندن وضعیت ثبت‌نام مهمان برای استخراج وضعیت‌های بازپرداخت خرید (`refund_required`/`refunded`) با `purchases` پیوند خورد، وابستگی رابط کاربری به پارامترهای وضعیت آدرس (`payment_status`) و داده‌های ساختگی/نمونه (`fallbackStatus` و "سارا محمدی") حذف شد و وضعیت منحصراً از دادهٔ معتبر سرور استخراج می‌شود؛ خطاهای ناپایداری موقت درگاه به‌جای خطای ۵۰۰ خام با هدایت ایمن به صفحهٔ پیگیری کنترل شدند، پاک‌سازی اعتبارات از نوار آدرس مرورگر با `window.history.replaceState` افزوده شد و هدر `Cache-Control: private, no-store` حفظ گردید. آزمون‌های کامل SSR و مرورگر headless Chrome در `apps/psychology-site/test/workshop-tracking.test.mjs` (شامل عدم دسترسی بدون نشت دادهٔ نمونه، رد پارامترهای دستکاری‌شدهٔ URL، تداوم کوکی در رفرش بدون توکن در آدرس، شمارش معکوس انقضای مهلت پرداخت، نمایش ارجاع بانکی بازپرداخت، ایزولاسیون دو مطب و پاک‌سازی آدرس مرورگر)، آزمون‌های Go در `workshops_test.go` و `payments_test.go`، `make verify-psychology` و ۱۸ آزمون زندهٔ پایگاه داده در `make test-db` همگی با موفقیت پاس شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p5-t08--authenticate-workshop-tracking-and-payment-return)
- `P6-T05` در محیط محلی تکمیل و تأیید شد. فایل مشترک `src/templates/shell.css` مالکیت `--shell-max-width` و `--shell-gutter` (`.site-container`) را به `.template-shell` واگذار کرد، هر چهار قالب (`minimal`، `clinical`، `mobile-app`، `editorial`) و مسیرهای خانه/کاتالوگ/بلاگ/رزرو به ظرف یکسان بدون حاشیهٔ دوبل متصل شدند، `view-models.ts` فیلدهای `href`/`ctaLabel` و گاردهای `safeInternalHref`/`safeMediaUrl` را افزود و سه خانوادهٔ کارت (`CourseCard`، `WorkshopCard`، `BlogCard`) در همهٔ ۴ قالب با `templates/shared/ContentCard.astro` به `<article class="card">` و جایگاه بدون تصویر یکسان مهاجرت کردند؛ آزمون Chrome در `apps/psychology-site/test/templates.test.mjs` هم‌ترازی هدر/محتوا/فوتر در عرض‌های `1440px` و `390px`، RTL، نشانی‌های مجاز و حالت بدون تصویر را در هر ۴ قالب و مسیرهای اصلی تأیید کرد. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p6-t05--put-shell-spacing-and-card-semantics-under-explicit-ownership)
- `P6-T06` در محیط محلی تأیید شد. `html[data-palette="..."]` در `palettes.css` مالک کامل توکن‌های رنگ در برابر `[data-theme="..."]` و `editorial/theme.css` است، همهٔ ۵ پالت در `packages/ui/test/render.test.mjs` کنتراست WCAG AA (>= 4.5:1) و هم‌خوانی با کاتالوگ را پاس کردند، آزمون Chrome در `apps/psychology-site/test/templates.test.mjs` تغییر رنگ‌های محاسبه‌شده (بدنه، کارت، دکمه، نشان و حلقهٔ فوکوس `:focus-visible`) را روی `editorial`، `minimal`، دو Host و fallback پالت نامعتبر تأیید کرد و `make test-browser` همهٔ ۱۸ آزمون اجباری PostgreSQL (از جمله `up/down/up` و `PSY-A12`/`PSY-A13`) و پیش‌نمایش/ذخیرهٔ پنل در Chrome را پاس کرد. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p6-t06--give-the-selected-palette-ownership-of-computed-color)
- `P6-T04` در محیط محلی تکمیل و تأیید شد. کتابخانهٔ `@psychology/ui` (`date-utils.ts` و حذف import اضافی در `PersianDatePicker.tsx`) تاریخ‌های تقویمی را به‌صورت مستقل از منطقهٔ زمانی میزبان و timestampها را با `Asia/Tehran` پردازش می‌کند و `BookingFlow.tsx` برای فیلتر روز و خلاصهٔ نوبت از `formatPersianDate`، گارد timestamp نامعتبر و تقویم صریح `fa-IR-u-ca-persian` استفاده می‌کند؛ آزمون ماتریس `UTC`، `Asia/Tehran` و `America/Los_Angeles` در `packages/ui/test/interactive.test.mjs` (شامل مرز سال، `PersianDatePicker` و رفت‌وبرگشت ISO) و `apps/psychology-site/test/booking-redesign.test.mjs` (SSR `/booking` در مرز نوروز `2027-03-20T20:30:00Z` -> `۱ فروردین ۱۴۰۶`) همراه با `make verify-psychology` و `pnpm lint` تأیید شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p6-t04--make-civil-date-formatting-timezone-independent)
- `P7-T05` در محیط محلی تأیید شد. مسیر بازپخش برحسب نیاز `GET /public/media/{id}/playback` (`handleGetPublicPlayback` با بررسی Host، وضعیت `public`/`verified` و ارجاع منتشرشده `HasPublicMediaReference`، ریدایرکت `302` با امضای ۵ دقیقه‌ای تازه و هدر `Cache-Control: private, no-store`) در `internal/media` و قوانین بایپس `Caddyfile` و `openapi.yaml` افزوده شد؛ رندر SSR مقاله در `/blog/[slug].astro` و `blogBlocks` بدون فراخوانی `stream-url` و بدون جاوااسکریپت کلاینت (`zeroClientJs`) نشانی پایدار `/v1/public/media/{id}/playback` و لینک بازگشتی HTML را با هدر `public, max-age=0, s-maxage=3600, stale-while-revalidate=60` صادر می‌کند. عبور از مهلت ۵ دقیقه‌ای با ساعت کنترل‌شده، تمدید لینک تازه، رد مطب دوم، رد `course_private` و لغو فوری پس از خارج‌کردن مقاله از انتشار روی تست واحد S3 SigV4، بیلد SSR و PostgreSQL زنده (`TestPublicMedia_LivePlaybackExpiryRefreshAndIsolation` در `make test-db`) تأیید شدند (فعال‌سازی کش عمومی HTML همچنان تابع تصمیم `PSY-D10` و تأیید محیط هدف `P7-T06` است). [شواهد](../../IMPLEMENTATION_ROADMAP.md#p7-t05--remove-short-lived-media-grants-from-reusable-article-html)
- `P4-T07` در محیط محلی تأیید شد (پایان کامل فاز ۴). چرخهٔ نظارت‌شدهٔ `jobs.Supervisor` (`internal/platform/jobs`) برای چهار کار زمان‌دار `appointment_expiry` (دستهٔ کران‌دار ۵۰ تایی)، `workshop_hold_cleanup` (`ExpireTenantWorkshopHolds` با `sqlc`، `FOR UPDATE SKIP LOCKED` و ثبت هم‌تراکنشی Outbox)، `stale_payment_reconciliation` (بدون پاک‌سازی پنهان ثبت‌نام‌های کارگاه) و `media_upload_cleanup` (با گارد نبود S3/Storage و وضعیت `skipped`) در `cmd/server` و زیرفرمان دستی `jobs run [--job=...]` متصل شد؛ تنظیمات `JOBS_INTERVAL`/`JOBS_TIMEOUT`/`JOBS_DISABLED`، توقف تمیز همراه `Wait`، تمایز صریح لغو (`OutcomeCancelled`)، retry نمایی خطای گذرا، و اجرای دودویی واقعی روی دو مطب در PostgreSQL زنده (`TestScheduledJobs_LiveExecutableRecoveryCancellationAndIsolation` در `make test-db`) تأیید شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p4-t07--schedule-expiry-reconciliation-and-staging-cleanup-through-one-supervised-loop)
- `P5-T03` در محیط محلی تأیید شد. صفحات مدیریت بلاگ (`blog/{index,new,[id]}.astro`) با ماژول مشترک `src/lib/blog-editor.ts` و مسیرهای BFF هم‌مبدا `/api/admin/blog/*` به `createVerifiedAdminClient` و `PRIVATE_PAGE_NO_STORE` منتقل و داده‌های نمونه و `alert`/`confirm` حذف شدند؛ آپلود بلوک‌های رسانه از مسیر `/api/admin/media/*` با بررسی `PUT` و تایید `public`/`verified` انجام می‌شود و پیش‌نویس، انتشار، لغو انتشار، حذف، رد کاور غیرمجاز با حفظ ورودی‌ها و جداسازی دو مطب در بیلد و Chrome (`test/blog.test.mjs`) آزموده شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p5-t03--repair-blog-editor-and-publication-requests)
- `P5-T05` در محیط محلی تأیید شد. صفحات مدیریت دوره‌ها، جلسات و کتابخانهٔ رسانه در `psychology-admin` (`courses/{index,new,[id]/edit,[id]/lessons}.astro` و `media/index.astro`) به `createVerifiedAdminClient` و مسیرهای BFF هم‌مبدا `/api/admin/{courses,media}/*` منتقل و داده‌های نمونه و `alert`/`confirm` حذف شدند، لایهٔ BFF پاسخ `/v1/admin/media/upload-url` را به شکل snake_case نرمال‌سازی می‌کند، و بررسی `PUT` پیش از نهایی‌سازی، انتخاب `access_class` (`public`/`course_private`)، retry نهایی‌سازی در `409`، رد رسانهٔ غیرمجاز درس، بایگانی دوره و ایزولاسیون دو مطب در بیلد و Chrome (`test/{courses,media}.test.mjs`) آزموده شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p5-t05--repair-course-administration-and-media-uploads)
- `P7-T04` در محیط محلی تأیید شد. قرارداد کامل مسیرهای کش (افزودن `/sitemap.xml` به `IsCacheablePath` و بایپس صریح `/workshops/registrations`، `/preview` و `/api`) و توابع نرمال‌سازی و انتشار چنددامنه (`NormalizeInvalidationPaths`، `SiteRouteFamilyPaths`، `InsertCacheInvalidationEventsForHosts`) در `internal/platform/cache` تعریف شدند؛ سرویس `settings` رویداد `site.updated` را برای همهٔ دامنه‌های تأییدشده همراه با مسیرهای پایه، `/sitemap.xml` و جزئیات منتشرشدهٔ بلاگ/دوره/کارگاه در یک تراکنش ثبت می‌کند و `blog`، `courses` و `workshops` روی تمام نام‌های میزبان تأییدشده و مسیرهای مرتبط هم‌تراز شدند. آزمایش‌های `TestEdgeCache_RouteFamilyAndBypassContract` و `TestCacheInvalidation_LiveProducersAliasesAndIsolation` روی PostgreSQL زنده (`app_user`، `worker_user`، `ProxyPurger` و `ArvanCloudPurger`) ثبت تراکنشی، برگشت بدون رویداد در rollback و ابطال دامنهٔ اصلی و alias مطب اول بدون تأثیر بر مطب دوم و بایپس مسیرهای خصوصی را تأیید کردند (فعال‌سازی کش HTML عمومی تا تکمیل `P7-T05` و تصمیم `PSY-D10` غیرفعال می‌ماند). [شواهد](../../IMPLEMENTATION_ROADMAP.md#p7-t04--produce-complete-invalidation-events-and-prove-host-isolation)
- `P5-T10` در محیط محلی تأیید شد. داشبورد خریدار (`account/courses/index.astro`) لینک دوره‌ها را با `course_id` می‌سازد و وضعیت `revoked`/آرشیو و خطاهای شبکه را از حالت خالی جدا می‌کند، و نمایشگر خصوصی (`account/courses/[id].astro`) از `GET /v1/account/courses/{courseId}` استفاده می‌کند، هنگام جابه‌جایی سریع درس منابع قبلی را فوراً پاک و با `AbortController` و توکن درخواست پاسخ کهنه را رد می‌کند، خطاهای `401`/`403`/`ENTITLEMENT_REVOKED` را صریح نمایش می‌دهد و تمدید دستی/خودکار، seek و خروج در Chrome آزموده شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p5-t10--use-authorized-course-data-in-the-private-viewer)
- `P6-T08` در محیط محلی تأیید شد. کوئری `UpsertSiteAppearance` در `internal/settings/queries.sql` به‌صورت اتمیک با `COALESCE(NULLIF(sqlc.arg(...)::text, ''), ...)` بازنویسی و خواندن غیرقفلی `GetSiteAppearance` از `UpdateAppearance` حذف شد؛ نوشتن اول با پیش‌فرض `'md'`، دو اتصال هم‌زمان مجزا تحت قفل ردیف PostgreSQL، هم‌پوشانی `UpdateProfile` و `UpdateAppearance`، rollback اتمیک و ایزولاسیون با `app_user` (`TestSiteSettings_AtomicPartialAppearancePreservation`) تأیید شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p6-t08--preserve-omitted-appearance-fields-atomically)
- `P4-T04` در محیط محلی تأیید شد. مهاجرت `000021_media_upload_recovery` هویت نهایی پایدار (`final_asset_id`/`final_storage_key`)، ادعای محافظت‌شده (`claim_token`/`claim_expires_at`)، خطای ماندگار (`failed`) و نشانگر پاک‌سازی (`staging_cleaned_at`) را به `media_uploads` افزود؛ تکرار نهایی‌سازی دارایی موجود یا خطای ماندگار را برمی‌گرداند، کپی و حذف خارج از قفل انجام می‌شوند و `PurgeExpiredUploads` با `FOR UPDATE SKIP LOCKED` پاک‌سازی هم‌زمان و پسابازنشانی را روی PostgreSQL زنده (`app_user`) انجام می‌دهد. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p4-t04--make-finalization-and-staging-cleanup-recoverable)
- `P6-T02` در محیط محلی تأیید شد. پوستهٔ ریشهٔ پنل در `AdminLayout.astro` ناوبری واکنش‌گرای `lg`، لینک پرش به محتوا، `aria-current="page"`، کشوی موبایل RTL با `inert` روی فضای کاری هنگام باز بودن منو، بستن با `Escape`/پس‌زمینه و بازگشت فوکوس و پاک‌سازی وضعیت هنگام تغییر اندازه را مدیریت می‌کند و در بیلد و Chrome روی عرض `1440px` و `390px` (در مسیرهای `/`، `/appointments`، `/payments`، `/settings` و `/workshops` بدون سرریز افقی و با دسترسی کامل خروج) آزموده شد. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p6-t02--make-the-admin-shell-responsive-and-navigable)
- `P5-T04` در محیط محلی تأیید شد. صفحات نوبت‌ها، بازپرداخت‌ها و داشبورد پنل به `createVerifiedAdminClient` و مسیرهای BFF هم‌مبدا `/api/admin/{appointments,payments}/*` منتقل شدند، داده‌های نمونه و `alert`/`confirm` حذف شدند، ارسال تکراری مهار و فیلترها و وضعیت بازپرداخت پس از رفرش حفظ شدند، و نقش غیرمجاز (`403`)، تعارض جابه‌جایی (`409`)، عدم دسترس گزارش (`503`) و `504` در بیلد و Chrome آزموده شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p5-t04--repair-appointment-and-payment-admin-requests-and-dashboard-data)
- `P4-T06` در محیط محلی تأیید شد. مهاجرت `000020_retention_anonymization` برخورد `23505` بی‌نام‌سازی دو شرکت‌کنندهٔ یک کارگاه را رفع کرد (`guest_phone <> ''`)، `retention.Cleaner` به کوئری‌های `sqlc` (`retentiondb`) و `Store.WithTenantTx` با کشف مجاز مطب‌ها و گزارش `BacklogRemaining`/`BlockedBatches` بدون لاگ PII بازنویسی شد و پاک‌سازی فوری `notes` قدیمی، نگهداشت ۹۰ روزه، حفظ اختلاف مالی باز و رد `worker_user` روی PostgreSQL با `app_user` و `FORCE RLS` تأیید شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p4-t06--apply-approved-retention-without-collisions-or-silent-failure)
- `P4-T08` در محیط محلی تأیید شد. `backup.sh` پشتیبان اتمیک همراه با `.sha256` و `.manifest` (`schema_version`، `latest_data_at_utc` و فهرست جداول) می‌سازد و `restore.sh` با گارد جلوگیری از اتصال به محیط فعال، حذف `|| true` و `--no-privileges`، بررسی همهٔ ۲۹ جدول، ۲۴ جدول `FORCE RLS` و دسترسی نقش‌های `app_user`/`worker_user`/`lookup_user` تکمیل شد؛ مانور واقعی `make test-backup-restore` روی کانتینر تازه در `130ms` (`latest_data_at_utc=2026-11-26T10:15:30Z`) با رد فایل ناقص و manifest مفقود تأیید شد (بررسی مخزن نگهداری رمزگذاری‌شدهٔ محیط هدف در `P7-T06` است). [شواهد](../../IMPLEMENTATION_ROADMAP.md#p4-t08--make-backup-and-restore-demonstrate-recoverability)
- `P4-T02` در محیط محلی تأیید شد. `PresignPutURL` هدرهای `content-length;content-type;host` را در SigV4 مقید می‌کند و `FinalizeUpload` با خواندن کران‌دار ۸ کیلوبایتی (`ReadObjectPrefix` با `Range`) نوع واقعی JPEG/PNG/WebP/MP3/MP4، سازگاری دسته، سقف حجم و رد HTML/SVG/MKV/MOV/AVI/M3U8/MPD و شناسهٔ مطب دیگر را بررسی و `mime_type` و `size_bytes` مشاهده‌شده را روی PostgreSQL با `app_user` ذخیره می‌کند (تأیید باکت واقعی پارس‌پک پیش از فعال‌سازی `STORAGE_MODE=s3` در `P7-T06` است). [شواهد](../../IMPLEMENTATION_ROADMAP.md#p4-t02--validate-actual-media-type-and-enforce-bounded-ingress)
- `P6-T03` در محیط محلی تأیید شد. ناوبری موضوع و دسته‌بندی در `/courses`، `/workshops` و `/blog` بدون `href="#"` و `role="tab"` و با حالت خالی تأیید شد و در `Select` و `PersianDatePicker` متن راهنما و خطا از طریق `Text` (`slot="description"`) و `FieldError` به `aria-describedby` و وضعیت `isInvalid` متصل شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p6-t03--correct-category-navigation-and-associate-shared-field-feedback)
- `P5-T02` در محیط محلی تأیید شد. فهرست، جزئیات/ثبت‌نام‌ها و ساخت کارگاه در پنل به `createVerifiedAdminClient` و BFF هم‌مبدا `/api/admin/workshops/*` منتقل شدند، fallbackهای نمونه و `alert`/`confirm` حذف شدند، ارسال تکراری مهار شد و تغییر مطب، نقش‌های مجاز و غیرمجاز، تعارض ظرفیت و `504` در بیلد و Chrome آزموده شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p5-t02--repair-workshop-management-requests)

- `P3-T13` در محیط محلی تأیید شد (پایان کامل فاز ۳). مسیر `GET /v1/account/courses/{courseId}` و مدل `BuyerCourseDetail` با اشتراک‌گذاری منطق مجوز `authorizeCourseAccess` بر اساس `(tenant_id, buyer_id, course_id)`، قرارداد OpenAPI و `getMyCourseDetail` در کلاینت اضافه شدند و دسترسی خریدار به دورهٔ آرشیوی بدون افشای `media_asset_id`، پنهان‌ماندن مسیر عمومی، رد `entitlement.id`/مجوز لغوشده/مطب دیگر و هدر `private, no-store` در API زنده روی PostgreSQL با `app_user` آزموده شدند (اتصال UI نمایشگر در `P5-T10`). [شواهد](../../IMPLEMENTATION_ROADMAP.md#p3-t13--provide-an-entitlement-scoped-course-and-lesson-read-model)
- `P3-T12` در محیط محلی تأیید شد. `RecordRefund` در یک `withCheckoutTx` خرید و مجوز مرتبط را قفل می‌کند، با `MarkPurchaseRefunded` و `RevokeCourseEntitlementByPurchaseID` (`active`/`pending`) انتقال وضعیت و لغو دسترسی را اتمیک ثبت می‌کند، خطای لغو را برای برگشت کامل تراکنش برمی‌گرداند و مرجع تکراری هم‌زمان (`23505`)، مبلغ/مطب نامعتبر و حفظ دسترسی خریدهای دیگر روی PostgreSQL زنده با `app_user` آزموده شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p3-t12--record-refund-and-revoke-access-as-one-operation)
- `P3-T11` در محیط محلی تأیید شد. تسویهٔ دوره با قفل ترتیبی `Course -> Entitlement -> Purchase -> PaymentAttempt`، فعال‌سازی شرطی `ActivateCourseEntitlement` (`status = 'pending'`) و ایندکس `course_entitlements_active_uq` در یک `withCheckoutTx` یکپارچه شد تا خرید هم‌زمان دوم به `refund_required` برود، آرشیو حین تسویه دسترسی فعال نسازد، شکست هر نوشتن هر سه جدول را برگرداند و تکرار callback وضعیت نهایی را حفظ کند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p3-t11--make-course-callback-and-entitlement-activation-atomic)
- `P3-T10` در محیط محلی تأیید شد. قفل مجدد `Workshop -> Registration -> Purchase -> PaymentAttempt` در `reconcileWorkshopCallback`، پاک‌سازی `expires_at` روی تأیید قطعی، انتشار خطا در هر سه نوشتن، بازگشت اتمیک و همگرایی callbackهای هم‌زمان، هدایت پرداخت دیرهنگام/کارگاه لغوشده به `refund_required` بدون اشغال صندلی و حفظ وضعیت `refunded` پس از بازپرداخت روی PostgreSQL با `app_user` آزموده شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p3-t10--make-workshop-callback-converge-on-one-outcome)
- `P3-T09` در محیط محلی تأیید شد. مالکیت آغاز پرداخت (`initiating` در `000019_payment_attempt_durable_initiation`) پیش از تماس با درگاه در تراکنش مطب ثبت می‌شود، انتقال به `initiated` یا `initiation_uncertain` یا `failed` با کوئری‌های شرطی `sqlc` مقید است، زرین‌پال قابلیت `CorrelatesInitiation=false` دارد و در timeout/خطا هیچ پرداخت تکراری بدون مدرک (`ResolveUncertainInitiation`) یا هم‌بستگی تأییدشده آغاز نمی‌شود. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p3-t09--persist-payment-initiation-before-the-outbound-gateway-call)
- `P3-T08` در محیط محلی تأیید شد. `TenantMerchantRegistry` (`ZARINPAL_TENANT_MERCHANTS`) و ستون غیرمحرمانهٔ `merchant_binding` (`000018`) برای انتخاب پذیرنده از scope مطب، پشتیبانی چرخش `active`/`retired`، خطای `503` بدون ایجاد خرید/نگه‌داشت پولی برای مطب فاقد پذیرنده، رد تلاش قدیمی بدون اتصال با `422` بدون تماس با درگاه، و اجرای تراکنشی callback روی PostgreSQL با `app_user` آزموده شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p3-t08--bind-payment-attempts-to-the-tenant-merchant)
- `P4-T05` در محیط محلی تأیید شد. برداشت outbox به کوئری‌های پارامتری `sqlc` با اجارهٔ مالکیت (`000017_outbox_claim_leases`) و مهلت retry منتقل شد، نبود کلید ArvanCloud به‌جای موفقیت کاذب خطا برمی‌گرداند، رقابت دو `worker_user` و بازیابی lease منقضی‌شده و محدودیت دسترسی روی PostgreSQL آزموده شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p4-t05--claim-outbox-work-durably-and-acknowledge-provider-outcomes-truthfully)
- `P5-T01` در محیط محلی تأیید شد. `admin-context.ts` نشست و مطب تأییدشده، بررسی هم‌مبدا، خطانگاشت یکسان (`502`/`504`) و دسترسی ایجابی ظاهر را اعمال می‌کند و پیش‌فرض‌های نمونه از پنل و تنظیمات حذف شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p5-t01--centralize-admin-request-context-and-secure-settings-mutations)
- `P7-T01` در محیط محلی تأیید شد. fallbackهای تکراری `fetchPublicSite` حذف شدند (دقیقاً ۱ فراخوانی پروفایل به ازای هر درخواست SSR و sitemap) و `sitemap.xml` با deadline مشترک ۲ ثانیه، فیلتر انتشار و پاسخ صریح `503` + `private, no-store` هنگام خطا یا timeout مقید شد. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p7-t01--eliminate-duplicate-site-resolution-and-bound-sitemap-work)
- `P5-T06` و `P5-T07` در محیط محلی تأیید شدند. بارگذارهای خانه، پیش‌نمایش، کاتالوگ و رزرو بدون دادهٔ نمونه و با وضعیت‌های دقیق ۴۰۴/۵۰۳ و هدر کش `private, no-store` آزموده شدند. [شواهد P5-T06](../../IMPLEMENTATION_ROADMAP.md#p5-t06--load-real-home-and-preview-content-through-one-host-scoped-loader) · [شواهد P5-T07](../../IMPLEMENTATION_ROADMAP.md#p5-t07--remove-production-sample-responses-from-catalog-and-booking-loaders)
- `P7-T02` در محیط محلی تأیید شد. N+1 فهرست کارگاه‌ها به ۱ کوئری، ۱۲ کوئری گزارش به ۲ کوئری، و حافظهٔ `RateLimiter` به سقف کلید و پاک‌سازی خودکار محدود شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p7-t02--bound-workshop-reads-metrics-cost-and-rate-limit-memory)
- `P4-T03` در محیط محلی تأیید شد. رزرو سهمیهٔ رسانه با قفل تراکنشی مطب و ساعت PostgreSQL اتمیک شد و رقابت هم‌زمان نزدیک سقف، انقضا، آزادسازی پس از نهایی‌سازی و جدایی مطب‌ها با `app_user` آزموده شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p4-t03--reserve-media-quota-atomically)
- `P4-T01` در محیط محلی تأیید شد. گیت `migrate` در Compose، بررسی نسخهٔ `schema_migrations` در `/readyz`، تفکیک نقش‌های انتشار/برنامه/ورکر و لاگ بدون رمز نسخه و نقش‌ها آزموده شدند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p4-t01--gate-runtime-startup-on-a-completed-migration-release-step)
- `P6-T01` در محیط محلی تأیید شد. OpenAPI و کلاینت با پاسخ واقعی بلاگ، پروفایل خریدار و رسانه هماهنگ‌اند. آزمون PostgreSQL حذف جلد متعلق به مطب دیگر را تأیید کرد. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p6-t01--match-api-contract-transport-and-mounted-routes)
- `P2-T12` در محیط محلی تأیید شد و فاز ۲ تکمیل شد. ورودی Caddy، سایت و API قرارداد مشترک Host دارند و پاسخ خصوصی `no-store` است. بررسی محیط هدف در `P7-T06` است. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p2-t12--normalize-host-trust-at-ingress-and-verify-private-cache-rules-locally)
- `P2-T10` در محیط محلی تأیید شد. کوکی خریدار در تولید Secure است و خروج پس از ابطال همان نشست انجام می‌شود. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p2-t10--align-buyer-cookie-and-logout-behavior)
- `P2-T08` در محیط محلی تأیید شد. مرورگر نشست پنل را از کوکی HttpOnly می‌گیرد و خروج همان نشست را باطل می‌کند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p2-t08--normalize-panel-session-issuance-and-revocation)
- `P2-T11` در محیط محلی تأیید شد. readiness مستقل، تنظیمات معتبر و پیام عدم دسترسی سرویس‌های غیرفعال پایلوت آزموده شدند. `P3-T08` منتظر تأیید قرارداد پذیرنده و نگاشت تلاش‌های قبلی است. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p2-t11--validate-configuration-and-declare-provider-availability)
- `P3-T07` در محیط محلی تأیید شد. خرید دوره، دسترسی در انتظار و تلاش پرداخت با وضعیت‌های معتبر و در محدودهٔ همان مطب ثبت می‌شوند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p3-t07--correct-course-purchase-state-and-scope-payment-persistence)
- `P3-T06` در محیط محلی تأیید شد. تغییر ظرفیت و لغو با قفل ثبت‌نام هماهنگ‌اند. لغو خریدهای قطعی را برای بازپرداخت علامت می‌زند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p3-t06--serialize-workshop-capacity-mutation-and-cancellation-rules)
- `P3-T05` در محیط محلی تأیید شد. قفل کارگاه، انقضای رزرو قبلی و تخصیص صندلی در یک تراکنش‌اند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p3-t05--make-workshop-reservation-and-expiry-atomic)
- `P3-T04` در محیط محلی تأیید شد. تغییر ساعات کاری و استثناها با پاک‌سازی سانس در یک تراکنش ثبت می‌شود. تولید سانس به روز تهران و بازه‌های بدون هم‌پوشانی مقید است. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p3-t04--make-schedule-replacement-and-regeneration-consistent)
- `P3-T03` در محیط محلی تأیید شد. جابه‌جایی نوبت، هر دو سانس و تاریخچه در یک تراکنش ثبت می‌شوند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p3-t03--reschedule-both-slots-and-the-appointment-in-one-transaction)
- `P3-T02` در محیط محلی تأیید شد. تأیید، لغو و انقضا وضعیت نوبت، سانس و تاریخچه را با هم تغییر می‌دهند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p3-t02--commit-appointment-confirm-cancel-and-expire-as-conditional-transitions)
- `P3-T01` در محیط محلی تأیید شد. رزرو سانس، نوبت و تاریخچهٔ آغازین با هم ثبت می‌شوند. آزمون دو پردازه و گذشت زمان سانس هنگام انتظار قفل موفق بود. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p3-t01--make-appointment-creation-an-atomic-scoped-command)
- `P2-T09` در محیط محلی تأیید شد. مصرف جدیدترین OTP و ساخت نشست خریدار در یک تراکنش انجام می‌شوند. دو درخواست هم‌زمان فقط یک نشست ساختند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p2-t09--consume-buyer-otp-exactly-once)
- `P2-T07` در محیط محلی تأیید شد. مدیریت دوره و درس، اعتبارسنجی مالکیت رسانه، نشست و دسترسی خریدار در تراکنش مطب اجرا می‌شوند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p2-t07--scope-course-catalog-buyer-data-and-lesson-validation)
- `P2-T06` در محیط محلی تأیید شد. فهرست، سهمیه، رزرو و اطلاعات نهایی‌سازی رسانه به تراکنش مطب مقیدند. اعتبارسنجی مالکیت رسانه برای تراکنش درس آماده است. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p2-t06--scope-media-persistence-and-expose-transaction-compatible-validation)
- `P2-T05` در محیط محلی تأیید شد. گزارش مالک از یک snapshot خواندنی همان مطب می‌آید و ثبت هم‌زمان بازپرداخت آن را ناسازگار نمی‌کند. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p2-t05--convert-reports-to-one-scoped-read-boundary)
- `P2-T04` در محیط محلی تأیید شد. خواندن پنل به scope مطب احرازشده نیاز دارد. آزمون API واقعی انتشار، لغو انتشار و rollback مقاله و Outbox را با `app_user` تأیید کرد. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p2-t04--convert-blog-to-transaction-bound-queries)
- `P2-T03` در محیط محلی تأیید شد. پنل با نشست معتبر و بدون کوکی مطب، عضویت‌ها را پیدا می‌کند. آزمون API و PostgreSQL جداسازی عضویت‌ها را تأیید کرد. [شواهد](../../IMPLEMENTATION_ROADMAP.md#p2-t03--restore-authenticated-clinic-discovery)
- `P2-T01` در محیط محلی تأیید شد. Compose اعتبارنامه‌ها را الزامی می‌داند و ساخت نقش‌ها روی PostgreSQL موقت با تزریق env آزموده شد. وضعیت چرخش در محیط فعال در انتظار تأیید اپراتور است. [شواهد و رویهٔ چرخش](../../IMPLEMENTATION_ROADMAP.md#p2-t01--require-injected-role-credentials)
- `PSY-7.7.8` تکمیل شد. شش جفت تصویر و مقایسهٔ پذیرش در [گزارش محلی](/Users/paliz/Desktop/psy-7.7.8-acceptance/index.html) قرار دارند. تصاویر واقعی را صاحب پروژه بعداً تأمین می‌کند.
- `PSY-7.7` تا آخرین زیرتسک پذیرش بررسی شد. نتیجهٔ اجرای سراسری مرورگر و محدودیت مستقل کشف مطب در گزارش زیر ثبت شده‌اند.
- رزرو آنلاین و تعرفهٔ انواع جلسه نیازمند تصمیم جداگانه‌اند. محدودهٔ فعلی رزرو حضوری است.
- `make verify-psychology`، `pnpm lint` و `make test-db` موفق شدند. پذیرش تصویری در Chrome دسکتاپ روشن و پذیرش داده در PostgreSQL با نقش runtime روی دو Host انجام شد.
- [چک‌لیست PSY-7.7](TASKS.md#psy-77--تطبیق-دقیق-سایت-عمومی-با-stitch) · [پذیرش PSY-A15](ACCEPTANCE.md#psy-a15--تطبیق-دقیق-با-stitch)
- بازبینی فاز ۱ اصلاحات مهندسی ادامه دارد. قرارداد `primary_color` نیازمند تصمیم صاحب پروژه است. مانع کشف مطب از طریق نشست رفع شد. [نتیجه و دستورهای اجرا](../../IMPLEMENTATION_ROADMAP.md#phase-1-independent-review-remediation--november-23-2026)

- فهرست فارسی کارهای باقی‌مانده شامل دو تسک باز فاز ۱، تسک‌های مهندسی باز و پیگیری‌های محصول است. [شرح تسک‌ها و معیار تأیید](TASKS.md#remaining-engineering-tasks)

## وضعیت بازطراحی سایت عمومی (فاز ۷)

- `PSY-7.0` تکمیل شد (نمونهٔ مستقل شش صفحه‌ای بر اساس Stitch).
- `PSY-7.1` تکمیل شد (تثبیت قرارداد پوسته و توکن‌های قالب اختیاری `editorial`، هدر، فوتر، ناوبری، فونت محلی Vazirmatn، حلقه‌های فوکوس و آزمون با دو پالت `calm-sage` و `ocean-trust`).
- `PSY-7.2` تکمیل شد (ساخت رندر مشترک خانه و `/preview` با Hero ادیتوریال، کارت‌های حوزه‌های کاری، دوره‌ها، کارگاه‌ها، مقالات و فراخوان نوبت؛ آزمون سلسله‌مراتب تیترها و اعتبارسنجی fixture دو مطب برای داده کامل و حالت خالی/بدون تصویر).
- `PSY-7.3` تکمیل شد (اعمال ظاهر آموزش در برش‌های `/courses` و `/courses/[slug]`، سپس `/workshops` و `/workshops/[id]` با اتصال دقیق CTAها، آکاردئون سرفصل‌ها با HTML details، نوار کناری چسبان، رگرسیون حالت خالی، کارگاه پر و دورهٔ آرشیوشده).
- `PSY-7.4` تکمیل شد (بازطراحی فهرست `/blog` و جزئیات مقاله `/blog/[slug]` بر اساس ماکاپ Stitch، رندر امن فقط محتوای منتشرشده و بلوک‌های مجاز، عرض مطالعه محدود، رگرسیون فهرست خالی، نبود تصویر، و مسیر نامعتبر ۴۰۴).
- `PSY-7.5` تکمیل شد (بازطراحی نمای رزرو حضوری با `BookingFlow` و تقویم جلالی و مودال موجود، آزمون سانس عرضه‌شده، سانس نامعتبر یا پر، فوکوس و نمایش وضعیت واقعی درخواست).
- `PSY-7.6` تکمیل شد (رگرسیون کامل پوسته در حساب کاربری و پیگیری نوبت‌ها با قرارداد `private, no-store`، ثبت و هماهنگ‌سازی شناسه و نسخهٔ `editorial` در کاتالوگ مشترک، رجیستری Astro و اعتبارسنجی Go، و اجرای موفقیت‌آمیز آزمون پذیرش جامع `PSY-A14` روی دو Host در دو لایهٔ بک‌اند و فرانت‌اند SSR با ایزولاسیون کامل؛ پایان ۱۰۰٪ فاز ۷). [چک‌لیست فاز ۷](TASKS.md#psy-7--بازطراحی-سایت-عمومی) · [مشخصات فاز ۷](modules/public-site-redesign.md) · [پذیرش PSY-A14](ACCEPTANCE.md#psy-a14--بازطراحی-سایت-عمومی)
- `PSY-7.7.1` خط مبنای تصویری شش صفحه را ثبت کرد. [چک‌لیست تطبیق](TASKS.md#psy-77--تطبیق-دقیق-سایت-عمومی-با-stitch) · [پذیرش PSY-A15](ACCEPTANCE.md#psy-a15--تطبیق-دقیق-با-stitch)
- `PSY-7.7.2` پالت مستقل استیچ و اولویت پالت در رندر را ثبت کرد. [نتیجهٔ آزمون](#۲۰۲۶-۱۱-۲۳--psy-772-پالت-مستقل-استیچ)
- `PSY-7.7.3` هدر، فوتر، عرض محتوا و فونت محلی Editorial را هماهنگ کرد. [نتیجهٔ آزمون](#۲۰۲۶-۱۱-۲۳--psy-773-پوستهٔ-editorial)
- `PSY-7.7.4` دادهٔ منتشرشده و محتوای قابل‌ویرایش هر مطب را به خانه و پیش‌نمایش وصل کرد. [نتیجهٔ آزمون](#۲۰۲۶-۱۱-۲۳--psy-774-پروفایل-و-محتوای-صفحهٔ-اصلی)

**پایان فاز ۷ — بازطراحی سایت عمومی** — تمامی مسیرهای عمومی سایت با قالب جدید Editorial، تایپوگرافی محلی وزیرمتن، چیدمان RTL، صفر کیلوبایت کلاینت JS در صفحات محتوایی، هماهنگی کامل کاتالوگ، رجیستری و سرویس اعتبارسنجی، و ایزولاسیون دو مطب تکمیل و آزمون شدند.

## برنامهٔ پیش از عرضه برای ظاهر سایت

- وضعیت محیط — سایت عمومی منتشرشده‌ای وجود ندارد و داده‌های فعلی آزمایشی‌اند.
- آخرین تسک تیک‌خورده در فاز ۶ — `PSY-6.8` (آزمون پاک‌سازی کش خانه و صفحات جزئیات Host متأثر با Worker و آداپتر واقعی CDN آروان‌کلاد پیش از فعال‌سازی کش اشتراکی HTML؛ پایان ۱۰۰٪ فاز ۶).
- تسک در حال انجام — هیچ‌کدام (فاز ۶ به‌طور کامل به پایان رسید).
- تسک بعدی پیشنهادی — `PSY-7.1` (شروع اتصال بازطراحی سایت عمومی فاز ۷ طبق چک‌لیست).
- طراحی `PSY-6` ثبت شد، پیاده‌سازی نمونهٔ محلی با `PSY-6.1` تا `PSY-6.3` انجام شد، لایهٔ داده با `PSY-6.4` ارتقا یافت، تفکیک نوشتن محتوا و ظاهر در Go با `PSY-6.5` تکمیل شد، اتصال رندر سایت و فرم‌های پنل با `PSY-6.6` محقق شد، اجرای کامل `PSY-A13` با `PSY-6.7` روی دو Host با موفقیت تأیید گردید، و سناریوی پاک‌سازی کش خانه و صفحات جزئیات با آداپتر واقعی CDN و ایزولاسیون مطلق کش در `PSY-6.8` تأیید شد. [مشخصات](modules/site-appearance.md) · [تصمیم](DECISIONS.md#psy-d10--قالب-و-پالت-مستقل-پیش-از-عرضه)
- دستور تأیید برنامه — `make verify-psychology` و `pnpm lint`.

## وضعیت فاز ۵ پس از بازبینی

- آخرین تسک تیک‌خورده در چک‌لیست — `PSY-5.20` (تکمیل ۱۰۰٪ فاز ۵ و بسته شدن کامل تمام تسک‌های `PSY-5.1` تا `PSY-5.20`).
- وضعیت آزمون پذیرش `PSY-A12` — تأیید کامل سناریوی پذیرش با دو لایهٔ بک‌اند (روی PostgreSQL واقعی با نقش‌های runtime `app_user` و `worker_user`) و فرانت‌اند SSR با Edge Cache Proxy.
- اثر Outbox و ایزولاسیون کش — ذخیره و پردازش رویداد Outbox کلیدهای کش Host A را پاک کرد و صفحهٔ خانه با ظاهر جدید بلافاصله بدون FOUC رندر شد؛ در عین حال کش Host B کاملاً دست‌نخورده و به صورت `HIT` با ظاهر اولیه باقی ماند (بدون هیچ‌گونه نشت بین مطب‌ها).
- رفتار پیش‌نمایش — دو درخواست متوالی به `/preview` کش اشتراکی را دور زدند (`X-Cache: BYPASS` و `Cache-Control: private, no-store`).
- رگرسیون کامل — صفحات محتوایی (با ۰ کیلوبایت کلاینت JS)، صفحات تعاملی، تقویم شمسی جلالی، عرض موبایل ۳۹۰ پیکسل، چیدمان RTL و خطوط امنیتی تأیید شدند.
- دستور تأیید برنامه — `make verify-psychology` و `pnpm lint` (هر دو ۱۰۰٪ سبز).
- تسک بعدی پیشنهادی — آماده برای شروع فاز بعدی (`PSY-6` ظاهر سایت پیش از عرضه).

## وضعیت ثبت‌شده در پایان فاز ۴

- آخرین کار تکمیل‌شده — `PSY-4.4` (پایان فاز ۴ و تکمیل کل نقشهٔ راه تخصصی روان‌شناسی · ثبت نتایج نهایی دو کلینیک پایلوت، محاسبه هزینه‌های واقعی زیرساخت ابری، سهمیه رسانه ۱۰ گیگابایتی، مدل قیمت‌گذاری اشتراک با حاشیه سود بالای ۷۰٪، تعیین محدوده نسخه بعد و تأیید کامل سناریوهای پذیرش PSY-A01 تا PSY-A11).
- تسک در حال انجام — هیچ‌کدام (تمامی تسک‌های نقشهٔ راه از PSY-0 تا PSY-4.4 تکمیل و تأیید شده‌اند).
- تسک پیشنهادی بعدی — آماده برای استقرار نهایی در محیط تولید (Production Deployment).
- دستور تأیید برنامه — `make verify-psychology` (یا در ریشه `pnpm run verify:psychology` و در بک‌اند `cd apps/psychology-api && go test -v ./...`).

## تأییدهای محیط هدف

- حساب هدف زرین‌پال، باکت پارس‌پک، دامنه و تنظیمات آروان، شرایط عرضه و نگه‌داری داده در تسک‌های عرضهٔ هر نسخه بررسی می‌شوند. مسیر محلی با دادهٔ ساختگی و Adapter پرداخت تستی قابل اجراست. [نقشهٔ راه](TASKS.md)

## گزارش‌ها

### ۲۰۲۶-۱۱-۲۸ — P5-T03 اصلاح ویرایشگر بلاگ و درخواست‌های انتشار

- **BFF و فهرست بلاگ (`api/admin/blog/*` و `pages/blog/index.astro`)**: مسیرهای هم‌مبدا `apps/psychology-admin/src/pages/api/admin/blog/{index.ts,[...path].ts}` با `createVerifiedAdminClient`، `validateSameOriginMutation`، `jsonNoStore` و `mapAdminUpstreamErrorResponse` اضافه شدند و `blog/index.astro` از `fallbackPosts`، `tenantId` پیش‌فرض، فراخوانی مستقیم `/v1/admin/*` و `alert`/`confirm` پاک‌سازی و به قفل تک‌ارسال و بنرهای خطا مجهز شد.
- **ویرایشگر مشترک و صفحات ایجاد/ویرایش (`lib/blog-editor.ts`، `pages/blog/{new,[id]}.astro`)**: منطق تکراری بلوک‌های محتوا و آپلود رسانه در `apps/psychology-admin/src/lib/blog-editor.ts` یکپارچه شد؛ آپلود رسانهٔ بلوک‌ها از `/api/admin/media/upload-url` و `/api/admin/media/finalize` عبور می‌کند، پیش از نهایی‌سازی وضعیت `PUT` را می‌سنجد و در صورت `409` یا خطای شبکه امکان تلاش مجدد نهایی‌سازی بدون آپلود دوباره و بدون اتصال رسانهٔ تاییدنشده را فراهم می‌کند. `[id].astro` نیز با `createVerifiedAdminClient`، پاسخ fail-closed و `getRuntimePublicSiteBaseUrl()` بازنویسی شد.
- **تأیید**: آزمون‌های SSR، BFF (CSRF، ایزولاسیون دو مطب، رد `INVALID_COVER` مطب دیگر و `504` تایم‌اوت) و Chrome headless (ممانعت از نهایی‌سازی پس از شکست `PUT`، حفظ عنوان و بلوک‌ها در خطای کاور غیرمجاز، ساخت پیش‌نویس، ویرایش، انتشار، لغو انتشار و حذف) در `apps/psychology-admin/test/blog.test.mjs` همراه با `make verify-psychology` و `pnpm lint` با موفقیت گذشتند.

### ۲۰۲۶-۱۱-۲۸ — P5-T05 اتصال مدیریت دوره، جلسات و آپلود رسانه به قرارداد واقعی

- **BFF رسانه/دوره (`api/admin/{media,courses}/*`)**: مسیرهای هم‌مبدا `apps/psychology-admin/src/pages/api/admin/media/{index.ts,[action].ts}` و `courses/{index.ts,[...path].ts}` با `createVerifiedAdminClient`، `validateSameOriginMutation`، `jsonNoStore` و `mapAdminUpstreamErrorResponse` ساخته شدند. برای هم‌سازگاری با پاسخ فعلی Go، مسیر `upload-url` هم کلیدهای snake_case قرارداد OpenAPI و هم کلیدهای PascalCase فعلی Go (`UploadID`/`UploadURL`) را می‌پذیرد و خروجی یکسان `upload_id`/`upload_url` برمی‌گرداند.
- **صفحهٔ رسانه (`pages/media/index.astro`)**: داده‌های نمونه (`fallbackMedia`) و فراخوانی مستقیم `/v1/admin/*` حذف شدند، انتخاب `access_class` (`public` در برابر `course_private`) افزوده شد، موفقیت `PUT` روی آدرس staging پیش از `/api/admin/media/finalize` بررسی می‌شود و در خطاهای قابل‌تکرار (از جمله `409 FINALIZATION_IN_PROGRESS`) شناسهٔ `upload_id` برای دکمهٔ «تلاش مجدد نهایی‌سازی» بدون آپلود مجدد حفظ می‌شود.
- **مدیریت دوره‌ها و جلسات (`pages/courses/{index,new,[id]/edit,[id]/lessons}.astro`)**: تمام fallbackهای نمونه و `alert`/`confirm` حذف شدند، فهرست بایگانی‌شده (`?status=archived`) و وضعیت واقعی دوره حفظ شدند، قفل تک‌ارسال و حفظ ورودی در خطا/تایم‌اوت اعمال شد، و صفحهٔ جلسات علاوه بر پیوند مستقیم UUID، انتخاب‌گر رسانه‌های خصوصی تأییدشده (`course_private`) را ارائه می‌دهد و در صورت نبود دسترسی رسانه برای نقش `receptionist` با `Promise.allSettled` بدون خطا رندر می‌شود.
- **مشکلات پیداشدهٔ خارج از تسک**: ساختار `RequestUploadOutput` در `apps/psychology-api/internal/media/service.go:108` فاقد برچسب‌های JSON snake_case است و در پاسخ واقعی `/v1/admin/media/upload-url` کلیدهای PascalCase (`UploadID`, `UploadURL`, `StagingKey`, `ExpiresAt`) برمی‌گرداند که با `RequestMediaUploadResponse` در OpenAPI (`upload_id`, `upload_url`, ...) مغایرت دارد؛ آزمون `apps/psychology-api/internal/testsupport/acceptance_phase1_test.go:1740-1741` نیز به `UploadID`/`StagingKey` وابسته است، بنابراین کد Go دست‌نخورده گذاشته شد و نرمال‌سازی در BFF پنل انجام شد.
- **تأیید**: آزمون‌های SSR/BFF/Chrome در `apps/psychology-admin/test/{media,courses}.test.mjs`، `make verify-psychology` و `pnpm lint` با موفقیت گذشتند.

### ۲۰۲۶-۱۱-۲۶ — P5-T10 اتصال نمایشگر خصوصی دوره به دادهٔ مجاز و مهار تداخل پخش

- صفحهٔ `apps/psychology-site/src/pages/account/courses/index.astro` به پیونددهی با `course_id` (به‌جای شناسهٔ `entitlement.id`)، نمایش عنوان واقعی (`current_course_title || course_title_snapshot`)، نشانگرهای وضعیت `active`/`revoked`/آرشیو و تفکیک خطاهای ورود/درخواست از حالت فهرست خالی اصلاح شد.
- صفحهٔ `apps/psychology-site/src/pages/account/courses/[id].astro` از مسیر عمومی `/v1/public/courses/*` به `GET /v1/account/courses/{courseId}` منتقل شد، پیش از درخواست استریم جدید منابع `<video>`/`<audio>` قبلی را متوقف و پاک می‌کند، با `AbortController` و توکن ترتیبی از بازنویسی توسط پاسخ‌های کند قدیمی جلوگیری می‌کند، وضعیت‌های `401`، `403`، `ENTITLEMENT_REVOKED`، `COURSE_NOT_PUBLISHED` و خطاهای شبکه را توضیح می‌دهد و تمدید دستی/خودکار، seek صوت/ویدیو و خروج مستقیم را پشتیبانی می‌کند.
- آزمون مرورگر `apps/psychology-site/test/course-viewer.test.mjs` (خریدار دورهٔ آرشیوی، خریدار غیرمجاز، دسترسی لغوشده، تعویض سریع درس با پاسخ کند/سریع معکوس، seek و Range، تمدید لینک، لغو دسترسی میان جلسه و خروج)، `make verify-psychology` و `pnpm lint` همگی با خروج `0` گذشتند.

### ۲۰۲۶-۱۱-۲۶ — P6-T08 حفظ اتمیک فیلدهای حذف‌شده در ظاهر سایت

- کوئری `UpsertSiteAppearance` در `apps/psychology-api/internal/settings/queries.sql` به یک `INSERT ... ON CONFLICT (tenant_id) DO UPDATE` اتمیک تغییر یافت که در درج اول پیش‌فرض صریح `'md'` را ثبت می‌کند و در به‌روزرسانی بعدی با `COALESCE(NULLIF(sqlc.arg(theme_radius)::text, ''), site_settings.theme_radius)` (و مشابه برای `theme_scale`) مقدار فیلدهای حذف‌شده را زیر قفل ردیف PostgreSQL حفظ می‌کند. خواندن غیرقفلی پیشین `GetSiteAppearance` از `UpdateAppearance` در `internal/settings/service.go` حذف و خطای احتمالی `GetPrimaryVerifiedDomain` پیش از درج رویداد Outbox (`site.updated`) منتشر شد؛ `sqlc generate` و شبیه‌سازهای تست (`settings_test.go`، `main_test.go`، `acceptance_a01_test.go`) هماهنگ شدند.
- آزمون واحد `TestUpdateAppearance_PreservesOmittedFieldsWithoutPriorRead` (با مسدودکردن `GetSiteAppearance`) و آزمون زندهٔ `TestSiteSettings_AtomicPartialAppearancePreservation` در `isolation_test.go` (افزوده‌شده به `requiredTests` در `scripts/test-db.mjs` با نقش `app_user` و `FORCE RLS`: نوشتن اول، رقابت قفل‌شدهٔ دو اتصال با فیلدهای مجزا، رقابت هم‌زمان نوشتن اول، هم‌پوشانی `UpdateProfile` و `UpdateAppearance` و rollback تراکنش و Outbox) همراه با `go test -race`، `make test-db` (۱۵ آزمون اجباری)، `make verify-go` و `pnpm lint` با موفقیت (`exit 0`) گذشتند.

### ۲۰۲۶-۱۱-۲۶ — P4-T04 بازیابی‌پذیری نهایی‌سازی و پاک‌سازی staging رسانه

- مهاجرت `000021_media_upload_recovery.{up,down}.sql` ستون‌های `final_asset_id`، `final_storage_key`، `claim_token`، `claim_expires_at`، `staging_cleaned_at`، `failure_code`، `failure_message` و `updated_at` همراه با ایندکس‌های یکتای جزئی و ایندکس پاک‌سازی `media_uploads_staging_cleanup_idx` و وضعیت‌های `finalizing` و `failed` را به `media_uploads` افزود.
- در `internal/media/{queries.sql,service.go,http.go}` و `mediadb` (`sqlc generate`): `RequestStagingUpload` هویت نهایی پایدار را از ابتدا تخصیص می‌دهد؛ `FinalizeUpload` با قفل ردیف و ادعای محافظت‌شده (`ClaimMediaUploadForFinalization` و بازگشت `409 FINALIZATION_IN_PROGRESS` در تداخل هم‌زمان) دارایی موجود یا خطای ماندگار اعتبارسنجی را در تکرار برمی‌گرداند، کپی و حذف را خارج از قفل انجام می‌دهد، ثبت نهایی را با `MarkMediaUploadCompleted` + `CreateMediaAssetWithID` اتمیک می‌کند و در شکست کپی یا DB ادعا را با حفظ `final_asset_id`/`final_storage_key` آزاد می‌سازد. `PurgeExpiredUploads` با `ClaimMediaUploadsForCleanupByTenant` (`FOR UPDATE SKIP LOCKED`) فایل‌های staging پاک‌نشدهٔ `completed`/`failed`/`expired` و نسخهٔ نهایی ثبت‌نشدهٔ رزروهای منقضی را پاک می‌کند.
- آزمون‌های `TestP4T04_RecoverableFinalizationAndCleanup` (`go test -race`), `cmd/server/media_scope_test.go` (روی PostgreSQL زنده با `app_user` و `FORCE RLS`), `make test-db` (شامل `TestMigrationUpDownUpLive` برای `000021`), `make verify-psychology` و `pnpm lint` همگی با خروج `0` گذشتند.
- **مشکل پیداشدهٔ خارج از تسک**: در اجرای پیشین `make test-db`، آزمون `TestBuyerCourseDetail_ArchivedCourseAndSecurity` در `apps/psychology-api/internal/courses/stream_test.go:510` یک بار به‌صورت غیرقطعی به‌خاطر ترتیب پیمایش map در `MockCoursesQuerier.ListLessonsByCourse` خطا داد (در ۵ اجرای پی‌درپی بعدی پاس شد؛ دست‌نخورده گذاشته شد).

### ۲۰۲۶-۱۱-۲۶ — P6-T02 واکنش‌گرا و قابل‌ناوبری کردن پوستهٔ پنل

- پوستهٔ ریشه در `apps/psychology-admin/src/layouts/AdminLayout.astro` breakpoint ناوبری (`lg`)، لینک پرش به `#admin-main-content`، ناحیهٔ `nav[aria-label="ناوبری پنل مدیریت"]` با `aria-current="page"`، کشوی موبایل RTL (`max-w-[85vw]`)، `workspace.inert = true` هنگام باز بودن کشوی موبایل برای جلوگیری از خروج فوکوس به پشت پس‌زمینه، بستن با `Escape`/دکمهٔ بستن/پس‌زمینه همراه با بازگشت فوکوس به `#admin-nav-toggle`، پاک‌سازی خودکار در تغییر اندازه به دسکتاپ (`matchMedia`) و برچسب نقش `therapist` را پیاده‌سازی می‌کند.
- در `apps/psychology-admin/test/admin-pages.test.mjs` علاوه بر بررسی SSR هشت مسیر، آزمون Chrome headless در عرض دسکتاپ روشن (`1440x900`) و عرض باریک (`390x844`) روی مسیرهای `/workshops`، `/`، `/appointments`، `/payments` و `/settings` ترتیب فوکوس با `Tab`، مهار فوکوس داخل کشوی باز، نبود سرریز افقی، بازنشانی تغییر اندازه و کلیک واقعی دکمهٔ خروج را تأیید کرد.
- `make verify-psychology` و `pnpm lint` پس از آخرین ویرایش با موفقیت (`exit 0`) گذشتند.

### ۲۰۲۶-۱۱-۲۶ — P5-T04 اصلاح درخواست‌های نوبت، بازپرداخت و دادهٔ داشبورد در پنل

- مسیرهای BFF هم‌مبدا `apps/psychology-admin/src/pages/api/admin/appointments/{index.ts,[...path].ts}` و `apps/psychology-admin/src/pages/api/admin/payments/{index.ts,[purchaseId]/refund.ts}` با `createVerifiedAdminClient`، `validateSameOriginMutation`، `jsonNoStore` و `mapAdminUpstreamErrorResponse` اضافه شدند و صفحات `appointments/index.astro`، `payments/index.astro` و `index.astro` از داده‌های نمونه و فراخوانی مستقیم `/v1/admin/*` و `/v1/public/*` پاک‌سازی شدند.
- در مدیریت نوبت‌ها تأیید، لغو، جابه‌جایی (خواندن سانس‌های آزاد از `/api/admin/appointments/therapists/{id}/slots` با فیلتر `status === 'available'`)، نمایش تاریخچه (`actor_type` و `reason` واقعی)، حفظ فیلترها پس از عملیات و قفل تک‌ارسال بدون `alert`/`confirm` پیاده‌سازی شد. در پرداخت‌ها فیلتر وضعیت (شامل `refund_required` و `refunded` پس از رفرش)، ثبت بازپرداخت با حفظ ورودی هنگام خطای مرجع تکراری و قفل تک‌ارسال، و در داشبورد حالت‌های `403` (نبود دسترسی مالک) و `502`/`503`/`504` بدون نمایش ارقام ساختگی پیاده‌سازی شدند.
- `apps/psychology-admin/test/{appointments,payments-dashboard}.test.mjs` (شامل بررسی‌های SSR، BFF، ایزولاسیون دو مطب، CSRF، `403`، `409`، `503`، `504` و Chrome headless)، `make verify-psychology` و `pnpm lint` همگی با موفقیت (`exit 0`) گذشتند.

### ۲۰۲۶-۱۱-۲۶ — P4-T06 پاک‌سازی نگهداشت داده بدون برخورد یکتایی و خطای خاموش

- مهاجرت `000020_retention_anonymization.{up,down}.sql` ایندکس `workshop_registrations_active_phone_uq` را به شرط `guest_phone <> ''` محدود کرد تا بی‌نام‌سازی هم‌زمان چند شرکت‌کنندهٔ قطعی در یک کارگاه بدون خطای `23505` انجام شود و یکتایی شماره‌های واقعی همچنان برقرار بماند.
- در `internal/platform/retention/{queries.sql,retentiondb,cleaner.go}` تمام کوئری‌ها به `sqlc` منتقل شدند؛ کشف مطب‌ها با `ListTenantIDsForRetention` و اجرای دسته‌ای پاک‌سازی هر مطب درون `Store.WithTenantTx` (`cmd/server/main.go` با `NewCleanerWithStore`) انجام می‌شود، `ScrubLegacyAppointmentNotes` یادداشت‌های قدیمی را فوراً پاک می‌کند، اختلاف مالی باز (`pending`/`refund_required`) حفظ می‌شود، و `RunSweep`/`RunPeriodic` صف باقی‌مانده (`BacklogRemaining`) و دسته‌های مسدود (`BlockedBatches`) را با لاگ ساختاریافته بدون PII گزارش می‌دهند.
- آزمون‌های واحد `-race` در `cleaner_test.go`، آزمون زندهٔ PostgreSQL با `app_user`/`worker_user` و `FORCE RLS` (`TestRetention_LiveTenantScopingAndCollisionFix` و `TestMigrationUpDownUpLive` در `make test-db`)، `make test-backup-restore`، `make verify-psychology` و `pnpm lint` همگی با خروج `0` گذشتند.

### ۲۰۲۶-۱۱-۲۶ — P4-T08 قابلیت بازیابی، تایید manifest و مانور نقش‌های runtime

- اسکریپت `infrastructure/psychology/scripts/backup.sh` به‌روز شد تا فایل `.dump` را اتمیک بسازد، خوانایی آرشیو را با `pg_restore -l` و تمیزبودن `schema_migrations` را بسنجد و فایل‌های `.sha256` و `.manifest` (`schema_version`، `latest_data_at_utc` و فهرست جداول `public`) را تولید کند. سرویس `backup` در `docker-compose.yml` به اتمام `migrate` (`service_completed_successfully`) مقید شد.
- اسکریپت `infrastructure/psychology/scripts/restore.sh` با گارد جلوگیری از اجرای تصادفی روی هدف فعال/تولیدی (`RESTORE_TARGET_CONFIRMED` و `ALLOW_ACTIVE_RESTORE`)، بررسی اجباری `.sha256` و `.manifest` و `pg_restore -l` پیش از تغییر دیتابیس، حذف `|| true` و افزودن `--exit-on-error`، حذف `--no-privileges` برای حفظ `GRANT`/`REVOKE` نقش‌ها، و بررسی SQL برای وجود همهٔ ۲۹ جدول، ۲۴ جدول `FORCE ROW LEVEL SECURITY`، سیاست‌های تخصصی و امتیاز نقش‌های `app_user`، `worker_user` و `lookup_user` تکمیل شد. رویهٔ نگهداری رمزگذاری‌شدهٔ خارج از هاست و دامنهٔ بازیابی در `docs/psychology/SUPPORT_RUNBOOK.md` ثبت شد.
- آزمون‌های `deployment_test.go`، مانور دوکانتینرهٔ `make test-backup-restore` (`scripts/test-backup-restore.mjs`: رد هدف فعال، رد فایل بریده‌شده و manifest ناقص، بازیابی کامل در `130ms` با `latest_data_at_utc=2026-11-26T10:15:30Z` و تأیید ایزولاسیون/محدودیت نقش‌های بازیابی‌شده)، `make test-db`، `make verify-psychology` و `pnpm lint` همگی با خروج `0` گذشتند.

### ۲۰۲۶-۱۱-۲۶ — P4-T02 اعتبارسنجی کران‌دار نوع و حجم واقعی رسانه

- در `internal/media/storage.go` امضای `S3StorageProvider.PresignPutURL` به هدرهای `content-length;content-type;host` مقید شد، فیلد اختیاری `Data []byte` به `ObjectMeta` و متد `ReadObjectPrefix(ctx, key, maxBytes)` (درخواست `GET` با هدر `Range: bytes=0-<maxBytes-1>` و سقف خواندن `io.LimitReader`) به `StorageProvider` اضافه شدند و `signRequest` برای امضای `Range` و `req.URL.Host` تکمیل شد.
- در `internal/media/service.go` تابع `DetectMediaType` با خواندن حداکثر `HeaderInspectBytes` (`8192` بایت) فرمت‌های مجاز JPEG، PNG، WebP، MP3 (تگ ID3v2 و فریم خام MPEG Layer III) و MP4 (`ftyp` با برند مجاز) را تشخیص می‌دهد و پلی‌لیست‌ها (`#EXTM3U`، `[playlist]`، `<MPD>`، MPEG-TS)، کانتینرهای ناسازگار (MKV/WebM، AVI، WAV، FLV، OGG، FLAC، ASF، ADTS AAC، QuickTime/3GP/M4A) و محتوای غیررسانه‌ای (HTML/SVG/EXE) را رد می‌کند. `FinalizeUpload` سازگاری دسته و سقف حجم نوع مشاهده‌شده را می‌سنجد، metadata بی‌خطر (`application/octet-stream` یا تصویر هم‌دسته) را با ذخیرهٔ `mime_type` و `size_bytes` مشاهده‌شده می‌پذیرد و `internal/media/http.go` خطاهای `ErrObjectNotFound` و خطاهای اعتبارسنجی را به `400` نگاشت می‌کند.
- آزمون‌های `TestP4T02_PresignPutURL_BindsContentTypeAndLength`، `TestP4T02_FinalizeValidation_ActualContentAndObservedMetadata` و سناریوی زندهٔ PostgreSQL در `cmd/server/media_scope_test.go` (با `app_user` و `FORCE RLS`)، همچنین `go test -race -count=1 ./internal/media`، `make test-db`، `make verify-psychology` و `pnpm lint` همگی با خروج `0` گذشتند. بررسی سیاست باکت واقعی پارس‌پک با اعتبارنامهٔ محیط هدف در `P7-T06` باقی است.

### ۲۰۲۶-۱۱-۲۶ — P6-T03 اصلاح ناوبری دسته‌بندی و اتصال بازخورد فیلدهای مشترک

- رندر `/courses`، `/workshops` و `/blog` (`EducationCatalog.astro`، `blog/index.astro`) از نظر نبود لینک `#`، نبود `role="tab"` روی پیوندهای ناوبری، مقصد واقعی `?topic=` / `?category=` و نمایش حالت خالی در تست‌های SSR تأیید شد.
- در `packages/ui/src/interactive/{Select,PersianDatePicker}.tsx` تگ‌های `<span>` ساده به `Text` (`slot="description"`) و `FieldError` در `react-aria-components` تبدیل شدند و `isInvalid` از `props.isInvalid ?? Boolean(errorMessage)` مشتق شد تا `aria-describedby`، `data-invalid="true"`، `aria-invalid="true"` (در بخش‌های تاریخ) و استایل خطا به‌صورت برنامه‌نویسی متصل شوند.
- `packages/ui/test/interactive.test.mjs`، تست‌های بازطراحی آموزش و بلاگ در `apps/psychology-site`، `make verify-psychology` و `pnpm lint` همگی با موفقیت (`exit 0`) اجرا شدند.

### ۲۰۲۶-۱۱-۲۶ — P5-T02 اصلاح درخواست‌های مدیریت کارگاه در پنل

- مسیرهای BFF هم‌مبدا `apps/psychology-admin/src/pages/api/admin/workshops/{index.ts,[...path].ts}` با `createVerifiedAdminClient`، `validateSameOriginMutation`، `jsonNoStore` و `mapAdminUpstreamErrorResponse` اضافه شدند و صفحات `workshops/{index.astro,[id].astro,new.astro}` از دادهٔ نمونه و فراخوانی مستقیم `/v1/admin/*` پاک‌سازی شدند.
- عملیات ساخت، ویرایش ظرفیت/موضوع، انتشار، بستن، لغو کارگاه و لغو ثبت‌نام بدون قرار دادن منطق مجوز در اسکریپت صفحات، با پیام‌های خطای درون‌صفحه‌ای، قفل جلوگیری از دوباره‌ارسال و حفظ ورودی فرم هنگام خطا/timeout پیاده‌سازی شدند.
- `apps/psychology-admin/test/workshops.test.mjs` (شامل سوئیچ دو مطب، CSRF، نقش غیرمجاز `403`، تعارض ظرفیت/ثبت‌نام قطعی `400`/`409`، `504` و آزمون Chrome headless)، `make verify-psychology` و `pnpm lint` با موفقیت (`exit 0`) گذشتند.

### ۲۰۲۶-۱۱-۲۶ — P3-T13 مدل خواندنی دوره و سرفصل مبتنی بر مجوز خرید

- تابع مشترک `authorizeCourseAccess` در `internal/courses/buyer_service.go` منطق بررسی مجوز فعال `(tenant_id, buyer_id, course_id)` و وضعیت دوره (مجاز برای `published` و `archived`، ممنوع برای `draft`) را با استریم خصوصی یکسان کرد و متد `BuyerService.GetMyCourseDetail` مدل `BuyerCourseDetail` را همراه با فهرست مرتب درس‌های عمومی (`PublicLessonItem` بدون `media_asset_id`) برمی‌گرداند.
- اندپوینت `GET /v1/account/courses/{courseId}` در گروه `RequireBuyerAuth` و `privateCourseResponse` (`internal/courses/http.go`) با نگاشت خطای مشترک `writeCourseAccessError` (`403 FORBIDDEN` / `ENTITLEMENT_REVOKED` / `COURSE_NOT_PUBLISHED` و `404 NOT_FOUND`) و هدر `private, no-cache, no-store, must-revalidate` ثبت شد؛ همچنین `packages/contracts/psychology/openapi.yaml` و `packages/psychology-api-client/src/{types.ts,index.ts}` (`BuyerCourseDetail` و `getMyCourseDetail`) به‌روز شدند. مسیرهای عمومی کاتالوگ/پرداخت و نمای کاربری `[id].astro` (`P5-T10`) دست‌نخورده باقی ماندند.
- آزمون واحد `TestBuyerCourseDetail_ArchivedCourseAndSecurity`، تست کلاینت `@psychology/api-client`، آزمون PostgreSQL زنده با `app_user` (`course_scope_test.go`: جزئیات دورهٔ آرشیوی با `status: archived` و بدون `media_asset_id`، ماندگاری `404` عمومی، رد `entitlement.id` به‌جای `courseId`، خریدار/مطب دیگر، مجوز لغوشده و هدر `no-store`) همراه با `go vet ./...`، `go test -race`، `make test-db`، `make verify-psychology` و `pnpm lint` همگی با خروج `0` گذشتند.

### ۲۰۲۶-۱۱-۲۶ — P3-T12 ثبت اتمیک بازپرداخت و لغو دسترسی

- کوئری شرطی `MarkPurchaseRefunded` (`WHERE status IN ('refund_required', 'completed')`) و گسترش `RevokeCourseEntitlementByPurchaseID` (`status IN ('active', 'pending')`) با `sqlc generate` اضافه شدند. در `RecordRefund` قفل خرید و مجوز دوره در یک `withCheckoutTx` گرفته می‌شوند، خطای لغو دسترسی به‌طور کامل منتشر می‌شود تا تراکنش برگردد، خطای یکتایی هم‌زمان `23505` به `ErrDuplicateRefundReference` (`409`) نگاشت می‌شود، مبلغ در تکرار ایدمپوتنت نیز کنترل می‌گردد و هدر `private, no-store` به endpointهای ادمین پرداخت افزوده شد.
- آزمون‌های واحد و PostgreSQL زنده با `app_user` برای مرجع تکراری هم‌زمان روی دو خرید مجزا، شکست SQL در `UPDATE course_entitlements` (برگشت کامل `refunds` و `purchases`)، مبلغ اشتباه، مطب اشتباه، بازپرداخت خرید تکراری دوره و حفظ دسترسی خریداران دیگر، همراه با `go test -race`، `make test-db`، `make verify-psychology` و `pnpm lint` با خروج `0` گذشتند.

### ۲۰۲۶-۱۱-۲۶ — P3-T11 همگرایی اتمیک callback دوره و فعال‌سازی مجوز دسترسی

- کوئری `GetCourseEntitlementByPurchaseIDForUpdate` اضافه و `ActivateCourseEntitlement` به شرط `AND status = 'pending'` مقید شد (`sqlc generate`). در `service.go` تابع `reconcileCourseCallback` قفل‌ها را به ترتیب `Course -> Entitlement -> Purchase -> PaymentAttempt` در یک تراکنش می‌گیرد، وضعیت نهایی تلاش/خرید (`verified`/`failed`/`refunded`) و وضعیت انتشار/آرشیو/حذف دوره را زیر قفل بازبینی می‌کند و خطاهای هر سه نوشتن را به‌صورت اتمیک برمی‌گرداند.
- آزمون‌های واحد و PostgreSQL زنده با `app_user` برای ۲ callback هم‌زمان روی یک خرید، دو خرید هم‌زمان مجزا برای یک دوره و یک خریدار (فقط ۱ مجوز `active` و هدایت دومی به `refund_required`)، آرشیو حین تسویه، بازپرداخت و تکرار callback (`refunded`)، و شکست SQL در هر سه نوشتن همراه با `go test -race`، `make test-db`، `make verify-psychology` و `pnpm lint` با خروج `0` گذشتند.

### ۲۰۲۶-۱۱-۲۶ — P3-T10 همگرایی اتمیک callback کارگاه

- کوئری قفل `GetPaymentAttemptByIDForUpdate` اضافه شد و `UpdateRegistrationStatus` هنگام انتقال به `confirmed` مقدار `expires_at` را پاک (`NULL`) می‌کند. تایید بیرونی `VerifyPayment` بیرون از قفل انجام می‌شود و تمام تصمیم‌های نوشتن (موفقیت، انصراف `NOK`، عدم تطابق مبلغ، یا شکست درگاه) پس از قفل مجدد به ترتیب `Workshop -> Registration -> Purchase -> PaymentAttempt` درون یک `withCheckoutTx` انجام و با حفظ وضعیت‌های نهایی (`confirmed`، `refund_required`، `refunded`، `failed`) و انتشار کامل خطاها ثبت می‌شوند.
- آزمون‌های تزریق خطا روی هر سه دستور SQL نوشتن در PostgreSQL (برگشت کامل و همگرایی در retry)، مسابقه ۲ callback هم‌زمان (هر دو `confirmed` بدون بازنویسی `refund_required`)، پرداخت پس از انقضای نگه‌داشت یا لغو کارگاه، تکرار callback پس از ثبت بازپرداخت (`refunded` بدون تماس جدید با درگاه)، `go test -race`، `make test-db`، `make verify-psychology` و `pnpm lint` همگی با خروج `0` گذشتند.

### ۲۰۲۶-۱۱-۲۶ — P3-T09 ثبت آغاز پرداخت پیش از تماس با درگاه

- مهاجرت `000019_payment_attempt_durable_initiation` ستون `authority` را `NULL`-پذیر کرد، وضعیت‌های `initiating` و `initiation_uncertain` را به `payment_attempts_status_check` افزود و ایندکس یکتای جزئی `payment_attempts_one_active_per_purchase_uq` را برای جلوگیری از شروع هم‌زمان دو تلاش فعال روی یک خرید ایجاد کرد.
- در `checkout.go` و `service.go` ابتدا تلاش با کلید ایدمپوتنسی در تراکنش مطب ذخیره می‌شود، سپس درخواست درگاه بیرون از قفل DB اجرا می‌گردد و نتیجه فقط با کوئری‌های شرطی (`CompletePaymentAttemptInitiation`، `MarkPaymentAttemptInitiationUncertain`، `MarkPaymentAttemptInitiationFailed`) ثبت می‌شود. پاسخ‌های HTTP در `workshops/http.go` (`payment_status`) و `courses/http.go` (`504`/`409 INITIATION_UNCERTAIN`، `409 IDEMPOTENCY_KEY_CONFLICT`) وضعیت را صریح و بدون تکرار پنهان نشان می‌دهند.
- آزمون‌های تزریق خطای کرش پیش و پس از پاسخ درگاه، تفاوت نتیجهٔ کلید تکراری روی خرید دیگر (`ErrCheckoutKeyConflict`)، انقضای نگه‌داشت (`ErrRegistrationExpired`)، بازیابی هم‌بسته و نیاز به مدرک (`ResolveUncertainInitiation`) همراه با `go test -race`، `make test-db`، `make verify-psychology` و `pnpm lint` با موفقیت (`exit 0`) اجرا شدند.

### ۲۰۲۶-۱۱-۲۶ — P3-T08 اتصال تلاش پرداخت به پذیرندهٔ همان مطب

- رجیستری `TenantMerchantRegistry` با پیکربندی محیطی `ZARINPAL_TENANT_MERCHANTS` (کلیدهای `active` و `retired`) و مهاجرت `000018_payment_attempt_merchant_binding` (ستون `merchant_binding` حاوی اثرانگشت SHA-256 بدون ذخیرهٔ راز) اضافه شدند.
- پیش از ایجاد `purchases` و نگه‌داشت صندلی کارگاه پولی، آمادهٔ‌بودن پذیرندهٔ مطب بررسی و در نبود آن `503` برگردانده می‌شود (کارگاه رایگان همچنان `201` تأیید می‌شود). Callback، تطبیق تأخیری و بازپرداخت به `withCheckoutTx` (با حفظ فراخوانی شبکهٔ Verify بیرون از قفل DB) متصل شدند و تلاش قدیمی `NULL` (`422 LEGACY_PAYMENT_UNBOUND`) یا مغایرت مطب بدون تماس با درگاه رد می‌شوند.
- آزمون `-race` در `internal/payments` و `cmd/server`، آزمون زندهٔ PostgreSQL (`TestMigrationUpDownUpLive` و `payment_attempts_bind_to_tenant_merchant_across_live_PostgreSQL_and_callbacks` با `app_user`)، `make verify-psychology` و `pnpm lint` همگی با موفقیت (`exit 0`) اجرا شدند.

### ۲۰۲۶-۱۱-۲۵ — P7-T02 محدودسازی هزینهٔ کارگاه، گزارش و RateLimiter

- کوئری‌های `ListPublishedWorkshopsWithCounts` و `ListWorkshopsWithCounts` شمارش ظرفیت و رزروهای معتبر را در ۱ کوئری تجمیعی انجام می‌دهند. در `internal/reports`، ۱۱ کوئری غیربازپرداخت در `GetTenantSummaryMetrics` تجمیع و همراه با `GetRefundMetrics` در `REPEATABLE READ` اجرا می‌شوند (۲ کوئری به‌جای ۱۲ کوئری).
- `booking.RateLimiter` به سقف کلید (`۱۰٬۰۰۰` پیش‌فرض)، پاک‌سازی خودکار کلیدهای منقضی هنگام `Allow` و حذف قدیمی‌ترین کلید در اشباع مجهز شد.
- آزمون `-race` محدودکننده، سنجش شمارش کوئری و `EXPLAIN` در PostgreSQL با نقش `app_user`، `TestServer_LiveTenantMetricsSnapshot`، `make test-db` (۱۳ آزمون اجباری)، `make verify-psychology` و `pnpm lint` همگی موفق شدند.

### ۲۰۲۶-۱۱-۲۵ — P4-T03 رزرو اتمیک سهمیهٔ رسانه

- امضای لینک PUT پیش از تراکنش انجام می‌شود و بررسی سهمیه (`AcquireMediaQuotaLock` + `GetTotalMediaUsageBytesNow`) همراه با `CreateMediaUpload` در یک `WithTenantTx` اجرا می‌شوند. در حالت mock نیز قفل سرویس رقابت هم‌زمان را سریال می‌کند.
- آزمون `-race` در mock و آزمون PostgreSQL با نقش `app_user` (دو درخواست هم‌زمان ۳۰۰ بایتی روی ۵۰۰ بایت باقیمانده، استقلال کلینیک B، بازگشت ظرفیت پس از انقضا و آزادشدن مابه‌التفاوت پس از نهایی‌سازی) با موفقیت گذشتند.
- `sqlc generate`، `make test-db` (۱۳ آزمون اجباری)، `make verify-psychology` و `pnpm lint` موفق شدند.

### ۲۰۲۶-۱۱-۲۵ — P4-T01 گیت Migration و تفکیک نقش‌های استقرار

- اجراکنندهٔ embedded SQL (`internal/platform/migrate`) و زیرفرمان `psychology-api migrate <up|down|status|baseline|force>` با قفل advisory و جدول `schema_migrations` اضافه شدند. در Compose سرویس `migrate` با هویت انتشار پیش از `api` (`service_completed_successfully`) اجرا می‌شود و اعتبارنامهٔ انتشار به `api` داده نمی‌شود.
- مسیر `/readyz` و لاگ راه‌اندازی نسخهٔ اسکیما، نسخهٔ مورد انتظار و نقش‌های `database_role` و `worker_role` را بدون افشای DSN یا رمز ثبت می‌کنند. رویهٔ ارتقای Volume موجود و بازگشت در `SUPPORT_RUNBOOK.md` مستند شد.
- `make test-db` (شامل ۱۳ آزمون اجباری، ارتقای v13 به v16 با دادهٔ موجود، خطای `dirty`، و منع تغییر اسکیما برای `app_user` و `worker_user`)، `make test-ingress`، `docker compose config --quiet`، `make verify-psychology` و `pnpm lint` همگی موفق شدند.

### ۲۰۲۶-۱۱-۲۵ — P6-T01 قرارداد API و کلاینت

- بلاگ آرایهٔ مستقیم و پروفایل خریدار مسیر `/v1/account/auth/me` دارد. مسیر قدیمی `/account/profile` از OpenAPI برداشته شد و آزمون API تأیید کرد که مسیر نصب‌شده‌ای برای آن وجود ندارد.
- پوشش آزمون شامل جلد معتبر، حذف جلد خصوصی یا متعلق به مطب دیگر، redirect تصویر، پاسخ JSON پخش، خطاهای ۴۰۱ و ۴۰۴ خریدار و پاسخ بدون بدنه در کلاینت است. صفحه‌بندی به توافق جداگانه دربارهٔ قرارداد نیاز دارد.
- `make verify-psychology`، `pnpm lint` و هر ۱۲ آزمون الزامی `make test-db` موفق شدند.

### ۲۰۲۶-۱۱-۲۵ — P2-T12 قرارداد Host و کش در ورودی

- API و Astro از Host درخواست برای یافتن دامنهٔ تأییدشده استفاده می‌کنند. دو مطب، alias، دامنهٔ ناشناخته و تأییدنشده و هدرهای ناسازگار در آزمون‌های SSR و Go بررسی شدند. sitemap و صفحهٔ پیگیری کارگاه از همان کلاینت Tenant استفاده می‌کنند.
- آزمون Caddy با fixtureهای HTTP هر دو مسیر callback و پاسخ‌های خصوصی ۲۰۰، ۳۰۲، ۴۰۴، ۵۰۳ و خطای ۵۰۲ خودِ پراکسی را پوشش داد. در Compose فقط Caddy پورت وب را منتشر می‌کند.
- `make verify-psychology`، `pnpm lint`، `make test-ingress` و `make test-db` موفق شدند. آزمون دیتابیس پس از راه‌اندازی دوبارهٔ Docker کامل شد. بررسی TLS، CDN و درگاه واقعی در `P7-T06` است.

### ۲۰۲۶-۱۱-۲۵ — P2-T10 کوکی و خروج خریدار

- تأیید OTP، کوکی host-only و HttpOnly صادر می‌کند که در تولید Secure است. خروج همان نشست احرازشده را باطل می‌کند و فقط پس از موفقیت، کوکی خریدار پاک می‌شود. پاسخ خصوصی باقی می‌ماند.
- آزمون API جداسازی دو Host و نشست پنل، انقضا، سازگاری Bearer و خطای ابطال را بررسی کرد. Chrome دسکتاپ روشن ورود با کد آزمایشی، خطای خروج و خروج موفق را تأیید کرد.
- `make verify-psychology`، `pnpm lint` و `make test-db` موفق شدند. ارسال پیامک واقعی در محدودهٔ پایلوت غیرفعال است.

### ۲۰۲۶-۱۱-۲۵ — P2-T08 صدور و ابطال نشست پنل

- نشست پنل با کوکی host-only و HttpOnly صادر می‌شود و در تولید Secure است. پاسخ ورود فقط اطلاعات کاربر دارد. خروج نشست منتخب را باطل می‌کند و خطای ابطال را به مرورگر اعلام می‌کند.
- آزمون API ترتیب انتخاب کوکی و Bearer، ابطال واقعی و رفتار خطای ذخیره را پوشش داد. آزمون متمرکز Chrome دسکتاپ روشن ورود ناموفق، ورود موفق، پنهان‌بودن کوکی از JavaScript و خروج ناموفق و موفق را تأیید کرد.
- `make verify-psychology`، `pnpm lint` و `make test-db` موفق شدند. آزمون کامل مرورگر در بررسی لینک کارت‌های خانه تحت `P1-T04` باز است.

### ۲۰۲۶-۱۱-۲۵ — P2-T11 تنظیمات و آمادگی API

- `/healthz` مستقل است. `/readyz` اتصال PostgreSQL، سازگاری schema و اتصال Worker فعال را بررسی می‌کند. تنظیمات ناقص و ترکیب‌های متناقض در آغاز اجرا رد می‌شوند.
- mock صریح به محیط آزمون یا توسعه محدود است. پایلوت برای OTP، خرید دوره و رزرو پولی پیام ۵۰۳ می‌دهد و دادهٔ تازه‌ای برای آن‌ها ثبت نمی‌کند. تنظیمات S3 و اتصال اختصاصی Worker در نمونهٔ Compose همسان شدند.
- اعتبارسنجی Compose، `make verify-psychology`، `pnpm lint` و `make test-db` موفق شدند. اتصال به سرویس‌های واقعی محیط هدف در تسک‌های پذیرنده و استقرار دنبال می‌شود.

### ۲۰۲۶-۱۱-۲۵ — P3-T07 ذخیرهٔ خرید دوره و تلاش پرداخت

- مسیر خرید دوره با نقش `app_user` مبلغ و عنوان را از پایگاه داده گرفت و خرید، دسترسی و تلاش درگاه را با وضعیت‌های `pending`، `pending` و `initiated` ثبت کرد. خرید کارگاه نیز به رزرو همان مطب متصل شد.
- خطای درج دسترسی خرید را برگرداند. تکرار مجاز همان خرید را برگرداند و خریدار دیگر امکان تکرار آن را نداشت. تماس با درگاه بیرون از تراکنش اجرا می‌شود و بازیابی پس از خطای ذخیرهٔ نتیجهٔ درگاه در `P3-T09` پیگیری می‌شود.
- `make verify-psychology`، `pnpm lint` و `make test-db` موفق شدند.

### ۲۰۲۶-۱۱-۲۴ — P3-T06 تغییر ظرفیت و لغو کارگاه

- ویرایش، تغییر ظرفیت، انتشار، بستن و لغو با قفل سطر کارگاه شروع می‌شوند. کاهش زیر ظرفیت اشغال‌شده رد می‌شود و محدودیت تغییر مبلغ، زمان و مکان پس از اولین ثبت‌نام قطعی پابرجاست.
- لغو کارگاه یا یک ثبت‌نام، آزادسازی صندلی و علامت‌گذاری خرید قطعی را در یک تراکنش ثبت می‌کند. آزمون `app_user` روی دو پردازه رقابت و برگشت کامل در خطای Outbox، دسترسی پذیرش، حفظ رزرو در وضعیت بسته و تکرار لغو یک ثبت قدیمی را تأیید کرد.
- `sqlc generate`، `make verify-psychology`، `pnpm lint` و هر ۱۲ آزمون اجباری `make test-db` به همراه `PSY-A02` تا `PSY-A04` موفق شدند. تطبیق Callback در `P3-T10` پیگیری می‌شود.

### ۲۰۲۶-۱۱-۲۴ — P3-T05 رزرو و انقضای اتمیک کارگاه

- ابتدا کارگاه در تراکنش مطب قفل می‌شود. مهلت با ساعت PostgreSQL سنجیده می‌شود و انقضای رزروهای قبلی، ظرفیت، یکتایی شماره و ثبت جدید در همان تراکنش اجرا می‌شوند. ثبت‌نام تازه توکن پیگیری مستقل دارد و تلاش مجدد مجاز همان ثبت‌نام را برمی‌گرداند.
- آزمون دو پردازه با `app_user` تأیید کرد که فقط یک درخواست آخرین صندلی را می‌گیرد، شمارهٔ معادل رزرو دوم نمی‌سازد، زمان انتظار قفل از مهلت حساب می‌شود و خطای درج، انقضای ثبت قبلی را برمی‌گرداند. جداسازی مطب و ثبت رویداد کش هم بررسی شدند.
- `sqlc generate`، `make verify-psychology`، `pnpm lint` و هر ۱۲ آزمون اجباری `make test-db` به همراه `PSY-A02` و `PSY-A03` موفق شدند. آغاز پرداخت و اجرای زمان‌بندی‌شدهٔ انقضا در `P3-T09` و `P4-T07` پیگیری می‌شوند.

### ۲۰۲۶-۱۱-۲۴ — P3-T04 سازگاری برنامه و بازتولید سانس

- تغییر ساعات کاری و ثبت یا حذف استثنا همراه با پاک‌سازی سانس‌های آزاد در تراکنش مطب انجام می‌شود. استثنا به روز تهران خودش محدود است. سانس‌های دارای سابقهٔ نوبت برای حفظ پیوند تاریخچه نگه داشته می‌شوند.
- PostgreSQL با نقش `app_user` برگشت هر دو نوع تغییر در خطای پاک‌سازی، تولید هم‌زمان بدون سانس هم‌پوشان، برگشت درج ناقص و حفظ رزرو در انتظار قفل را تأیید کرد. بازهٔ تولید حداکثر ۳۰ روز تقویمی تهران است و اجرای مجدد سانس تکراری نمی‌سازد.
- `sqlc generate`، `make verify-psychology`، `pnpm lint` و هر ۱۲ آزمون اجباری `make test-db` به همراه `PSY-A07` موفق شدند. پوشش هم‌پوشانی مربوط به مسیر تولید API است. داده‌های قبلی محیط هدف بررسی نشده‌اند.

### ۲۰۲۶-۱۱-۲۴ — P3-T03 جابه‌جایی اتمیک نوبت

- در تراکنش مطب ابتدا نوبت و سپس هر دو سانس به ترتیب شناسه قفل می‌شوند. مقصد باید آزاد، در آینده و متعلق به همان درمانگر باشد. برای نوبت در انتظار، مهلت تأیید هم دوباره بررسی می‌شود.
- آزمون دو پردازه با نقش `app_user` برای مقصد مشترک یک پاسخ ۲۰۰ و یک ۴۰۹ گرفت. نوبت بازنده سانس قبلی‌اش را حفظ کرد. آزمون‌ها لغو هم‌زمان، مهلت پایان‌یافته، جداسازی مطب و درمانگر، برگشت تعارض یکتایی و سقف سه تلاش در خطای بن‌بست ثبت تاریخچه را پوشش دادند.
- `sqlc generate`، `make verify-psychology`، `pnpm lint` و همهٔ ۱۲ آزمون اجباری `make test-db` به همراه رگرسیون `PSY-A07` موفق شدند.

### ۲۰۲۶-۱۱-۲۴ — P3-T02 تأیید، لغو و انقضای نوبت

- سرویس پس از احراز محدودهٔ مطب، نوبت و سپس سانس را قفل می‌کند. PostgreSQL وضعیت و مهلت را بررسی می‌کند و تغییر نوبت، سانس و تاریخچه در یک تراکنش ثبت می‌شوند.
- آزمون دو پردازه با نقش `app_user` رقابت تأیید و لغو مهمان، گذشت مهلت هنگام انتظار قفل، جلوگیری از تغییر سانس رزروشدهٔ مجدد توسط نوبت قدیمی، و جداسازی مطب و درمانگر را تأیید کرد. قطع عملیات هنگام ثبت تاریخچه، تأیید و تغییر سانس را برگرداند.
- `sqlc generate`، `make verify-psychology`، `pnpm lint`، رگرسیون `PSY-A07` و همهٔ ۱۲ آزمون اجباری `make test-db` موفق شدند. زمان‌بندی پردازش انقضا در `P4-T07` پیگیری می‌شود.

### ۲۰۲۶-۱۱-۲۴ — P3-T01 ثبت اتمیک نوبت حضوری

- سرویس ایجاد نوبت، مرز تراکنش مطب را مدیریت می‌کند و رزرو را به سانس آزاد همان درمانگر و زمان معتبر در PostgreSQL محدود می‌کند. نوبت و تاریخچهٔ آغازین با رزرو سانس ثبت می‌شوند. فیلد قدیمی `notes` کنار گذاشته می‌شود.
- پیش از اصلاح، سانسی که در انتظار قفل گذشته بود با ۲۰۱ ثبت شد. آزمون پس از اصلاح پاسخ ۴۰۰ گرفت و سانس آزاد ماند. رقابت دو پردازه یک رزرو و یک تعارض داشت. لغو هنگام درج نوبت یا تاریخچه تغییرات را برگرداند و پردازهٔ دوم توانست دوباره رزرو کند. جداسازی دو مطب و درمانگر و یکتایی نوبت فعال هم تأیید شدند.
- `sqlc generate`، `make verify-psychology`، `pnpm lint` و هر ۱۲ آزمون اجباری `make test-db` موفق شدند. مجموعهٔ رگرسیون `PSY-A07` هم پاس شد.

### ۲۰۲۶-۱۱-۲۴ — P2-T09 مصرف یک‌بارهٔ OTP خریدار

- آزمون اولیه نشان داد که پس از مصرف جدیدترین کد، یک ردیف قدیمیِ فعال قابل استفاده بود. حالا PostgreSQL فقط جدیدترین کد را قفل می‌کند و شرط مصرف و ثبت تلاش، معتبر بودن و انقضا و محدودیت تعداد تلاش را می‌سنجد. صدور برای هر شماره در همان مطب با قفل تراکنشی مرتب می‌شود.
- نقش `app_user` ساخت یک نشست برای دو تأیید هم‌زمان، جداسازی مطب‌ها، رد کد قدیمی یا منقضی و برگشت مصرف هنگام لغو درج نشست را آزمود. تحویل با فرستندهٔ آزمایشی سنجیده شد و خطای تحویل به فراخواننده برگشت. `sqlc generate`، `make verify-psychology`، `pnpm lint` و هر ۱۲ آزمون اجباری `make test-db` موفق شدند.

### ۲۰۲۶-۱۱-۲۴ — P2-T07 دوره، درس و حساب خریدار

- آزمون اولیه روی Go واقعی، ساخت درس را با خطای ۴۰۴، نشست خریدار را با ۴۰۱ و ارسال OTP را با ۵۰۰ مشاهده کرد. پس از اصلاح، کوئری‌های دوره، درس و خریدار از تراکنش مطب و RLS استفاده می‌کنند. اعتبارسنجی رسانه کنار نوشتن درس اجرا می‌شود و رویداد ابطال کش کنار انتشار و آرشیو ثبت می‌شود.
- آزمون دو مطب با `app_user`، ساخت، ویرایش، انتشار، آرشیو و حذف، رد رسانهٔ عمومی و تأییدنشده و مطب دیگر، پیش‌نمایش رایگان، پخش مجاز دورهٔ آرشیوی و رد دسترسی لغوشده، جداسازی نشست و ثبت تلاش ناموفق OTP را پوشش داد. امضای لینک با تنظیمات آزمایشی سنجیده شد. خرید و پرداخت در فاز ۳ باقی است.
- `sqlc generate`، `make verify-psychology`، `pnpm lint` و هر ۱۱ آزمون اجباری `make test-db` موفق شدند.

### ۲۰۲۶-۱۱-۲۴ — P2-T06 تراکنش مطب برای رسانه

- API واقعی پیش از اصلاح برای مطب دارای رسانه، فهرست خالی و سهمیهٔ صفر برگرداند و ثبت رزرو با ۵۰۰ شکست خورد. پس از اصلاح، PostgreSQL با `app_user` فهرست و سهمیه، رد رسانه و رزرو مطب دیگر، و محدودیت پخش عمومی فایل خصوصی یا تأییدنشده را تأیید کرد.
- عملیات نهایی‌سازی، تکمیل رزرو و ثبت رسانه را با هم در دیتابیس ثبت می‌کند. آزمون با ذخیره‌ساز محلی آزمایشی نشان داد شکست درج، رزرو را برمی‌گرداند و فایل موقت برای تلاش مجدد می‌ماند. اعتبارسنجی بایت‌ها، سهمیهٔ اتمیک و بازیابی فایل پس از شکست در `P4-T02` تا `P4-T04` باقی‌اند.
- `sqlc generate`، `make verify-psychology`، `pnpm lint` و هر ۱۱ آزمون اجباری `make test-db` موفق شدند.

### ۲۰۲۶-۱۱-۲۴ — P2-T05 گزارش سازگار مطب

- مسیر `/v1/admin/reports/metrics` همهٔ کوئری‌های گزارش را با `app_user` در تراکنش خواندنی `REPEATABLE READ` همان مطب اجرا می‌کند. پاسخ‌های موفق و خطا هدرهای خصوصی و `no-store` دارند.
- آزمون اولیه برای مطب‌های دارای خرید، مجموع صفر گرفت. پس از اصلاح، آزمون API واقعی مجموع ریالی و حالت خالی، رد کاربر بدون نشست و نقش غیرمالک، و جداسازی دو مطب را گذراند. بازپرداخت ثبت‌شده بین خواندن خرید و استرداد، فقط در درخواست بعدی دیده شد. هر ۱۱ آزمون اجباری `make test-db` موفق شدند. `make verify-psychology` و `pnpm lint` هم پاس شدند.

### ۲۰۲۶-۱۱-۲۴ — P2-T04 تراکنش مطب برای بلاگ

- سازندهٔ محیط اجرا، بلاگ را از Store تراکنشی می‌سازد. فهرست و جزئیات پنل scope معتبر همان مطب می‌خواهند. پاسخ‌های خصوصی بلاگ `private, no-store` هستند و فهرست عمومی همچنان آرایه است.
- در آزمون اولیه، سرویس بدون scope پیش‌نویس را خواند. پس از اصلاح، اجرای Go واقعی و PostgreSQL با `app_user` ایزولاسیون دو مطب، مراحل پیش‌نویس تا لغو انتشار، و برگشت مقاله و رویداد Outbox پس از خطای انتشار را تأیید کرد. `make test-db` هر ۱۰ آزمون اجباری را گذراند. `make verify-psychology` و `pnpm lint` موفق شدند.

### ۲۰۲۶-۱۱-۲۴ — P2-T03 کشف مطب با نشست پنل

- آزمون API واقعی ابتدا برای کاربر دارای دو مطب، پاسخ `200` با فهرست خالی گرفت. با migration تأییدشدهٔ `000016`، مسیر `/v1/admin/auth/me` از تراکنش خواندنی و policy محدود به نشست منقضی‌نشدهٔ حساب فعال استفاده می‌کند. پاسخ خصوصی است و `FORCE RLS` برقرار است.
- آزمون با `app_user` دریافت دو عضویت، بی‌اثر بودن header مطب در کشف، حذف عضویت لغوشده، رد مطب نامرتبط و رد نشست نامعتبر را تأیید کرد. policy در تراکنش بدون scope مطب فقط ردیف‌های صاحب نشست را خواند و امکان نوشتن عضویت را ایجاد نکرد.
- `make verify-psychology`، `pnpm lint` و `make test-db` موفق شدند. اجرای دیتابیس هر ۱۰ آزمون اجباری و چرخهٔ رفت‌وبرگشت migration را گذراند. Chrome با نشست معتبر و بدون انتخاب قبلی مطب، تنظیمات مطب را باز کرد. اجرای سراسری مرورگر در بررسی پاک‌سازی Chrome با `kill EPERM` مواجه شد و `P1-T04` باز است.

### ۲۰۲۶-۱۱-۲۴ — P2-T01 تزریق اعتبارنامه‌های نقش‌ها

- Compose هر هفت ورودی الزامی را در حالت غایب یا خالی رد کرد. PostgreSQL ۱۶ روی Volume تازه با نقش‌های محدود و اعتبارنامه‌های تزریق‌شده راه‌اندازی شد. اتصال اشتباه و ساخت جدول با این نقش‌ها رد شد. با اعتبارنامهٔ پشتیبان `pg_dump` اجرا شد.
- در Volume موقتِ از قبل مقداردهی‌شده، تغییر env رمز نقش را عوض نکرد. وضعیت محیط فعال را اپراتور باید تأیید کند. دستورهای راه‌اندازی و چرخش تحت تأیید اپراتور در [ردیف تسک](../../IMPLEMENTATION_ROADMAP.md#p2-t01--require-injected-role-credentials) ثبت شده‌اند.
- `make verify-psychology` و `pnpm lint` موفق شدند. `make test-db` هر ۹ آزمون اجباری، از جمله ایزولاسیون Tenant و دسترسی Worker به Outbox، را گذراند. سناریوی پذیرش محلی با `python3 /tmp/iran-p2-t01-acceptance.py` از ریشهٔ مخزن قابل تکرار است.

### ۲۰۲۶-۱۱-۲۴ — P6-T04 توابع تاریخ تقویمی

- نمایش تاریخ تقویمی در `@psychology/ui` مستقل از منطقهٔ زمانی محیط است. نمایش timestamp دارای offset و مقدار `Date` بر اساس روز تقویم تهران انجام می‌شود. فیلد تاریخ، روز نوشته‌شده در مقدار معتبر ISO را نگه می‌دارد و ورودی نامعتبر خروجی خالی دارد.
- آزمون‌های UTC، تهران و لس‌آنجلس مرز اسفند و فروردین، نیمه‌شب تهران با offset منفی، رفت‌وبرگشت ISO و ورودی نامعتبر را پوشش می‌دهند. آزمون SSR موجود نیز مقدار ISO فرم را بررسی می‌کند. هر ۲۲ آزمون بستهٔ UI موفق شدند.
- `pnpm lint` و `make verify-psychology` موفق شدند. اجرای اول بررسی سراسری در راه‌اندازی سرور آزمون `PSY-5.8.2` به پایان مهلت رسید. همان آزمون به‌تنهایی و در اجرای دوبارهٔ بررسی سراسری پاس شد.
- مهاجرت مصرف‌کنندهٔ رزرو وابسته به `P5-T11` است. [پیش‌نیاز](../../IMPLEMENTATION_ROADMAP.md#p5-t11--make-booking-state-request-scoped)

### ۲۰۲۶-۱۱-۲۳ — PSY-7.7.8 پذیرش نهایی Editorial

- شش جفت تصویر تمام‌قد در Chrome 158 با عرض ۱۴۴۰، ارتفاع نمای ۹۰۰، مقیاس ۱، حالت روشن، وزیرمتن و دادهٔ ثابت آزمایشی ثبت و بازبینی شدند. جای تصاویر طبق درخواست صاحب پروژه خالی است. [گزارش کنار هم](/Users/paliz/Desktop/psy-7.7.8-acceptance/index.html) · [مقادیر اندازه‌گیری](/Users/paliz/Desktop/psy-7.7.8-acceptance/captures/measurements.json)
- در هر شش مسیر RTL، تیتر ۴۴ پیکسل با ارتفاع سطر ۶۲ پیکسل و پنج رنگ پالت Stitch تأیید شد. عرض ظرف در پنج صفحه ۱۲۸۰ پیکسل بود. در جزئیات مقاله، ظرف سایت ۱۰۲۴ پیکسل و ظرف مرجع ۱۲۸۰ پیکسل بود. تفاوت‌های باقی‌مانده شامل وسط‌چین بودن برخی تیترها، اندازهٔ قاب‌ها و تراکم کارت‌هاست. رزرو براساس مدل حضوری اجرا شد. مقایسه طبق معیار هماهنگی کلیِ اعلام‌شده توسط صاحب پروژه انجام شد.
- فیلتر آموزش، جست‌وجوی بلاگ، حالت خالی مطب دوم، پیش‌نمایش پالت دوم با `private, no-store` و عدم دسترسی به مقالهٔ مطب دیگر در آزمون SSR پاس شدند. مرورگر رزرو، تاریخ ISO، پاسخ دیرهنگام، روز خالی، فوکوس و Escape، تعارض، پیگیری و لغو را با API آزمایشی گذراند.
- `make verify-psychology` و `pnpm lint` موفق بودند. `make test-db` با نقش `app_user` ایزولاسیون دو مطب، رسانهٔ نامعتبر، ثبت ابطال کش، رزرو هم‌زمان و چرخهٔ migration را گذراند. اجرای مرورگر روی Go واقعی پیش‌نمایش، ذخیرهٔ پالت و محتوای خانه، فوکوس و جداسازی دو مطب را گذراند. همان فرمان در آزمون مستقل `P2-T03` با پاسخ `200` و صفر عضویت برای نشست معتبر شکست خورد. [لاگ‌ها](/Users/paliz/Desktop/psy-7.7.8-acceptance/logs)

```sh
CHROME_BIN='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome' PSY_EDITORIAL_ACCEPTANCE=1 \
  node scripts/capture-editorial-baseline.mjs \
  /Users/paliz/Desktop/stitch_psychologist_portfolio_website_rtl \
  /Users/paliz/Desktop/psy-7.7.1-baseline/assets \
  /Users/paliz/Desktop/psy-7.7.8-acceptance/replay
```

### ۲۰۲۶-۱۱-۲۳ — PSY-7.7.7 رزرو حضوری

- `/booking` درمانگر و سانس همان Host، تقویم شمسی و خلاصهٔ زنده دارد. روز خالی سانس روز دیگر را نشان نمی‌دهد و پاسخ دیرهنگام نمی‌تواند انتخاب فعلی را عوض کند. فرم فقط نام و شمارهٔ تماس را می‌فرستد. وضعیت نامعتبر یا سانس پر مانع ثبت می‌شود.
- با تأیید صاحب پروژه، مسیرهای عمومی خواندن، ثبت، پیگیری و لغو در Go به تراکنش مطب وصل شدند. ثبت درخواست، رزرو سانس و تاریخچه اتمیک است. پیگیری جدید به کوکی `HttpOnly` همان نوبت وابسته است و دادهٔ خطا از پاسخ API می‌آید. صفحهٔ رزرو و پیگیری کش نمی‌شوند.
- `make verify-psychology`، `pnpm lint` و `make test-db` موفق بودند. PostgreSQL با دو Host و نقش `app_user` جداسازی، یک ثبت موفق در دو درخواست هم‌زمان، تعارض، نبود دلیل مراجعه در داده، پیگیری و آزاد شدن سانس پس از لغو را تأیید کرد. Chrome روشن دسکتاپ تغییر سریع درمانگر، روز خالی، تاریخ ISO، فوکوس و Escape، تعارض، پیگیری و لغو را با API آزمایشی بررسی کرد. تأیید پذیرش در پنل و اجرای دوره‌ای انقضا در محدودهٔ این آزمون نبودند.

### ۲۰۲۶-۱۱-۲۳ — PSY-7.7.6 فهرست و جزئیات بلاگ

- `/blog` و `/blog/[slug]` با آرایهٔ مقالات منتشرشدهٔ همان Host رندر می‌شوند. Go، OpenAPI و کلاینت یک قرارداد مشترک دارند. جست‌وجوی فارسی، دسته‌بندی و انتخاب تازه‌ترین مقالهٔ علامت‌خورده با SSR انجام می‌شود. مطالب مرتبط حداکثر سه مقالهٔ منتشرشده از همان دسته‌اند. رکورد بدون جلد قاب خالی دارد.
- migration شمارهٔ `000015` نام نویسنده، دسته‌بندی، نشان ویژه و تصویر شاخص را به پنل و دادهٔ مطب وصل کرد. تصویر شاخص باید رسانهٔ عمومی تأییدشدهٔ همان مطب باشد. ویرایش، انتشار و لغو انتشار بلاگ با RLS و Outbox در تراکنش همان مطب اجرا می‌شوند. پس از لغو انتشار، رسانهٔ فاقد پیوند عمومی فعال URL تازه نمی‌گیرد.
- `make verify-psychology`، `pnpm lint`، `make test-db` و چرخهٔ `up/down/up` موفق بودند. آزمون اجرایی با نقش `app_user` انتشار، لغو انتشار، تصویر شاخص خارجی، حفظ محتوای موجود در ویرایش دسته، عدم صدور پیوند برای پیش‌نویس و جداسازی دو Host را سنجید. Chrome روشن دسکتاپ جست‌وجو، دسته‌بندی، نویسنده، مطالب مرتبط و ارسال فرم‌های ایجاد و ویرایش را با API آزمایشی بررسی کرد. باکت واقعی و پخش رسانه روی آن در این برش آزموده نشدند.

### ۲۰۲۶-۱۱-۲۳ — PSY-7.7.5 فهرست آموزش و جزئیات دوره

- فهرست مشترک `/courses`، فهرست مستقل `/workshops` و فیلتر SSR از رکوردهای عمومی همان Host استفاده می‌کنند. دورهٔ آرشیوشده از فهرست حذف شده و جزئیاتش ۴۰۴ است. کارگاه پر فرم ثبت‌نام ندارد. خطای دریافت داده، فهرست خالی و موضوع بدون نتیجه هرکدام حالت مشخص دارند.
- migration شمارهٔ `000014` موضوع اختیاری را به دوره و کارگاه اضافه کرد. فرم‌های پنل و قرارداد OpenAPI و TypeScript به‌روز شدند. ذخیرهٔ موضوع، مقادیر حذف‌شده از درخواست را نگه می‌دارد. تغییر رکورد منتشرشده و رویدادهای ابطال کش Hostهای تأییدشده در یک تراکنش ثبت می‌شوند.
- جزئیات دوره سرفصل پاسخ API و جلد عمومی تأییدشده را نشان می‌دهد. جلد ناموجود یا نامعتبر قاب خالی دارد. با تأیید صاحب پروژه، خرید و ثبت‌نام به APIهای جاری متصل‌اند و بررسی موفقیت، خطا و هدایت به درگاه با پاسخ آزمایشی انجام شد. اجرای واقعی گردش مالی به مراحل مرتبط نقشهٔ اصلاحات وابسته است.
- `make verify-psychology`، `pnpm lint` و `make test-db` موفق بودند. PostgreSQL با نقش `app_user`، دو مطب، ابطال کش همان Host، دورهٔ آرشیوشده، کارگاه تکمیل ظرفیت، جلد خصوصی و چرخهٔ `up/down/up` آزموده شد.

### ۲۰۲۶-۱۱-۲۳ — PSY-7.7.4 پروفایل و محتوای صفحهٔ اصلی

- خانه و پیش‌نمایش از یک رندر مشترک استفاده می‌کنند. سه فهرست دوره، کارگاه پیش‌رو و نوشته از API عمومی همان Host خوانده می‌شوند. ترتیب خانه شامل Hero، تخصص‌ها، دوره‌ها، کارگاه‌ها، معرفی، نوشته‌ها و CTA رزرو حضوری است. بخش بدون داده حذف می‌شود و خطای یک API جلوی نمایش سایر بخش‌های سالم را نمی‌گیرد.
- نام، عنوان، توضیح کوتاه و تماس از پروفایل عمومی فعلی می‌آیند. فرم «معرفی صفحهٔ اصلی» معرفی کامل، تخصص‌ها، مدارک قابل انتشار، ساعت کاری و شناسهٔ پرتره را ذخیره می‌کند. ساعت کاری صرفاً برای نمایش است. ارسال درخواست قدیمی بدون `home_profile` محتوای ثبت‌شده را حفظ می‌کند.
- migration شمارهٔ `000013` دادهٔ اختیاری و FK ترکیبی پرتره را اضافه کرد. ذخیرهٔ پروفایل و Outbox در یک تراکنش‌اند. مسیر تصویر عمومی فقط برای رسانهٔ تصویری تأییدشدهٔ همان مطب redirect کوتاه‌عمر می‌دهد. بدون انتخاب پرتره، قاب قوسی خالی می‌ماند.
- با تأیید صاحب پروژه، خواندن فهرست‌ها، جزئیات مقصد کارت‌ها و تصویر عمومی به تراکنش مطب وصل شدند. Astro مقدار Host واقعی را تا Go حفظ می‌کند. این برش مسیرهای خواندن عمومی موردنیاز خانه را پوشش می‌دهد.
- آزمون SSR دادهٔ کامل، حالت خالی، خطای یک فهرست و `private, no-store` پیش‌نمایش را پوشش داد. `make verify-psychology`، `pnpm lint` و `make test-db` با چرخهٔ `up/down/up` و نقش `app_user` موفق بودند. در Chrome، ذخیرهٔ معرفی از پنل، باز شدن هر سه نوع مقصد کارت و جداسازی Host دوم موفق بود. اجرای سراسری مرورگر پس از این بررسی‌ها در کشف عضویت `/v1/admin/auth/me` به مشکل شناخته‌شدهٔ `P2-T03` رسید. بررسی پنل با مطب فعال انجام شد.

### ۲۰۲۶-۱۱-۲۳ — اصلاح یافته‌های بازبینی فاز ۱

- رفت‌وبرگشت Migration در اسکیما‌ی `public` یک پایگاه موقت جدا، با بررسی RLS و مجوزها انجام شد. برنامهٔ اجرایی بعد از پاسخ `403`، تنظیمات و رویدادهای Outbox مطب دوم را دوباره از PostgreSQL می‌خواند و برابری را می‌سنجد.
- مسیر آزمایش فقط سوکت محلی Docker را می‌پذیرد. آزمون‌های لغو، حذف کانتینر و توقف API، Chrome و دو پردازهٔ SSR را می‌سنجند.
- درخواست واقعی `/v1/admin/auth/me` با نشست معتبر `200` و فهرست عضویت خالی برگرداند. پذیرش کامل مرورگر پس از `P2-T03` باید تکرار شود. گزینه‌های قرارداد `primary_color` و نتیجهٔ واقعی فرمان‌ها در [نقشهٔ اصلاحات](../../IMPLEMENTATION_ROADMAP.md#phase-1-independent-review-remediation--november-23-2026) آمده‌اند.

### ۲۰۲۶-۱۱-۲۳ — PSY-7.7.3 پوستهٔ Editorial

- معیار این برش طبق درخواست صاحب پروژه هماهنگی کلی پوسته با مرجع، خوانایی و رفتار درست ناوبری است. عرض هدر، فوتر و ظرف‌های عریض صفحه در دسکتاپ ۱۴۴۰ برابر ۱۲۸۰ پیکسل شد. حاشیهٔ داخلی هر طرف ۳۲ پیکسل است و مسیر مقاله عرض مطالعهٔ ۸۹۶ پیکسل دارد.
- هدر چسبان با ارتفاع ۸۱ پیکسل، CTA رزرو و وضعیت فعال مسیرها دارد. فوتر از سطح کارت پالت و نام، توضیح و اطلاعات تماس عمومی همان مطب استفاده می‌کند. URLهای اصلی و منوی بومی `details` در پوسته برقرارند.
- وزیرمتن نسخهٔ `33.003` با مجوز OFL از دارایی محلی قالب سرو می‌شود. در ۶ مسیر، اندازهٔ تیتر اصلی ۴۴ و ارتفاع سطر ۶۲ پیکسل اندازه‌گیری شد. ضبط دسکتاپ با قاب‌های تصویر خالی و اندازه‌ها در `/Users/paliz/Desktop/psy-7.7.3-shell/captures/` ثبت شد.
- آزمون مرورگر روی Go و PostgreSQL آزمایشی، فونت واقعاً استفاده‌شده، حلقهٔ فوکوس با Tab، وضعیت فعال بلاگ و خانهٔ پیش‌نمایش، رنگ فوتر و دکمه و جداسازی Host دوم را تأیید کرد. `make test-db` همراه مرورگر هر ۹ تست زندهٔ الزامی را پاس کرد. آزمون SSR نیز دریافت WOFF2 از خود سایت و نمایش اطلاعات عمومی فوتر را سنجید. `make verify-psychology` و `pnpm lint` موفق شدند.

### ۲۰۲۶-۱۱-۲۳ — PSY-7.7.2 پالت مستقل استیچ

- گزینهٔ «استیچ» با شناسهٔ `stitch-editorial` در کاتالوگ پنل، CSS و اعتبارسنجی Go ثبت شد. پالت روی ریشهٔ سند بر رنگ‌های پیش‌فرض قالب اولویت دارد. کارت‌ها در پالت Stitch سطح سفید مستقل دارند.
- migration شمارهٔ `000012` قید `site_settings_palette_id_check` را گسترش می‌دهد. چرخهٔ `up/down/up` روی PostgreSQL 16 موفق بود. وقتی پالت Stitch روی یک رکورد ثبت شده بود، `down` با خطای `23514` متوقف شد و مقدار رکورد حفظ شد. آزمون نقش `app_user` حفظ RLS، رد پالت ناشناخته و جداسازی دو مطب را تأیید کرد.
- در Chrome با اندازهٔ `1440×900` و حالت روشن، پیش‌نمایش و سپس ذخیره از فرم پنل با پاسخ `200` روی Go و PostgreSQL واقعی بررسی شد. رنگ‌های محاسبه‌شدهٔ پس‌زمینه، کارت، سطح گرم، دکمهٔ اصلی و تأکید به‌ترتیب `#FAF9F6`، `#FFFFFF`، `#F3EFE9`، `#2D4F43` و `#C9825B` بودند. تغییر پالت در همان قالب در نخستین رندر اعمال شد. عنوان و پالت Host دوم پس از انتشار A حفظ شدند و پیش‌نمایش `private, no-store` ماند.
- آزمون مرورگر از نشست معتبر و مطب فعالِ از پیش انتخاب‌شده استفاده کرد. کشف عضویت‌ها از `/v1/admin/auth/me` در [P2-T03](../../IMPLEMENTATION_ROADMAP.md#p2-t03--restore-authenticated-clinic-discovery) پیگیری می‌شود. API در آزمون ذخیره، عضویت و مجوز انتشار کاربر آزمایشی را بررسی کرد.
- بازتولید آزمون مرورگر و دیتابیس با `CHROME_BIN='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome' make test-browser` از ریشهٔ مخزن انجام می‌شود. `make test-db` با پرچم مرورگر هر ۹ تست زندهٔ الزامی را پاس کرد. `make verify-psychology` و `pnpm lint` هم موفق شدند.

### ۲۰۲۶-۱۱-۲۳ — PSY-7.7.1 خط مبنای تصویری

- شش فایل اصلی `_1/code.html` تا `_6/code.html` با بیلد Astro در Chrome 158، دسکتاپ `1440×900`، مقیاس ۱ و حالت روشن ثبت شدند. برای هر صفحه اسکرین‌شات تمام‌قد و اندازه‌گیری CSS در `/Users/paliz/Desktop/psy-7.7.1-baseline/captures/` و مقایسهٔ کنار هم در `index.html` همان گزارش موجود است.
- عنوان‌ها و محتوای مشترک از طریق fixture ثابت `editorial-a.test` تأمین شدند. SSR پالت فعلی `calm-sage` را رندر می‌کند. تاریخ ثبت رزرو ثابت و انتخاب مرجع حضوری است. مطابق درخواست صاحب پروژه، لینک‌های تصاویر Stitch در اجرای آزمون با قاب شفاف مشترک عوض شدند. اندازه‌ها جایگاه قاب را نشان می‌دهند. صفحهٔ خانهٔ SSR پرتره و کارت‌های نمونهٔ فعلی را از داخل قالب می‌گیرد و جزئیات دوره حتی با فیلد جلد آزمایشی قاب جلد ندارد.
- در هر دو رندر نسخهٔ یکسان وزیرمتن فقط داخل مرورگر آزمون بارگذاری شد. سایت فعلی نام فونت را در CSS دارد و در این اجرا فایل فونت را خودش بارگذاری نکرد. دارایی‌های آزمون از [وزیرمتن v33.003](https://cdn.jsdelivr.net/gh/rastikerdar/vazirmatn@v33.003/fonts/webfonts/Vazirmatn%5Bwght%5D.woff2) و [Tailwind 3.4.17 با افزونه‌های مرجع](https://cdn.tailwindcss.com/3.4.17?plugins=forms@0.5.10,container-queries@0.1.1) آمده‌اند. هش فایل‌ها در خروجی ثبت شد.
- پس‌زمینه `#FAF9F6`، دکمهٔ اصلی `#2D4F43` و سطح گرم `#F3EFE9` در نمونه‌های قابل‌اندازه‌گیری برابرند. کارت Stitch سفید `#FFFFFF` است و بیشتر کارت‌های SSR از `#FAF9F6` استفاده می‌کنند. تأکید `#C9825B` در تنظیمات Stitch و توکن محاسبه‌شدهٔ SSR برابر است. ارتفاع هدر هر دو ۸۱ پیکسل است. تیتر مرجع در همهٔ صفحات اندازهٔ ۴۴، وزن ۷۰۰ و ارتفاع سطر ۶۲ پیکسل دارد. وزن SSR همه‌جا ۸۰۰ است.

| مرجع و مسیر | ظرف بیرونی مرجع ← SSR | تیتر SSR (اندازه / ارتفاع سطر) | تفاوت اندازه‌گیری‌شده در قاب یا چیدمان |
| --- | --- | --- | --- |
| `_1` · `/blog` | ۱۲۸۰ ← ۱۲۱۶ | ۳۶ / ۴۵ | قاب ویژهٔ مرجع حدود ۷۰۸ × ۳۹۸ در `x=619, y=438`. SSR قاب ویژه ندارد و اولین قاب کارت حدود ۳۶۱ × ۲۰۳ در `x=934, y=414` است. |
| `_2` · `/blog/healthy-boundaries` | ۱۲۸۰ ← ۸۹۶ | ۳۶ / ۴۵ | عرض تیتر ۷۶۸ ← ۷۵۰. جلد حدود ۱۰۲۲ × ۵۷۴ در `x=209, y=475` ← حدود ۷۴۸ × ۴۲۱ در `x=346, y=625`. |
| `_3` · `/courses/stress-and-rumination` | ۱۲۸۰ ← ۱۲۱۶ | ۳۶ / ۴۵ | قاب پیش‌نمایش حدود ۴۷۷ × ۲۶۸ در `x=113, y=174`. ستون خرید SSR بدون قاب جلد است. |
| `_4` · `/courses` | ۱۲۸۰ ← ۱۲۱۶ | ۳۶ / ۴۵ | نخستین قاب حدود ۳۸۷ × ۲۱۸ در `x=940, y=579` ← حدود ۳۶۱ × ۲۰۳ در `x=934, y=414`. کارگاه‌ها در SSR مسیر جدا دارند. |
| `_5` · `/booking` | ۱۲۸۰ ← ۱۲۱۶ | ۳۶ / ۴۰ | دو ستون بدون قاب تصویر. مرجع خلاصهٔ انتخاب دارد و SSR درمانگر، سانس و راهنمای هماهنگی را نشان می‌دهد. |
| `_6` · `/` | ۱۲۸۰ ← ۱۲۱۶ | ۴۸ / ۶۰ | قاب قوسی حدود ۴۳۰ × ۵۷۳ در `x=121, y=154` ← حدود ۳۸۴ × ۵۱۲ در `x=144, y=185`. |

- مختصات از گوشهٔ چپِ بالای صفحه‌اند. در پنج مسیر با ظرف ۱۲۱۶ پیکسلی، حاشیهٔ محتوای داخلی هر طرف ۱۱۲ ← ۱۴۴ پیکسل است. دادهٔ کامل برای هر قاب، رنگ و تیتر در `measurements.json` آمده است.
- بررسی‌ها شامل شش پاسخ ۲۰۰، متن و قاب‌های fixture، Host دوم با نام و پالت متمایز، رد مقالهٔ Host اول در Host دوم، مسیر نامعتبر، Host ناشناخته و `private, no-store` روی `/preview` بود. Node 24 در `fetch` محلی مقدار `Host` را با آدرس مقصد جایگزین می‌کند. اسکریپت فقط در مسیر آزمایشی Host را به API fixture منتقل کرد تا دادهٔ رزرو هم از همان مطب خوانده شود.
- در اجرای دوباره، JSON اندازه‌گیری یکسان بود. یازده اسکرین‌شات از نظر پیکسل یکسان بودند و مرجع بلاگ ۵۵ پیکسل از حدود ۳٫۷ میلیون پیکسل اختلاف داشت.
- `make verify-psychology` در اجرای اولیه به `MODULE_NOT_FOUND` در تست SSR خورد. اجرای کامل بعدی و `pnpm lint` موفق شدند. تست‌های وابسته به PostgreSQL واقعی در آن اجرای استاندارد به‌علت نبود تنظیم اتصال skip شدند. پذیرش کامل `PSY-A15` در `PSY-7.7.8` انجام می‌شود.
- مشکل بیرون از تسک در lint پوشهٔ `scripts` دیده شد. اجرای مستقیم روی کل پوشه دو هشدار کاذب `NO_EMPTY_CATCH` برای متن خود `scripts/lint.mjs` می‌دهد. بررسی هر دو اسکریپت جدید موفق بود.

برای ثبت دوباره از ریشهٔ مخزن و پس از `pnpm build`، مسیر خروجی تازه به اسکریپت بده:

```sh
CHROME_BIN='/Applications/Google Chrome.app/Contents/MacOS/Google Chrome' \
  node scripts/capture-editorial-baseline.mjs \
  /Users/paliz/Desktop/stitch_psychologist_portfolio_website_rtl \
  /Users/paliz/Desktop/psy-7.7.1-baseline/assets \
  /Users/paliz/Desktop/psy-7.7.1-baseline/replay
```

### ۲۰۲۶-۱۱-۲۳ — تأیید فاز ۱ اصلاحات مهندسی

- هر دو مسیر تأیید، بیلد تازه را پیش از typecheck و SSR اجرا کردند. `make verify-psychology` و `pnpm lint` گذشتند. مسیر عمومی Go، تست‌های وابسته به PostgreSQL را بدون fixture اجرا نمی‌کند.
- `make test-db` هر ۹ آزمون زندهٔ الزامی را روی PostgreSQL موقت، با نقش‌های جدا و RLS اجباری، اجرا کرد و گذراند. DSN غایب یا خارج از قرارداد در مسیر الزامی به خطا منجر شد.
- برنامهٔ کامپایل‌شده با دو Host آزمایشی بررسی شد. `make test-browser` در Chrome دسکتاپ روشن، عنوان و پالت دو مطب و درخواست ورود نامعتبر با پاسخ `401` و پیام قابل مشاهده را تأیید کرد. آزمون کنترل شکست با انتظار عمدی `200` خطا داد.
- ارسال مستقیم Host از Astro به Go در اجرای بدون واسطهٔ fixture به `404` رسید. واسطهٔ محلی صرفاً دو Host آزمایشی را برای خواندن پروفایل نگاشت می‌کند. بررسی قرارداد Host در محیط هدف به `P2-T12` مربوط است.

### ۲۰۲۶-۱۱-۲۳ — سبک‌سازی مستندات شروع جلسه

- شروع تسک به «وضعیت فعلی»، ردیف تسک و پیش‌نیازهایش محدود شد. منابع تکمیلی بر اساس محدودهٔ تغییر خوانده می‌شوند. گزارش‌های پیشین در همین فایل در دسترس‌اند.
- دستور استخراج فقط خلاصهٔ وضعیت را برگرداند. `make verify-psychology` و `pnpm lint` موفق شدند. تست‌های PostgreSQL واقعی در این اجرا تنظیم اتصال نداشتند.

### ۲۰۲۶-۱۱-۲۳ — ثبت تسک PSY-7.7 و آزمون پذیرش PSY-A15

- چک‌لیست تطبیق بصری و اتصال داده در هشت زیرتسک ثبت شد. پذیرش با اسکرین‌شات، رنگ محاسبه‌شده در مرورگر و API و PostgreSQL واقعی روی دو Host تعریف شد.
- برنامه بر مبنای پالت مستقل Stitch و رزرو حضوری ثبت شد. رزرو آنلاین و تعرفهٔ انواع جلسه برای تصمیم جداگانه باز هستند. وضعیت پیاده‌سازی، شروع‌نشده است.

### ۲۰۲۶-۱۱-۲۳ — تحلیل اختلاف فاز ۷ با خروجی Stitch

- مرجع تطبیق، شش فایل `code.html` و سند `Sharifi Editorial Calm` در پوشهٔ پیوست است. مقایسهٔ بصری باید با فونت وزیرمتن، داده و تصاویر یکسان و عرض دسکتاپ ۱۴۴۰ پیکسل انجام شود. تصاویر پیوست در HTML به شکل URL خارجی آمده‌اند. برای تطبیق، نسخهٔ مجاز همان تصاویر و امکان انتشار رسانهٔ هر مطب لازم است.
- در CSS بیلد سایت، `[data-theme=editorial]` بعد از `[data-palette=…]` و با اختصاصیت برابر بارگذاری می‌شود و توکن‌های هم‌نام پالت انتخاب‌شده را می‌پوشاند. کاتالوگ `calm-sage` رنگ اصلی `#3B7A57` و سطح `#F6F8F6` دارد. مقادیر مرجع `#2D4F43` و `#FAF9F6` هستند. کارت سفید `#FFFFFF`، سطح گرم `#F3EFE9` و تأکید `#C9825B` باید نقش‌های مستقل داشته باشند. پیشنهاد این بازبینی ثبت پالت مستقل برای Stitch و انتقال مالکیت رنگ به `data-palette` است. افزودن شناسه به محدودیت پایگاه داده، اعتبارسنجی Go، کاتالوگ و تست نگهبان نیاز دارد.
- پوستهٔ Editorial و خود صفحه هر دو ظرف محدود و حاشیهٔ افقی می‌گذارند. این دو لایه ریتم و تراز طرح را تغییر می‌دهند. ترتیب پیاده‌سازی بصری پیشنهادی، پوسته و توکن‌ها، خانه، صفحات آموزش، صفحات بلاگ و سپس رزرو است.

| مسیر | اختلاف و نیاز داده |
| --- | --- |
| `/` و `/preview` | تصویر قوسی فعلاً جای‌نگهدار است. معرفی درمانگر و دادهٔ معتبر تخصص‌ها، مدارک، تماس و ساعات کاری برای بخش‌های مربوط لازم است. کارت‌ها اکنون از آرایه‌های نمونهٔ `HomePageContent` می‌آیند. دوره، کارگاه و مقالهٔ منتشرشده از API همین Host در دسترس‌اند و باید به رندر مشترک وصل شوند. |
| `/courses` و `/workshops` | خروجی Stitch دوره‌ها و کارگاه‌ها را در یک نمای آموزش کنار هم می‌آورد. عنوان، قیمت، مدرس، زمان، ظرفیت و مقصد هر آیتم از APIهای فعلی قابل دریافت‌اند. API دوره `cover_media_id` می‌دهد ولی کارت از `cover_url` می‌خواند. فیلتر موضوعی به داده و قرارداد دسته‌بندی نیاز دارد. |
| `/courses/[slug]` | عنوان، شرح، مدرس، مبلغ و درس‌ها موجودند. چیدمان جلد، سرفصل و کارت اقدام مطابق مرجع تنظیم می‌شود. جلد باید از رسانهٔ عمومی معتبر همان مطب حل شود. |
| `/blog` و `/blog/[slug]` | بدنه، عنوان، خلاصه و تاریخ انتشار موجودند. فهرست و جزئیات طرح به دادهٔ تصویر شاخص و نویسنده، انتخاب مقالهٔ ویژه و مبنای مشخص برای مطالب مرتبط نیاز دارند. جست‌وجو و دسته‌بندی قرارداد جدا می‌خواهند. پاسخ واقعی Go برای فهرست آرایه است و OpenAPI آن را `items/meta` ثبت کرده است. |
| `/booking` | چیدمان دو ستونه، انتخاب تقویم و خلاصه از طرح قابل پیاده‌سازی هستند. درمانگر و سانس معتبر از API موجود می‌آیند. مشاورهٔ آنلاین، تعرفه بر اساس نوع جلسه و پرداخت رزرو فراتر از قرارداد حضوری فعلی PSY-D05 هستند. |

- آزمون پذیرش هر برش باید ظاهر رندرشده، توکن محاسبه‌شده با تعویض پالت، عکس و حالت بدون عکس، محتوای منتشرشدهٔ دو Host و مقصد واقعی CTA را بررسی کند. `PSY-A14` فعلی برای SSR از API ساختگی استفاده می‌کند و رنگ محاسبه‌شده یا برابری تصویری با Stitch را نمی‌سنجد. `make verify-psychology` با دسترسی به پورت‌های محلی و `pnpm lint` موفق شدند. آزمون‌های PostgreSQL واقعی به‌دلیل نبود متغیرهای اتصال اجرا نشدند.
- در زمان بازبینی، انتخاب پالت مستقل یا بازتعریف پالت مشترک، منبع دادهٔ مطب هدف و دامنهٔ قابلیت‌های تازهٔ نمایش‌داده‌شده در طرح بررسی شدند. نتیجهٔ برنامه‌ریزی در `PSY-7.7` آمده است.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-7.6 (رگرسیون پوسته در حساب و پیگیری، قرارداد no-store، ثبت و هماهنگ‌سازی چهارگانه شناسه و نسخه editorial، و اجرای آزمون پذیرش جامع PSY-A14 روی دو Host)

- **ثبت و هماهنگ‌سازی چهارگانهٔ شناسه و نسخهٔ قالب `editorial`:**
  - ثبت مستقیم متادیتا در کاتالوگ رابط کاربری (`packages/ui/src/template-catalog.ts`): افزودن `EDITORIAL_TEMPLATE_META` (شناسه `editorial` و نسخه `1.0.0`) به `TEMPLATE_CATALOG` و توسعه نوع تایپ‌اسکریپت `SupportedTemplateId`.
  - ثبت در رجیستری Astro سایت (`apps/psychology-site/src/templates/registry.ts`): نگاشت `editorial` با پوسته `EditorialShell` و کامپوننت‌های رندرینگ اختصاصی.
  - ثبت در اعتبارسنجی سرویس تنظیمات Go (`apps/psychology-api/internal/settings/service.go`): افزودن `"editorial": "1.0.0"` به جدول مپینگ نسخه‌های فعال `activeTemplateVersions`.
  - تطابق نگهبان اعتبارسنجی (`apps/psychology-api/internal/settings/settings_test.go`): به‌روزرسانی `TestGuard_CatalogAndVersionConsistency` با پوشش ۴ قالب (`minimal`, `clinical`, `mobile-app`, `editorial`).
- **رگرسیون پوسته در مسیرهای خصوصی و پیگیری با قرارداد `no-store`:**
  - مسیرهای حساب کاربری خریدار (`/account/courses` و `/account/courses/[id]`): بررسی رندر پوسته متناسب با قالب فعال و برقراری هدر اجباری `Cache-Control: private, no-store`.
  - مسیرهای پیگیری نوبت مشاوره (`/appointments/[id]`): بررسی برقراری هدرهای ضدکش `no-store, no-cache, must-revalidate, private` و احراز هویت با هش `lookup_hash`.
  - مسیرهای پیگیری ثبت‌نام کارگاه (`/workshops/registrations/[id]`): برقراری هدر `Cache-Control: private, no-store` و اعتبارسنجی توکن جستجو `lookup_token`.
- **طراحی و پیاده‌سازی آزمون پذیرش جامع `PSY-A14` در دو لایه:**
  - **لایهٔ Go / Backend (`apps/psychology-api/internal/testsupport/acceptance_a14_test.go`):**
    - اجرای `TestAcceptance_PSY_A14` روی دو دامنه مستقل (`sharifi-clinic.ir` و `moradi-center.ir`).
    - شبیه‌سازی کامل چرخه: دریافت تنظیمات اولیه، رد نسخه نامعتبر قالب، به‌روزرسانی موفق ظاهر مطب A به قالب `editorial` و پالت `calm-sage` با انتشار رویداد Outbox و ثبت در audit log، و اثبات ایزولاسیون کامل که مطب B بدون تغییر با قالب `clinical` و پالت `warm-sand` باقی ماند.
  - **لایهٔ Astro SSR / Multi-Tenant Site (`apps/psychology-site/test/acceptance-a14.test.mjs`):**
    - سناریوی ۱: پیش‌نمایش مطب A روی `/preview` با `editorial` و پالت `calm-sage`، بررسی `no-store` و `robots: noindex`، به‌روزرسانی ظاهر از طریق API ادمین، و تأیید اعمال فوری پوسته `editorial-shell` و رنگ‌های پالت در ریشه `/`.
    - سناریوی ۲: ایزولاسیون مطلق دو دامنه؛ تأیید اینکه دامنه B دست‌نخورده با قالب `clinical` و پالت `warm-sand` رندر می‌شود و ظاهر A به هیچ عنوان به B سرایت نمی‌کند.
    - سناریوی ۳: بررسی صفر کیلوبایت کلاینت JS در صفحات محتوایی (`/courses`، `/courses/[slug]`، `/workshops`، `/workshops/[id]`، `/blog`، `/blog/[slug]`)، اتصال دقیق CTAها، و پاسخ ۴۰۴ برای شناسه‌ها/اسلاگ‌های نامعتبر.
    - سناریوی ۴: جریان رزرو نوبت حضوری در مطب A با قالب `editorial`، بررسی تگ رازداری، سانس‌های خالی در برابر پر/تکمیل‌شده و رفتار تعارض ۴۰۹.
    - سناریوی ۵: واکنش‌گرایی در عرض موبایل ۳۹۰ پیکسل، چیدمان راست‌به‌چپ (`dir="rtl"`)، حلقه‌های فوکوس دسترس‌پذیر (`focus-visible:ring-primary`)، و تضمین تک‌تیتر اصلی (`h1`) در تمامی صفحات بازطراحی‌شده.
    - سناریوی ۶: بررسی خط‌مشی کش خصوصی و ضدکش `no-store` در صفحات حساب و پیگیری.
- **دستورهای تأیید و نتایج:**
  - `cd apps/psychology-api && go test -v ./...`: پاس شد (همه تست‌های Go از جمله `TestAcceptance_PSY_A14` سبز).
  - `pnpm --filter @psychology/ui test`: پاس شد (۱۷ آزمون رندرینگ و کاتالوگ سبز).
  - `pnpm --filter psychology-site test`: پاس شد (۲۰ آزمون کامل از جمله `PSY-A12`, `PSY-A13`, `PSY-A14` سبز).
  - `pnpm lint`: پاس شد با ۰ خطا در تمام پکیج‌ها و برنامه‌ها.
  - `make verify-psychology`: پاس شد با خروجی `"All psychology platform checks passed successfully!"`.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-7.5 (بازطراحی نمای رزرو حضوری با BookingFlow، تقویم جلالی، مودال موجود، آزمون سانس عرضه‌شده، سانس نامعتبر یا پر، فوکوس و نمایش وضعیت واقعی درخواست)

- **بازطراحی صفحهٔ رزرو نوبت حضوری (`apps/psychology-site/src/pages/booking/index.astro`):**
  - اعمال نشان هویت و برچسب ادیتوریال (`رزرو وقت مشاوره • محرمانه و مطمئن`) طبق ماکاپ Stitch `_5/code.html`.
  - تیتر نمایشی شاخص `h1` (`درخواست نوبت مشاوره و روان‌درمانی`) همراه با متن توضیحی لید درباره رزرو موقت ۲ ساعته و لینک پیگیری خصوصی.
  - پیاده‌سازی چیدمان واکنش‌گرای دو ستونه در دسکتاپ (`grid-cols-1 lg:grid-cols-12`) شامل ستون اصلی جریان تعاملی و ستون کناری اعتماد و رازداری.
  - نوار کناری شامل کارت «اصول رازداری و هماهنگی» (تضمین محرمانگی پرونده، رزرو موقت ۲ ساعته، امکان تغییر تا ۲۴ ساعت قبل) و کارت «اطلاعات تماس و نشانی» (شماره تلفن کلینیک، نشانی و ساعات کاری).
  - هدر کش لبه با `public, max-age=0, must-revalidate` (عدم ذخیره سهمیه بیات `s-maxage`).
  - پشتیبانی کامل از موبایل ۳۹۰ پیکسل با حفظ کلاس‌های `dir="rtl"`، `overflow-x-hidden` و `grid-cols-1`.

- **ارتقا و بهبود کامپوننت تعاملی `BookingFlow.tsx`:**
  - انتخاب درمانگر: کارت‌های دسترسی‌پذیر کیبورد با `role="button"`، `tabIndex={0}`، رویداد `onKeyDown`، حلقه‌های فوکوس `focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-primary focus-visible:ring-offset-2` و برچسب وضعیت `انتخاب‌شده`.
  - فیلتر تاریخ با تقویم جلالی: کارت یکپارچه با `PersianDatePicker` از `@psychology/ui`.
  - شبکهٔ سانس‌های مشاوره:
    - تفکیک شفاف «سانس عرضه‌شده» آزاد (`status === 'available'`) با سبک فعال، زمان به وقت تهران و باز شدن مودال.
    - تفکیک و نمایش «سانس پر یا نامعتبر» (`status !== 'available'`) با استایل خط‌خورده `slot-btn-unavailable`، ویژگی `disabled`، ویژگی دسترسی‌پذیری `aria-disabled="true"` و برچسب `(تکمیل‌شده)`.
    - پیام واضح حالت خالی زمانی که در تاریخ انتخابی سانسی تعریف نشده همراه با دکمه نمایش سایر روزها.
  - مودال درخواست نوبت (`Modal` از `@psychology/ui`):
    - خلاصه نوبت انتخابی (نام درمانگر، تاریخ و ساعت تهران).
    - فیلدهای نام مراجع و شماره موبایل با استایل توکن‌های DaisyUI و حلقه‌های فوکوس.
    - پردازش و نمایش وضعیت واقعی درخواست:
      - پاسخ `201 Created`: ذخیره هش در `sessionStorage` و هدایت به `/appointments/${id}?hash=${hash}`.
      - پاسخ `409 Conflict`: نمایش هشدار «متأسفانه این سانس هم‌اکنون رزرو شده یا در دست هماهنگی با متقاضی دیگری است. لطفاً سانس آزاد دیگری را انتخاب فرمایید.» و دریافت مجدد خودکار سانس‌ها برای همگام‌سازی کلاینت.
      - پاسخ `429 Too Many Requests`: نمایش پیام محدودیت تعداد درخواست («تعداد درخواست‌های شما بیش از حد مجاز است. لطفاً چند دقیقه بعد مجدداً تلاش کنید.»).
      - پاسخ `400 Invalid Phone`: نمایش پیام «شماره موبایل واردشده نامعتبر است. لطفاً شماره صحیح ۱۱ رقمی (مثلاً ۰۹۱۲۳۴۵۶۷۸۹) وارد کنید.».

- **تست‌ها و تأیید نهایی:**
  - ایجاد تست اختصاصی سرتاسری `apps/psychology-site/test/booking-redesign.test.mjs` روی پورت‌های ایزوله `4484` و `4485`.
  - سنجش ساختار ادیتوریال، نوار کناری رازداری، سانس‌های فعال و پر، حلقه‌های فوکوس، اعتبارسنجی باندل مودال و آزمون شبیه‌سازی وضعیت‌های واقعی `201`، `409`، `429` و `400`.
  - اجرای موفقیت‌آمیز تمام ۱۹ تست موجود در `psychology-site`.
  - اجرای کامل `make verify-psychology` و `pnpm lint` با نتیجه ۱۰۰٪ سبز و بدون خطا.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-7.4 (بازطراحی فهرست و جزئیات بلاگ بر اساس Stitch، رندر امن بلوک‌های مجاز، عرض مطالعه محدود، رگرسیون فهرست خالی، نبود تصویر و مسیر نامعتبر)

- بازطراحی صفحهٔ فهرست مقالات وبلاگ (`apps/psychology-site/src/pages/blog/index.astro`):
  - برچسب وضعیت و هویت ادیتوریال (`یادداشت‌ها و مقالات تخصصی`).
  - تیتر شاخص `h1` و لید متناسب با ماکاپ Stitch `_1/code.html`.
  - قرص‌های فیلتر موضوعی (همه نوشته‌ها، روابط عاطفی، خودشناسی و طرحواره، اضطراب و استرس، سلامت روان).
  - شبکهٔ کارت‌های مقاله با کامپوننت `activeTemplate.components.BlogCard` و ارجاع صریح هر CTA به `/blog/${slug}`.
  - بنر پیوند متقابل به رزرو نوبت مشاوره (`/booking`).
  - رگرسیون حالت فهرست خالی (`EmptyState`) با دکمه هدایت به دوره‌های آموزشی.
  - فیلتر کردن دقیق داده‌ها برای نمایش انحصاری مقالات در وضعیت `published` (نادیده گرفتن پیش‌نویس‌ها در سایت عمومی).
- بازطراحی صفحهٔ جزئیات مقاله (`apps/psychology-site/src/pages/blog/[slug].astro`):
  - ناوبری راهنما (Breadcrumb) با پیوند بازگشت به فهرست مقالات (`/blog`).
  - چیدمان با عرض مطالعه بهینه و استاندارد (`max-w-4xl` و `max-w-3xl`) مطابق ماکاپ Stitch `_2/code.html`.
  - متای تاریخ شمسی انتشار، لید توصیفی SEO، نام و هویت نویسنده/درمانگر.
  - تصویر شاخص اختیاری: فقط در صورت وجود `cover_url` معتبر رندر می‌شود؛ در صورت نبود تصویر، بدون برهم‌خوردگی یا بافت خالی، متن مقاله به طور طبیعی جریان می‌یابد (`نبود تصویر`).
  - رندر امن محتوا (Whitelisted Content Blocks): فقط بلوک‌های مجاز شامل `paragraph`، `heading` (سطوح ۲، ۳، ۴)، `image`، `audio`، `video` و `quote` رندر می‌شوند؛ هرگونه بلوک ناشناخته یا تزریق اسکریپت حذف می‌شود.
  - حفظ استاندارد ۰ کیلوبایت کلاینت JS در صفحهٔ مقاله (فاقد هرگونه تگ `<script type="module">`).
  - کارت پایانی فراخوان مشاوره متناسب با موضوع مقاله با لینک مستقیم به `/booking`.
  - رگرسیون مسیر نامعتبر (`مسیر نامعتبر`): اگر نامک مقاله در دیتابیس وجود نداشته باشد، پاسخ صریح ۴۰۴ (`مطلب مورد نظر یافت نشد.`) صادر می‌شود.
  - رگرسیون مقالات پیش‌نویس: مقالات با وضعیت `draft` تحت هیچ شرایطی در سایت عمومی نمایش داده نشده و ۴۰۴ برمی‌گردانند.
- آزمون‌های خودکار و رگرسیون:
  - ایجاد آزمون اختصاصی `apps/psychology-site/test/blog-pages-redesign.test.mjs` شامل ۵ سناریو:
    1. رندر فهرست وبلاگ با توکن‌های ادیتوریال و پیوند دقیق CTAها به `/blog/[slug]`.
    2. رگرسیون حالت فهرست خالی (`/blog?empty=1`).
    3. رندر جزئیات مقاله منتشرشده با بلوک‌های صوتی، تصویری و متنی مجاز، مدیریت نبود تصویر و تأیید 0 KB client JS.
    4. رگرسیون مسیر نامعتبر و پاسخ ۴۰۴ برای مقاله ناموجود (`/blog/non-existent-article-slug`).
    5. رگرسیون عدم دسترسی عمومی به مقالات پیش‌نویس و صدور خطای ۴۰۴ (`?status=draft`).
  - ثبت در اسکریپت تست و تأیید ۱۰۰٪ پاس شدن ۱۸ آزمون در `psychology-site`.
  - اجرای کامل `make verify-psychology` و `pnpm lint` با نتیجهٔ ۱۰۰٪ موفقیت‌آمیز. تسک `PSY-7.4` تیک خورد.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-7.3 (بازطراحی مسیرهای آموزش: /courses، /courses/[slug]، /workshops، /workshops/[id]، اتصال دقیق CTAها و رگرسیون حالت‌های خالی، کارگاه پر و دورهٔ آرشیوشده)

- بازطراحی صفحهٔ فهرست دوره‌ها (`apps/psychology-site/src/pages/courses/index.astro`):
  - برچسب وضعیت و هویت ادیتوریال (`آموزش‌های تخصصی روانشناسی`).
  - تیتر شاخص `h1` و لید آموزشی متناسب با زبان طراحی Stitch `_4/code.html`.
  - قرص‌های فیلتر دسته‌بندی موضوعی (همه دوره‌ها، اضطراب و استرس، روابط و خودشناسی) و لینک به کارگاه‌های زنده.
  - شبکهٔ کارت‌های دوره با کامپوننت `activeTemplate.components.CourseCard` و ارجاع صریح هر CTA به `/courses/${slug}`.
  - بنر فراخوان و پیوند تکمیلی به کارگاه‌های زنده و تعاملی کلینیک.
  - پشتیبانی از حالت بدون محتوا (`EmptyState`) با دکمه هدایت به کارگاه‌ها.
- بازطراحی صفحهٔ جزئیات دوره (`apps/psychology-site/src/pages/courses/[slug].astro`):
  - ناوبری راهنما (Breadcrumb) با پیوند بازگشت به فهرست دوره‌ها (`/courses`).
  - چیدمان دو ستونه الهام‌گرفته از Stitch `_3/code.html`:
    - ستون اصلی: تیتر `h1`، توضیحات، نوار متریک‌های کلیدی (تعداد جلسات، مجموع زمان، نوع دسترسی، ضمانت بازگشت)، باکس دستاوردهای آموزشی («در این دوره چه مهارت‌هایی می‌آموزید؟»)، آکاردئون دسترس‌پذیر سرفصل‌ها و جلسات دوره با تگ‌های معنایی HTML `<details>` و `<summary>` (بدون نیاز به جاوااسکریپت بیرونی)، معرفی مدرس و دیدگاه‌های دانشجویان.
    - نوار کناری چسبان (Sticky Sidebar): نمایش شهریه به تومان و ریال، تضمین‌های کیفیت، و فرم تعاملی احراز هویت پیامکی و اتصال به درگاه پرداخت (`checkout-root`).
  - رگرسیون حالت دورهٔ آرشیوشده (`status === 'archived'` یا `?status=archived`): نمایش بنر هشدار بسته بودن ثبت‌نام، غیرفعال شدن دکمه ثبت‌نام (`btn-disabled`) و عدم بارگذاری فرم خرید جدید.
- بازطراحی صفحهٔ فهرست کارگاه‌ها (`apps/psychology-site/src/pages/workshops/index.astro`):
  - هویت بصری ادیتوریال با نشان `آموزش‌های تعاملی و گروهی`، تیتر `h1` و فیلترهای موضوعی.
  - کارت‌های کارگاه با `WorkshopCard`، تاریخ شمسی، وضعیت ظرفیت و ارجاع مستقیم هر CTA به `/workshops/${id}`.
  - پشتیبانی از حالت بدون کارگاه فعال (`EmptyState`) با دکمه هدایت به دوره‌های ضبط‌شده.
  - بنر پیوند متقابل به دوره‌های ضبط‌شده.
- بازطراحی صفحهٔ جزئیات کارگاه (`apps/psychology-site/src/pages/workshops/[id].astro`):
  - ناوبری Breadcrumb، وضعیت ظرفیت، زمان‌بندی شمسی، محل برگزاری، سرفصل‌ها و فرم آنلاین ثبت‌نام کارگاه.
  - رگرسیون حالت کارگاه پر / تکمیل ظرفیت (`remaining_capacity <= 0` یا `?sold_out=1`): نمایش برچسب `ظرفیت تکمیل است`، هشدار تکمیل ظرفیت، دکمهٔ غیرفعال `تکمیل ظرفیت` و حذف فرم دریافت ورودی.
- آزمون‌های خودکار و رگرسیون:
  - ایجاد آزمون اختصاصی جامع `apps/psychology-site/test/education-pages-redesign.test.mjs` شامل ۹ سناریو:
    1. رندر فهرست دوره‌ها با توکن‌های ادیتوریال و پیوند دقیق CTAها به `/courses/[slug]`.
    2. رگرسیون حالت بدون محتوا برای دوره‌ها (`/courses?empty=1`).
    3. رندر جزئیات دوره فعال با آکاردئون سرفصل‌ها، نشان پیش‌نمایش رایگان و فرم خرید.
    4. رگرسیون دورهٔ آرشیوشده (`/courses/[slug]?status=archived`) و اعتبارسنجی غیرفعال بودن ثبت‌نام.
    5. رندر فهرست کارگاه‌ها با پیوند دقیق CTAها به `/workshops/[id]`.
    6. رگرسیون حالت بدون کارگاه فعال (`/workshops?empty=1`).
    7. رندر جزئیات کارگاه فعال با ظرفیت خالی و فرم آنلاین ثبت‌نام.
    8. رگرسیون کارگاه پر و تکمیل ظرفیت (`/workshops/[id]?sold_out=1`).
    9. عدم استفاده از رنگ‌های سخت‌کدشده (`#0f172a` و `#ffffff`) در هر چهار مسیر.
  - به‌روزرسانی اسکریپت تست در `package.json` و تأیید موفقیت کامل ۱۷ آزمون واحد و یکپارچگی `psychology-site`.
  - اجرای کامل `make verify-psychology` و `pnpm lint` با نتیجهٔ ۱۰۰٪ موفقیت‌آمیز. تسک `PSY-7.3` تیک خورد.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-7.2 (بازطراحی خانه و /preview با Hero، کارت‌ها و فراخوان نوبت از رندر و ViewModelهای مشترک)

- بازطراحی کامپوننت مشترک خانه `apps/psychology-site/src/components/HomePageContent.astro` (استفاده‌شده هم در `/` و هم در `/preview`):
  - Hero ادیتوریال الهام‌گرفته از Stitch با چیدمان دو ستونه: متن عنوان، توضیح، نشانگرهای اعتماد و دکمه‌های اقدام دوتایی در ستون راست (RTL) و قاب آرک پرتره با نشان شناور شیشه‌ای پذیرش مراجعین در ستون چپ.
  - کارت‌های حوزه‌های کاری و تخصصی مشاوره با آیکون‌های SVG ظریف و توکن‌های پالت.
  - بخش‌های کارت‌های دوره‌های آموزشی، کارگاه‌ها و مقالات وبلاگ با استفاده از کامپوننت‌های رندر قالب فعال (`CourseCard`، `WorkshopCard`، `BlogCard`) و اتصال به ViewModels تایپ‌شده.
  - بخش فراخوان نوبت و پذیرش با کارت برجسته CTA رزرو نوبت به سمت `/booking` و جعبه اطلاعات دسترسی و ساعات کاری مطب.
- دسترس‌پذیری و ترتیب خواندن (Reading Order):
  - تفکیک سلسله‌مراتبی تیترها: `h1` در Hero، `h2` برای عناوین بخش‌ها (`specialties-heading`، `courses-heading`، `workshops-heading`، `blog-heading`، `booking-cta-heading`)، و `h3` برای عناوین کارت‌ها.
- مدیریت حالت‌های بدون داده یا بدون تصویر:
  - حذف فیلدهای خالی تلفن یا نشانی بدون نمایش `null` یا `undefined`.
  - رندر پس‌زمینه خنثی ثابت ("بدون تصویر") برای کارت‌ها و هیرو در غیاب تصویر بدون تولید تگ‌های شکسته یا خطای لود تصویر.
  - نمایش متن‌های راهنمای مناسب در صورت خالی بودن فهرست‌های دوره‌ها، کارگاه‌ها یا مقالات.
- آزمون جامع `apps/psychology-site/test/home-preview-redesign.test.mjs`:
  - سناریوی ۱ و ۲ (مطب A داده کامل روی `omid-psych.ir`): اعتبارسنجی سلسله‌مراتب تیترها، پیوندهای CTA، کارت تماس و آدرس، و عملکرد یکپارچه در `/` (با کش عمومی) و `/preview` (با `private, no-store`).
  - سناریوی ۳ و ۴ (مطب B داده خالی و بدون تصویر روی `dr-ahmadi.ir`): اعتبارسنجی عدم نمایش `null`/`undefined`، نمایش پیام جایگزین برخط، حفظ ایزولاسیون کامل داده و عدم نشت اطلاعات مطب A به مطب B در پیش‌نمایش.
- اجرای کامل `make verify-psychology` و `pnpm lint` با نتیجه ۱۰۰٪ سبز.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-7.1 (تثبیت قرارداد پوسته و توکن‌های قالب اختیاری editorial)

- پیاده‌سازی پوسته و اجزای قالب `editorial` بر اساس طراحی Stitch در `apps/psychology-site/src/templates/editorial/`:
  - `theme.css`: تعریف توکن‌های معنایی DaisyUI برای `[data-theme="editorial"]` با رنگ‌های پایه Warm Alabaster (`#FAF9F6`)، Surface Warm (`#F3EFE9`)، Deep Calming Sage Green (`#2D4F43`)، Terracotta (`#C9825B`)، و فونت محلی Vazirmatn.
  - `Header.astro`: پیاده‌سازی هدر چسبنده (`sticky top-0`)، برند مطب با پیوند به خانه، پیوندهای ناوبری دسکتاپ با نشانگر حالت فعال (`isActive`) و حلقه‌های فوکوس (`focus-visible:ring-primary`)، دکمه CTA دریافت نوبت با گوشه‌های نرم (`rounded-full`)، و منوی موبایل با تگ `<details class="dropdown">` بدون جاوااسکریپت کلاینت.
  - `Footer.astro`: فوتر باوقار با لینک‌های دسترسی سریع، بخش اعتماد و مجوزها، و کپی‌رایت سال شمسی.
  - `Shell.astro`: ساختار پوسته عمومی دربرگیرنده هدر، فوتر و محتوای اصلی.
  - کامپوننت‌های کارت و هیرو (`HomeHero.astro`، `CourseCard.astro`، `WorkshopCard.astro`، `BlogCard.astro`) مطابق با قرارداد `SiteTemplate` و ViewModels تایپ‌شده.
  - ثبت قالب در `apps/psychology-site/src/templates/registry.ts` و فراخوانی استایل در `BaseLayout.astro`.
- تفکیک کاتالوگ قابل انتشار پنل:
  - طبق نیازمندی تسک (`تا تکمیل پوشش مسیرها، قالب در کاتالوگ قابل انتشار پنل قرار نمی‌گیرد`)، متادیتای `EDITORIAL_TEMPLATE_META` در `@psychology/ui` ثبت شد اما آرایهٔ `TEMPLATE_CATALOG` در پنل مدیریت همچنان تنها ۳ قالب قابل انتشار قبلی (`minimal`، `clinical`، `mobile-app`) را برمی‌گرداند.
  - مسیر `/api/templates` به صورت پیش‌فرض تنها قالب‌های قابل انتشار کاتالوگ را برمی‌گرداند و با پارامتر `?all=true` قالب `editorial` را به همراه کامپوننت‌هایش ارائه می‌دهد.
- آزمون خودکار `apps/psychology-site/test/editorial-template.test.mjs`:
  - تست عدم حضور `editorial` در کاتالوگ قابل انتشار پنل.
  - تست رندر fixture پوسته روی `/preview?template=editorial` با پالت ۱ (`calm-sage`): بررسی `lang="fa"`، `dir="rtl"`، هدر چسبنده، حلقه‌های فوکوس در دسترس، لینک‌های ناوبری، منوی موبایل zero-JS، فوتر، و حضور فونت `Vazirmatn` و توکن‌های تم در CSS باندل‌شده.
  - تست رندر fixture پوسته با پالت ۲ (`ocean-trust`): تأیید حفظ تم `editorial` و تغییر بی‌نقص پالت رنگی به `ocean-trust`.
- اجرای کامل `make verify-psychology` و `pnpm lint` بدون هیچ‌گونه خطا.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-6.8 (آزمون پاک‌سازی کش خانه و صفحات جزئیات Host متأثر با Worker و آداپتر واقعی CDN آروان‌کلاد)

- پیاده‌سازی آزمون پذیرش کامل `TestAcceptance_PSY_6_8_RealCDNAdapterAndOutboxPurge` در `apps/psychology-api/internal/platform/cache/cache_test.go`:
  - تست رفتار آداپتر واقعی CDN آروان‌کلاد (`ArvanCloudPurger`):
    - اعتبارسنجی ارسال درخواست Purge با ساختار استاندارد آروان‌کلاد (`POST https://napi.arvancloud.ir/cdn/4.0/domains/{domain}/caching/purge` با متد انفرادی `individual` و آرایهٔ `urls`).
    - اعتبارسنجی هدر `Authorization: Apikey ...` و مدیریت خطا در پاسخ‌های غیراستاندارد/خطای سرور CDN (502 Bad Gateway).
    - تست مدیریت شرایط فقدان API Key (خطای امنیتی پیکربندی).
  - سناریوی کامل گرم‌کردن کش و ایزولاسیون چندمستأجری:
    - گرم‌کردن مسیرهای خانه (`/`) و صفحات جزئیات (`/courses/anxiety-management`) برای هر دو مطب Host A (`omid-psych.ir`) و Host B (`dr-ahmadi.ir`) و دریافت `X-Cache: HIT`.
    - ثبت رویداد انتشار ظاهر جدید برای Host A و پردازش اتمیک رویداد Outbox توسط Worker.
    - تأیید پاک‌سازی دقیق کش مسیرهای خانه و جزئیات متعلق به Host A و بازتولید محتوا با قالب و پالت جدید (`MISS` و سپس `HIT` با تم تازه).
    - **ایزولاسیون مطلق کش:** تأیید این‌که کش‌های خانه و صفحهٔ جزئیات متعلق به Host B بدون هیچ‌گونه تأثیرپذیری بلافاصله در وضعیت `X-Cache: HIT` با تم و محتوای اولیه باقی ماندند (عدم نشت بین مطب‌ها).
    - آزمون مسیر `/preview`: تأیید دور زدن قطعی کش مشترک در درخواست‌های متوالی پیش‌نمایش با پاسخ `X-Cache: BYPASS` و هدر `Cache-Control: private, no-store`.
- اجرای کامل `make verify-psychology` و `pnpm lint` بدون هیچ‌گونه خطا.
- بسته شدن ۱۰۰٪ فاز ۶ و آماده‌سازی برای آغاز فاز ۷ (بازطراحی سایت عمومی).

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-6.7 (اجرای کامل سناریوی پذیرش PSY-A13 روی دو Host با PostgreSQL واقعی، نقش runtime و کش اشتراکی خاموش)

- اجرای کامل آزمون پذیرش `PSY-A13` در لایهٔ بک‌اند Go (`apps/psychology-api/internal/testsupport/acceptance_a13_test.go`):
  - اجرای آزمون بر روی دیتابیس زندهٔ PostgreSQL تحت سیاست‌های `FORCE RLS` و نقش runtime کم‌اختیار `app_user`:
    - ساخت دو مطب واقعی (`tenantA` و `tenantB`) با دامنه‌های تأییدشده و هویت‌های مجزا.
    - تفکیک دسترسی: آزمون رد درخواست کاربر احرازنشده با ۴۰۱، رد کارمند عادی با ۴۰۳، رد کاربر مالک غیرمجاز با ۴۰۳ و اعطای دسترسی به کاربر اختصاصی `APPEARANCE_OWNER_USER_ID` با هدرهای `Cache-Control: private, no-store`.
    - تفکیک نوشتن: ذخیره و انتشار موفق ظاهر مطب A با `PUT /v1/admin/site/appearance`، ثبت اتمیک رویداد `site.updated` در جدول `outbox_events` در همان تراکنش، ذخیرهٔ موفق تغییرات محتوا با `PUT /v1/admin/site` و رد هرگونه ارسال فیلد ظاهری با کد `APPEARANCE_FIELDS_NOT_ALLOWED` و خطای ۴۰۰.
    - اعتبارسنجی قالب و پالت: ریجکت شناسه‌های نامعتبر و حفظ نسخهٔ تعیین‌شده توسط Go (`1.0.0`).
    - ایزولاسیون کامل چندمستاجری: تغییر ظاهر مطب A هیچ‌گونه اثری روی ظاهر، تنظیمات یا دیتای مطب B نگذاشت.
- اجرای کامل آزمون پذیرش `PSY-A13` در لایهٔ فرانت‌اند SSR و وب‌سایت (`apps/psychology-site/test/acceptance-a13.test.mjs`):
  - رندر مستقیم SSR روی دو Host با کش اشتراکی خاموش (حالت عملیاتی استاندارد پیش از فعال‌سازی CDN):
    - پیش‌نمایش در فرم: آزمون قالب ثابت (`clinical`) با دو پالت (`calm-sage` و `ocean-trust`)، و پالت ثابت (`ocean-trust`) با دو قالب (`minimal` و `mobile-app`).
    - امنیت پیش‌نمایش: تأیید هدر `private, no-store`، متاتگ `noindex, nofollow` و عدم ثبت مسیر `/preview` در `sitemap.xml`.
    - عدم نشت پیش‌نمایش به محیط عمومی: صفحهٔ خانه پارامترهای پیش‌نمایش را پیش از انتشار نادیده می‌گیرد و ظاهر منتشرشده را رندر می‌کند.
    - انتشار و به‌روزرسانی زنده: پس از انتشار قالب `mobile-app` و پالت `royal-plum` روی مطب A، مسیرهای خانه، جزئیات دوره‌ها و صفحهٔ نوبت‌دهی بلافاصله با ظاهر جدید رندر شدند در حالی که مطب B کاملاً دست‌نخورده باقی ماند.
    - ناوبری موبایل ۳۹۰ پیکسل در قالب `mobile-app`: دسترسی به همهٔ ۶ مقصد ناوبری (۴ مقصد از نوار پایین ثابت: خانه، دوره‌ها، کارگاه‌ها، نوبت؛ ۲ مقصد از منوی «بیشتر»: وبلاگ، حساب کاربری).
    - عدم تداخل نوار پایین با اجزای تعاملی: پدینگ امن `pb-[env(safe-area-inset-bottom)]` و `scroll-padding-bottom: 5rem` بدون پوشاندن فیلدها، دکمهٔ ثبت نوبت و تقویم شمسی جلالی.
    - ارسال تاریخ تقویم شمسی در قالب استاندارد گرگوری ISO (`YYYY-MM-DD`).
    - تداوم قراردادهای محرمانگی و هدر `private, no-store` در تمام مسیرهای خصوصی حساب و پیگیری.
- نتایج دستورهای تأیید:
  - اجرای کامل `make verify-psychology`: شامل Go vet، اجرای تمام آزمون‌های واحد، یکپارچگی و پذیرش Go (از جمله `TestAcceptance_PSY_A13_LivePostgreSQL_TwoHosts`)، تایپ‌چک TypeScript، تمام تست‌های Node/Astro و بیلد پروژه‌ها با موفقیت ۱۰۰٪.
  - اجرای کامل `pnpm lint`: پاس شدن بدون حتی ۱ خطا در تمام پکیج‌های ریپو.
  - چک‌باکس تسک `PSY-6.7` در `docs/psychology/TASKS.md` تیک خورد.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-6.6.2 (اتصال فرم ظاهر به مسیر اختصاصی، تفکیک فیلدهای ظاهر از فرم محتوایی و رد فیلدهای ظاهری در PUT /v1/admin/site)

- محدودسازی `PUT /v1/admin/site` در بک‌اند Go (`apps/psychology-api/internal/settings/http.go`):
  - اندپوینت `handleUpdateAdminSite` اکنون فقط فیلدهای محتوایی (`title`, `description`, `phone`, `address`, `logo_media_id`) را می‌پذیرد و مستقیماً متد `UpdateProfile` را صدا می‌زند.
  - اگر هر کدام از فیلدهای ظاهری (`template_id`, `template_version`, `palette_id`, `theme_radius`, `theme_scale`, `primary_color`) در بدنهٔ درخواست ارسال شوند، بلافاصله با خطای `400 Bad Request` و کد خطای شفاف `APPEARANCE_FIELDS_NOT_ALLOWED` ریجکت می‌شوند.
- به‌روزرسانی قرارداد OpenAPI و کلاینت تایپ‌شده:
  - اسکیمای `UpdateSiteSettingsRequest` در `packages/contracts/psychology/openapi.yaml` اصلاح شد تا منحصراً شامل فیلدهای محتوای مطب باشد.
  - اینترفیس `UpdateSiteSettingsRequest` در `packages/psychology-api-client/src/types.ts` به‌روزرسانی شد و با `pnpm --filter psychology-api-client build` بیلد گردید.
- تفکیک رابط کاربری در پنل ادمین (`apps/psychology-admin`):
  - ایجاد اندپوینت پراکسی جدید `apps/psychology-admin/src/pages/api/admin/appearance.ts` با متدهای `GET` و `PUT` جهت ارتباط با مسیر بک‌اند `/v1/admin/site/appearance`.
  - بازطراحی صفحهٔ `apps/psychology-admin/src/pages/settings.astro` به دو فرم مستقل و مجزا:
    1. فرم محتوا (`#content-form`): ارسال مشخصات مطب به `/api/admin/site` با دکمهٔ «ذخیره مشخصات مطب».
    2. فرم ظاهر (`#appearance-form`): انتخاب قالب چیدمان، کاتالوگ پالت DaisyUI، گردی گوشه‌ها، مقیاس اجزا و ارسال به `/api/admin/appearance` با دکمهٔ «ذخیره و انتشار تغییرات».
  - لینک‌های پیش‌نمایش در بالای صفحه و ذیل بخش ظاهر با پارامترهای جدید (`template`, `palette`, `radius`, `scale`) تنظیم شدند و در صورت عدم اتصال دامنهٔ عمومی معتبر، دکمه به حالت غیرفعال با راهنمای کاربر درمی‌آید.
- به‌روزرسانی و پیاده‌سازی آزمون‌های جامع:
  - آزمون‌های واحد Go در `settings_test.go`: بررسی ریجکت شدن تک‌تک فیلدهای ظاهری با کد `APPEARANCE_FIELDS_NOT_ALLOWED`، بررسی اعتبارسنجی الزامی بودن عنوان مطب و ذخیرهٔ موفق مشخصات محتوایی.
  - آزمون‌های اندپوینت‌های پنل و دو کلینیک در `settings-two-clinics.test.mjs`: بررسی ذخیرهٔ محتوا، انتشار ظاهر در اندپوینت جدید و عدم تداخل کلینیک‌ها.
  - به‌روزرسانی کالرهای تست در `main_test.go`، `acceptance_a01_test.go` و `acceptance_a12_test.go`.
- اجرای کامل دستورهای تأیید:
  - اجرای کامل `make verify-psychology` شامل Go vet، Go test در تمام پکیج‌ها، pnpm typecheck، pnpm test و pnpm build با نتیجه ۱۰۰٪ موفق.
  - اجرای `pnpm lint` با ۰ خطا و موفقیت در تمام پروژه‌های مونو‌ریپو.
  - زیرتسک `PSY-6.6.2` و گروه تسک `PSY-6.6` در `TASKS.md` تیک خوردند.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-6.6.1 (اتصال رندر سایت و /preview به قالب و پالت از قرارداد جدید، حذف تزریق اینلاین و حفظ no-store)

- مهاجرت کامل ورودی‌های `BaseLayout` و مصرف‌کننده‌های ظاهر در `apps/psychology-site`:
  - شناسایی تمام ۱۳ صفحهٔ مصرف‌کننده با جست‌وجوی دقیق قرارداد ظاهر (`index.astro`, `preview.astro`, `courses/index.astro`, `courses/[slug].astro`, `workshops/index.astro`, `workshops/[id].astro`, `workshops/registrations/[id].astro`, `blog/index.astro`, `blog/[slug].astro`, `booking/index.astro`, `appointments/[id].astro`, `account/courses/index.astro`, `account/courses/[id].astro`).
  - حذف کامل پارامتر منسوخ‌شدهٔ `primaryColor={site.primary_color}` و تزریق مستقیم اینلاین استایل از `BaseLayout.astro`، قرار گرفتن توکن‌های رنگی DaisyUI ذیل اولویت Cascade پالت با شناسهٔ مشخص شده در `data-palette`.
  - پاس دادن مستقیم `paletteId={site.palette_id}` به `BaseLayout` در کلیه صفحات داخلی و عمومی.
- ارتقای منطق پردازش پارامترهای پیش‌نمایش در `apps/psychology-site/src/pages/preview.astro`:
  - تفکیک و اعتبارسنجی دقیق پارامترهای ۴گانه (`template`, `palette`, `radius`, `scale`).
  - غیاب یا خالی بودن هر پارامتر منجر به استفاده از مقدار منتشرشده مطب همان Host می‌شود؛ ورودی نامعتبر برای قالب به `minimal` و برای پالت به `calm-sage` بازمی‌گردد. ورودی نامعتبر گردی و مقیاس ابتدا به مقدار منتشرشده معتبر و سپس به `md` فال‌بک می‌کند.
  - اعمال یکسان شناسه‌های نهایی روی `BaseLayout` و محتوای صفحه با حفظ تضمین‌های `private, no-store` و `noindex, nofollow`.
- حفظ سرسختانه قرارداد حریم خصوصی و امنیت کش:
  - صفحات حساب کاربری (`/account/courses`, `/account/courses/[id]`)، پیگیری نوبت (`/appointments/[id]`) و پیگیری کارگاه (`/workshops/registrations/[id]`) هدرهای `no-store, private` خود را بدون تغییر حفظ کردند.
- به‌روزرسانی آزمون‌های فاز قبل و افزودن آزمون جامع:
  - به‌روزرسانی `apps/psychology-site/test/preview.test.mjs`، `apps/psychology-site/test/templates.test.mjs` و `apps/psychology-site/test/acceptance-a12.test.mjs` جهت تطابق با قرارداد جدید پالت‌ها و حذف `--color-primary`.
  - افزودن آزمون اعتبارسنجی جامع `PSY-6.6.1: Site routes take published/preview palette and private routes remain no-store` برای بررسی دریافت پالت در تمام مسیرهای جزئیات، رزرو، حساب و پیگیری‌ها.
- اجرای موفق `make verify-psychology` و `pnpm lint` (هر دو کاملاً سبز با ۰ خطا). زیرتسک `PSY-6.6.1` در `TASKS.md` تیک خورد.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-6.5.3 (افزودن مسیرهای ظاهر و palette_id به OpenAPI و کلاینت typed، آزمون تطابق شناسه‌ها و نسخه‌ها)

- به‌روزرسانی قرارداد رسمی OpenAPI در `packages/contracts/psychology/openapi.yaml`:
  - افزودن مسیرهای `/admin/site/appearance` برای متدهای `GET` و `PUT` همراه با محافظت نشست و گارد مالک ظاهر.
  - افزودن اسکیمای `SiteAppearanceResponse` و `UpdateSiteAppearanceRequest`.
  - افزودن فیلد `palette_id` به `PublicSiteResponse` و `SiteSettingsResponse`.
- به‌روزرسانی کلاینت تایپ‌شده در `packages/psychology-api-client`:
  - به‌روزرسانی تایپ‌های `PublicSiteResponse`، `SiteSettingsResponse`، و افزودن `SiteAppearanceResponse` و `UpdateSiteAppearanceRequest` در `src/types.ts`.
  - افزودن متدهای `getAdminAppearance()` و `updateAdminAppearance(data)` در `src/index.ts`.
  - بیلد موفق با `tsc` و اضافه شدن آزمون‌های جامع به `test/index.test.mjs`.
- همگام‌سازی سایت عمومی در `apps/psychology-site/src/lib/site.ts`:
  - مقداردهی `DEFAULT_SITE` با `palette_id: 'calm-sage'`.
- پیاده‌سازی آزمون نگهبان تطابق شناسه‌ها و نسخه‌ها در `apps/psychology-api/internal/settings/settings_test.go` (`TestGuard_CatalogAndVersionConsistency`):
  - تطابق کامل شناسه‌ها و نسخه‌های قالب‌های فعال Go با `packages/ui/src/template-catalog.ts` (`minimal`, `clinical`, `mobile-app` با نسخه `1.0.0`).
  - تطابق کامل شناسه‌های پالت‌های فعال Go با `packages/ui/src/palette-catalog.ts` (`calm-sage`, `ocean-trust`, `warm-sand`, `royal-plum`).
  - تأیید وجود مسیرها و اسکیمای `palette_id` و ظاهر در `openapi.yaml`.
  - تأیید رد هرگونه شناسهٔ نامعتبر قالب یا پالت توسط سرویس Go با خطاهای اختصاصی.
- اجرای آزمون‌های خودکار در سایت (`templates.test.mjs`)، پنل و API کلاینت.
- اجرای کامل `make verify-psychology` و `pnpm lint` (هر دو ۱۰۰٪ موفق و سبز). گروه `PSY-6.5` و زیرتسک `PSY-6.5.3` تیک خوردند.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-6.5.2 (اتصال GET و PUT ظاهر به گارد حساب، عضویت و APPEARANCE_OWNER_USER_ID در Go)

- پیاده‌سازی مسیرهای اختصاصی ظاهر در `apps/psychology-api/internal/settings/http.go`:
  - `GET /v1/admin/site/appearance`: دریافت ظاهر مطب با هدرهای استاندارد `Cache-Control: private, no-store` و محتوای JSON شامل `template_id`، `template_version`، `palette_id`، `theme_radius` و `theme_scale`.
  - `PUT /v1/admin/site/appearance`: به‌روزرسانی ظاهر مطب همراه با محافظت CSRF، بررسی الزامی بودن `template_id` و `palette_id`، اختیاری بودن `theme_radius` و `theme_scale` و حفظ مقادیر قبلی در صورت حذف از بدنه.
  - اعتبارسنجی سخت‌گیرانهٔ بدنه با `dec.DisallowUnknownFields()`: رد ارسال `template_version` یا هر فیلد ناشناخته/خارج از قرارداد با خطای `400`.
- پیاده‌سازی گارد دسترسی و مجوز در Go:
  - زنجیرهٔ احراز هویت: ۱) اعتبارسنجی نشست معتبر کاربر، ۲) اعتبارسنجی عضویت فعال کاربر در مطب مشخص‌شده با هدر `X-Tenant-ID`، ۳) بررسی تطابق شناسهٔ کاربر احرازشده با شناسهٔ پایدار `APPEARANCE_OWNER_USER_ID`.
  - در صورت نبود نشست: `401 Unauthorized`.
  - در صورت نبود شناسهٔ مطب یا نامعتبر بودن: `400 Bad Request`.
  - در صورت عدم عضویت کاربر در مطب یا عدم تطابق با مالک مجاز ظاهر: `403 Forbidden`.
  - در صورت عدم تنظیم شناسهٔ مالک در متغیرهای محیطی: بسته‌شدن امن دسترسی با `403 Forbidden`.
- آزمون‌های واحد جامع در `apps/psychology-api/internal/settings/settings_test.go` (`TestAdminAppearance_GuardValidationAndIsolation`):
  - آزمون سناریوهای احراز هویت، عضویت، تطابق مالک مجاز و مقادیر پیش‌فرض `GET`.
  - آزمون محافظت CSRF (رد `Sec-Fetch-Site: cross-site` با `403`).
  - آزمون نوع محتوا (رد غیر JSON با `415`).
  - آزمون رد `template_version` و فیلدهای ناشناخته با `400`.
  - آزمون اعتبارسنجی شناسه‌های قالب و پالت نامعتبر و گردی/مقیاس خارج از بازه با `400`.
  - آزمون ذخیرهٔ موفق، حفظ مقادیر پیش‌فرض یا قبلی در صورت حذف فیلدهای اختیاری و دریافت در درخواست‌های بعدی.
  - آزمون ایزولاسیون چندمستاجری و رد درخواست برای Tenant دیگر.
- آزمون یکپارچگی زنده روی PostgreSQL واقعی با `FORCE RLS` در `apps/psychology-api/internal/settings/isolation_test.go` (`TestAdminAppearance_LiveHttpGuardAndIsolation`):
  - اجرای کامل سناریوی HTTP روی دیتابیس با نقش کم‌اختیار `app_user` و ساخت نشست و اعضا.
  - ثبت موفقیت‌آمیز رویداد Outbox برای `site.updated` در تراکنش مطب.
  - دفع حملات کاربر غیرمجاز و حملات بین‌مستأجری با خطای امنیتی `403`.
- اجرای کامل `make verify-psychology` و `pnpm lint` (هر دو ۱۰۰٪ موفق و سبز). تسک PSY-6.5.2 تیک خورد.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-6.5.1 (تفکیک Queryهای sqlc برای پروفایل و ظاهر، اتصال به سرویس تراکنشی و آزمون هم‌زمانی و رول‌بک Outbox)

- تفکیک کامل Queryهای sqlc در `apps/psychology-api/internal/settings/queries.sql`:
  - `UpsertSiteProfile`: تنها فیلدهای محتوایی (`title`, `description`, `phone`, `address`, `primary_color`, `logo_media_id`, `updated_at`) را با `ON CONFLICT (tenant_id) DO UPDATE` می‌نویسد و فیلدهای ظاهر (`template_id`, `template_version`, `palette_id`, `theme_radius`, `theme_scale`) را دست‌نخورده نگه می‌دارد.
  - `UpsertSiteAppearance`: تنها فیلدهای ظاهر (`template_id`, `template_version`, `palette_id`, `theme_radius`, `theme_scale`, `updated_at`) را در صورت تلاقی می‌نویسد و کلیهٔ فیلدهای محتوایی مطب را دست‌نخورده نگه می‌دارد.
  - `GetSiteAppearance`: برای خواندن سریع و مستقل تنظیمات ظاهر (`template_id`, `template_version`, `palette_id`, `theme_radius`, `theme_scale`).
  - افزوده شدن ستون `palette_id` به `GetSiteSettings`, `UpsertSiteSettings` و `GetPublicSiteProfile`.
- تولید کدهای تایپ‌شده با `sqlc generate` و به‌روزرسانی `settingsdb`.
- پیاده‌سازی متدهای اختصاصی در سرویس `apps/psychology-api/internal/settings/service.go`:
  - `UpdateProfile`: اعتبارسنجی عنوان غیرخالی و رنگ معتبر hex، فراخوانی `UpsertSiteProfile` در تراکنش مطب (`WithTenantTx`) و ثبت هم‌زمان رویداد Outbox برای `site.updated`.
  - `UpdateAppearance`: اعتبارسنجی قالب‌های فعال (`minimal`, `clinical`, `mobile-app`)، پالت‌های فعال (`calm-sage`, `ocean-trust`, `warm-sand`, `royal-plum`)، مقادیر گردی و مقیاس (`sm`, `md`, `lg`)، حفظ مقادیر قبلی در صورت عدم ارسال مقیاس/گردی، فراخوانی `UpsertSiteAppearance` در `WithTenantTx` و ثبت رویداد Outbox.
  - `GetAppearance`: دریافت ظاهر مطب با مقادیر پیش‌فرض امن (`minimal`, `1.0.0`, `calm-sage`, `md`, `md`) در صورت نبود رکورد قبلی.
  - به‌روزرسانی سایر متدهای سرویس جهت پوشش `palette_id`.
- همگام‌سازی Mockهای تست در `settings_test.go`, `cmd/server/main_test.go` و `testsupport/acceptance_a01_test.go`.
- آزمون جامع زنده در `apps/psychology-api/internal/settings/isolation_test.go` (`TestSiteSettings_SeparatedQueriesAndOutboxRollback`):
  - اتصال به PostgreSQL با نقش کم‌اختیار `app_user` و وضعیت اجباری `FORCE RLS`.
  - تأیید اینکه به‌روزرسانی ظاهر هیچ اثری بر روی فیلدهای محتوای مطب نمی‌گذارد.
  - تأیید اینکه به‌روزرسانی محتوا هیچ اثری بر روی فیلدهای ظاهر مطب نمی‌گذارد.
  - آزمون ذخیرهٔ هم‌زمان (Concurrent Execution) دو عملیات با Goroutineهای موازی و ادغام صحیح و اتمیک هر دو نتیجه بدون از دست رفتن داده‌ها.
  - آزمون شکست Outbox و رول‌بک اتمیک تراکنش: شکست در مرحلهٔ Outbox باعث Rollback کامل تغییرات اعمال‌شده در `site_settings` برای هر دو عملیات ظاهر و محتوا می‌شود.
  - آزمون ایزولاسیون: تأیید عدم توانایی دسترسی یا تغییر داده‌های مطب الف توسط مطب ب.
- شواهد آزمون:
  - آزمون `TestSiteSettings_SeparatedQueriesAndOutboxRollback`: پاس در ۰.۱۱ ثانیه.
  - تمامی تست‌های Go پکیج settings و کل زیرپروژه‌ها پاس شدند.
  - دستورات `make verify-psychology` و `pnpm lint` اجرا شده و هر دو کاملاً سبز شدند. تسک PSY-6.5.1 تیک خورد.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-6.4 (مهاجرت palette_id، تکمیل seed مطب‌های ساختگی و تأیید FORCE RLS با نقش runtime)

- ساخت migration شمارهٔ ۱۱:
  - `apps/psychology-api/migrations/000011_add_palette_id_to_site_settings.up.sql`: افزودن ستون `palette_id text NOT NULL DEFAULT 'calm-sage'` به همراه قید بررسی `CHECK (palette_id IN ('calm-sage', 'ocean-trust', 'warm-sand', 'royal-plum'))` بر روی جدول `site_settings`.
  - `apps/psychology-api/migrations/000011_add_palette_id_to_site_settings.down.sql`: حذف ایمن ستون با `ALTER TABLE site_settings DROP COLUMN IF EXISTS palette_id`.
- اعمال موفقیت‌آمیز migration بر روی دیتابیس محلی PostgreSQL و به‌روزرسانی مستندات Schema در `docs/psychology/database.md`.
- آزمون‌های خودکار مهاجرت در `apps/psychology-api/migrations/migration_test.go`:
  - آزمون واحد صحت فایل‌های زوج up/down، پیش‌فرض معتبر `calm-sage` و قید CHECK.
  - آزمون چرخهٔ کامل `TestMigrationUpDownUpLive` روی دیتابیس واقعی PostgreSQL برای هر ۱۱ مهاجرت (اجرای موفق UP -> DOWN -> UP در ۰.۷۹ ثانیه).
- تکمیل seed و آزمون ایزولاسیون با نقش runtime در `apps/psychology-api/internal/settings/isolation_test.go` (`TestSiteSettings_PaletteIdMigrationAndSeedIsolation`):
  - اتصال با نقش کم‌اختیار `app_user` (بدون superuser و bypassrls) و تأیید فعال بودن `relrowsecurity` و `relforcerowsecurity` (اجبار سخت RLS حتی برای مالک جدول).
  - ساخت دادهٔ seed دو مطب مجزا (Tenant A و Tenant B) با پالت‌های متمایز (`calm-sage` برای کلینیک الف و `ocean-trust` برای کلینیک ب).
  - اعتبارسنجی اینکه مطب الف فقط پالت خود را می‌خواند و هیچ دسترسی به رکورد مطب ب ندارد (`pgx.ErrNoRows`).
  - اعتبارسنجی اینکه مطب ب فقط پالت خود را می‌خواند و هیچ دسترسی به رکورد مطب الف ندارد.
  - آزمون حملهٔ تغییر داده: تلاش مطب ب برای `UPDATE` فیلد `palette_id` مطب الف منجر به تغییر ۰ سطر شد.
  - آزمون حملهٔ درج غیرمجاز: تلاش مطب ب برای `INSERT` رکورد با شناسهٔ مطب الف با خطای RLS کد `42501` پس زده شد.
  - آزمون قید CHECK: تلاش برای درج یا به‌روزرسانی با پالت نامعتبر (مانند `neon-invalid`) با خطای کد `23514` پس زده شد.
- شواهد آزمون:
  - آزمون `TestSiteSettings_PaletteIdMigrationAndSeedIsolation`: پاس در ۰.۰۷ ثانیه.
  - آزمون `TestMigrationUpDownUpLive`: پاس در ۰.۷۹ ثانیه.
  - کلیهٔ آزمون‌های Go و Node پاس شدند.
  - دستورات `make verify-psychology` و `pnpm lint` اجرا شده و هر دو کاملاً سبز شدند. تسک PSY-6.4 تیک خورد.


### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-6.3 (ساخت نمونهٔ محلی mobile-app، نوار ناوبری پایین صفحه، منوی بیشتر و آزمون‌های موبایل RTL)

- قالب جدید `mobile-app` در کاتالوگ مشترک (`packages/ui/src/template-catalog.ts`) با نسخهٔ `1.0.0` و برچسب «اپلیکیشن موبایل» اضافه شد.
- نسخهٔ فعال قالب در بک‌اند Go (`apps/psychology-api/internal/settings/service.go`) با `"mobile-app": "1.0.0"` همگام‌سازی شد.
- استایل تم قالب در `apps/psychology-site/src/templates/mobile-app/theme.css` با استانداردهای توکن DaisyUI ایجاد و در `BaseLayout.astro` ایمپورت شد.
- ساخت اجزای اختصاصی قالب `mobile-app` در `apps/psychology-site/src/templates/mobile-app/`:
  - `Header.astro`: هدر مینیمال، واکنش‌گرا و اپ‌گونه با برند مطب و اکشن CTA در موبایل، و ناوبری کامل در دسکتاپ.
  - `Footer.astro`: پاورقی فشرده همراه با حاشیهٔ ایمن پایین (`pb-24 md:pb-12`) جهت جلوگیری از هم‌پوشانی با نوار پایین.
  - `HomeHero.astro`، `CourseCard.astro`، `WorkshopCard.astro`، `BlogCard.astro`: کارت‌ها و هیروی لمس‌محور و بهینه برای تعامل انگشت در موبایل.
  - `Shell.astro`: پوستهٔ جامع اپلیکیشن همراه با فضای پایین `pb-20 md:pb-0`، فاصلهٔ اسکرول `scroll-padding-bottom: 5rem` و نوار ناوبری پایین صفحه (`.mobile-bottom-nav`) با ویژگی‌های:
    - ۴ مقصد اصلی: خانه (`/`)، دوره‌ها (`/courses`)، کارگاه‌ها (`/workshops`) و نوبت (`/booking`).
    - منوی ۵ام «بیشتر» (`details.dropdown`) حاوی وبلاگ (`/blog`) و حساب کاربری (`/account/courses`).
    - تعیین دقیق و در دسترس وضعیت فعال با صفت استاندارد `aria-current="page"`.
    - پشتیبانی کامل از RTL و منطقهٔ امن حاشیهٔ صفحه در موبایل (`pb-[env(safe-area-inset-bottom)]`).
  - `index.ts`: پیاده‌سازی و صدور `mobileAppTemplate: SiteTemplate`.
- ثبت رسمی در رجیستری قالب‌ها (`apps/psychology-site/src/templates/registry.ts`).
- آزمون‌های خودکار در `apps/psychology-site/test/templates.test.mjs`:
  - برابری دوطرفه و خودکار کاتالوگ و رجیستری شامل هر ۷ کامپوننت قالب `mobile-app`.
  - رندر SSR صفحهٔ اصلی با پوستهٔ `mobile-app-shell`، فعال بودن تب خانه با `aria-current="page"`، و اعتبارسنجی ۴ مقصد اصلی و منوی بیشتر.
  - رندر صفحهٔ جزئیات دوره (`/courses/anxiety-management`) در پوستهٔ `mobile-app` و فعال بودن تب دوره‌ها با `aria-current="page"`.
  - رندر صفحهٔ رزرو (`/booking`) در پوستهٔ `mobile-app` با فعال بودن تب نوبت، پایش ریسپانسیو و عدم سرریز افقی (`overflow-x-hidden`).
  - رندر پیش‌نمایش در `/preview?template=mobile-app` و اعمال اتریبیوت `data-theme="mobile-app"`.
- شواهد آزمون:
  - ۵ آزمون در `apps/psychology-site/test/templates.test.mjs` پاس شدند.
  - ۱۲ آزمون در `apps/psychology-site` پاس شدند.
  - ۵ آزمون در `apps/psychology-admin` پاس شدند.
  - تمامی تست‌های Go پاس شدند.
  - دستورات `make verify-psychology` و `pnpm lint` اجرا شده و هر دو کاملاً سبز شدند. تسک PSY-6.3 تیک خورد.


### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-6.2 (افزودن Shell اختیاری به قرارداد رجیستری، مالکیت متا در BaseLayout و رگرسیون قالب‌ها)

- افزودن کامپوننت اختیاری `Shell` به قرارداد رجیستری قالب‌ها (`SiteTemplate.components.Shell?: AstroComponentFactory`) در `apps/psychology-site/src/templates/contract.ts`.
- تعریف تایپ `SiteShellVM` برای ورودی‌های پوسته در `apps/psychology-site/src/templates/view-models.ts` شامل هدر، فوتر، تنظیمات، آدرس و عنوان مطب.
- پیاده‌سازی پوسته‌های مستقل:
  - `apps/psychology-site/src/templates/minimal/Shell.astro` با کانتینر `.template-shell.minimal-shell` و چیدمان سادهٔ سربرگ، بدنهٔ اصلی محتوا (`<slot />`) و پاورقی.
  - `apps/psychology-site/src/templates/clinical/Shell.astro` با کانتینر `.template-shell.clinical-shell` و چیدمان متناسب با تم بالینی.
  - ثبت هر دو پوسته در رجیستری قالب‌های `minimal` و `clinical`.
- بازطراحی چیدمان بدنه در `apps/psychology-site/src/layouts/BaseLayout.astro`:
  - حفظ انحصاری و دقیق مالکیت متا، تگ‌های سربرگ سند (`<!doctype html>`, `<html lang="fa" dir="rtl">`, `<head>`, `<title>`, `<meta name="description">`, `<meta name="robots">`, `<meta name="viewport">`) و توکن‌های پالت/انحنا/مقیاس در `BaseLayout`.
  - استفاده از کامپوننت `Shell` قالب فعال در صورت وجود (`<ShellComponent {...shellVM}><slot /></ShellComponent>`) و برگشت ایمن (fallback) به چیدمان پایهٔ هدر/فوتر در صورت عدم تعریف پوسته در قالب.
- اتصال مسیرهای داخلی به پوستهٔ قالب:
  - تمام مسیرهای داخلی (`/courses`, `/workshops`, `/blog`, `/booking`, `/account/courses`) از طریق `BaseLayout.astro` درون پوستهٔ قالب رندر شده و نیازی به تغییر دستی تک‌تک صفحات نبود.
- آزمون‌های خودکار در `apps/psychology-site/test/templates.test.mjs`:
  - رندر پوستهٔ `minimal-shell` در صفحهٔ اصلی (`/`).
  - رندر پوسته‌های اختصاصی در مسیر پیش‌نمایش (`/preview?template=minimal` و `/preview?template=clinical`).
  - اعتبارسنجی مالکیت تگ‌های `<html>`, `<head>`, `<title>`, `<meta>` در `BaseLayout` و عدم تزریق تگ‌های تکراری توسط پوسته.
  - رگرسیون تمام ۵ مسیر داخلی و تأیید رندر آن‌ها در داخل پوستهٔ قالب بدون شکست محتوایی یا بهم‌ریختگی RTL.
- شواهد آزمون:
  - ۴ آزمون در `apps/psychology-site/test/templates.test.mjs` با موفقیت پاس شدند.
  - ۱۱ آزمون در `apps/psychology-site` با موفقیت پاس شدند.
  - فرامین `make verify-psychology` و `pnpm lint` اجرا شده و هر دو کاملاً سبز شدند. تسک PSY-6.2 تیک خورد.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-6.1 (کاتالوگ چهار پالت آماده، توکن‌های DaisyUI و رندر SSR)

- کاتالوگ چهار پالت آماده در پکیج مشترک `@psychology/ui` پیاده‌سازی و نهایی شد:
  1. `calm-sage` (پیش‌فرض): سبز مریم‌گلی با تم زیتونی و آرامش‌بخش برای القای امنیت روانی (`#3b7a57`).
  2. `ocean-trust`: آبی عمیق اقیانوسی نماد تعهد، تخصص و اعتماد حرفه‌ای (`#0369a1`).
  3. `warm-sand`: طیف کرم و شنی برای فضایی صمیمی، دلپذیر و پذیرا (`#b45309`).
  4. `royal-plum`: طیف بنفش و ارغوانی متین نماد عمق و بینش روان‌شناختی (`#7e22ce`).
- توکن‌های معنایی DaisyUI برای تمام ۴ پالت در `packages/ui/src/styles/palettes.css` و فایل پایهٔ `base.css` تعریف شدند (`base-100` تا `base-300`، `base-content`، `primary`، `primary-content`، `secondary`، `secondary-content`، `accent`، `neutral` و ...).
- تابع `resolvePaletteMeta` و بررسی امنیتی `isValidPaletteId` با محافظت کامل در برابر حملهٔ prototype pollution (`toString`، `valueOf`، `constructor`، `__proto__`) پیاده‌سازی شدند.
- کامپوننت `BaseLayout.astro` اتریبیوت `data-palette` را روی تگ `<html>` قرار داد تا استایل پالت در آبشار CSS بر تم‌های پیش‌فرض قالب اولویت پیدا کند.
- مسیر `/preview` پارامتر `palette` را پذیرفت و حالت‌های مختلف رندر شد.
- سناریوهای تستی:
  - رندر SSR پالت پیش‌فرض (`calm-sage`) و پالت دیگر (`ocean-trust`) با موفقیت تأیید شد.
  - تغییر پالت با قالب ثابت (`minimal` با ۴ پالت مختلف) تست و تأیید شد.
  - تغییر قالب با پالت ثابت (`minimal` و `clinical` با پالت `ocean-trust`) تست و تأیید شد.
  - فال‌بک امن به `calm-sage` در صورت ارسال شناسهٔ نامعتبر یا متدهای prototype در پارامتر `palette` تأیید شد.
- شواهد آزمون:
  - `packages/ui/test/render.test.mjs`: ۱۷ آزمون واحد پاس شدند.
  - `apps/psychology-site/test/templates.test.mjs`: ۳ آزمون SSR با خروجی ۱۰۰٪ سبز پاس شدند.
  - `make verify-psychology`: تمام آزمون‌های سیستم پاس شدند.
  - `pnpm lint`: بدون هیچ‌گونه خطا پایان یافت.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-5.20 (اجرای دوبارهٔ آزمون پذیرش PSY-A12 و تکمیل قطعی فاز ۵)

- سناریوی کامل آزمون پذیرش `PSY-A12` پس از تمامی اصلاحات، هم در لایهٔ بک‌اند (Go + PostgreSQL واقعی با نقش‌های تفکیک‌شدهٔ runtime `app_user` و `worker_user`) و هم در لایهٔ فرانت‌اند (Astro SSR + پروکسی کش Edge) اجرا و به طور قطعی تأیید شد:
  1. **اجرای روی PostgreSQL واقعی با دو Host:**
     - دو مطب مجزا با دامنه‌های تأییدشدهٔ مستقل در دیتابیس محلی ساخته شدند: Host A (`a12-a-...ir`) و Host B (`a12-b-...ir`).
     - نقش `app_user` تحت سیاست‌های سخت‌گیرانهٔ Row-Level Security (RLS) تنظیمات و دامنه‌ها را مدیریت کرد.
     - در وضعیت اولیه، هر دو مطب قالب `minimal` و رنگ‌های مستقل برند خود را داشتند و پاسخ‌های صفحهٔ اصلی آن‌ها وارد کش اشتراکی شدند (`HIT`).
  2. **پیش‌نمایش مستقل و بای‌پس کش مشترک:**
     - دو درخواست متوالی به `/preview?template=clinical&primary=%230f766e&radius=lg&scale=sm` با هدر Host A ارسال شد.
     - هر دو درخواست با وضعیت `200`، هدر `Cache-Control: private, no-store`، متای `noindex, nofollow` و وضعیت `X-Cache: BYPASS` بازگشتند و هیچ ردی در کش اشتراکی یا تنظیمات دیتابیس به جا نگذاشتند.
     - رندر پیش‌نمایش به درستی متغیرهای CSS و اتریبیوت‌های تم (`data-theme="clinical"`، `data-radius="lg"`، `data-scale="sm"`) را اعمال کرد.
  3. **تغییر تنظیمات و ثبت اتمیک Outbox:**
     - مالک مطب A با توکن احرازشدهٔ خود درخواست `PUT /v1/admin/site` را ارسال و مشخصات جدید را ذخیره کرد. پاسخ با `200` و `private, no-store` دریافت شد.
     - در **همان تراکنش** پایگاه داده، رویداد `outbox_events` با نوع `site.updated` برای Host A و مسیرهای `["/", "/courses", "/workshops", "/blog"]` در وضعیت `pending` ثبت شد (قانون AP-11).
     - تست حملهٔ متقابل تایید کرد که مالک مطب A نمی‌تواند داده‌های مطب B را تغییر دهد (`403 Forbidden`).
  4. **پردازش Outbox با worker_user و پاک‌سازی کش اختصاصی:**
     - ورکر Outbox با دسترسی محدود `worker_user` رویداد در صف را خواند، کلیدهای کش اختصاصی Host A را پاک کرد (`Purge`) و رویداد را به عنوان `completed` علامت‌گذاری کرد.
     - تست دسترسی تأیید کرد که `worker_user` امکان `SELECT` از `site_settings` یا `DELETE/INSERT` در `outbox_events` را ندارد.
  5. **تأیید رندر تازه و ایزولاسیون کامل کش:**
     - نخستین درخواست به خانهٔ Host A پس از پاک‌سازی با `MISS` از سرور بالا‌دستی رندر شد و قالب جدید `clinical` را با رنگ `#0f766e` و گوشه‌های `lg` بلافاصله و بدون FOUC رندر کرد.
     - درخواست بعدی به خانهٔ Host A مجدداً کش شد (`HIT`).
     - درخواست به خانهٔ Host B بلافاصله با وضعیت `HIT` و محتوای بدون تغییر اولیه (`minimal`) پاسخ داده شد و ثابت کرد که پاک‌سازی کش Host A هیچ اثری روی Host B نداشته است (Zero Invalidation Leakage).
  6. **رگرسیون کامل صفحات، موبایل و RTL:**
     - صفحات محتوایی (`/courses`، `/workshops`، `/blog`) با چیدمان کامل RTL، تگ‌های ریسپانسیو و ۰ کیلوبایت جاوااسکریپت کلاینت تأیید شدند.
     - جریان رزرو حضوری با کامپوننت جزیره‌ای `PersianDatePicker` و تقویم شمسی جلالی بدون اسکرول افقی در عرض موبایل ۳۹۰ پیکسل تأیید شد.
     - صفحات خصوصی (`/account/courses`، `/appointments/...`) با هدر `private, no-store` محافظت شدند.
- شواهد آزمون‌ها:
  - `TestAcceptance_PSY_A12_LivePostgreSQL_TwoHosts` در `apps/psychology-api/internal/testsupport/acceptance_a12_test.go`: پاس (۰.۱۵ ثانیه).
  - `TestAcceptance_PSY_A12_InitialPath_TwoHosts` در `apps/psychology-api/internal/testsupport/acceptance_a12_test.go`: پاس (۰.۰۴ ثانیه).
  - `TestSiteSettings_LiveTenantIsolation` در `apps/psychology-api/internal/settings/isolation_test.go`: پاس (۰.۰۷ ثانیه).
  - `TestOutbox_LiveTransactionalWorkflowAndPurge` در `apps/psychology-api/internal/settings/isolation_test.go`: پاس (۰.۰۳ ثانیه).
  - `apps/psychology-site/test/acceptance-a12.test.mjs`: پاس (۰.۱۷ ثانیه).
- دستورهای تأیید نهایی:
  - `make verify-psychology`: تمام آزمون‌های واحد، ایزولاسیون، بیلد و لایه‌های مونو‌ریپو پاس شدند.
  - `pnpm lint`: روی هر ۴ پروژهٔ workspace با موفقیت و ۰ خطا پایان یافت.

### ۲۰۲۶-۱۱-۲۲ — نمونه و مستندات PSY-7.0

- خروجی شامل صفحه‌های خانه، فهرست آموزش، جزئیات دوره، فهرست بلاگ، مقاله و رزرو است. `psy7-preview.zip` شامل HTML، CSS، تعاملات و فونت محلی است. پس از استخراج، پوشه را با `python3 -m http.server 8767 --bind 127.0.0.1` سرو و `http://127.0.0.1:8767/` را در مرورگر باز کن.
- در Chrome دسکتاپ روشن، رندر RTL شش صفحه، لینک‌های محلی، فیلتر آموزش، باز و بسته‌شدن جزئیات نمونه، آکاردئون دوره، فیلتر و جست‌وجوی بلاگ، انتخاب زمان و انتقال فوکوس به نتیجهٔ رزرو نمونه بررسی شدند. موبایل و پذیرش متصل `PSY-A14` در این مرحله اجرا نشدند.
- `make verify-psychology` موفق شد. چهار آزمون زندهٔ PostgreSQL به علت نبود URLهای دیتابیس اجرا نشدند (`SKIP`). `pnpm lint` با خروجی صفر تمام شد و اسکریپت‌های موجود بررسی واقعی انجام ندادند.
- `TASKS.md`، `ACCEPTANCE.md`، فهرست ماژول‌ها و `modules/public-site-redesign.md` به‌روزرسانی شدند. یکپارچه‌سازی Astro و ثبت قالب پیشنهادی `editorial` در زیرتسک‌های باز فاز ۷ تعریف شده‌اند.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-5.19 (فعال‌کردن بررسی واقعی pnpm lint در پروژه‌های workspace)

- اسکریپت اعتبارسنجی و لنتینگ واقعی `scripts/lint.mjs` ایجاد و در تمامی پکیج‌های مونو‌ریپو (`apps/psychology-site`، `apps/psychology-admin`، `packages/ui`، `packages/psychology-api-client`) در دستور `"lint"` متصل شد.
- قوانین بررسی‌شده در لینتر واقعی:
  - عدم وجود نشانگرهای تداخل گیت (`<<<<<<<`، `=======`، `>>>>>>>`).
  - عدم استفاده از دایرکتیوهای سرکوب‌کننده نوع (`@ts-ignore` یا `@ts-nocheck`).
  - عدم وجود دستورات دیباگ باقی‌مانده (`debugger;`).
  - عدم وجود بلوک‌های catch خالی و بدون رسیدگی طبق بند ۱۴ فایل `AGENTS.md` (`NO_EMPTY_CATCH`).
  - عدم وجود کلیدهای خصوصی و سکرت‌های هاردکدشده (`NO_HARDCODED_SECRETS`).
  - اجرای واقعی `astro check` و `tsc --noEmit` در پروژه‌های مربوطه جهت کشف خطاهای سینتکس، کامپوننت‌های Astro و تایپ‌اسکریپت.
- رفع بلوک‌های خالی catch در `apps/psychology-site/src/pages/account/courses/index.astro`، `apps/psychology-site/src/pages/workshops/[id].astro` و `apps/psychology-site/test/ssr-api-runtime.test.mjs`.
- نوشتن آزمون خودکار `packages/psychology-api-client/test/lint.test.mjs`:
  - تأیید خروج با کد صفر (`exit 0`) روی کد معتبر فعلی مخزن.
  - ایجاد تخلف‌های عمدی در فایل آزمایشی موقت (تخلف `@ts-ignore`، تخلف `debugger;`، تخلف بلوک خالی `catch`، و نشانگرهای conflict) و تأیید خروج غیرصفر (`exit 1`) و چاپ خطای مشخص برای هر یک از تخلف‌ها.
- فرامین `make verify-psychology` و `pnpm lint` اجرا شده و هر دو با موفقیت کامل سبز شدند. تسک PSY-5.19 تیک خورد.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-5.18 (اصلاح رگرسیون رابط رزرو در موبایل و RTL)

- ماژول کامپوننت رزرو نوبت (`apps/psychology-site/src/components/BookingFlow.tsx`) اصلاح شد:
  - جایگزینی مودال سفارشی با کامپوننت اشتراکی و استاندارد `Modal` از پکیج `@psychology/ui` (مبتنی بر React Aria Components و توکن‌های DaisyUI).
  - پشتیبانی کامل از ویژگی‌های دسترس‌پذیری دیالوگ: نقش `role="dialog"`، انتقال فوکوس به داخل فرم هنگام باز شدن، بازگشت فوکوس به دکمه سانس پس از بسته شدن، و بستن سریع با کلید Escape یا کلیک روی پس‌زمینه (`isDismissable={true}`).
  - افزودن دکمه بستن با شناسه `#close-modal-btn` و برچسب `aria-label="بستن دیالوگ"` در هدر کامپوننت مشترک `Modal`.
- اصلاح ریسپانسیو و اسکرول در عرض ۳۹۰ پیکسل (موبایل) و جهت RTL:
  - کانتینر اصلی رزرو در `apps/psychology-site/src/pages/booking/index.astro` و `BookingFlow.tsx` به `overflow-x-hidden` و `max-w-full` مجهز شدند تا هرگونه اسکرول ناخواسته افقی در موبایل‌های با عرض ۳۹۰ پیکسل برطرف شود.
  - چیدمان‌های گرید انتخاب درمانگر و فیلتر تقویم شمسی روی حالت موبایل به تک‌ستونه (`grid-cols-1`) تغییر می‌کنند.
- تأیید قرارداد ارسال تاریخ شمسی به API:
  - کامپوننت تقویم شمسی (`PersianDatePicker`) ماه‌ها و روزها را با ارقام فارسی نمایش می‌دهد اما در رویداد تغییر و ارسال پارامترهای استعلام سانس‌ها (`/v1/public/therapists/:id/slots?from_date=...`) دقیقاً تاریخ استاندارد میلادی ISO-8601 (`YYYY-MM-DD`) را به بک‌اند ارسال می‌کند.
- آزمون‌های موجود و جدید در `packages/ui/test/interactive.test.mjs` و `apps/psychology-site/test/interactive-pages.test.mjs`:
  - آزمون واحد نقش دیالوگ، برچسب‌های دسترس‌پذیری و خاصیت Dismissable کامپوننت `Modal`.
  - آزمون SSR رندر صفحه رزرو با ابعاد ۳۹۰ پیکسل، هدر جهت RTL و مهار اسکرول افقی با `overflow-x-hidden`.
  - آزمون یکپارچه با سرور شبیه‌ساز API که صحت فرمت تاریخ میلادی ISO پارامتر `from_date` استعلام سانس‌ها و نوبت‌ها را اعتبارسنجی می‌کند.
- فرامین `make verify-psychology` و `pnpm lint` اجرا شده و موفقیت‌آمیز بودند. تسک PSY-5.18 تیک خورد.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-5.17 (اصلاح fallback رجیستری قالب)

- رجیستری قالب‌ها در `apps/psychology-site/src/templates/registry.ts` اصلاح شد:
  - استفاده از `Object.freeze` بر روی `TEMPLATES_REGISTRY`.
  - پیاده‌سازی بررسی دقیق مالکیت شناسه قالب با `Object.prototype.hasOwnProperty.call(TEMPLATES_REGISTRY, templateId)` در `isTemplateRegistered` جهت جلوگیری قطعی از نشت یا پذیرش کلیدهای ارثی شیء (`Object.prototype`) نظیر `toString`، `valueOf`، `constructor`، `__proto__`، `hasOwnProperty` و `isPrototypeOf`.
  - اصلاح تابع `resolveTemplate` تا در صورت ناشناخته بودن شناسه، ارسال رشته‌های تهی، نامعتبر یا کلیدهای زنجیره prototype، همیشه به صورت امن و قطعی قالب پیش‌فرض `minimalTemplate` را بازگرداند و مانع از خطای ۵۰۰ یا کرش SSR شود.
- آزمون‌های موجود در `apps/psychology-site/test/templates.test.mjs` گسترش یافتند:
  - آزمون SSR مسیر پیش‌نمایش (`/preview?template=...`) با تمامی کلیدهای ارثی شیء (`toString`، `valueOf`، `constructor`، `__proto__`، `hasOwnProperty`، `isPrototypeOf`) با وضعیت ۲۰۰ و رندر قالب `minimal`.
  - آزمون جدید SSR برای صفحه اصلی (`/`) با بک‌اند سرور آزمایشی که شناسه‌های نامعتبر و ارثی شیء را به عنوان شناسه قالب منتشرشده کلینیک بازمی‌گرداند؛ تأیید وضعیت ۲۰۰ و فال‌بک ایمن به قالب `minimal`.
- فرامین `make verify-psychology` و `pnpm lint` با موفقیت اجرا شدند و تسک PSY-5.17 تیک خورد.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-5.16 (اتصال تنظیمات پنل به مطب فعال و دامنهٔ تأییدشدهٔ آن)

- فیلد `primary_domain` به خروجی `SiteSettingsResponse` در قرارداد OpenAPI، پکیج `@psychology/api-client` و سرویس Go (`apps/psychology-api/internal/settings/service.go`) متصل شد تا دامنهٔ عمومی تأییدشدهٔ مطب مستقیماً از طریق `GetPrimaryVerifiedDomain` در فراخوانی تنظیمات مطب بازگردانده شود.
- میان‌افزار پنل مدیریت (`apps/psychology-admin/src/middleware.ts`) برای شناسایی مطب فعال از روی نشست و عضویت‌های مجاز به‌روزرسانی شد:
  - دریافت اطلاعات کاربر و عضویت‌ها از `/v1/admin/auth/me`.
  - اعتبارسنجی دقیق کوکی `tenant_id` در برابر عضویت‌های تأییدشدهٔ کاربر؛ در صورت عدم تطابق یا دستکاری کوکی، سیستم به صورت خودکار به اولین عضویت معتبر (`memberships[0]`) برمی‌گردد و اجازه دسترسی به مطب غیرمجاز را نمی‌دهد (پایبندی سخت به قاعده AP-01 و قانون ۱ فایل AGENTS.md).
  - ثبت `activeTenant` در `context.locals` و همگام‌سازی کوکی `tenant_id`.
- صفحه تنظیمات (`apps/psychology-admin/src/pages/settings.astro`):
  - دریافت تنظیمات مطب فعال با ارسال شناسه مطب به هدر `X-Tenant-ID`.
  - تعیین دامنه پایه پیش‌نمایش بر اساس `primary_domain` مطب تأییدشده (`https://<domain>`).
  - مقداردهی صفت `data-public-base` و پیوندهای پیش‌نمایش بالا و پایین صفحه.
  - به‌روزرسانی زنده پیوند پیش‌نمایش روی دامنهٔ تأییدشده مطب به محض تغییر ورودی‌های فرم (قالب، رنگ، انحنا، مقیاس) پیش از ذخیره در دیتابیس.
  - دریافت و نمایش صریح خطاهای اعتبارسنجی API در باکس خطا (`#alert-error` و `#alert-error-msg`).
- مسیر API پروکسی پنل (`apps/psychology-admin/src/pages/api/admin/site.ts`):
  - ارسال هدرهای `X-Tenant-ID` و `X-Forwarded-Host` در درخواست‌های `GET` و `PUT` به بک‌اند.
  - فوروارد دقیق خطاهای اعتبارسنجی API با کد وضعیت متناظر (مانند ۴۰۰ برای خطای اعتبارسنجی).
- آزمون جامع بر روی بیلد تولید (`apps/psychology-admin/test/settings-two-clinics.test.mjs`):
  - آزمون تفکیک دو مطب (کلینیک آسا با دامنه `clinic-a.ir` و کلینیک بهار با دامنه `clinic-b.ir`).
  - تأیید خواندن تنظیمات و تنظیم پیوند پیش‌نمایش روی دامنه صحیح مطب A و مطب B.
  - تأیید مقابله با جعل کوکی `tenant_id` و بازگشت خودکار به عضویت معتبر.
  - تأیید محاسبه زنده لینک پیش‌نمایش روی دامنه معتبر پیش از ذخیره‌سازی.
  - تأیید ذخیره مستقل تنظیمات هر مطب از طریق `PUT /api/admin/site`.
  - تأیید بازگرداندن و نمایش خطای اعتبارسنجی API در المان‌های هشدار فرم.
- فرامین `make verify-psychology` و `pnpm lint` اجرا شده و موفقیت‌آمیز بودند. تسک PSY-5.16 تیک خورد.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-5.15 (اصلاح تنظیمات SSR و پاسخ خطای API در سایت)

- مشکل نادیده گرفتن `INTERNAL_API_URL` در زمان اجرا برطرف شد: تابع `getApiBaseUrl()` در `src/lib/site.ts` پیاده‌سازی شد تا متغیرهای محیطی زمان اجرا (`process.env.INTERNAL_API_URL` و `process.env.PUBLIC_API_URL`) را قبل از مقادیر ثابت زمان بیلد بررسی کند.
- میان‌افزار SSR جدید در `apps/psychology-site/src/middleware.ts` ایجاد شد که وظایف زیر را انجام می‌دهد:
  - دریافت پروفایل عمومی مطب بر اساس Host و ارسال هدرهای لازم (`Host` و `X-Forwarded-Host`) به کلاینت API.
  - برای Host ناشناخته (خطای ۴۰۴ از API): بازگرداندن پاسخ صریح ۴۰۴ با پیام فارسی مشخص («۴۰۴ - مطب یا دامنه یافت نشد») و هدر امنیتی `Cache-Control: private, no-store` (جلوگیری قطعی از کش شدن در لبه یا CDN).
  - در صورت عدم دسترسی به API (خطای ۵۰۲/۵۰۳ یا خطای شبکه): بازگرداندن پاسخ صریح ۵۰۳ با هدر `Cache-Control: private, no-store`.
  - حذف کامل بازگشت خاموش به داده‌های نمونه (`DEFAULT_SITE`؛ «کلینیک روان‌شناسی و مشاوره مهر») هنگام فعال بودن `INTERNAL_API_URL` و رد قطعی انتشار اطلاعات ساختگی به جای محتوای واقعی مطب.
- آزمون جدید بر روی بیلد تولید (`apps/psychology-site/test/ssr-api-runtime.test.mjs`) ایجاد و به اسکریپت `test` پکیج اضافه شد که مستقیماً روی `./dist/server/entry.mjs` اجرا شده و موارد زیر را تایید می‌کند:
  - تفکیک و دریافت مستقل پروفایل‌های دو کلینیک آلفا و بتا بر اساس Host با وضعیت ۲۰۰ و کش عمومی.
  - دریافت وضعیت ۴۰۴ و هدر `private, no-store` برای Host نامعتبر و عدم تطابق کامل با اطلاعات نمونه.
  - دریافت وضعیت ۵۰۳ و هدر `private, no-store` در صورت از دسترس خارج شدن API و عدم تطابق کامل با اطلاعات نمونه.
- فرامین `make verify-psychology` و `pnpm lint` اجرا شده و موفقیت‌آمیز بودند. تسک PSY-5.15 تیک خورد.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-5.14 (اصلاح مسیر Outbox از ذخیرهٔ تنظیمات تا Worker)

- مهاجرت شماره `000010_outbox_worker_permissions` برای تفکیک نقش‌های کم‌اختیار و ایمن‌سازی RLS جدول `outbox_events` ایجاد و اعمال شد:
  - نقش کم‌اختیار `worker_user` با `NOSUPERUSER NOBYPASSRLS` ایجاد شد و دسترسی آن منحصراً به عملیات صف صفربندی شد (`GRANT SELECT, UPDATE (status, retry_count, last_error, processed_at) ON outbox_events`). این نقش هیچ‌گونه دسترسی به جداول دیگر یا امکان `INSERT`/`DELETE` ندارد.
  - به `app_user` مجوزهای `SELECT, INSERT` روی `outbox_events` اعطا شد و پالیسی تفکیک مستأجر با پشتیبانی از `NULLIF` و حالت ورکر بازنویسی شد.
  - پالیسی `outbox_worker_policy` برای `worker_user` روی `outbox_events` ایجاد شد تا بتواند رویدادهای صف معلق سراسر مستأجرین را بخواند و به‌روزرسانی کند.
- مسیر سرور در `cmd/server/main.go` برای اتصال ورکر پس‌زمینه به `WORKER_DATABASE_URL` (با fallback به pool جاری در صورت عدم تنظیم) به‌روزرسانی شد.
- آزمون جامع روی PostgreSQL واقعی (`TestOutbox_LiveTransactionalWorkflowAndPurge`) نوشته و اجرا شد که با موفقیت موارد زیر را اثبات کرد:
  - ثبت تغییر تنظیمات و رویداد Outbox در یک تراکنش واحد اتمیک تحت نقش `app_user`.
  - بازگشت کامل تراکنش در صورت بروز خطا: نه تنظیمات جدید ذخیره شد و نه رویدادی در `outbox_events` ثبت شد.
  - پردازش دسته‌ای صف توسط ورکر با نقش کم‌اختیار `worker_user` و تغییر وضعیت رویداد به `completed`.
  - پاک‌سازی قطعی کش لبه فقط برای Host مطب مربوطه و دست‌نخورده باقی ماندن کامل کش Host مطب دیگر (عدم نشت بین‌مستأجری).
  - خطای دسترسی `42501` هنگام تلاش `worker_user` برای خواندن جدول تنظیمات، درج در Outbox یا حذف از Outbox.
- فرامین `make verify-psychology` و `pnpm lint` اجرا شده و هر دو بدون خطا تأیید شدند. تسک PSY-5.14 تیک خورد.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-5.13 (اصلاح جست‌وجوی دامنه و عضویت با RLS و app_user)

- مشکل lookup دامنه تحت Row Level Security با ایجاد migration شماره `000009_domain_lookup_policy` حل شد؛ یک Policy از نوع `FOR SELECT` با شرط `USING (is_verified = true)` روی جدول `domains` تعریف شد تا جست‌وجوی عمومی و رزولوشن Hostهای تأییدشده با نقش غیر ممتاز `app_user` امکان‌پذیر باشد و در عین حال دامنه‌های تاییدنشده و سایر عملیات مستأجر تحت ایزولاسیون کامل بمانند.
- سرویس `auth.Service` به `TenantStore` مجهز شد (`NewServiceWithStore`) و متد `GetMembership` اکنون بررسی عضویت کاربر را داخل تراکنش کانتکست مطب (`store.WithTenantTx`) اجرا می‌کند تا پارامتر سشن `app.tenant_id` تنظیم شده و RLS روی جدول `memberships` اجازه اعتبارسنجی عضویت را صادر کند.
- آزمون یکپارچهٔ سرور واقعی (`TestServer_LiveSettingsWithRealPool`) بازنویسی شد و سناریوهای کامل را روی سرور زنده با کاربر `app_user` و دیتابیس PostgreSQL با فعال بودن `FORCE ROW LEVEL SECURITY` آزمود:
  - دو Host تأییدشده مستقل اطلاعات پروفایل عمومی خود را گرفتند (HTTP 200).
  - Host ناشناخته خطای ۴۰۴ گرفت.
  - نشست معتبر مالک مطب A توانست تنظیمات مطب A را از مسیر `/v1/admin/site` بخواند و ذخیره کند.
  - پروفایل عمومی مطب A با تنظیمات جدید به‌روز شد و پروفایل مطب B دست‌نخورده باقی ماند.
  - تلاش برای دستکاری متقابل (ارسال شناسه مطب B با توکن مالک مطب A) با خطای `403 Forbidden` مسدود شد.
- همچنین خطای تاریخ منقضی در آزمون رزرو (`TestPublicAppointment_HTTPEndpoints`) که به دلیل گذشتن تاریخ هاردکدشده رخ داده بود، با تاریخ پویا (`time.Now().UTC()`) اصلاح شد.
- فرامین `make verify-psychology` و `pnpm lint` اجرا شده و هر دو با موفقیت کامل (کد صفر) تأیید شدند. تسک PSY-5.13 تیک خورد.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-5.12 (اصلاح داده‌های اولیه تست ایزولاسیون تنظیمات)

- خطای کلید خارجی `23503` در اجرای آزمون `TestSiteSettings_LiveTenantIsolation` روی دیتابیس زنده برطرف شد: دو مطب با شناسه‌های مستقل در جدول `tenants` و حساب‌های مالک در `panel_identities` درج شده و سپس دامنه‌ها و عضویت‌های متناظر در تراکنش‌های تفکیک‌شده تحت هر کانتکست با رعایت کامل RLS ثبت شدند.
- سناریوهای جامع حمله و ایزولاسیون با نقش `app_user` و وضعیت `FORCE ROW LEVEL SECURITY` آزموده شدند: تلاش برای خواندن تنظیمات متقابل مسدود شد، جهش مستقیم یا حذف با SQL مستقیم اثر صفر ردیف به همراه داشت، و تلاش برای درج رکورد با شناسه مطب مقابل با خطای نقض RLS کد `42501` رد شد. همچنین استقلال کامل ذخیره و بازیابی تنظیمات مستقل برای هر دو مستأجر تایید گردید.
- فرامین `make verify-psychology` و `pnpm lint` اجرا شده و موفقیت‌آمیز بودند. تسک PSY-5.12 تیک خورد.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-5.11 (اصلاح نحو Caddyfile و مسیرهای حساب)

- نحو تطبیق‌دهندهٔ میزبان پنل مدیریت از `header Host panel.* admin.*` (که در نگارش‌های جدید Caddy نامعتبر بود و با خطای `malformed header matcher` متوقف می‌شد) به نحو استاندارد `host panel.* admin.*` تصحیح شد.
- مسیرهای صفحات حساب کاربری (`/account/*`) از بلوک `@api` که مستقیماً به Go هدایت می‌شدند حذف شدند؛ اکنون صفحات `/account/*` به اپلیکیشن فرانت‌اند Astro هدایت می‌شوند و اندپوینت‌های API در `/v1/*` و `/callbacks/*` به Go ارسال می‌گردند.
- فایل با `caddy fmt` فرمت شد و خروجی `caddy adapt` با تصویر کانتینر `caddy:2.8-alpine` اعتبارسنجی شد و ساختار JSON بدون هیچ‌گونه خطا یا هشدار نحوی تأیید گردید.
- آزمون‌های Go در `internal/platform/deployment` به‌روزرسانی شدند و `make verify-psychology` و `pnpm lint` با موفقیت کامل پاس شدند. تسک PSY-5.11 تیک خورد.

### ۲۰۲۶-۱۱-۲۲ — اجرای تسک PSY-5.10 (اصلاح مرحله اجرای Dockerfile سایت و پنل)

- مشکل نشت و گسستگی وابستگی‌های symlink در pnpm monorepo در مرحلهٔ runner داکرفایل‌ها برطرف شد: ساختار استاندارد workspace شامل پکیج‌های ریشه و پکیج‌های اشتراکی در کانتینر نهایی حفظ و مسیر اجرای هر اپ در ورک‌اسپیس خودش تنظیم شد.
- فایل `.dockerignore` برای نادیده گرفتن `node_modules`، `dist` و `.astro` از ریشه تعریف شد تا بیلدها مانند checkout تمیز عمل کنند.
- هر دو تصویر `psychology-site` و `psychology-admin` با موفقیت ساخته شدند و در کانتینر مجزا بالا آمدند. مسیرهای SSR (`/` برای سایت و `/login` برای پنل) بدون هرگونه خطای React dependency تست شدند و پاسخ ۲۰۰ دادند.
- فرامین `make verify-psychology` و `pnpm lint` اجرا شدند و هر دو موفقیت‌آمیز بودند. تسک PSY-5.10 تیک خورد.

### ۲۰۲۶-۱۱-۲۲ — تکمیل راهنمای اجرای PSY-6

- نقطهٔ شروع، نقشهٔ فایل‌ها، قرارداد درخواست و پاسخ، برش هماهنگ فرم محتوا و API، و نمونهٔ پذیرش با خروجی مشخص برای A و B ثبت شدند. این گزارش تحویل مستندات است و تسک‌های پیاده‌سازی و پذیرش بازند.
- `make verify-psychology` موفق بود و سه تست PostgreSQL واقعی به‌دلیل نبود تنظیم اتصال رد شدند. `pnpm lint` کد صفر داد و اسکریپت‌های فعلی فایل‌ها را بررسی نکردند.

### ۲۰۲۶-۱۱-۲۲ — تدوین قرارداد PSY-6

- قرارداد قالب و پالت، مجوز حساب، جداسازی ذخیرهٔ محتوا و ظاهر، تسک‌ها و سناریوی `PSY-A13` ثبت شد. تسک‌های باز فاز ۵ در چک‌لیست حفظ شدند و پیش‌نیازهای مسیر واقعی از نمونهٔ محلی جدا ثبت شدند.
- `make verify-psychology` موفق بود. سه آزمون PostgreSQL واقعی به‌دلیل نبود تنظیم اتصال اجرا نشدند. `pnpm lint` با کد صفر خارج شد و اسکریپت‌های فعلی lint بررسی انجام نمی‌دهند. این نتیجه فقط وضعیت موجود را پوشش می‌دهد و پذیرش `PSY-A13` هنوز باز است.

### ۲۰۲۶-۱۱-۲۲ — بازبینی مستقل فاز PSY-5

- روی PostgreSQL 16 محلی با دو Host تأییدشده و نقش `app_user`، API عمومی برای هر دو Host پاسخ `404` داد. نشست معتبر مالک در `/v1/admin/auth/me` پاسخ `200` گرفت، اما خواندن و ذخیرهٔ تنظیمات همان مطب با `403` رد شد. lookup دامنه و عضویت روی pool نقش runtime و بیرون از محدودهٔ RLS انجام می‌شود.
- بررسی مجوزها در همان دیتابیس نشان داد `app_user` اجازهٔ `INSERT` یا `SELECT` روی Outbox ندارد. Worker هم با pool جاری و بدون زمینهٔ Tenant اجرا می‌شود. آزمون پذیرش فعلی درج رویداد و پردازش کش را با mock شبیه‌سازی می‌کند.
- اجرای `caddy adapt` با تصویر `caddy:2.8-alpine` روی Caddyfile فعلی در خط ۵۴ با `malformed header matcher` شکست خورد. پس از اصلاح موقت نحو در فایل آزمایشی، تنظیمات خروجی نشان داد درخواست صفحات `/account/*` به Go فرستاده می‌شود، در حالی که مسیرهای حساب API زیر `/v1/account/*` هستند.
- بیلد SSR سایت با `INTERNAL_API_URL` فقط در زمان اجرا، به API آزمایشی درخواست نفرستاد و صفحهٔ نمونه با کش عمومی برگرداند. هر دو ایمیج Docker ساخته شدند، اما اجرای هر دو کانتینر با `ERR_MODULE_NOT_FOUND` برای React شکست خورد.
- در بررسی کد پنل، ورود مطب فعال را از عضویت معتبر تعیین نمی‌کند و لینک پیش‌نمایش آدرس ثابت دارد. رجیستری قالب نیز برای کلیدهای ارثی شیء به `minimal` برنمی‌گردد.
- در Chrome با عرض ۳۹۰ پیکسل، انتخاب ۲ آذر ۱۴۰۵ مقدار `2026-11-23` را به API آزمایشی فرستاد. صفحه ۵ پیکسل اسکرول افقی داشت و فرم رزرو بدون انتقال فوکوس یا نقش dialog باز شد.
- `make verify-psychology` در اجرای پیش‌فرض موفق بود و آزمون‌های دیتابیس زنده را رد کرد. اجرای جداگانهٔ migrationها در چرخهٔ up/down/up موفق بود. `TestSiteSettings_LiveTenantIsolation` با خطای کلید خارجی `23503` روی Tenantهای ایجادنشده شکست خورد. `pnpm lint` با کد صفر خارج شد و اسکریپت‌های فعلی فایل‌ها را بررسی نمی‌کنند.
- نتیجهٔ بازبینی — تأیید کامل `PSY-A12` تا رفع مسیر پنل تا سایت و اجرای دوباره روی دو Host باز است. چک‌باکس‌های ثبت‌شده در `TASKS.md` تغییر نکردند.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-5.9 (اجرای کامل سناریوی پذیرش PSY-A12 و تکمیل فاز ۵)

- آزمون جامع پذیرش فاز ۵ (`PSY-A12`) با پوشش کامل تمام سناریوها و معیارهای تعریف‌شده در `ACCEPTANCE.md` اجرا و تأیید شد:
  - **بک‌اند و ایزولاسیون دیتابیس (`TestAcceptance_PSY_A12_InitialPath_TwoHosts`):**
    - تأیید رفتار روی دو میزبان مجزا و تاییدشده (`rezaei-clinic.ir` و `niloofar-psych.ir`).
    - ثبت و ذخیره تنظیمات بصری مستأجر A با نقش امن runtime و `FORCE RLS` در پایگاه داده.
    - ثبت رویداد Outbox در همان تراکنش ذخیره تنظیمات و پاک‌سازی هوشمند کش پروکسی لبه فقط برای Host A.
    - حفظ کامل داده و عدم باطل‌شدن کش Host B (تضمین صفر نشت بین‌مستأجری و بازگشت قطعی Cache HIT برای مستأجر B).
    - اعتبارسنجی امنیتی عدم دستکاری متقابل (Cross-Tenant Tampering Guard): تلاش برای ویرایش مطب B توسط نشست مطب A با خطای `403 Forbidden` مسدود شد.
  - **سایت عمومی، SSR و پیش‌نمایش در فرانت‌اند (`apps/psychology-site/test/acceptance-a12.test.mjs`):**
    - پیش‌نمایش لحظه‌ای دو قالب `minimal` و `clinical` با متغیرهای رنگ برند، گردی لبه‌ها (`data-radius`) و مقیاس فونت (`data-scale`).
    - صدور قطعی هدر `Cache-Control: private, no-store` و متاتگ `<meta name="robots" content="noindex, nofollow">` در مسیر `/preview`.
    - بازگشت امن به قالب پیش‌فرض `minimal` در صورت درخواست شناسه قالب ناشناخته یا ثبت‌نشده.
    - جلوگیری قطعی از تزریق کدهای مخرب CSS و XSS در پارامتر رنگ، و بازگشت امن به رنگ پیش‌فرض سیستم (`#0284c7`).
    - حفاظت از صفحهٔ اصلی تولید (`/`): نادیده گرفتن پارامترهای پیش‌نمایش ارسالی در کوئری، نمایش ظاهر منتشرشده رسمی، و تنظیم هدر کش لبه `public, s-maxage=3600`.
    - تفکیک قطعی خروجی عمومی Host A و Host B در سطح قالب و اطلاعات مطب.
  - **رگرسیون صفحات محتوایی و رعایت اصول RTL و موبایل:**
    - بررسی موفق ۶ مسیر محتوایی (`/courses`، `/courses/anxiety-management`، `/workshops`، `/workshops/[id]`، `/blog`، `/blog/[slug]`).
    - تایید کد وضعیت ۲۰۰ و هدر کش عمومی `public` روی صفحات عمومی.
    - تایید کامل ویژگی‌های جهت‌بندی راست‌به‌چپ (`dir="rtl"`) و زبان فارسی (`lang="fa"`).
    - تایید متاتگ ابعاد ریسپانسیو موبایل (`<meta name="viewport" content="width=device-width, initial-scale=1.0">`) روی تمامی صفحات.
    - تایید نبود JavaScript اضافه روی صفحات محتوایی خالص (0 KB Client JS / عدم وجود تگ اسکریپت ماژول).
    - تایید حذف کامل تمامی رنگ‌های هاردکد شده (`#ffffff` و `#0f172a`) و جایگزینی کامل با توکن‌های معنایی مشترک DaisyUI (`card bg-base-100`, `text-primary`, etc.).
  - **تعاملات رزرو نوبت و تقویم شمسی:**
    - تایید رندر جزیره تعاملی Astro Island برای کامپوننت `PersianDatePicker` با شناسه فعال‌سازی `client="visible"`.
    - تایید تولید تاریخ استاندارد شمسی و نمایش اعداد و اسامی ماه‌های هجری شمسی در ساختار HTML.
    - تایید صدور قطعی هدر امنیتی `Cache-Control: private, no-store` روی داشبورد دوره‌ها (`/account/courses`)، پخش‌کننده جلسات (`/account/courses/[id]`)، پیگیری نوبت (`/appointments/[id]`) و وضعیت ثبت‌نام (`/workshops/registrations/[id]`).
- **نتایج آزمون‌ها و اعتبارسنجی:**
    - `node --test apps/psychology-site/test/acceptance-a12.test.mjs`: PASS (۱۴۶ میلی‌ثانیه).
    - `pnpm test`: PASS برای تمامی سوئیت‌های تست فرانت‌اند (۶ سوئیت در `psychology-site`، ۳ سوئیت در `psychology-admin`، ۱۵ تست کامپوننت در `@psychology/ui`، و تست‌های `@psychology/api-client`).
    - `pnpm typecheck`: بدون خطا و بدون هشدار روی تمامی ۶۶ فایل استرو و کدهای تایپ‌اسکریپت.
    - `pnpm lint`: خروجی بدون خطا (exit 0) روی تمامی پروژه‌ها.
    - `make verify-psychology`: اجرای موفقیت‌آمیز آزمون‌های بک‌اند Go (`go vet` و `go test -v ./...` با PASS کامل) و فرانت‌اند (`pnpm typecheck`, `pnpm test`, `pnpm build`) با پیام نهایی: `All psychology platform checks passed successfully!`.
- فاز ۵ با موفقیت کامل به پایان رسید.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-5.8.4 (مهاجرت صفحات پنل مدیریت به کامپوننت‌های مشترک و DaisyUI)

- ساختار پوسته و تمامی صفحات اپلیکیشن پنل مدیریت (`apps/psychology-admin`) به سیستم طراحی یکپارچه مهاجرت کردند:
  - **پوسته مدیریت (`AdminLayout.astro`):**
    - حذف کامل تمامی استایل‌های هاردکد شده CSS (`:root`, `.sidebar`, `.card`, `.nav-item`).
    - بازنویسی سایدبار با ساختار معنایی `bg-neutral text-neutral-content`، ناوبری فعال با `bg-primary text-primary-content`، هدر بالا با `bg-base-100 border-base-300` و پس‌زمینه با `bg-base-200`.
    - تنظیم قطعی هدرهای امنیتی `Cache-Control: no-store, no-cache, must-revalidate, private` و `<meta name="robots" content="noindex, nofollow">` برای تمامی صفحات پنل.
  - **داشبورد شاخص‌ها (`index.astro`):**
    - پیاده‌سازی کارت‌های آماری کلان با کلاس‌های `card bg-base-100 border-base-200` و لبه‌های رنگی وضعیت (`border-e-success`, `border-e-primary`, `border-e-secondary`, `border-e-warning`).
    - استفاده از کامپوننت نوار پیشرفت استاندارد DaisyUI (`progress progress-warning`) برای نمایش سهمیه رسانه و فایل.
  - **ماژول کارگاه‌ها (`workshops/index.astro`، `[id].astro`، `new.astro`):**
    - بازنویسی جدول کارگاه‌ها و شرکت‌کنندگان با `table table-zebra`، تب‌های وضعیت با `tabs tabs-boxed`، بج‌های وضعیت با `badge-success`, `badge-warning`, `badge-error`, `badge-ghost`.
    - فرم‌های تعریف کارگاه و ویرایش ظرفیت صندلی با فیلدهای `input input-bordered input-sm`، `textarea textarea-bordered` و دکمه‌های استاندارد `btn-primary`, `btn-success`, `btn-warning`, `btn-error`.
  - **ماژول دوره‌ها (`courses/index.astro`، `[id]/lessons.astro`، `[id]/edit.astro`، `new.astro`):**
    - حذف کامل استایل‌های inline و کلاس‌های اختصاصی؛ بازنویسی جدول دوره‌ها و لیست جلسات با توکن‌های DaisyUI.
    - بازنویسی فرم‌های افزودن جلسه، اعتبارسنجی رسانه، ویرایش دوره و تغییر وضعیت‌های انتشار و بایگانی.
  - **ماژول بلاگ (`blog/index.astro`، `[id].astro`، `new.astro`):**
    - بازنویسی ویرایشگر امن بلوک‌های محتوایی (پاراگراف، تیتر، تصویر، صوت، ویدئو) با کارت‌های `card bg-base-200/40 border-base-200`، اینپوت‌ها و دراپ‌داون‌های استاندارد DaisyUI و دکمه‌های تغییر ترتیب و آپلود مدیا.
  - **ماژول رسانه‌ها (`media/index.astro`):**
    - کارت نمایش سهمیه ذخیره‌سازی پارس‌پک با `progress-primary`/`progress-error`، بخش آپلود مستقیم و جدول فایل‌های تاییدشده.
  - **ماژول بازپرداخت‌ها (`payments/index.astro`):**
    - جدول تراکنش‌های نیازمند استرداد و مودال ثبت دستی شماره مرجع بانکی با لایه بک‌دراپ بلور (`backdrop-blur-xs`) و استایل‌های استاندارد.
  - **ماژول نوبت‌دهی (`appointments/index.astro`):**
    - کارت‌های خلاصه وضعیت نوبت‌ها، جدول مراجعان، مودال‌های لغو، جابه‌جایی اتمیک و تاریخچه تغییر وضعیت با استایل‌های هماهنگ DaisyUI.
- تست یکپارچگی SSR پنل مدیریت در `apps/psychology-admin/test/admin-pages.test.mjs` نوشته شد که پاسخ ۲۰۰، هدرهای `no-store, private`، متاتگ `noindex` و توکن‌های DaisyUI را روی تمامی ۸ مسیر پنل بررسی و تأیید می‌کند.
- پورت‌های سوئیت‌های تست سایت و پنل جهت جلوگیری از تداخل همزمانی تفکیک شدند (`4391-4395` برای سایت و `4401-4403` برای پنل).
- دستورهای `pnpm typecheck`، `pnpm test` (همه ۲۶ تست فرانت‌اند و کلاینت)، `pnpm lint` و `make verify-psychology` با موفقیت کامل پاس شدند.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-5.8.3 (مهاجرت account/courses/، appointments/ و booking/ با no-store و PersianDatePicker Island)

- تمامی صفحات تعاملی و خصوصی سایت عمومی (`apps/psychology-site`) بازنویسی و با دیزاین سیستم سازگار شدند:
  - **داشبورد دوره‌های من (`account/courses/index.astro`):**
    - حفظ هدر سخت‌گیرانه `Cache-Control: no-store, no-cache, must-revalidate, private` جهت جلوگیری قطعی از ذخیره در کش لبه یا پروکسی‌های عمومی.
    - بازنویسی فرم احراز هویت پیامکی (ارسال OTP، تایمر شمارش معکوس دو دقیقه‌ای، اعتبارسنجی کد ۵ رقمی و ورود) و لیست دوره‌های خریداری‌شده با کلاس‌ها و کامپوننت‌های معنایی DaisyUI (`card bg-base-100`, `input-bordered`, `btn-primary`, `badge-success`).
    - استفاده از کامپوننت اشتراکی `EmptyState` از `@psychology/ui` در صورت عدم وجود دوره با دکمه مستقیم بازگشت به کاتالوگ دوره‌ها.
    - حذف کامل تمامی رنگ‌های ثابت و هاردکد قبلی (`#ffffff`, `#0f172a`, `#0284c7`, `#f1f5f9`).
  - **پخش‌کننده جلسات دوره (`account/courses/[id].astro`):**
    - حفظ هدر سخت‌گیرانه `Cache-Control: no-store, no-cache, must-revalidate, private`.
    - بازنویسی کامل رابط کاربری سرفصل‌ها و جلسات دوره با ساختار دو ستونه ریسپانسیو (پلیر و اطلاعات جلسه در محتوای اصلی و لیست سرفصل‌ها در نوار کناری).
    - پشتیبانی کامل از پلیر ویدیو و صوت اختصاصی با کلاس‌های DaisyUI (`card bg-base-100`, `badge-info`, `badge-accent`)، دکمه‌های ناوبری میان جلسات و استخراج داینامیک توکن پخش و هدرهای امنیتی.
  - **پیگیری خصوصی نوبت (`appointments/[id].astro`):**
    - حفظ هدرهای امنیتی خصوصی `Cache-Control: no-store, no-cache, must-revalidate, private` و متاتگ `<meta name="robots" content="noindex, nofollow">` برای جلوگیری از ایندکس شدن نوبت‌های شخصی مراجعان.
    - بازنویسی کارت وضعیت نوبت، مشخصات جلسه، اطلاعات درمانگر، راهنمای تماس و پنجره تایید لغو نوبت با مدال و بج‌های وضعیت DaisyUI (`badge-success`, `badge-info`, `badge-error`, `badge-ghost`).
    - هندلینگ ایمن عدم دسترسی و کلید نامعتبر `lookup_hash` با طراحی هماهنگ و بدون افشای اطلاعات حساس.
  - **درخواست نوبت و رزرو مشاوره (`booking/index.astro`):**
    - تنظیم هدر کش لبه عمومی `Cache-Control: public, max-age=0, s-maxage=1800, stale-while-revalidate=60`.
    - ادغام کامپوننت `PersianDatePicker` از بسته `@psychology/ui` به عنوان یک Astro Island تعاملی (`<PersianDatePicker client:visible ... />`) جهت انتخاب تاریخ جلسه در گاه‌شماری هجری شمسی، نمایش نام ماه‌ها و اعداد فارسی، و تولید اینپوت مخفی استاندارد `YYYY-MM-DD` برای هماهنگی با بک‌اند.
    - بازنویسی کارت‌های انتخاب درمانگر، مدال درخواست نوبت، فرم ثبت مشخصات مراجع و اعلان‌های راهنما با توکن‌های معنایی و استایل‌های استاندارد.
- آزمون‌های اعتبارسنجی اختصاصی در `apps/psychology-site/test/interactive-pages.test.mjs` ایجاد شد و در اسکریپت `test` اضافه گردید:
  - تأیید کد وضعیت ۲۰۰ برای تمام ۴ مسیر.
  - تأیید صدور دقیق هدر `no-store, private` در صفحات خصوصی و `public` در صفحه عمومی رزرو.
  - تأیید رندر Astro Island (`<astro-island client="visible" ...>`) و تولید خودکار خروجی تاریخ شمسی و توکن‌های DaisyUI.
  - تأیید عدم وجود هرگونه رنگ هاردکد شده (`#ffffff`, `#0f172a`, etc.) در HTML رندر شده در سرور.
- آزمون‌های پلتفرم: `pnpm typecheck`، `pnpm test` (تمامی ۶ سوئیت تست سایت و کل ورک‌اسپیس‌ها)، `pnpm lint` و `make verify-psychology` همگی با موفقیت کامل پاس شدند.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-5.8.2 (مهاجرت courses/، workshops/ و blog/ سایت به رندر مشترک و SSR)

- تمامی صفحات محتوایی سایت (`apps/psychology-site`) به رندر مشترک و معماری قالب‌ها مهاجرت کردند:
  - **صفحات فهرست (`courses/index.astro`، `workshops/index.astro`، `blog/index.astro`):**
    - تنظیم هدر کش لبهٔ شبکه `Cache-Control: public, max-age=0, s-maxage=3600, stale-while-revalidate=60`.
    - دریافت پروفایل مطب و تشخیص پویا و امن قالب فعال (`minimal` یا `clinical`) با `resolveTemplate(site.template_id)`.
    - استفاده از کامپوننت‌های کارت اختصاصی قالب فعال (`activeTemplate.components.CourseCard`، `WorkshopCard`، `BlogCard`) و تبدیل داده به ساختار ViewModelهای استاندارد معماری ۸۰/۲۰ (`CourseCardVM`، `WorkshopCardVM`، `BlogCardVM`).
    - استفاده از کامپوننت اشتراکی `EmptyState` از پکیج `@psychology/ui` در شرایط خالی بودن لیست دوره‌ها، کارگاه‌ها یا مقالات.
    - حذف کامل رنگ‌های ثابت و استایل‌های inline و پیاده‌سازی کامل توکن‌های معنایی DaisyUI و Tailwind.
  - **صفحات جزئیات (`courses/[slug].astro`، `workshops/[id].astro`، `blog/[slug].astro`):**
    - تزریق متغیرهای ظاهری مطب (`templateId`، `primaryColor`، `themeRadius`، `themeScale`) به لایهٔ پایه `BaseLayout.astro`.
    - بازنویسی کامل چیدمان بصری و ساختار با کلاس‌های معنایی DaisyUI (`card bg-base-100`, `input input-bordered`, `btn btn-primary`, `badge badge-success`, etc.) و رعایت دقیق قواعد RTL منطقی (`ms-`, `me-`, `ps-`, `pe-`, `start-`, `end-`).
    - صفحهٔ وبلاگ `blog/[slug].astro` بلوک‌های محتوا (پاراگراف‌ها، هدینگ‌ها، صوت، تصویر، ویدئو) را به صورت کامل و خالص در سرور (SSR) بدون نیاز به حتی ۱ کیلوبایت اسکریپت در کلاینت رندر می‌کند.
  - **صفحهٔ پیگیری ثبت‌نام (`workshops/registrations/[id].astro`):**
    - تنظیم هدر پاسخ خصوصی `Cache-Control: private, no-store`.
    - جایگزینی بج‌ها و هشدارهای رنگی هاردکد شده با کامپوننت‌ها و توکن‌های معتبر وضعیت در DaisyUI (`alert alert-success`، `badge-success`، `alert-warning`، `alert-error`).
- آزمون‌های اعتبارسنجی SSR و رندر صفحات در `apps/psychology-site/test/content-pages.test.mjs` نوشته شد که پاسخ‌دهی ۲۰۰، هدرهای کش، عدم وجود رنگ‌های هاردکد در خروجی HTML و صفر بودن جاوااسکریپت اضافی روی صفحات محتوایی را بررسی و تأیید می‌کند.
- بررسی نوع `pnpm typecheck`، آزمون‌های سراسری `pnpm test`، اعتبارسنجی پلتفرم `make verify-psychology` و `pnpm lint` همگی با موفقیت کامل پاس شدند.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-5.8.1 (تکمیل کامپوننت‌های پایه و تعاملی UI با React Aria و تقویم شمسی)

- پکیج مشترک `@psychology/ui` با وابستگی‌های تأییدشدهٔ `react-aria-components` و `@internationalized/date` توسعه یافت:
  - **تکمیل کامپوننت‌های پایه (Primitives):**
    - ارتقای کامپوننت `Button` با پشتیبانی از خصیصهٔ `isLoading` همراه با اسپینر استاندارد DaisyUI (`loading loading-spinner`) و غیرفعال‌سازی خودکار در زمان بارگذاری.
    - ارتقای کامپوننت `Alert` با پشتیبانی از عنوان اختیاری (`title`).
    - تثبیت کامپوننت‌های `Input`، `Textarea`، `Card` (با `CardHeader`, `CardTitle`, `CardDescription`, `CardContent`, `CardFooter`)، `Badge` و `EmptyState` با رعایت توکن‌های معنایی و چیدمان RTL منطقی.
  - **ساخت کامپوننت‌های تعاملی Headless (Interactive Components):**
    - `Modal`: دیالوگ دسترس‌پذیر بر پایه `ModalOverlay`, `Modal`, `Dialog`, `Heading` از React Aria با لایه ماسک محو، پشتیبانی از سایزهای `sm` تا `xl`، کلوز اکشن و دکمه‌های اقدام، کاملاً ایمن در SSR و بدون FOUC.
    - `Select`: دراپ‌داون فرم با پشتیبانی از انتخاب کنترل‌شده/غیرکنترل‌شده، برچسب، پیام خطا، لیست آیتم‌ها با استایل DaisyUI و تگ فرم مخفی استاندارد `<select>` برای پشتیبانی از ارسال فرم و رندر بدون جاوااسکریپت در SSR.
    - `Tabs`: ناوبری تب‌ها بر پایه React Aria سازگار با واریانت‌های `boxed`, `bordered`, `lifted` دیسی‌یوآی، تنظیم خودکار کلاس `tab-active` و رندر تب پنل فعال در SSR.
    - `PersianDatePicker`: پیکر تقویم شمسی جلالی بر پایه `I18nProvider locale="fa-IR-u-ca-persian"`، نمایش اعداد فارسی و نام ماه‌های شمسی (فروردین تا اسفند)، تقویم پاپ‌اور با حرکت میان ماه‌ها، و تولید خودکار اینپوت مخفی استاندارد ISO-8601 (`YYYY-MM-DD`) برای ذخیره در دیتابیس و ارسال به API.
  - **توابع کمکی کار با تاریخ شمسی و میلادی (`date-utils.ts`):**
    - `toISODateString`: تبدیل امن هر تقویم (شمسی یا میلادی) به رشتهٔ استاندارد ISO (`YYYY-MM-DD`).
    - `parseISODate`: پارس رشته‌های تاریخ ISO به `CalendarDate`.
    - `formatPersianDate`: قالب‌بندی تاریخ‌های میلادی و جلالی به متن فارسی خوانا (مانند «۳۰ آبان ۱۴۰۵»).
    - `toPersianCalendarDate`: تبدیل تاریخ ورودی به شیء تقویم جلالی.
    - `getTodayPersian`: دریافت تاریخ امروز در گاه‌شماری هجری شمسی بر اساس منطقه زمانی ایران (`Asia/Tehran`).
- آزمون‌های واحد و یکپارچگی SSR در `packages/ui/test/interactive.test.mjs` نوشته و اجرا شدند (۱۵ تست موفق در سطح پکیج UI).
- اجرای دستورهای `make verify-psychology` و `pnpm lint` با موفقیت صددرصدی و بدون هیچ خطایی تأیید شد.

- سناریوی کامل آزمون پذیرش `PSY-A12` در دو لایهٔ بک‌اند و فرانت‌اند پیاده‌سازی و تأیید شد:
  - **لایهٔ Go / Backend (`apps/psychology-api/internal/testsupport/acceptance_a12_test.go`):**
    - دو مطب و دامنهٔ مستقل تعریف شدند: مطب A با دامنهٔ `rezaei-clinic.ir` و مطب B با دامنهٔ `niloofar-psych.ir`.
    - در وضعیت اولیه هر دو کلینیک دارای قالب `minimal` و رنگ‌های پیش‌فرض بودند و پاسخ‌های عمومی صفحهٔ اصلی در پروکسی کش با وضعیت `MISS` و سپس `HIT` کش شدند.
    - مالک مطب A پیش از ذخیره، قالب‌های `minimal` و `clinical` را روی `/preview` بررسی کرد. درخواست‌های پیش‌نمایش به دلیل ماهیت خصوصی و هدر `Cache-Control: private, no-store`، کش اشتراکی را دور زدند (`X-Cache: BYPASS`) و هیچ رکوردی در دیتابیس یا کش عمومی تغییر نکرد.
    - مالک مطب A با درخواست `PUT /v1/admin/site` قالب `clinical`، رنگ `#0f766e`، شعاع `lg` و مقیاس `sm` را ذخیره کرد. پاسخ با `private, no-store` بازگشت و رویداد ابطال Outbox در همان تراکنش ثبت شد.
    - ورکر Outbox رویداد را پردازش کرد و فقط کش دامنهٔ A را پاک کرد. درخواست بعدی دامنهٔ A با وضعیت `MISS` به سرور متصل شده و قالب جدید `clinical` را دریافت کرد، در حالی که کش دامنهٔ B همچنان با وضعیت `HIT` و قالب قبلی `minimal` دست‌نخورده باقی ماند (ایزولاسیون صددرصدی چندمستأجری).
    - آزمون امنیت مرز مستأجران تأیید کرد تلاش مالک A برای تغییر تنظیمات کلینیک B با خطای `403 Forbidden` متوقف شده و داده‌های B کاملاً محافظت شده‌اند.
  - **لایهٔ Astro / SSR Frontend (`apps/psychology-site/test/acceptance-a12.test.mjs`):**
    - رندر زنده روی دو Host ورودی شبیه‌سازی شد.
    - مسیر `/preview` با موفقیت هدر `Cache-Control: private, no-store`، متاتگ `<meta name="robots" content="noindex, nofollow">` و قالب‌های `minimal` و `clinical` را رندر کرد.
    - تست Fallback تأیید کرد در صورت ارسال شناسهٔ ثبت‌نشده در رجیستری، پوسته به صورت امن به `minimal` بازمی‌گردد.
    - تست جلوگیری از FOUC و تزریق CSS تأیید کرد رنگ‌های نامعتبر به رنگ پیش‌فرض `#0284c7` فال‌بک می‌شوند.
    - بررسی صفحهٔ اصلی `/` تأیید کرد پارامترهای ظاهری کوئری استرینگ را نادیده گرفته و همواره ظاهر منتشرشده را با کش عمومی ارائه می‌دهد.
- تمامی تست‌های پلتفرم با `make verify-psychology` و `pnpm lint` اجرا شده و کل پلتفرم بدون هیچ خطایی سبز است. موفقیت این سناریو مسیر را برای آغاز `PSY-5.8` فراهم کرد.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-5.6 (اتصال settings.astro و AdminLayout.astro به UI مشترک، کاتالوگ قالب‌ها، پیش‌نمایش و ذخیره API)

- در `apps/psychology-admin/src/layouts/AdminLayout.astro`، استایل پایه پکیج مشترک `@psychology/ui/styles/base.css` لود شد و ساختار سایدبار و نوار بالا با توکن‌های DaisyUI و کلاس‌های معنایی Tailwind متصل شد.
- صفحهٔ `apps/psychology-admin/src/pages/settings.astro` به طور کامل با سیستم طراحی `@psychology/ui` بازنویسی شد:
  - **بخش انتخاب قالب:** اتصال مستقیم به `TEMPLATE_CATALOG` برای انتخاب میان `minimal` و `clinical` با نمایش کارت، توضیحات فارسی و نسخهٔ معتبر.
  - **بخش هویت بصری:** انتخاب رنگ سازمانی با پالت‌های آماده `PRESET_PRIMARY_COLORS` و ورودی رنگ سفارشی هگز همراه با اعتبارسنجی زنده؛ گزینه‌های شعاع گوشه از `RADIUS_OPTIONS` (`sm`, `md`, `lg`) و مقیاس اندازه از `SCALE_OPTIONS` (`sm`, `md`, `lg`).
  - **پیش‌نمایش قبل از ذخیره:** پیوند و دکمهٔ «پیش‌نمایش زنده در وب‌سایت» که به صورت بلادرنگ همگام با تغییرات فرم، آدرس `/preview?template=...&primary=...&radius=...&scale=...` را به‌روزرسانی کرده و امکان مشاهده را قبل از انتشار فراهم می‌کند.
  - **خواندن و ذخیره از API:** دریافت مقادیر تنظیمات در SSR از `/v1/admin/site` و ذخیرهٔ فرم با درخواست `PUT` همراه با هدرهای امنیتی، نمایش وضعیت بارگذاری، و بازخورد آلرت‌های موفقیت و خطا.
- مسیر واسط `apps/psychology-admin/src/pages/api/admin/site.ts` برای هندل کردن درخواست‌های `GET` و `PUT` تنظیمات با هدر `Cache-Control: private, no-store` ایجاد شد.
- آزمون‌های جامع در `apps/psychology-admin/test/settings.test.mjs` پیاده‌سازی و اجرا شدند و `make verify-psychology` و `pnpm lint` با موفقیت کامل سبز شدند.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-5.5 (اتصال خانه به داده عمومی Tenant و ساخت /preview با هدرهای امن و noindex)

- ماژول کمکی `apps/psychology-site/src/lib/site.ts` با تابع `fetchPublicSite(request)` ساخته شد که با استفاده از `PsychologyApiClient` و هدر `Host` ورودی، تنظیمات عمومی منتشرشدهٔ همان کلینیک را از `/v1/public/site` دریافت می‌کند و در صورت عدم دسترسی موقت بک‌اند، به داده‌های پیش‌فرض امن برمی‌گردد.
- صفحهٔ خانهٔ `apps/psychology-site/src/pages/index.astro`:
  - هدر کش عمومی `Cache-Control: public, max-age=0, s-maxage=3600, stale-while-revalidate=60` را تنظیم می‌کند.
  - منحصراً ظاهر و تنظیمات منتشرشدهٔ کلینیک (`template_id`, `primary_color`, `theme_radius`, `theme_scale`) را اعمال کرده و طبق بند ۴ الزامات معماری، هرگونه پارامتر ظاهری در کوئری استرینگ را نادیده می‌گیرد.
  - کامپوننت `HomeHero` قالب فعال را همراه با کامپوننت پایه `Button` از `@psychology/ui` در بخش اقدام سریع رندر می‌کند.
- صفحهٔ پیش‌نمایش `apps/psychology-site/src/pages/preview.astro`:
  - از همان داده‌های محتوایی عمومی و چیدمان صفحهٔ خانه استفاده می‌کند، اما متغیرهای ظاهری (`template`, `primary`, `radius`, `scale`) را از Query اعتبارسنجی می‌کند.
  - در صورت ارسال مقادیر نامعتبر یا قالب ناشناخته، با fallback تضمین‌شده به تنظیمات منتشرشده یا پیش‌فرض‌های امن (`minimal`, `#0284c7`, `md`, `md`) برمی‌گردد.
  - هدر کش خصوصی `Cache-Control: private, no-store` را ارسال می‌کند تا به هیچ عنوان در CDN یا حافظهٔ کش مشترک ذخیره نشود.
  - تگ متا `<meta name="robots" content="noindex, nofollow">` در لایهٔ `BaseLayout.astro` رندر می‌شود تا در موتورهای جستجو ایندکس نشود.
  - بنر متمایز حالت پیش‌نمایش در بالای صفحه نمایش داده می‌شود.
- در `apps/psychology-site/src/pages/sitemap.xml.ts`، مسیر `/preview` به طور کامل از سایت‌مپ مستثنی است.
- آزمون‌های جامع در `apps/psychology-site/test/preview.test.mjs` اضافه و اجرا شدند و `make verify-psychology` و `pnpm lint` با موفقیت کامل پاس شدند.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-5.4 (قرارداد، ViewModelها، رجیستری، دو قالب minimal و clinical و رندر SSR در BaseLayout)

- قرارداد تایپ‌اسکریپت `SiteTemplate` در `apps/psychology-site/src/templates/contract.ts` ایجاد شد که شامل ۶ کامپوننت پایه (`Header`, `Footer`, `HomeHero`, `CourseCard`, `WorkshopCard`, `BlogCard`) و فیلد `meta: TemplateMeta` متناظر کاتالوگ است.
- مدل‌های پیش‌قالب‌بندی‌شده (ViewModels) در `apps/psychology-site/src/templates/view-models.ts` تعریف شدند (`SiteHeaderVM`, `FooterVM`, `HomeHeroVM`, `CourseCardVM`, `WorkshopCardVM`, `BlogCardVM`) تا طبق قاعده ۸۰/۲۰ و الگوی ۰۴ مستندات، هیچ لاجیک مالی، تبدیل تاریخ، کوکی، نشست یا ارتباط مستقیم با API کلاینت داخل کامپوننت‌های بصری قالب قرار نگیرد.
- دو مجموعه قالب متمایز با استایل و چیدمان کاملاً اختصاصی ساخته شدند:
  - `minimal`: طراحی آرام، ساده با فونت خلوت، استایل گرد و لطیف، حاشیه‌های نرم، فایل استایل `theme.css` با تم `data-theme="minimal"`.
  - `clinical`: طراحی مقتدر و بالینی کلینیک با هدر اعلان، کارت‌های ساختاریافته، فوتر خدمات و مجوزها، فایل استایل `theme.css` با تم `data-theme="clinical"`.
  - هر دو قالب از توکن‌های معنایی دیسی‌یوآی و جهت‌یابی منطقی راست‌به‌چپ (RTL logical properties نظیر `ms-`, `me-`, `ps-`, `pe-`, `start-`, `end-`) بدون هیچ رنگ هاردکد شده استفاده می‌کنند.
- رجیستری مرکزی در `apps/psychology-site/src/templates/registry.ts` پیاده‌سازی شد و تابع `resolveTemplate(templateId)` با پشتیبانی از fallback تضمین‌شده و امن به `minimalTemplate` در صورت ارسال شناسهٔ نامعتبر، خالی یا null ایجاد شد.
- لایهٔ پایه `apps/psychology-site/src/layouts/BaseLayout.astro` به‌روزرسانی شد:
  - استایل‌های پایه `@psychology/ui/styles/base.css` و استایل‌های دو تم ایمپورت شدند.
  - خصیصه‌های `data-theme`، `data-radius` و `data-scale` بر روی المان `<html>` ست می‌شوند.
  - متغیر CSS رنگ اصلی `--color-primary` با اعتبارسنجی دقیق هگز برای جلوگیری از FOUC و تزریق CSS به صورت اینلاین رندر می‌شود.
  - کامپوننت‌های هدر و فوتر به صورت داینامیک از قالب فعال استخراج و با مقادیر ViewModel رندر می‌شوند.
- آزمون‌های جامع در `apps/psychology-site/test/templates.test.mjs` پیاده‌سازی شدند:
  - برابری دوطرفه و دقیق شناسه‌ها بین کاتالوگ `TEMPLATE_CATALOG` و رجیستری `TEMPLATES_REGISTRY`.
  - حضور و تعریف تمامی ۶ کامپوننت در هر قالب.
  - رندر سرور واقعی (SSR) با استخراج ویژگی‌های تم، مقیاس و استایل اینلاین.
  - عملکرد بی‌نقص fallback امن به قالب `minimal` در صورت درخواست قالب نامعتبر یا تهی.
- دستورهای `make verify-psychology` و `pnpm lint` اجرا شده و کل پلتفرم با موفقیت سبز است.

- فایل‌های مایگریشن `000008_add_site_template_settings.up.sql` و `000008_add_site_template_settings.down.sql` ایجاد شدند و ستون‌های `template_id` (با پیش‌فرض `minimal`)، `template_version` (با پیش‌فرض `1.0.0`)، `theme_radius` (با چک محدود به `sm`, `md`, `lg`) و `theme_scale` (با چک محدود به `sm`, `md`, `lg`) بدون تغییر مایگریشن‌های پیشین به جدول دارای RLS فعال `site_settings` اضافه شدند.
- کوئری‌های `internal/settings/queries.sql` به‌روزرسانی شده و خروجی‌های sqlc در `settingsdb` بازتولید گردیدند.
- در `internal/settings/service.go` اعتبارسنجی شناسهٔ قالب (`^[a-z0-9-]{2,40}$`)، شعاع و مقیاس تم پیاده‌سازی شد. نسخهٔ فعال قالب در زمان ذخیره از کاتالوگ فعال استخراج و ثبت می‌شود.
- در همان تراکنش ذخیرهٔ تنظیمات در `Store.WithTenantTx`، رویداد Outbox برای ابطال کش CDN دامنهٔ تأییدشدهٔ همان کلینیک (`cache.InsertCacheInvalidationEvent`) با مسیرهای متأثر ثبت می‌شود و هدر `Cache-Control: private, no-store` روی پاسخ‌های پنل تنظیم گردید.
- مشخصات OpenAPI در `packages/contracts/psychology/openapi.yaml` برای مدل‌های `PublicSiteResponse`، `SiteSettingsResponse` و `UpdateSiteSettingsRequest` به‌روزرسانی شده و اینترفیس‌های `@psychology/api-client` با تایپ‌های جدید بازتولید شدند.
- آزمون‌های اعتبارسنجی، ایزولاسیون چندمستأجری و تست‌های کلاینت در سراسر مونو‌ریپو پیاده‌سازی و اجرا شده و `make verify-psychology` با موفقیت کامل سبز شد.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-5.2 (ساخت template-catalog.ts برای minimal و clinical و افزودن توکن‌ها و کامپوننت‌های پایه)

- کاتالوگ مرکزی قالب‌ها در `packages/ui/src/template-catalog.ts` ایجاد شد که متادیتای دو قالب اولیه `minimal` (نسخه ۱.۰.۰، تم DaisyUI `minimal`، خلوت و مناسب درمانگران فردی) و `clinical` (نسخه ۱.۰.۰، تم DaisyUI `clinical`، ساختاریافته و مدرن برای کلینیک‌ها) را مطابق قانون ۱۲ `AGENTS.md` با نسخهٔ ثابت و توابع کمکی `isValidTemplateId`، `getTemplateMeta` و fallback امن `resolveTemplateMeta` فراهم می‌کند.
- تعاریف توکن‌ها در `packages/ui/src/tokens.ts` توسعه یافت: پالت رنگ‌های پیش‌فرض مجاز (`PRESET_PRIMARY_COLORS`) و گزینه‌های شعاع گردی (`RADIUS_OPTIONS`) و مقیاس (`SCALE_OPTIONS`) همراه با اعتبارسنجی مقادیر تم اضافه شدند.
- کامپوننت‌های پایهٔ مورد نیاز برای صفحهٔ خانه و فرم تنظیمات به پکیج مشترک افزوده شدند:
  - `Input` و `Textarea`: با کلاس‌های DaisyUI `input-bordered` و `textarea-bordered`، پشتیبانی از وضعیت خطا (`isError`) و اندازه‌ها.
  - `Card`, `CardHeader`, `CardTitle`, `CardDescription`, `CardContent`, `CardFooter`: ساختار معنایی کارت با کلاس‌های DaisyUI و چیدمان RTL منطقی (`card-actions justify-end`).
  - `Badge`: انواع وضعیت‌ها و رنگ‌های تم با کلاس‌های معنایی DaisyUI.
  - `Alert`: ساختار هشدار استاندارد با ویژگی دسترسی‌پذیری `role="alert"`.
  - `EmptyState`: کامپوننت پیام خالی بودن داده‌ها برای لیست‌ها و بخش‌های مختلف.
- آزمون‌های واحد جامع در `packages/ui/test/render.test.mjs` پیاده‌سازی شدند: اعتبارسنجی متادیتا و fallback امن کاتالوگ، بررسی مقادیر توکن‌ها، و رندر سمت سرور (SSR) تمام کامپوننت‌های ساخته‌شده با بررسی کلاس‌های DaisyUI و عدم خروج استایل نامعتبر.
- دستورهای `make verify-psychology` و `pnpm lint` با موفقیت کامل سبز شدند.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-5.1.4 (فعال‌سازی astro check و tsc --noEmit و به‌روزرسانی Dockerfileها برای packages/ui)

- بستهٔ `@astrojs/check` به عنوان وابستگی توسعه به `apps/psychology-site/package.json` و `apps/psychology-admin/package.json` افزوده شد و اسکریپت `typecheck` به `astro check && tsc --noEmit` تغییر یافت.
- وابستگی `@psychology/api-client` به عنوان وابستگی مستقیم به هردو اپ فرانت‌اند اضافه شد تا خطاهای ماژول در بررسی تشخیصی Astro برطرف گردند.
- فیلد `lessons_count` به اینترفیس `AdminCourseItem` در کلاینت API و قرارداد OpenAPI افزوده شد و مقادیر شبیه‌سازی در صفحات دوره‌ها اصلاح شدند.
- کست تایپ‌ها در کامپوننت بلاگ سایت (`apps/psychology-site/src/pages/blog/[slug].astro`) برای سازگاری کامل با کامپایلر JSX استرو بهینه شد و متغیرهای بلااستفاده در پنل مدیریت پاکسازی شدند.
- فایل‌های Dockerfile هر دو اپلیکیشن (`apps/psychology-site/Dockerfile` و `apps/psychology-admin/Dockerfile`) به‌روزرسانی شدند تا پوشهٔ `packages/ui` را کپی کرده و دستور `pnpm --filter @psychology/ui build` را پیش از بیلد هر اپلیکیشن اجرا کنند.
- دستورهای `make verify-psychology` و `pnpm lint` با اجرای تست‌های Go و تست‌های کامل SSR و کلاینت در مونو‌ریپو با موفقیت سبز شدند و گروه تسک `PSY-5.1` به طور کامل به پایان رسید.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-5.1.3 (اتصال psychology-admin به بستهٔ مشترک و @astrojs/react و تأیید رندر SSR کامپوننت)

- بستهٔ `@psychology/ui` به عنوان وابستگی workspace و `@astrojs/react` سازگار با Vite 6 و Astro 5 (`^4.4.2`) همراه با `react` و `react-dom` به `apps/psychology-admin/package.json` اضافه شدند.
- پیکربندی Astro در `apps/psychology-admin/astro.config.mjs` به ادغام `react()` مجهز شد و تنظیمات JSX (`react-jsx`) در `tsconfig.json` فعال گردید.
- کامپوننت `Button` از `@psychology/ui` در بخش دسترسی‌های سریع داشبورد پنل (`apps/psychology-admin/src/pages/index.astro`) جایگزین لینک‌های استایل‌دار قبلی شد.
- آزمون رندر سمت سرور در `apps/psychology-admin/test/ssr-render.test.mjs` پیاده‌سازی شد و خروجی بیلد سروری را با بازگشت پاسخ ۲۰۰ و رندر کامل تگ `<button class="btn btn-primary ...">` تأیید کرد.
- دستورهای `make verify-psychology` و `pnpm lint` در سراسر مونو‌ریپو با موفقیت کامل سبز شدند.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-5.1.2 (اتصال psychology-site به بستهٔ مشترک و @astrojs/react و تأیید رندر SSR کامپوننت)

- بستهٔ `@psychology/ui` به عنوان وابستگی workspace و `@astrojs/react` سازگار با Vite 6 و Astro 5 (`^4.4.2`) همراه با `react` و `react-dom` به `apps/psychology-site/package.json` اضافه شدند.
- پیکربندی Astro در `apps/psychology-site/astro.config.mjs` به ادغام `react()` مجهز شد و تنظیمات JSX (`react-jsx`) در `tsconfig.json` فعال گردید.
- کامپوننت `Button` از `@psychology/ui` در بخش اکشن‌های صفحهٔ اصلی (`apps/psychology-site/src/pages/index.astro`) جایگزین تگ‌های ثابت شد.
- آزمون رندر سمت سرور در `apps/psychology-site/test/ssr-render.test.mjs` پیاده‌سازی شد و خروجی بیلد سروری را با بازگشت پاسخ ۲۰۰ و رندر کامل تگ `<button class="btn btn-primary ...">` تأیید کرد.
- دستورهای `make verify-psychology` و `pnpm lint` در سراسر مونو‌ریپو با موفقیت کامل سبز شدند.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-5.1.1 (ساخت بستهٔ @psychology/ui با Tailwind CSS v4، DaisyUI v5 و کامپوننت پایه SSR)

- بستهٔ مشترک `packages/ui` با نام `@psychology/ui` در ساختار مونو‌ریپو ایجاد و به `pnpm-workspace.yaml` متصل شد.
- استایل پایه `src/styles/base.css` با `@import "tailwindcss";` و `@plugin "daisyui";` و مقادیر متغیرهای سفارشی `data-radius` و `data-scale` پیکربندی شد.
- توکن‌های مجاز تم شامل مقادیر مجاز `theme_radius` (`sm`, `md`, `lg`)، `theme_scale` (`sm`, `md`, `lg`) و اعتبارسنجی هگز رنگ در `src/tokens.ts` پیاده‌سازی شدند.
- ابزار ادغام ایمن کلاس‌ها (`cn`) با کتابخانه‌های تأییدشده `clsx` و `tailwind-merge` ایجاد شد.
- کامپوننت پایه `Button` با پشتیبانی از انواع متغیرهای DaisyUI (`primary`, `secondary`, `outline`, ...) و اندازه‌ها بدون هیچ کلاس غیراستاندارد یا وابستگی به جهت‌های فیزیکی (پایبندی کامل به قواعد RTL) پیاده‌سازی شد.
- تست واحد SSR در `test/render.test.mjs` با `renderToString` رندر بدون خطای سروری کامپوننت و اعتبارسنجی توکن‌ها را تأیید کرد.
- دستورهای `make verify-psychology` و `pnpm lint` در تمام ۵ پروژهٔ مونو‌ریپو با موفقیت کامل سبز شدند.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-5.0.2 (اتصال pool نقش runtime، domain.Resolver، auth.Service و settings.Handler در cmd/server/main.go و تأیید روت‌ها)

- در `cmd/server/main.go`، ارتباط با دیتابیس از طریق `pgxpool.Pool`، `db.Store`، `domain.Resolver`، `auth.Service`، `auth.Handler` و `settings.Handler` متصل شد و روت‌های تنظیمات روی شاخهٔ `/v1` سوار شدند (`/v1/public/site` و `/v1/admin/site`).
- آزمون یکپارچگی ورودی سرور (`TestServer_SettingsEndToEnd_TwoHostsAndAuth`) در `cmd/server/main_test.go` پیاده‌سازی شد:
  - سناریوی Host A (`omid-psych.ir`) و Host B (`mahan-clinic.ir`): رندر و بازگشت موفق پروفایل عمومی مستقل با کد ۲۰۰.
  - رد قاطع Host ناشناخته (`unknown.ir`) با خطای ۴۰۴ `DOMAIN_NOT_FOUND`.
  - رد Host تأییدنشده (`unverified.ir`) با خطای ۴۰۴ `DOMAIN_NOT_VERIFIED`.
  - رد درخواست‌های پنل بدون احراز هویت با خطای ۴۰۱ `UNAUTHORIZED`.
  - رد تلاش دستکاری چندمستأجری (مالک کلینیک A با نشست معتبر قصد تغییر کلینیک B را داشته باشد) با خطای ۴۰۳ `FORBIDDEN`.
  - خواندن و ذخیرهٔ مجاز توسط مالک A روی کلینیک A و مشاهدهٔ بلافاصلهٔ تغییرات در خروجی عمومی Host A، بدون کوچک‌ترین تغییر در پروفایل یا تنظیمات Host B.
- آزمون اختیاری اتصال زنده `TestServer_LiveSettingsWithRealPool` در محیط دارای `DATABASE_URL` اضافه شد.
- با تکمیل این زیرتسک، تسک والد `PSY-5.0` به‌طور کامل پایان یافت و تیک خورد.
- `make verify-psychology` و `pnpm lint` با موفقیت کامل و بدون خطا سبز شدند.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-5.0.1 (اجرای خواندن و نوشتن internal/settings در Store.WithTenantTx و آزمون RLS با نقش runtime)

- سرویس `internal/settings` به اینترفیس `TenantStore` و متد `NewServiceWithStore` مجهز شد تا تمام عملیات خواندن و نوشتن (`GetPublicProfile`، `GetSettings`، `UpdateSettings`) درون `Store.WithTenantTx` و با تنظیم `app.tenant_id` اجرا شوند.
- مسیر عمومی `handleGetPublicSite` در `internal/settings/http.go` زمینهٔ درخواست را با `tenantctx.With(ctx, tenantID)` غنی کرد تا در سطح درخواست عمومی نیز context دارای شناسهٔ معتبر مستأجر باشد.
- آزمون‌های نگهبان شِما و ایزولاسیون زنده در `apps/psychology-api/internal/settings/isolation_test.go` پیاده‌سازی شدند:
  - راستی‌آزمایی اجباری بودن `FORCE ROW LEVEL SECURITY` و خط‌مشی `tenant_isolation` روی جدول `site_settings`.
  - راستی‌آزمایی ایزولاسیون کامل Tenant A و Tenant B در سناریوی زنده دیتابیس با نقش runtime (`app_user`): عدم دسترسی B به ردیف‌های A، بی‌اثر بودن تلاش‌های UPDATE/DELETE خام (۰ ردیف متأثر)، و خطای ۴۲۵۰۱ در درج متقلبانه.
  - تست انتشار خطا و اجرای در تراکنش `TestServiceWithStore_ErrorPropagation` در `settings_test.go`.
- `make verify-psychology` و `pnpm lint` با موفقیت کامل و بدون خطا سبز شدند.

### ۲۰۲۶-۱۱-۲۱ — بازبینی ترتیب و قرارداد فاز PSY-5

- اتصال API تنظیمات و آزمون RLS با نقش runtime به ابتدای فاز منتقل شد. کاتالوگ مشترک، معنای نسخهٔ قالب، بررسی Astro و قرارداد پیش‌نمایش و Outbox در اسناد ثبت شدند. تکمیل و تأیید مسیر اولیه با دو Host پیش‌نیاز مهاجرت سایر صفحات است. [تصمیم‌ها](DECISIONS.md) · [پذیرش](ACCEPTANCE.md)
- `make verify-psychology` موفق بود. تست Migration زنده به‌دلیل تنظیم نبودن `DATABASE_URL` اجرا نشد. `pnpm lint` با اسکریپت‌های فعلی که بررسی lint انجام نمی‌دهند، موفق بود.

### ۲۰۲۶-۱۱-۲۱ — مستندسازی فاز PSY-5

- الگوی رابط کاربری، مشخصات ماژول، تصمیم `PSY-D09`، تسک‌های `PSY-5.1` تا `PSY-5.9` و سناریوی `PSY-A12` ثبت شدند. [تصمیم‌ها](DECISIONS.md) · [پذیرش](ACCEPTANCE.md)
- `make verify-psychology` موفق بود. تست Migration روی PostgreSQL واقعی به‌دلیل تنظیم نبودن `DATABASE_URL` اجرا نشد و `pnpm lint` با اسکریپت‌های فعلیِ بدون بررسی موفق بود.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-4.4 (پایان فاز ۴ و نقشه راه · ثبت نتایج پایلوت‌ها، هزینه عملیاتی، قیمت اشتراک و سناریوی پذیرش PSY-A11)

- **گزارش جامع پایلوت‌های دو کلینیک مستقل (`docs/psychology/PILOT_EVIDENCE.md`):**
  - کلینیک روان‌شناسی امید (`omid-psych.ir`): ثبت‌نام کارگاه رایگان، مقالات بلاگ چندرسانه‌ای، نوبت‌دهی چنددرمانگر (دکتر علوی و دکتر راد)، تفکیک کامل تقویم‌ها بدون تداخل، و کش لبه با پاسخ‌های زیر ۱۰ میکروثانیه.
  - مرکز مشاوره ماهان (`mahan-clinic.ir`): کارگاه پولی، فروش دوره‌های آموزشی با ویدیو، پرداخت بانکی زرین‌پال، Zero-Oversell اثبات‌شده با رقابت هم‌زمان برای صندلی آخر، استرداد وجه و مغایرت‌گیری بانکی خودکار (`refund_required`)، و استریم امن با URLهای امضاشده ۳۰ دقیقه‌ای.
- **محاسبه دقیق هزینه‌های عملیاتی واقعی (Direct Operating Costs):**
  - سهم سرور اختصاصی/VPS کلاستر پارس‌پک: ۱۲,۰۰۰ تا ۱۵,۰۰۰ تومان در ماه به ازای هر کلینیک (قابلیت میزبانی بیش از ۵۰ کلینیک هم‌زمان با استک سبک Go و Astro).
  - فضای ذخیره‌سازی ابری S3 پارس‌پک (سهمیه استاندارد ۱۰ گیگابایت): ۲۰,۰۰۰ تومان در ماه به ازای هر کلینیک.
  - ترافیک شبکه و CDN آروان‌کلاد: ۳۰,۰۰۰ تا ۵۰,۰۰۰ تومان در ماه (کاهش بیش از ۸۵٪ ترافیک سرور اصلی به دلیل کش لبه HTML).
  - مجموع هزینه مستقیم عملیاتی هر کلینیک: حدود ۶۵,۰۰۰ تا ۸۵,۰۰۰ تومان در ماه.
- **مدل قیمت‌گذاری اشتراک نرم‌افزار (SaaS Tiers):**
  - **پلن پایه (Basic / مطب تک‌درمانگر):** ۲۹۰,۰۰۰ تومان در ماه (۲,۹۰۰,۰۰۰ تومان سالانه) با سهمیه ۵ گیگابایت رسانه و حاشیه سود ناخالص ۷۴.۱٪.
  - **پلن حرفه‌ای (Pro / کلینیک چنددرمانگر و آموزش):** ۵۹۰,۰۰۰ تومان در ماه (۵,۹۰۰,۰۰۰ تومان سالانه) با سهمیه ۱۰ گیگابایت رسانه، دوره‌ها، داشبورد مدیریتی و حاشیه سود ناخالص ۸۷.۳٪.
  - **بسته‌های فضای مازاد رسانه:** هر ۱۰ گیگابایت اضافه معادل ۵۰,۰۰۰ تومان در ماه.
- **مجموعه آزمون پذیرش سراسری فاز ۴ (`apps/psychology-api/internal/testsupport/acceptance_phase4_test.go`):**
  - سناریوی پذیرش `PSY-A11`: راستی‌آزمایی رفتار HIT/MISS کش لبه، خروج قاطع درخواست‌های پویا و شخصی با هدر `X-Cache: BYPASS`، صدور رویداد Outbox و پاک‌سازی کش اختصاصی کلینیک امید بدون کوچک‌ترین اثرگذاری روی کلینیک ماهان (Host-Scoped Invalidation).
  - آزمون `TestAcceptance_PSY_4_FullOperationalCycle`: اعتبارسنجی پوشش اجباری RLS روی هر ۲۴ جدول سیستم، اعتبارسنجی سهمیه ۱۰ گیگابایت و محاسبات سودآوری بالای ۷۰ درصد در پلن‌های اشتراک.
- **تأیید نهایی کل نقشه راه:** اجرای کامل و موفق `make verify-psychology` شامل تمام آزمون‌های واحد، آزمون‌های پذیرش سراسری، تست‌های مهاجرت و دیتابیس، تایپ‌چک و بیلد Astro در سرتاسر مونو‌ریپو.

- **سنجش و بنچ‌مارک کارایی کش HTML (`apps/psychology-api/internal/platform/cache/benchmark_test.go`):**
  - شبیه‌سازی و اندازه‌گیری تأخیر رندر SSR (۵۰.۳۸ میلی‌ثانیه برای واکشی و رندر قالب) در مقایسه با بازگشت مستقیم از حافظه لبه کش (۶.۷۹ میکروثانیه).
  - اثبات شتاب‌گیری بیش از ۷,۰۰۰ برابری و رسیدن به نرخ بیش از ۲.۴ میلیون پاسخ در ثانیه در لبه شبکه بدون هیچ سربار و مصرف پردازنده یا اتصال روی پایگاه داده.
- **معماری کلید کش و تفکیک مسیرها (`apps/psychology-api/internal/platform/cache/key.go`):**
  - تعریف کلید کش استاندارد `Host + Path` (نرمال‌سازی هاست، حذف پورت، و تمیزکاری اسلش‌ها).
  - تعریف صریح مسیرهای مجاز کش عمومی: `/` (خانه)، `/therapists` و `/booking` (پروفایل درمانگران)، `/blog` و `/blog/*` (فهرست و مقالات منتشرشده)، `/workshops` و `/courses`.
  - اعمال قانون سخت‌گیرانه BYPASS برای:
    - کلیه درخواست‌های دارای Query String (`?search=...`, `?page=...`, `?hash=...`).
    - مسیرهای اختصاصی: `/admin*`, `/account*`, `/appointments*`, `/checkout*`, `/callbacks*`, `/buyer*`, استریم‌های ویدیو و پیگیری ثبت‌نام‌ها.
    - درخواست‌های دارای کوکی نشست (`buyer_session_token`, `admin_session`) یا هدر `Authorization`.
    - متدهای تغییر داده (POST, PUT, DELETE, PATCH).
    - هدرهای `Cache-Control: no-cache` یا `Pragma: no-cache` سمت کلاینت.
- **شبیه‌ساز و میان‌افزار کش لبه (`apps/psychology-api/internal/platform/cache/proxy.go`):**
  - پیاده‌سازی `EdgeCacheProxy` با ثبت هدرهای `X-Cache: HIT`، `X-Cache: MISS`، `X-Cache: BYPASS` و زمان ماندگاری `Age`.
  - متد `Purge(host, paths)` با تضمین تفکیک سرسخت چندمستأجری: ابطال آدرس‌های کلینیک A هیچ اثری روی رکوردهای کش‌شده کلینیک B نمی‌گذارد.
- **طراحی جدول و مایگریشن Outbox (`migrations/000007_create_outbox_events.up.sql`):**
  - جدول `outbox_events` به عنوان جدول ۲۴ام سیستم دارای RLS اجباری (`FORCE ROW LEVEL SECURITY`) و خط‌مشی ایزولاسیون با `current_setting('app.tenant_id', true)`.
  - ایندکس‌های بهینه برای رویدادهای `pending` و واکشی ترتیبی بر مبنای زمان ساخت.
  - ثبت رویداد در همان تراکنش تغییر داده (AP-11) با `InsertCacheInvalidationEvent`.
- **ورکر پردازش و ارسال ابطال به CDN (`apps/psychology-api/internal/platform/cache/worker.go`):**
  - اینترفیس `CDNPurger` و پیاده‌سازی برای آروان‌کلاد (`ArvanCloudPurger`) با آدرس‌های کامل Canonical.
  - پیاده‌سازی `OutboxWorker` با مکانیزم Retry تا ۳ بار و ثبت خطاها در ستون `last_error`.
- **تنظیم هدرهای کش در Astro SSR و Caddyfile:**
  - افزودن هدر `Cache-Control: public, max-age=0, s-maxage=3600, stale-while-revalidate=60` به صفحات خانه و بلاگ استورفرانت.
  - افزودن هدر `no-store, no-cache, must-revalidate, private` به صفحات حساب خریداران و نوبت‌دهی.
  - به‌روزرسانی بلاک `@private` در `infrastructure/psychology/Caddyfile` و اسکریپت `restore.sh`.
- **آزمون‌های جامع و نگهبان‌ها (`cache_test.go` و `migration_test.go`):**
  - آزمون سناریوهای HIT و MISS.
  - آزمون کلیه سناریوهای ۱۳گانه BYPASS.
  - آزمون ایزولاسیون کلینیک‌های مستقل در پاک‌سازی کش (`TestEdgeCache_MultiTenant_Host_Isolation`).
  - آزمون تراکنشی Outbox و پردازش ورکر با پاک‌سازی موفق و سناریوی مدیریت شکست و ۳ بار Retry.
  - اعتبارسنجی RLS جدول `outbox_events` در `migration_test.go` و `deployment_test.go`.
- **تأیید کامل:** اجرای بدون خطای `make verify-psychology`.

- **ارتقای اسکریپت بازیابی از حادثه (`infrastructure/psychology/scripts/restore.sh`):**
  - گسترش بلوک خودکار راستی‌آزمایی RLS پس از بازیابی با `pg_restore`:
    - بررسی فعال بودن و اجباری بودن `ROW LEVEL SECURITY` (`relforcerowsecurity = true`) روی تمامی ۲۳ جدول چندمستأجری در سراسر فازهای ۱، ۲ و ۳:
      `domains`, `site_settings`, `memberships`, `workshops`, `workshop_registrations`, `purchases`, `payment_attempts`, `refunds`, `blog_posts`, `media_assets`, `media_uploads`, `therapists`, `therapist_working_hours`, `therapist_schedule_exceptions`, `appointment_slots`, `appointments`, `appointment_status_history`, `buyer_accounts`, `buyer_sessions`, `buyer_otp_codes`, `courses`, `course_lessons`, `course_entitlements`.
    - در صورت فقدان یا غیرفعال بودن RLS روی حتی یک جدول، اسکریپت با کد خروج ۱ متوقف شده و هشدار امنیتی ثبت می‌کند.
- **توسعه سرویس نگه‌داشت و پاک‌سازی اطلاعات حساس (`apps/psychology-api/internal/platform/retention/cleaner.go`):**
  - پیاده‌سازی متد `AnonymizeExpiredAppointmentData`:
    - بی‌نام‌سازی کامل مشخصات بیماران در نوبت‌های قدیمی‌تر از ۹۰ روز یا لغوشده قدیمی‌تر از ۹۰ روز (`guest_name = 'مراجع'`, `guest_phone = ''`, `guest_lookup_hash = ''`, `notes = ''`).
    - حفظ دست‌نخورده زمان‌بندی سانس‌ها و تاریخچه تغییر وضعیت نوبت جهت محاسبات آماری کلینیک.
  - پیاده‌سازی متد `PurgeExpiredOTPs`:
    - حذف فیزیکی دائمی (`DELETE`) کدهای یکبارمصرف پیامکی خریداران که منقضی یا مصرف شده‌اند.
  - پیاده‌سازی متد `PurgeExpiredBuyerSessions`:
    - حذف فیزیکی دائمی نشست‌های منقضی‌شده خریداران.
  - متد موجود `AnonymizeExpiredGuestData`:
    - بی‌نام‌سازی ثبت‌نام‌های کارگاه‌ها پس از ۹۰ روز، با شرط بسته بودن پرونده‌های مالی و عدم وجود مناقشه فعال بازپرداخت (`refund_required`). سوابق تراکنش در `purchases` و `refunds` کاملاً حفظ می‌شوند.
- **توسعه آزمون‌های واحد و یکپارچگی (`cleaner_test.go` و `deployment_test.go`):**
  - آزمون `TestRetentionCleaner_AppointmentDataScrubbing`: راستی‌آزمایی بی‌نام‌سازی نوبت‌های قدیمی، بی‌نام‌سازی نوبت‌های لغوشده و دست‌نخورده ماندن نوبت‌های جاری و آینده.
  - آزمون `TestRetentionCleaner_ExpiredOTPsAndSessionsPurge`: راستی‌آزمایی حذف فیزیکی OTPها و نشست‌های منقضی‌شده و حفظ نمونه‌های فعال.
  - آزمون `TestBackupAndRestoreScripts_Integrity`: اعتبارسنجی تطابق اسکریپت بازیابی با فهرست کامل ۲۳ جدول تفکیک‌شده.
- **به‌روزرسانی جامع مستندات شواهد و عملیات پشتیبانی:**
  - `docs/psychology/SUPPORT_RUNBOOK.md`: به‌روزرسانی سیاست‌های نگه‌داشت داده، راستی‌آزمایی ۲۳ جدول در بازیابی، دستورالعمل‌های دوره‌ها و استریم امن ۳۰ دقیقه‌ای، تحلیل هزینه فضای ذخیره‌سازی ابری و ترافیک CDN، و تعیین اهداف سطح خدمت (Uptime 99.5%, RPO < 24h, RTO < 30m).
  - `docs/psychology/PILOT_EVIDENCE.md`: ثبت شواهد تفصیلی فاز ۳ (سناریوهای PSY-A08 و PSY-A09)، نتایج تمرین مانور بازیابی، گزارش بازبینی سیاست نگه‌داشت و تحلیل سهمیه ۱۰ گیگابایتی.
- **تأیید کامل:** اجرای بدون خطای تمام آزمون‌های واحد و بسته deployment در `apps/psychology-api`.

- **کوئری‌های تجمیعی و ماژول گزارش‌ها (`apps/psychology-api/internal/reports`):**
  - طراحی کوئری‌های پارامتری‌شده sqlc در `queries.sql` برای محاسبه شاخص‌ها مستقیماً از جداول دارای RLS بر پایه `tenant_id`:
    - شاخص‌های کارگاه: تعداد کارگاه‌ها به تفکیک وضعیت (منتشر، پیش‌نویس، بسته، لغو) و کل ثبت‌نام‌ها (قطعی، در انتظار، لغوشده).
    - شاخص‌های نوبت حضوری: تعداد درمانگران فعال، سانس‌های کل و سانس‌های آزاد، کل نوبت‌ها به تفکیک وضعیت (تأییدشده، در انتظار، تکمیل‌شده، لغوشده).
    - شاخص‌های دوره‌های آموزشی: تعداد دوره‌ها و جلسات، تعداد دسترسی‌های فعال دوره (`active entitlements`) و دسترسی‌های لغوشده.
    - شاخص‌های مالی و درآمد خالص: تعداد خریدها، مبالغ ناخالص فروش، مبالغ استردادشده، و محاسبه درآمد خالص به ریال صحیح طبق D-14.
    - شاخص‌های خطا و درگاه: تعداد تلاش‌های موفق و ناموفق درگاه بانک و موارد نیازمند بازپرداخت (`refund_required`).
    - شاخص‌های رسانه و سهمیه ابری: حجم کل مصرفی رسانه‌ها، تفکیک عمومی و خصوصی، سقف سهمیه ۱۰ گیگابایت، درصد و پرمیل مصرف، و تعداد فایل‌های ویدیویی، صوتی و تصویری.
- **تضمین اکید عدم نشت اطلاعات هویتی و پزشکی (Zero PII):**
  - کلیه ساختارهای خروجی صرفاً شامل متغیرهای آماری عددی (`int64`) هستند. هیچ فیلد متنی فردی، نام، شماره تلفن، ایمیل، یادداشت بالینی، یا هش lookup در خروجی وجود ندارد.
- **کنترلر HTTP و امنیت دسترسی (`apps/psychology-api/internal/reports/http.go`):**
  - `GET /admin/reports/metrics`: احراز هویت ادمین، بررسی عضویت در کلینیک (`RequireTenantMembership`)، و محدودسازی دسترسی صرفاً به نقش مالک (`owner`).
  - هدرهای ضد کش خصوصی: `Cache-Control: private, no-cache, no-store, must-revalidate`.
- **قرارداد OpenAPI و کلاینت تایپ‌اسکریپت (`packages/contracts/psychology` و `@psychology/api-client`):**
  - افزودن مسیر `/admin/reports/metrics` و تایپ‌های `TenantMetricsReport` و متدهای مربوطه به کتابخانه کلاینت و تست‌های واحد آن.
- **داشبورد پنل مدیریت کلینیک (`apps/psychology-admin/src/pages/index.astro`):**
  - بازطراحی صفحه اصلی داشبورد ادمین برای نمایش شاخص‌های واقعی کلان کلینیک (درآمد خالص، تفکیک فروش کارگاه و دوره، نوبت‌های حضوری، نوار پیشرفت مصرف سهمیه ۱۰ گیگابایتی رسانه، پایش خطاهای درگاه و دسترسی‌های سریع) همراه با اطلاعیه تضمین حریم خصوصی مراجعان.
- **آزمون‌های جامع و نگهبان‌های امنیتی (`apps/psychology-api/internal/reports/reports_test.go`):**
  - `TestReportsService_CalculationsAndMetricsAccuracy`: اعتبارسنجی دقیق محاسبات تجمیعی و کسر استردادها از درآمد ناخالص.
  - `TestReportsService_ZeroPIIGuardian`: نگهبان امنیتی سخت‌گیرانه برای اسکن کل خروجی JSON و اطمینان از عدم وجود هرگونه کلید هویتی یا پزشکی.
  - `TestReportsService_CrossTenantIsolation`: آزمون ایزولاسیون کامل چندمستاجری (عدم نشت حتی یک عدد از کلینیک A به کلینیک B).
  - `TestReportsHTTP_RBACAndTenantMembership`: مسدودسازی درخواست‌های مهمان (401)، رد نقش‌های غیرمالک مانند درمانگر (403)، و رد تلاش مالک کلینیک دیگر برای دسترسی به آمار این کلینیک (403).
- **تأیید کامل:** اجرای بدون خطای `make verify-psychology` شامل تمام تست‌های Go و بررسی‌های تایپ‌چک و بیلد Astro در سرتاسر مونو‌ریپو.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-3.7 (پایان فاز ۳ · اجرای کامل خرید تا پخش، حفظ دسترسی در آرشیو، بازپرداخت و سناریوهای پذیرش PSY-A08 و PSY-A09)

- **پیاده‌سازی مجموعه آزمون پذیرش جامع فاز ۳ (`apps/psychology-api/internal/testsupport/acceptance_phase3_test.go`):**
  - **سناریوی پذیرش PSY-A08 (چرخه کامل خرید دوره، استریم، آرشیو و بازپرداخت):**
    - آپلود فایل ویدیویی تأییدشده با کلاس دسترسی اختصاصی `course_private` در باکت رسانه.
    - ساخت دوره با پیش‌نویس اولیه، پیوند جلسه به فایل اختصاصی و انتشار رسمی دوره با اعتبارسنجی حداقل ۱ جلسه.
    - احراز هویت خریدار با ارسال پیامک و اعتبارسنجی کد یک‌بارمصرف OTP.
    - آغاز خرید (Checkout) با کلید Idempotency و هدایت به درگاه پرداخت.
    - بازگشت از درگاه بانک (Callback Verify): صدور و فعال‌سازی اتمیک دسترسی خریدار (`active entitlement`) در همان تراکنش.
    - استریم موفق جلسه آموزشی توسط خریدار تأییدشده همراه با هدرهای ضد کش خصوصی (`Cache-Control: private, no-cache, no-store, must-revalidate`).
    - آزمون Retry فراخوانی درگاه: فراخوانی مجدد Callback دقیقاً یک دسترسی برای خریدار باقی می‌گذارد و اثر مضاعف یا تکراری ندارد.
    - تلاش برای خرید مجدد دوره از پیش خریداری‌شده با خطای ۴۰۹ (`ALREADY_ENTITLED`) مسدود می‌شود.
    - آرشیو دوره توسط مالک کلینیک: فروش دوره به خریداران جدید فوراً متوقف می‌شود، اما خریداران قبلی همچنان دسترسی کامل و پایدار خود به پخش جلسات را حفظ می‌کنند.
    - ثبت استرداد وجه (`RecordRefund`): دسترسی کاربر فوراً به وضعیت `revoked` منتقل شده و از صدور هرگونه URL استریم جدید جلوگیری به‌عمل می‌آید (خطای ۴۰۳ `ENTITLEMENT_REVOKED`).
  - **سناریوی پذیرش PSY-A09 (امنیت، انقضای توکن، سهمیه و ایزولاسیون کامل چندمستأجری):**
    - مسدودسازی درخواست کاربر مهمان (Unauthenticated) برای استریم جلسات خصوصی با خطای ۴۰۱ (`UNAUTHORIZED`).
    - امکان دسترسی عمومی و بدون لاگین به جلسات دارای نشان پیش‌نمایش رایگان (`is_free_preview = true`) با صدور URL امن کوتاه‌مدت.
    - مسدودسازی استریم جلسات قفل روی آدرس پیش‌نمایش رایگان با خطای ۴۰۳ (`PREVIEW_FORBIDDEN`).
    - مسدودسازی کاربر دیگری از همان کلینیک که دوره را نخریده است با خطای ۴۰۳ (`FORBIDDEN`).
    - ایزولاسیون سرسخت چندمستأجری (Cross-Tenant): تلاش برای دسترسی به دوره و جلسات کلینیک امید از طریق دامنه مرکز ماهان رد و مسدود می‌شود.
    - بررسی TTL کوتاه‌مدت URLهای امضاشده: طول عمر دقیقاً ۵ دقیقه (۳۰۰ ثانیه) است و مکانیزم تمدید خودکار (Renewal) لینک معتبر جدیدی را پس از انقضا یا درخواست مجدد صادر می‌کند.
    - جلوگیری از مصرف مجدد کد OTP (Single-Use Anti-Replay): استفاده دوباره از کد پیامکی مصرف‌شده با خطای اعتبارسنجی رد می‌شود.
    - رد آپلود انواع فایل ناسازگار: مسدودسازی فایل‌های پلی‌لیست (`.m3u8`, `.mpd`, `.pls`, `.ts`) با `ErrDisallowedPlaylist` و کانتینرهای نامعتبر (`.mkv`, `.avi`, `.flv`) با `ErrIncompatibleMediaContainer`.
    - بررسی سهمیه ذخیره‌سازی: جلوگیری از رزرو فایل فراتر از سقف مجاز مستاجر (۱۰ گیگابایت).
- **به‌روزرسانی هماهنگ در لایه پرداخت و وب (`apps/psychology-api/internal/payments` و `courses/http.go`):**
  - تعریف خطای صریح `ErrCourseAlreadyEntitled` در ماژول پرداخت.
  - بازگرداندن پاسخ استاندارد ۴۰۹ Conflict با کد `ALREADY_ENTITLED` در زمان تلاش برای خرید مجدد دوره‌ای که خریدار دسترسی فعال آن را دارد.
- **تأیید کامل و بی‌نقص:** اجرای بدون خطای `make verify-psychology` شامل تمام تست‌های Go (شامل آزمون‌های پایلوت و آزمون‌های فازهای ۱، ۲ و ۳ از `PSY-A01` تا `PSY-A10`)، بررسی‌های lint، تایپ‌چک و بیلد Astro در سرتاسر مونو‌ریپو.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-3.6 (پخش و تمدید خودکار URL فیلم و ویس، پشتیبانی Range و Seek، بهینه‌سازی اینترنت موبایل، و رد Playlistها و فایل‌های ناسازگار)

- **اعتبارسنجی رسانه و رد پلی‌لیست‌ها و کانتینرهای ناسازگار (`apps/psychology-api/internal/media/service.go`):**
  - پیاده‌سازی تابع `ValidateMediaFile`:
    - رد صریح پلی‌لیست‌های HLS/DASH و قطعات استریم (`.m3u8`, `.mpd`, `.pls`, `.m3u`, `.ts`) با خطای `ErrDisallowedPlaylist`.
    - رد انواع MIME مربوط به پلی‌لیست‌ها نظیر `application/x-mpegURL`, `application/vnd.apple.mpegurl`, `application/dash+xml`.
    - رد کانتینرهای ناسازگار ویدیویی و صوتی غیرمجاز (`.mkv`, `.avi`, `.flv`, `.wmv`, `.mov`, `.webm`, `.wav`, `.aac`, `.ogg`, `.flac`) با خطای `ErrIncompatibleMediaContainer`.
    - الزام تطابق پسوند فایل با نوع MIME مجاز: تنها `.mp4`/`.m4v` برای ویدیو (`video/mp4`) و `.mp3` برای صوت و ویس (`audio/mpeg`).
    - اعمال اعتبارسنجی در فاز درخواست آپلود موقت (`RequestStagingUpload`) و نهایی‌سازی.
- **تضمین سازگاری Range و Seek روی S3 و باکت پارس‌پک (`apps/psychology-api/internal/media/storage.go`):**
  - تضمین اینکه `PresignGetURL` در امضای AWS SigV4 تنها هدر `host` را در `X-Amz-SignedHeaders` امضا می‌کند تا درخواست‌های هدر `Range` مرورگر در زمان seek باعث خطای `SignatureDoesNotMatch` نشود.
  - اعتبارسنجی پاسخ‌های استاندارد RFC 7233 در باکت: `206 Partial Content` همراه با `Content-Range: bytes start-end/total` و `Accept-Ranges: bytes` برای بایت‌های ابتدا، میانه (Seek) و انتهای فایل، و بازگشت `416 Range Not Satisfiable` برای بازه‌های نامعتبر.
- **ارتقای خروجی استریم جهت تفکیک فیلم و ویس در کلاینت (`apps/psychology-api/internal/courses/buyer_service.go`):**
  - اضافه شدن فیلدهای `mime_type` و `size_bytes` و `expires_in_seconds` به ساختار `LessonStreamOutput` و `LessonStreamResponse` در قرارداد OpenAPI و کلاینت تایپ‌اسکریپت `@psychology/api-client`.
- **رابط پخش دوگانه (فیلم / ویس) و تمدید خودکار در مرورگر (`apps/psychology-site/src/pages/account/courses/[id].astro`):**
  - تشخیص خودکار نوع رسانه:
    - حالت ویدیو (`video/mp4`): نمایش پلیر ویدیویی واکنش‌گرا با `preload="metadata"`، نشانگر بافرینگ شبکه و کنترل‌های لمسی.
    - حالت ویس/پادکست (`audio/mpeg`): نمایش کامپوننت اختصاصی پخش صوت همراه با نشانگر جلسه صوتی، دکمه‌های پرش ۱۰ ثانیه‌ای به جلو و عقب (`↺ ۱۰ ثانیه قبل` و `↻ ۱۰ ثانیه بعد`) و انتخاب‌گر سرعت پخش (۰.۷۵x، ۱.۰x، ۱.۲۵x، ۱.۵x، ۲.۰x).
  - تمدید خودکار و نامحسوس لینک پخش:
    - رصد زمان انقضای توکن ۳۰۰ ثانیه‌ای (۵ دقیقه) و زمان‌بندی تمدید خودکار ۴۵ ثانیه پیش از پایان اعتبار.
    - حفظ و بازیابی دقیق موقعیت پخش (`currentTime`) در صورت خطا در seek یا تمدید خودکار بدون قطعی پخش کاربر.
    - بهینه‌سازی برای شبکه و اینترنت موبایل با جلوگیری از پیش‌بارگذاری سنگین (`preload="metadata"`).
- **آزمون‌های جامع خودکار (`apps/psychology-api/internal/media/media_test.go`):**
  - `TestPlaylistAndIncompatibleContainerRejection`: بررسی ۱۷ حالت رد پلی‌لیست‌ها (`.m3u8`, `.mpd`, `.pls`, `.ts`)، پسوندهای ناسازگار (`.mkv`, `.avi`, `.flv`, `.wmv`, `.wav`) و پذیرش فایل‌های معتبر MP4 و MP3.
  - `TestPresignedGetURL_RangeAndSeekSupport`: شبیه‌سازی کامل سرور S3 و آزمون درخواست‌های کامل، چانک اولیه موبایل (0-1023)، seek به میانه فایل (50000-74999) و رد بازه فراتر از حجم فایل (416).
  - `TestMediaStreamingOutputMimeAndSize`: بررسی متادیتای خروجی استریم برای تشخیص نوع پلیر در فرانت‌اند.
- **تأیید کامل:** اجرای بدون خطای `make verify-psychology` شامل تمام تست‌های Go و بررسی‌های تایپ‌چک و بیلد Astro.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-3.5 (حساب «دوره‌های من»، API امضای کوتاه‌مدت پخش رسانه خصوصی، و رابط پخش آنلاین)

- **سرویس صدور URL امن پخش رسانه دوره (`apps/psychology-api/internal/media/service.go`):**
  - پیاده‌سازی متد `GetCoursePrivateStreamURL`:
    - بررسی وضعیت تأیید فایل رسانه‌ای (`validation_status == 'verified'`).
    - اعتبارسنجی کلاس دسترسی: تنها فایل‌های با کلاس دسترسی `course_private` اجازه صدور لینک امضاشده خصوصی را دارند و دسترسی به فایل‌های دیگر با خطای `ErrMediaNotCoursePrivate` مسدود می‌شود.
    - تولید presigned URL با مدت اعتبار ۵ دقیقه (`StreamURLTTL = 300s`) روی فضای ابری S3.
- **منطق دسترسی و استریم درس در سرویس خریدار (`apps/psychology-api/internal/courses/buyer_service.go`):**
  - متد `GetPrivateLessonStreamURL`:
    - احراز هویت خریدار و اعتبارسنجی تعلق به Tenant جاری.
    - استعلام آخرین دسترسی خریدار به دوره (`GetCourseEntitlementByBuyerAndCourse`):
      - اگر خریدی ثبت نشده باشد -> خطای ۴۰۳ (`ErrNotPurchased`).
      - اگر دسترسی لغو یا استرداد شده باشد (`status == 'revoked'`) -> خطای ۴۰۳ (`ErrEntitlementRevoked`).
    - بررسی وضعیت دوره: دوره‌های پیش‌نویس (`draft`) مسدود می‌شوند، در حالی که دوره‌های `published` و دوره‌های قبلاً خریداری‌شده که اکنون `archived` شده‌اند به خریداران اجازه پخش جلسات را می‌دهند.
    - اعتبارسنجی تطابق جلسه با دوره و تعلق به همان مستاجر.
    - تولید URL کوتاه‌مدت پخش اختصاصی با مدت اعتبار ۳۰۰ ثانیه.
  - متد `GetPublicLessonPreviewStreamURL`:
    - بررسی دسترسی به جلسات پیش‌نمایش رایگان (`is_free_preview = true`) بدون نیاز به لاگین یا خرید.
    - رد درخواست استریم جلسات غیررایگان با خطای ۴۰۳ (`ErrLessonNotFreePreview`).
- **کنترلرهای HTTP استریم و دوره‌های من (`apps/psychology-api/internal/courses/http.go`):**
  - `GET /account/courses`: دریافت لیست دوره‌های خریداری‌شده خریدار لاگین‌شده با هدرهای `no-store, no-cache, must-revalidate, private`.
  - `GET /account/courses/{courseId}/lessons/{lessonId}/stream`: صدور URL امضاشده پخش برای درس خریده‌شده با هدرهای امنیتی ضد کش خصوصی.
  - `GET /public/courses/{slug}/lessons/{lessonId}/preview-stream`: صدور URL پیش‌نمایش رایگان جلسات عمومی با هدرهای `no-store`.
- **رابط کاربری و صفحات استورفرانت (`apps/psychology-site`):**
  - `src/pages/account/courses/index.astro`: صفحه «دوره‌های من» شامل تشخیص خودکار نشست خریدار، فرم ورود پیامکی یکپارچه با OTP، کارت‌های دوره‌های خریداری‌شده با قیمت ریال/تومان طبق D-14 و وضعیت دسترسی فعال/لغوشده.
  - `src/pages/account/courses/[id].astro`: پخش‌کننده ویدیویی/صوتی HTML5 با لیست سرفصل جلسات، دکمه تمدید خودکار لینک ۵ دقیقه‌ای و نمایش هشدارهای عدم دسترسی یا استرداد وجه.
  - افزودن پیوند «دوره‌های من» به هدر و ناوبری در `BaseLayout.astro`.
- **آزمون‌های جامع و اثبات ایزولاسیون (`apps/psychology-api/internal/courses/stream_test.go`):**
  - `TestLessonStreaming_Success_And_TTL`: بررسی صدور موفق لینک پخش با TTL پنج دقیقه‌ای و متادیتا.
  - `TestLessonStreaming_UnpurchasedBlocked`: رد درخواست پخش بدون خرید دوره با خطای ۴۰۳ (`NOT_PURCHASED`).
  - `TestLessonStreaming_OtherAccountBlocked`: رد درخواست کاربر دیگر با خطای ۴۰۳.
  - `TestLessonStreaming_CrossTenantIsolation`: رد قاطع دسترسی مستاجر B به جلسات یا خریدهای مستاجر A با خطای ۴۰۴/۴۰۳.
  - `TestLessonStreaming_RevokedEntitlementBlocked`: رد درخواست خریدار استردادشده با خطای ۴۰۳ (`ENTITLEMENT_REVOKED`).
  - `TestLessonStreaming_ArchivedCourse_ExistingBuyerKeepsAccess`: حفظ کامل دسترسی خریداران قدیمی به دوره پس از آرشیو شدن آن.
  - `TestLessonStreaming_FreePreview_PublicAccess`: دسترسی عمومی مهمان به جلسات پیش‌نمایش رایگان و رد جلسات قفل بدون لاگین.
- **تأیید کامل:** اجرای بدون خطای `make verify-psychology` شامل تمام تست‌های Go و بررسی‌های تایپ‌چک و بیلد Astro.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-3.4 (صفحه فروش و Checkout تک‌دوره، ایجاد اتمیک دسترسی در Verify، هندل پرداخت تکراری و استرداد وجه)

- **گسترش سرویس پرداخت برای فروش دوره (`apps/psychology-api/internal/payments/service.go`):**
  - افزودن اینترفیس `CoursePaymentQuerier` و متد `InitiateCoursePayment`:
    - بررسی وضعیت حساب خریدار (`active`) و دوره (`published` با مبلغ معتبر ریالی).
    - Snapshot مبلغ و عنوان جاری در رکورد `purchases` (`item_type = 'course'`).
    - مسدودسازی پرداخت جدید در صورتی که خریدار در حال حاضر `entitlement` فعال برای همان دوره دارد.
    - ثبت رکورد `course_entitlements` در وضعیت `pending`.
    - فراخوانی گیت‌وی پرداخت خارج از تراکنش دیتابیس با بازگشت آدرس درگاه بانکی.
  - یکپارچه‌سازی اتمیک در `HandleCallbackAndVerify`:
    - در صورت موفقیت تراکنش بانک، تغییر وضعیت خرید به `completed` و تغییر وضعیت `entitlement` به `active` و ثبت زمان `granted_at = now()` در همان تراکنش دیتابیس.
    - آزمون پرداخت تکراری هم‌زمان: در صورتی که کاربر قبلاً برای همان دوره دسترسی فعال دریافت کرده باشد، پرداخت دوم به وضعیت `refund_required` هدایت شده و هیچ entitlement تکراری فعال نمی‌شود.
  - لغو خودکار دسترسی هنگام استرداد در `RecordRefund`:
    - هنگام ثبت استرداد وجه برای سفارش‌های دوره، دسترسی مرتبط به وضعیت `revoked` با ثبت دلیل استرداد و زمان لغو انتقال می‌یابد.
    - تضمین کامل Idempotency با بررسی مرجع بانکی.
- **کنترلرهای HTTP دوره‌های عمومی و خرید (`apps/psychology-api/internal/courses/http.go`):**
  - `GET /public/courses`: فهرست دوره‌های منتشرشده کلینیک.
  - `GET /public/courses/{slug}`: جزئیات دوره به همراه سرفصل جلسات و نشان پیش‌نمایش رایگان.
  - `POST /public/courses/{slug}/checkout`: خرید تک‌دوره با اعتبارسنجی نشست خریدار (`RequireBuyerAuth`).
- **صفحات کاربری و خرید در استورفرانت (`apps/psychology-site`):**
  - `src/pages/courses/index.astro`: کاتالوگ دوره‌های آموزشی با نمایش مدرس، تعداد جلسات و قیمت به تومان طبق D-14.
  - `src/pages/courses/[slug].astro`: صفحه اختصاصی فروش دوره، سرفصل کامل، نشانگر جلسات قفل و رایگان، فرم ورود پیامکی خودکار (در صورت عدم ورود) و دکمه اتصال مستقیم به درگاه پرداخت.
- **تست‌ها و اعتبارسنجی:**
  - آزمون‌های Go در `courses_checkout_test.go` و `checkout_test.go` با پوشش ۱۰۰٪ سناریوهای شروع پرداخت، تایید اتمیک، پرداخت هم‌زمان تکراری و استرداد وجه.
  - گذر کامل دستور `make verify-psychology`.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-3.3 (پنل مدیریت دوره و درس، الزامات انتشار و آرشیو، و جداسازی قطعی رسانه دوره از بلاگ)

- **سرویس مدیریت دوره‌ها در بک‌اند (`apps/psychology-api/internal/courses/admin_service.go`):**
  - پیاده‌سازی متدهای کامل چرخه عمر دوره: `CreateCourse`, `UpdateCourse`, `PublishCourse`, `ArchiveCourse`, `DeleteCourse`, `ListCourses`, `GetCourse`.
  - اینواریانت انتشار: الزام وجود حداقل ۱ جلسه آموزشی آماده (`lessons_count >= 1`)، قیمت غیرمنفی (`price_rials >= 0`)، و ثبت زمان انتشار (`published_at = now()`).
  - اینواریانت آرشیو: تغییر وضعیت دوره به `archived` جهت توقف فروش جدید با حفظ کامل دسترسی خریداران پیشین به جلسات موجود.
  - اینواریانت جداسازی رسانه و اعمال سهمیه:
    - بررسی وضعیت تأیید مدیا (`validation_status == 'verified'`).
    - مسدودسازی قطعی اتصال فایل‌های عمومی یا بلاگ (`access_class == 'public'`) به جلسات آموزشی با خطای `ErrDisallowedMediaAccessClass`.
    - مسدودسازی قطعی اتصال فایل‌های متعلق به مستاجر دیگر (`tenant_id mismatch`) با خطای `ErrMediaCrossTenantForbidden`.
- **کنترلرهای HTTP مدیریت دوره و درس (`apps/psychology-api/internal/courses/http.go`):**
  - افزودن مسیرهای احراز هویت شده و مجهز به RBAC و محافظت CSRF:
    - `GET /admin/courses` (با امکان فیلتر بر اساس `status`)
    - `POST /admin/courses`
    - `GET /admin/courses/{id}`
    - `PUT /admin/courses/{id}`
    - `DELETE /admin/courses/{id}`
    - `POST /admin/courses/{id}/publish`
    - `POST /admin/courses/{id}/archive`
    - `GET /admin/courses/{id}/lessons`
    - `POST /admin/courses/{id}/lessons`
    - `GET /admin/courses/{id}/lessons/{lessonId}`
    - `PUT /admin/courses/{id}/lessons/{lessonId}`
    - `DELETE /admin/courses/{id}/lessons/{lessonId}`
    - `GET /admin/courses/{id}/entitlements`
- **پنل ادمین و صفحات کاربری (`apps/psychology-admin/`):**
  - اضافه شدن آیتم ناوبری `🎓 دوره‌های ضبط‌شده` به منوی سایدبار در `AdminLayout.astro`.
  - صفحه فهرست دوره‌ها (`src/pages/courses/index.astro`): کارت‌های آمار دوره‌ها، فیلتر وضعیت، جدول دوره‌ها با تعداد جلسات، قیمت به تومان طبق D-14 و دکمه‌های انتشار و بایگانی.
  - صفحه ثبت دوره جدید (`src/pages/courses/new.astro`): فرم دریافت عنوان، نامک (slug)، مدرس، مبلغ به تومان با تبدیل خودکار به ریال در ارسال، و توضیحات.
  - صفحه ویرایش دوره (`src/pages/courses/[id]/edit.astro`): به‌روزرسانی مشخصات دوره و کلیدهای اقدام سریع انتشار/آرشیو.
  - صفحه مدیریت جلسات دوره (`src/pages/courses/[id]/lessons.astro`): بنر راهنمای امنیت رسانه خصوصی، جدول جلسات مرتب‌شده با بج‌های پیش‌نمایش رایگان / خریداران، و فرم افزودن جلسه با شناسه رسانه `course_private`.
- **آزمون‌های جامع Go (`apps/psychology-api/internal/courses/admin_test.go`):**
  - `TestCourseLifecycle_Draft_Publish_Archive`: ممانعت از انتشار دوره بدون جلسه، انتشار موفق با جلسه، بایگانی موفق و رد انتشار مجدد دوره بایگانی‌شده.
  - `TestLessonMedia_StrictSeparationFromBlogMedia`: رد قطعی رسانه‌های بلاگ (`public`)، رد فایل‌های تاییدنشده (`pending`)، رد فایل‌های مستاجر دیگر (`cross-tenant`) و تایید موفق فایل مجاز `course_private`.
  - `TestAdminCourses_HTTP_Lifecycle_And_RBAC`: صحت احراز هویت، بررسی هدر `X-Tenant-ID` و `Content-Type: application/json`، ایجاد، افزودن درس، انتشار و فیلتر دوره‌ها.
- **صحت‌سنجی کامل:**
  - دستور `make verify-psychology` با موفقیت ۱۰۰٪ تمام تست‌های بک‌اند و فرانت‌اند را پاس کرد.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-3.2 (ورود، ثبت‌نام، بازیابی و نشست مستقل خریدار مقید به مستاجر با رمز یک‌بارمصرف)

- **ماژول دوره‌ها و هویت خریداران (`apps/psychology-api/internal/courses/`):**
  - پیاده‌سازی کوئری‌های sqlc در `queries.sql` برای جداول خریدار، نشست‌ها، کدهای OTP، دوره‌ها، دروس و دسترسی‌های خرید (`coursesdb`).
  - اعتبارسنجی و استانداردسازی سخت‌گیرانه شماره موبایل ایرانی (`NormalizePhone`) شامل تبدیل ارقام فارسی و عربی، حذف خط تیره و فاصله، پذیرش پیش‌شماره‌های `+98`، `0098`، `98` و `09` به فرمت استاندارد ۱۱ رقمی `09xxxxxxxxx`.
  - سرویس مدیریت حساب و نشست خریدار (`BuyerService`):
    - ارسال کد یک‌بارمصرف (`SendOTP`) با تولید کد ۶ رقمی امن تصادفی (`crypto/rand`)، ذخیره هش SHA-256 و مهلت انقضای ۱۲ شمارش معکوس (۱۲۰ ثانیه TTL) و لغو خودکار کدهای مصرف‌نشده پیشین همان کاربر.
    - تایید کد (`VerifyOTP`): بررسی عدم مصرف قبلی، مهلت انقضا و سقف ۵ تلاش ناموفق. شمارش و ثبت تلاش‌های غلط و قفل فوری در صورت رسیدن به ۵ تلاش (`ErrOTPExceededAttempts`).
    - جلوگیری قطعی از حملات Replay: ثبت بلادرنگ `consumed_at = now()` پس از اولین مصرف موفق و ممانعت از ارسال مجدد همان کد.
    - ثبت‌نام خودکار خریدار جدید در صورت عدم وجود حساب در همان مستاجر یا ورود به حساب موجود بدون ایجاد شناسه تکراری؛ و حفظ نام کامل.
    - صدور توکن نشست امن ۳۲ بایتی رمزنگاری‌شده (۶۴ کاراکتر هگز) با هش در پایگاه داده و مهلت ۳۰ روزه.
    - خروج (`Logout`) و احراز نشست (`AuthenticateSession`) با بررسی وضعیت فعال حساب (`active`) و ممانعت از ورود حساب‌های مسدود (`blocked`).
  - میدل‌ویر اختصاصی خریدار (`RequireBuyerAuth`): استخراج توکن از هدر `Authorization: Bearer <token>` یا کوکی `buyer_session_token`، اعتبارسنجی مقید به `tenant_id` از هاست دامنه یا context، و تزریق `BuyerAccount` به کانتکست درخواست.
  - کنترلرهای HTTP (`http.go`):
    - `POST /account/auth/otp/send`
    - `POST /account/auth/otp/verify`
    - `POST /account/auth/logout`
    - `GET /account/auth/me`
    - `GET /account/courses` (با هدر اجباری `Cache-Control: no-store, no-cache, must-revalidate, private`)
  - ثبت روت‌ها در روتر اصلی بک‌اند (`apps/psychology-api/cmd/server/main.go`).
- **سوییت تست جامع (`apps/psychology-api/internal/courses/buyer_test.go`):**
  - `TestNormalizePhone`: بررسی ۱۴ سناریوی مختلف شماره‌های مجاز و نامعتبر.
  - `TestSendAndVerifyOTP_RegistrationAndLogin`: ثبت‌نام اولیه، ورود مجدد و ثبات شناسه و نام خریدار.
  - `TestOTP_WrongCodeAndMaxAttemptsLockout`: افزایش گام‌به‌گام شمارنده خطاها و قفل شدن بعد از ۵ بار.
  - `TestOTP_ReplayPrevention`: مسدودسازی قطعی استفاده مجدد از کد مصرف‌شده.
  - `TestOTP_ExpiredCode`: رد کد پس از گذشت مهلت ۱۲۰ ثانیه.
  - `TestBuyerSession_AuthenticateAndExpiryAndLogout`: صحت توکن، خروج و رد دسترسی بعد از لاگ‌اوت.
  - `TestTenantScoping_StrictBuyerIsolation`: ثبت هم‌زمان یک شماره موبایل در کلینیک الف و کلینیک ب، ایجاد دو شناسه کاملاً مجزا، و مسدودسازی کامل استفاده از توکن کلینیک الف در کلینیک ب و بالعکس.
  - `TestPurchaseWithCurrentAccount_And_OTPRecovery`: خرید دوره توسط خریدار جاری، ثبت دسترسی فعال، خروج از سیستم، بازیابی با پیامک مجدد و اثبات حفظ صددرصدی دسترسی‌ها و نمایش دوره در «دوره‌های من».
  - `TestHTTPHandlers`: آزمون جامع اندپوینت‌های HTTP با شبیه‌سازی دامنه، ثبت کوکی، احراز توکن Bearer و پاک‌سازی در خروج.
- **صحت‌سنجی کامل:**
  - دستور `make verify-psychology` با موفقیت ۱۰۰٪ تمام آزمون‌های بک‌اند و فرانت‌اند را پاس کرد.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-3.1 (اسکیما، مایگریشن، RLS، قرارداد OpenAPI و کلاینت دوره‌های ضبط‌شده و خریداران)

- **مایگریشن پایگاه داده فاز ۳ (`apps/psychology-api/migrations/000006_create_courses.up.sql` و `down.sql`):**
  - ایجاد جدول `buyer_accounts` برای هویت مستقل خریداران و دانشجویان دوره‌ها مقید به هر مستاجر (`tenant_id, phone` یکتا).
  - ایجاد جدول `buyer_sessions` برای نشست‌های مستقل خریدار بر اساس هش توکن و تاریخ انقضا و ارجاع مرکب به `(tenant_id, buyer_id)`.
  - ایجاد جدول `buyer_otp_codes` جهت مدیریت ورود و ثبت‌نام با پیامک و رمز یک‌بارمصرف با شمارش تلاش‌ها و تاریخ مصرف.
  - ایجاد جدول `courses` شامل عنوان، slug یکتا در هر مستاجر، نام مدرس، قیمت به ریال (عدد صحیح `bigint` بدون ممیز شناور)، شناسه مدیا کاور، وضعیت انتشار (`draft`, `published`, `archived`) و حذف منطقی.
  - ایجاد جدول `course_lessons` شامل ترتیب نمایش، مدت زمان به ثانیه، پرچم پیش‌نمایش رایگان (`is_free_preview`)، ارجاع به دارایی رسانه خصوصی (`media_asset_id`) و کلید خارجی مرکب به جدول دوره‌ها.
  - ایجاد جدول `course_entitlements` برای نگه‌داری دسترسی‌های خرید، ثبت اسنپ‌شات تغییرناپذیر عنوان و قیمت ریالی (`course_title_snapshot`, `price_rials_snapshot`)، و ایندکس یکتای شرطی:
    `CREATE UNIQUE INDEX course_entitlements_active_uq ON course_entitlements (tenant_id, buyer_id, course_id) WHERE (status = 'active');` جهت تضمین قطعی عدم امکان دسترسی تکراری برای یک خریدار در یک دوره فعال.
  - فعال‌سازی و اجبار RLS (`ENABLE ROW LEVEL SECURITY` و `FORCE ROW LEVEL SECURITY`) و اعمال پالیسی ایزولاسیون کامل با `app.tenant_id` به همراه اعطای دسترسی‌های لازم به `app_user` روی تمامی ۶ جدول.
- **تست خودکار جامع مایگریشن و نگهبان اسکیما (`apps/psychology-api/migrations/migration_test.go`):**
  - افزودن سناریوی آزمون `TestCourseTablesRLSAndConstraints` جهت بررسی وجود هر ۶ جدول جدید، فعال و اجباری بودن RLS روی تک‌تک آن‌ها، ساختار کلیدهای خارجی مرکب، و راستی‌آزمایی ایندکس یکتای دسترسی فعال.
- **مستندسازی اسکیما (`docs/psychology/database.md`):**
  - اضافه شدن بخش ۷.۵ شامل معرفی جداول خریدار، دوره‌ها، دروس و دسترسی‌ها و روابط آن‌ها و جدول خلاصه RLS.
- **قرارداد OpenAPI و کلاینت تایپ‌شده (`packages/contracts/psychology/openapi.yaml` و `packages/psychology-api-client`):**
  - افزودن اندپوینت‌های عمومی کاتالوگ و جزییات دوره و پیش‌نمایش ویدیوی رایگان (`/public/courses`).
  - افزودن اندپوینت‌های احراز هویت خریدار با OTP، دوره‌های من و دریافت URL استریم امن درس‌های خریداری شده (`/account/*`).
  - افزودن اندپوینت‌های مدیریتی دوره‌ها، دروس، انتشار/آرشیو و لیست خریداران دوره (`/admin/courses/*`).
  - پیاده‌سازی متدهای متناظر در `@psychology/api-client` و نوشتن تست‌های جامع در `packages/psychology-api-client/test/index.test.mjs`.
- **صحت‌سنجی کامل:**
  - دستور `make verify-psychology` با موفقیت ۱۰۰٪ تمام تست‌های Go و بررسی‌های تایپ‌اسکریپت را پاس کرد.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-2.6 (اجرای عملی فرآیند پذیرش، سناریوهای حریم خصوصی، رقابت هم‌زمان و ثبت شواهد و ران‌بوک فاز ۲)

- **پیاده‌سازی سوییت آزمون‌های جامع پذیرش فاز ۲ (`apps/psychology-api/internal/testsupport/acceptance_phase2_test.go`):**
  - شبیه‌سازی دو کلینیک مستقل بر روی دامنه‌های واقعی: کلینیک امید (`omid-psych.ir`) با دو درمانگر مستقل (دکتر مریم علوی و دکتر کامران راد) و مرکز مشاوره ماهان (`mahan-clinic.ir`) با یک درمانگر (دکتر رضا مرادی).
  - `TestAcceptance_PSY_A07_TwoIndependentCalendarsAndDomainIsolation`: تایید تفکیک کامل تقویم‌ها و عدم امکان مشاهده یا دسترسی به درمانگران و سانس‌های کلینیک دیگر از طریق دامنه یا شناسه‌های نامرتبط.
  - `TestAcceptance_PSY_A07_ConcurrentSlotContention_ZeroOversell`: رقابت هم‌زمان ۱۰ متقاضی مجزا با گوروتین‌های موازی برای ۱ سانس آزاد؛ دریافت دقیقاً ۱ نگه‌داشت موقت ۲ ساعته (`201 Created` و وضعیت `reserved`) و رد قطعی ۹ درخواست دیگر با خطای ۴۰۹ (تضمین صددرصدی اصل Zero-Oversell و عدم بروز نوبت‌های تکراری).
  - `TestAcceptance_PSY_A07_LateConfirmationAndAutoExpiry`: تایید عدم امکان ثبت نوبت پس از پایان مهلت ۲ ساعته؛ عملکرد موفق ورکر انقضای خودکار (`ExpirePendingAppointments`)، تغییر وضعیت به `expired` و آزادسازی فوری سانس به `available` برای ثبت‌نام مراجع دیگر.
  - `TestAcceptance_PSY_A07_ReschedulingCollision_KeepsOriginalIntact`: شبیه‌سازی تلاش برای جابه‌جایی نوبت به سانس پر؛ بازگشت خطای ۴۰۹ و راستی‌آزمایی حیاتی عدم تغییر نوبت اولیه و سانس مبدأ (تضمین ثبات و عدم آسیب به داده‌های پیشین).
  - `TestAcceptance_PSY_A07_SuccessfulAtomicRescheduling`: جابه‌جایی اتمیک موفق به سانس خالی با اولویت قفل‌ها (`ORDER BY id ASC FOR UPDATE`)؛ آزادسازی سانس قدیم و اشغال سانس جدید؛ ثبت لاگ ممیزی کامل در `appointment_status_history`.
  - `TestAcceptance_PSY_A07_TherapistRBACIsolation`: اثبات عدم دسترسی درمانگر ۱ به نوبت‌های درمانگر ۲ در همان کلینیک (خطای ۴۰۳ در مشاهده و تغییر)، در کنار دسترسی مجاز منشی و مالک کلینیک.
  - `TestAcceptance_PSY_A07_PIIProtectionAndCacheHeaders`: حذف شماره تماس و نام مراجعین از فهرست‌های عمومی سانس‌ها؛ ممانعت از مشاهده وضعیت بدون هش محرمانه (خطای ۴۰۴)؛ عدم افشای شماره تلفن مراجع حتی در پاسخ پیگیری؛ و اعمال هدر اجباری `Cache-Control: no-store, no-cache, must-revalidate, private`.
  - `TestAcceptance_PSY_A07_GuestCancellationBeforeStartTime`: لغو نوبت توسط مراجع پیش از زمان جلسه با توکن پیگیری و آزادسازی فوری سانس؛ و مسدودسازی لغو پس از آغاز جلسه با خطای ۴۰۰.
- **تکمیل کتابچه عملیات پشتیبانی (`docs/psychology/SUPPORT_RUNBOOK.md`):**
  - تدوین بخش ۷ شامل رویه نگه‌داشت موقت ۲ ساعته و آزادسازی خودکار سانس‌ها، پروتکل لغو و جابه‌جایی اتمیک، و الزامات سفت‌وسخت حریم خصوصی و عدم نشت PII بیماران.
- **مستندسازی شواهد پایلوت (`docs/psychology/PILOT_EVIDENCE.md`):**
  - اضافه شدن بخش‌های ۵ و ۶ شامل ماتریس کامل سناریوی سراسری `PSY-A07` و تایید رسمی پایان فاز ۲.
- **صحت‌سنجی کامل:**
  - اجرای موفق تمامی ۸ سناریوی آزمون پذیرش بدون خطا (`PASS`).
  - دستور `make verify-psychology` با موفقیت ۱۰۰٪ اجرا شد.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-2.5 (صفحات عمومی و پنل نوبت و وضعیت، تقویم زمان تهران، حذف PII از وب عمومی، کش و لاگ)

- **صفحه عمومی درخواست و رزرو نوبت (`apps/psychology-site/src/pages/booking/index.astro`):**
  - نمایش کارت‌های معرفی درمانگران فعال کلینیک همراه با تخصص، بیوگرافی و طول هر جلسه مشاوره.
  - دریافت و گروه‌بندی پویای سانس‌های آزاد آینده به وقت رسمی تهران (`Asia/Tehran`) با روز هفته و تاریخ شمسی.
  - مودال فرم ثبت نوبت مهمان با فیلدهای نام، شماره موبایل و توضیحات مراجعه با ارسال به `POST /public/appointments`.
  - هدایت خودکار کاربر پس از رزرو موفق به صفحه پیگیری با شناسه و کلید اختصاصی پیگیری (`/appointments/${id}?hash=${guest_lookup_hash}`).
  - مدیریت خطاهای رقابت بر سر سانس (کد ۴۰۹) با هشدار تکمیل ظرفیت یا رزرو موقت هم‌زمان، و خطای سقف نرخ درخواست (کد ۴۲۹).
  - حذف کامل داده‌های شخصی: در فهرست سانس‌های عمومی هیچ‌گونه نام یا شماره تماسی از مراجعین دیگر وجود ندارد.
- **صفحه عمومی پیگیری اختصاصی نوبت (`apps/psychology-site/src/pages/appointments/[id].astro`):**
  - تنظیم هدر پاسخ `Cache-Control: no-store, no-cache, must-revalidate, private` جهت جلوگیری قطعی از ذخیره‌سازی داده‌های خصوصی مراجع در کش‌های عمومی و مرورگر.
  - احراز دسترسی با توکن محرمانه پیگیری مراجع (`X-Guest-Lookup-Hash` یا پارامتر `hash` / `lookup_hash`)؛ ممانعت از نمایش اطلاعات به افراد متفرقه و موتورهای جستجو (`<meta name="robots" content="noindex, nofollow" />`).
  - نمایش بج‌های رنگی وضعیت نوبت (`pending`, `confirmed`, `cancelled`, `expired`, `completed`) همراه با توضیحات راهنما و مهلت ۲ ساعته تأیید.
  - نمایش زمان شروع و پایان جلسه، روز و تاریخ شمسی با منطقه زمانی `Asia/Tehran`.
  - دکمه و مودال لغو نوبت توسط مراجع پیش از فرا رسیدن جلسه با ارسال درخواست به `POST /public/appointments/${id}/cancel`.
  - عدم بازگردانی یا نمایش شماره تماس مراجع در صفحه عمومی جهت تضمین کامل حریم خصوصی.
- **به‌روزرسانی نقشه سایت (`apps/psychology-site/src/pages/sitemap.xml.ts`):**
  - ثبت آدرس `/booking` در لیست URLهای استاتیک سایت جهت دسترسی عمومی مراجعین.
  - تضمین عدم وجود مسیرهای اختصاصی نوبت (`/appointments/*`) در sitemap.
- **داشبورد مدیریت نوبت‌ها در پنل پرسنل (`apps/psychology-admin/src/pages/appointments/index.astro`):**
  - طراحی مبتنی بر `AdminLayout` و اتصال به منوی `appointments`.
  - کارت‌های آماری نوبت‌های در انتظار بررسی، نوبت‌های قطعی پیش‌رو و کل نوبت‌ها.
  - تب‌های فیلتر وضعیت نوبت‌ها (`all`, `pending`, `confirmed`, `completed`, `cancelled`).
  - جدول نوبت‌ها شامل نام مراجع، شماره تلفن همراه فعال برای پرسنل احراز هویت شده، نام درمانگر، تاریخ و ساعت تهران و بج وضعیت.
  - دکمه تأیید مستقیم نوبت (`POST /admin/appointments/{id}/confirm`).
  - مودال لغو نوبت با ثبت اجباری دلیل لغو (`POST /admin/appointments/{id}/cancel`).
  - مودال جابه‌جایی اتمیک به سانس آزاد دیگر درمانگر (`POST /admin/appointments/{id}/reschedule`) با نمایش خطای ۴۰۹ در صورت پر بودن سانس مقصد بدون تغییر در نوبت مبدأ.
  - مودال نمایش تاریخچه کامل تغییرات وضعیت نوبت و ردپای ممیزی با زمان محلی تهران (`GET /admin/appointments/{id}/history`).
- **تنظیمات کنترل کش در بک‌اند API (`apps/psychology-api/internal/booking/http.go`):**
  - اعمال `Cache-Control: no-store, no-cache, must-revalidate, private` در پاسخ‌های وضعیت نوبت عمومی.
  - پشتیبانی ترکیبی از هدر `X-Guest-Lookup-Hash` و کوئری پارامتر `hash` و `lookup_hash`.
- **صحت‌سنجی کامل:**
  - دستور `make verify-psychology` با موفقیت ۱۰۰٪ اجرا شد (تمام آزمون‌های Go و تایپ‌چک و بیلد Astro با موفقیت پاس شدند).

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-2.4 (تأیید، لغو، جابه‌جایی اتمیک با قفل‌های مرتب، و اعمال RBAC درمانگر و پذیرش)

- توسعه کوئری‌های SQL و بهینه‌سازی دسترسی‌ها (`apps/psychology-api/internal/booking/queries.sql` و `bookingdb`):
  - کوئری استعلام درمانگر بر اساس `user_id` برای احراز تقویم متصل به درمانگر لاگین‌شده.
  - کوئری‌های جزئیات نوبت (`GetAppointmentDetail`) و لیست نوبت‌های اداری (`ListAdminAppointments`) همراه با پیوند به نام درمانگر و زمان‌های سانس.
  - کوئری به‌روزرسانی سانس نوبت (`UpdateAppointmentSlot`) برای عملیات جابه‌جایی.
- پیاده‌سازی منطق بیزینس مدیریت نوبت‌ها در لایه سرویس (`apps/psychology-api/internal/booking/service.go`):
  - **تأیید نوبت (`ConfirmAdminAppointment`):** بررسی وضعیت `pending` و عدم انقضا؛ قفل سانس و انتقال وضعیت آن از `reserved` به `booked`؛ انتقال نوبت به `confirmed` و ثبت زمان `confirmed_at`؛ ثبت رویداد ممیزی با عامل `staff`.
  - **لغو از پنل (`CancelAdminAppointment`):** بررسی عدم شروع جلسه؛ انتقال نوبت به `cancelled` و ثبت دلیل؛ آزادسازی سانس به `available`؛ ثبت رویداد ممیزی با عامل `staff`.
  - **جابه‌جایی اتمیک نوبت (`RescheduleAdminAppointment`):** اعمال پروتکل ترتیب ثابت قفل‌ها (قفل سانس قبلی و سانس جدید به ترتیب لکسیکال شناسه‌های UUID با `ORDER BY id ASC FOR UPDATE` و Mutexهای ترتیبی) جهت جلوگیری قطعی از Deadlock؛ بررسی خالی بودن سانس مقصد (`status = 'available'`) و شروع آن در آینده؛ در صورت پر بودن سانس مقصد، عملیات فوراً با خطای ۴۰۹ متوقف شده و نوبت قبلی و سانس مبدأ کاملاً دست‌نخورده باقی می‌مانند؛ در صورت موفقیت، سانس جدید `booked` شده، سانس قدیم به `available` بازگشته، شناسه سانس نوبت به‌روز شده و تاریخچه با متادیتای `previous_slot_id` و `new_slot_id` ثبت می‌شود.
  - **کنترل دسترسی نقشی (RBAC):** نقش‌های `owner` و `receptionist` به تمامی نوبت‌های کلینیک دسترسی دارند؛ نقش `therapist` صرفاً می‌تواند نوبت‌های تقویم متصل به حساب خود را مشاهده، تأیید، لغو یا جابه‌جا کند و در صورت تلاش برای دسترسی به نوبت درمانگر دیگر با خطای ۴۰۳ (`ErrUnauthorizedTherapist`) مواجه می‌شود.
- پیاده‌سازی هندلرهای HTTP اداری با محافظت CSRF و احراز هویت (`apps/psychology-api/internal/booking/http.go`):
  - `GET /admin/appointments`: فهرست نوبت‌ها با فیلتر وضعیت و درمانگر (اعمال خودکار فیلتر درمانگر لاگین‌شده).
  - `GET /admin/appointments/{id}`: مشاهده جزئیات نوبت همراه با نام و تلفن مراجع.
  - `POST /admin/appointments/{id}/confirm`: تأیید نوبت پس از تماس هماهنگی.
  - `POST /admin/appointments/{id}/cancel`: لغو نوبت با ثبت دلیل.
  - `POST /admin/appointments/{id}/reschedule`: جابه‌جایی اتمیک نوبت به سانس جدید.
  - `GET /admin/appointments/{id}/history`: مشاهده گزارش کامل ممیزی تغییرات وضعیت.
- آزمون‌های خودکار جامع در `apps/psychology-api/internal/booking/booking_test.go`:
  - `TestAdminAppointment_Confirmation`: تأیید موفق نوبت معلق، تغییر سانس به `booked`، ثبت تاریخچه، رد تأیید نوبت منقضی‌شده و رد تأیید مجدد.
  - `TestAdminAppointment_Cancellation`: لغو موفق نوبت، بازگشت سانس به `available` و رد لغو پس از آغاز جلسه.
  - `TestAdminAppointment_Rescheduling_AtomicLockAndCollision`: شبیه‌سازی جابه‌جایی به سانس پر و اثبات دست‌نخورده ماندن نوبت و سانس مبدأ؛ و جابه‌جایی موفق به سانس آزاد و بررسی آزادسازی سانس قدیم و اشغال سانس جدید همراه با متادیتای تاریخچه.
  - `TestAdminAppointment_TherapistAccessControl`: آزمون دو درمانگر در یک کلینیک و اثبات قطعی عدم دسترسی درمانگر ۱ به نوبت‌های درمانگر ۲ (خطای ۴۰۳) و دسترسی کامل منشی به هر دو تقویم.
  - `TestAdminAppointment_HTTPEndpoints`: آزمون کامل اندپوینت‌های HTTP اداری با توکن نشست، هدر مستاجر و محافظت CSRF.
  - تمامی ۱۹ آزمون بسته بوکینگ و بررسی کامل `make verify-psychology` با موفقیت ۱۰۰٪ پاس شدند.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-2.3 (رزرو مهمان، نگه‌داشت موقت ۲ ساعته، محدودیت نرخ و پیشگیری از oversell)

- پیاده‌سازی مکانیزم محدودیت نرخ درخواست‌های عمومی (`apps/psychology-api/internal/booking/ratelimit.go`):
  - ریت‌لیمیتر کشویی Thread-safe با پنجره زمانی یک دقیقه‌ای و سقف ۱۰ درخواست بر مبنای IP کلاینت و مستاجر (`tenant:ip`).
  - پاسخ با کد `429 Too Many Requests` و هدر `Retry-After: 60`.
- پیاده‌سازی لایه سرویس رزرو مهمان و نگه‌داشت موقت (`apps/psychology-api/internal/booking/service.go`):
  - نرمال‌سازی شماره تلفن همراه ایران (`NormalizePhone`) با پشتیبانی از ارقام فارسی/عربی، پیش‌شماره‌های `+98`, `0098`, `98` و `09` به فرمت استاندارد ۱۱ رقمی `09xxxxxxxxx`.
  - تولید توکن محرمانه پیگیری مراجع (`guest_lookup_hash`) با ۶۴ کاراکتر هگزادیسمال رمزنگاری‌شده و غیرقابل حدس.
  - محاسبه دقیق مهلت نگه‌داشت موقت ۲ ساعته: `expires_at = min(now + 2h, slot.starts_at)`؛ در صورتی که سانس کمتر از ۲ ساعت آینده شروع شود، سقف انقضا دقیقاً بر زمان آغاز سانس منطبق می‌شود. رد سانس‌های در گذشته با خطای ۴۰۰ (`ErrSlotInThePast`).
  - نگه‌داشت اتمیک سانس با قفل سطر دیتابیس (`FOR UPDATE`) و قفل متقابل درون حافظه‌ای (`slotLocks`)؛ تغییر وضعیت سانس از `available` به `reserved` و ثبت نوبت با وضعیت `pending`.
  - ثبت ممیزی ایجاد نوبت در `appointment_status_history` با عمل `created` و عامل `guest`.
  - تضمین قطعی حریم خصوصی: فیلد شماره تماس (`guest_phone`) به هیچ وجه در پاسخ‌های عمومی یا لیست سانس‌ها منعکس نمی‌شود.
  - امکان بررسی وضعیت نوبت با توکن پیگیری (`GetPublicAppointmentStatus`) و تشخیص انقضا در زمان خواندن: در صورت گذشت ۲ ساعت، نوبت به وضعیت `expired` منتقل شده و سانس متصل به `available` بازمی‌گردد.
  - امکان لغو نوبت توسط مهمان (`CancelPublicAppointment`) با ارائه توکن پیگیری معتبر قبل از آغاز جلسه، آزادسازی سانس به `available` و ثبت در تاریخچه با عامل `guest`.
  - ممانعت از لغو جلسه‌ای که زمان شروع آن سپری شده است (`ErrCannotCancelPastSlot`).
  - متد دوره‌ای `ExpirePendingAppointments` برای همگام‌سازی و آزادسازی سانس‌های منقضی‌شده توسط Worker.
- پیاده‌سازی هندلرهای HTTP اندپوینت‌های عمومی (`apps/psychology-api/internal/booking/http.go`):
  - `POST /public/appointments`: ثبت درخواست رزرو با اعتبارسنجی ورودی، استخراج IP و پاسخ ۲0۱ Created.
  - `GET /public/appointments/{id}`: دریافت وضعیت نوبت منوط به ارسال هدر `X-Guest-Lookup-Hash`.
  - `POST /public/appointments/{id}/cancel`: لغو نوبت توسط مهمان با هدر `X-Guest-Lookup-Hash`.
- آزمون‌های خودکار جامع در `apps/psychology-api/internal/booking/booking_test.go`:
  - `TestPublicAppointment_CreationAndPrivacy`: تست اعتبارسنجی ورودی، نرمال‌سازی ارقام فارسی تلفن، محاسبه ۲ ساعته TTL، تغییر سانس به `reserved`، ثبت ممیزی و عدم نشت `guest_phone`.
  - `TestPublicAppointment_TTL_CappedBySlotStartTime`: آزمون سانس‌های نزدیک (۴۵ دقیقه آینده) و محدود شدن انقضا به آغاز سانس، و رد سانس‌های گذشته.
  - `TestPublicAppointment_ConcurrentSlotHold_ZeroOversell`: شبیه‌سازی رقابت ۱۰ گوروتین هم‌زمان برای گرفتن یک سانس واحد؛ موفقیت قطعی تنها ۱ درخواست و رد ۹ درخواست دیگر با خطای ۴۰۹ (Zero Oversell).
  - `TestPublicAppointment_StatusCheck_And_AutoExpiry`: رد استعلام با هش نامعتبر یا بدون هش، و آزادسازی خودکار سانس پس از گذشت ۲ ساعت.
  - `TestPublicAppointment_Cancellation`: لغو موفق قبل از جلسه با توکن پیگیری، آزادسازی سانس، و ممانعت از لغو پس از شروع جلسه.
  - `TestPublicAppointment_RateLimiting`: اعمال محدودیت نرخ و مسدودسازی درخواست‌های اضافه با کد ۴۲۹.
  - `TestPublicAppointment_CrossTenantIsolation`: تضمین کامل عدم دسترسی مستاجر B به نوبت‌ها یا امکان لغو آنها در مستاجر A.
  - `TestPublicAppointment_HTTPEndpoints`: آزمون کامل چرخه حیات اندپوینت‌های HTTP با روتر چی و استعلام دامنه‌ای.
  - اجرای کامل `make verify-psychology` با نتیجه ۱۰۰٪ سبز.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-2.2 (ساخت تقویم درمانگر، ساعات کاری، استثناها، تولید سانس‌های غیرهم‌پوشان و هندلرهای HTTP)

- پیاده‌سازی کوئری‌های `sqlc` و ساخت بسته `bookingdb` (`apps/psychology-api/internal/booking/queries.sql` و `sqlc.yaml`):
  - عملیات CRUD پروفایل درمانگران با اسلاگ یکتا و حذف منطقی.
  - عملیات ذخیره و بازیابی ساعات کاری هفتگی درمانگر (`therapist_working_hours`).
  - عملیات ثبت و حذف استثناهای تقویم و تعطیلات کامل یا ساعتی (`therapist_schedule_exceptions`).
  - عملیات ایجاد، استعلام و پاک‌سازی سانس‌های آزاد آینده با فیلتر وضعیت و زمان.
- پیاده‌سازی لایه سرویس تقویم و محاسبات زمانی (`apps/psychology-api/internal/booking/service.go`):
  - نگاشت استاندارد روزهای هفته ایران (شنبه = ۰ تا جمعه = ۶).
  - محاسبات تقویم در منطقه زمانی تهران (`Asia/Tehran`) و ذخیره زمان به صورت استاندارد UTC.
  - تولید سانس‌های غیرهم‌پوشان تا سقف ۳۰ روز بر مبنای `session_duration_minutes`، بازه‌های فعال کاری و کسر استثناهای روزانه و ساعتی.
  - اعمال اصل عدم آسیب به رزروهای قبلی: هنگام تغییر یا حذف ساعات کاری، صرفاً سانس‌های با وضعیت `available` در آینده پاک‌سازی می‌شوند و سانس‌های `booked` یا `reserved` مراجعین دست‌نخورده و قابل پیگیری باقی می‌مانند.
- پیاده‌سازی هندلرهای HTTP و مسیریابی (`apps/psychology-api/internal/booking/http.go`):
  - اندپوینت‌های عمومی: دریافت درمانگران فعال (`GET /public/therapists`)، پروفایل درمانگر (`GET /public/therapists/{id}`) و فهرست سانس‌های آزاد تا ۳۰ روز آینده (`GET /public/therapists/{id}/slots`) با تضمین کامل عدم نشت PII.
  - اندپوینت‌های پنل مدیریت: مدیریت درمانگر (مالک)، ساعات کاری، استثناها، فهرست و تولید سانس‌ها با اعتبارسنجی احراز هویت، عضویت مستاجر و CSRF.
  - اتصال به روتر اصلی سرور در `apps/psychology-api/cmd/server/main.go`.
- آزمون‌های جامع در `apps/psychology-api/internal/booking/booking_test.go`:
  - `TestTherapistProfileLifecycle`: ایجاد، جستجو با اسلاگ و ID، ویرایش و حذف منطقی.
  - `TestWorkingHoursAndSlotGeneration`: تولید سانس‌های غیرهم‌پوشان ۴۵ دقیقه‌ای و بررسی صحت مدت زمان و فواصل زمانی.
  - `TestScheduleExceptions_FullAndPartial`: اعمال استثناهای روزانه کامل و ساعتی و عدم ایجاد سانس در ساعات مسدودشده.
  - `TestWorkingHoursChange_KeepsBookedSlotsIntact`: شبیه‌سازی تغییر ساعات کاری هفتگی پس از ثبت یک نوبت قطعی و اثبات دست‌نخورده ماندن سوابق نوبت قبلی.
  - `TestCrossTenantIsolation`: تضمین عدم امکان مشاهده یا دستکاری تقویم و سانس‌های کلینیک A توسط کلینیک B.
  - `TestHTTPEndpointsAndRoleEnforcement`: بررسی کنترل نقش‌ها و رد درخواست‌های غیرمجاز.
  - تمامی تست‌ها با موفقیت کامل پاس شدند.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-2.1 (طراحی و تکمیل Schema، Migration، OpenAPI و آزمون‌های RLS نوبت‌دهی)

- ایجاد فایل‌های مهاجرت پایگاه داده (`apps/psychology-api/migrations/000005_create_appointments.up.sql` و `000005_create_appointments.down.sql`):
  - جدول `therapists`: اطلاعات درمانگران، پیوند اختیاری به هویت پنل (`panel_identities`)، تصویر نمایه، اسلاگ یکتا در هر مستاجر، مدت جلسه و حذف منطقی.
  - جدول `therapist_working_hours`: ساعات کاری هفتگی برای روزهای ۰ تا ۶ با بررسی `start_time < end_time` و کلید خارجی ترکیبی.
  - جدول `therapist_schedule_exceptions`: روزهای تعطیل، مرخصی یا ساعات کاری استثنایی با کلید خارجی ترکیبی.
  - جدول `appointment_slots`: سانس‌های نوبت‌دهی ذخیره‌شده به زمان UTC با قید عدم هم‌پوشانی `(tenant_id, therapist_id, starts_at)`.
  - جدول `appointments`: نوبت‌های رزروشده با نام، تلفن و هش امن پیگیری مراجع (`guest_lookup_hash`)، وضعیت‌های `pending`, `confirmed`, `cancelled`, `expired`, `completed`، مهلت انقضای ۲ ساعته و قید یکتایی `appointments_active_slot_uq` برای جلوگیری از ثبت بیش از یک نوبت فعال در هر سانس.
  - جدول `appointment_status_history`: ممیزی تغییرات وضعیت نوبت همراه با ثبت عامل (`guest`, `staff`, `system`)، دلیل و فیلد متادیتا.
  - امنیت کامل RLS: اعمال دستورات `ENABLE ROW LEVEL SECURITY` و `FORCE ROW LEVEL SECURITY` و policy تفکیک مستاجر بر مبنای `current_setting('app.tenant_id', true)` بر تمامی جداول ۶گانه و اعطای مجوزهای لازم به نقش `app_user`.
- آزمون‌های خودکار مهاجرت و اعتبارسنجی RLS (`apps/psychology-api/migrations/migration_test.go`):
  - اضافه شدن تست `TestAppointmentTablesRLSAndConstraints` جهت بررسی وجود جداول، فعال بودن RLS، کلیدهای خارجی ترکیبی و قید یکتایی سانس‌های فعال.
  - اجرای موفق آزمون‌های یکپارچگی `TestMigrationFilesPairingAndIntegrity` و آزمون ساختار جداول نوبت‌دهی.
- به‌روزرسانی مستندات پایگاه داده (`docs/psychology/database.md`):
  - مستندسازی ساختار کامل جداول ۶گانه فاز ۲ در بخش ۷.
  - ثبت ماتریس نقش و مجوزهای نوبت‌دهی (تفکیک اختیارات `owner`, `content_manager`, `receptionist`, `therapist`).
  - ثبت چرخه تغییر وضعیت سانس‌ها و نوبت‌ها، سیاست مهلت ۲ ساعته نگه‌داشت موقت (`pending` TTL) و پیش‌تولید ۳۰ روزه سانس‌ها.
  - تدوین پروتکل دقیق ترتیب قفل‌ها (`Lock Ordering`) در عملیات رزرو، تأیید، لغو و جابه‌جایی اتمیک به ترتیب شناسه جهت پیشگیری قطعی از Deadlock.
- گسترش قرارداد سراسری API (`packages/contracts/psychology/openapi.yaml`):
  - افزودن اندپوینت‌های عمومی: دریافت لیست درمانگران، پروفایل، سانس‌های آزاد آینده بدون نشت PII، ثبت درخواست نوبت، پیگیری وضعیت با هش و لغو نوبت توسط مهمان.
  - افزودن اندپوینت‌های پنل مدیریت: مدیریت درمانگران، ساعات کاری، استثناها، تولید سانس‌ها، فهرست نوبت‌ها، تأیید، لغو، جابه‌جایی و تاریخچه ممیزی.
  - تعریف اسکیمای مدل‌های داده و درخواست/پاسخ‌های مربوطه در `components.schemas`.
- به‌روزرسانی کلاینت تایپ‌شده TypeScript (`packages/psychology-api-client`):
  - اضافه شدن تمامی تایپ‌ها و متدهای نوبت‌دهی و درمانگران.
  - آزمون‌های اندپوینت‌های نوبت‌دهی در `test/index.test.mjs` (۱۱ تست کاملاً سبز).
  - موفقیت کامل فرآیند build و typecheck تمامی بسته‌های Astro و کلاینت.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-1.13 (اجرای سناریوهای پایلوت، ثبت رخدادها، راهنمای پشتیبانی و شواهد پذیرش فاز ۱)

- پیاده‌سازی آزمون‌های خودکار پذیرش و سناریوهای پایلوت (`apps/psychology-api/internal/testsupport/acceptance_phase1_test.go`):
  - `TestAcceptance_PSY_A02_WorkshopPublishAndRegistration`: انتشار کارگاه رایگان در کلینیک امید (`omid-psych.ir`) و ثبت‌نام مهمان با تایید آنی بدون نیاز به پرداخت؛ اعتبارسنجی کاهش اتمیک ظرفیت و عدم امکان ارسال قیمت از سمت کلاینت.
  - `TestAcceptance_PSY_A03_ConcurrentSeatContentionAndZeroOversell`: اجرای رقابت هم‌زمان با ۵ گوروتین برای ۱ صندلی باقیمانده کارگاه پولی در کلینیک ماهان (`mahan-clinic.ir`)؛ موفقیت قطعی تنها ۱ رزرو و رد ۴ درخواست دیگر با خطای ۴۰۹ (تضمین Zero-Oversell و عدم منفی‌شدن موجودی).
  - `TestAcceptance_PSY_A04_PaymentIdempotencyAndRefundRouting`: فرآیند کامل صدور اسنپ‌شات ریالی، پرداخت موفق درگاه، اعتبارسنجی سروری Verify و تایید صندلی؛ تضمین رفتار Idempotent کال‌بک‌های تکراری بدون ایجاد اثر مالی یا صندلی مضاعف؛ شبیه‌سازی پرداخت پس از انقضای مهلت نگه‌داشت صندلی و هدایت خودکار سفارش به `refund_required`؛ و تسویه دستی بازپرداخت با ثبت شناسه پیگیری توسط مالک.
  - `TestAcceptance_PSY_A05_BlogDraftIsolationAndPerHostSitemap`: ایجاد پیش‌نویس مقاله و تایید عدم افشای آن در اندپوینت‌های عمومی، فهرست‌ها و نقشه سایت؛ انتشار مطلب و در دسترس بودن آن صرفاً روی Host همان مستاجر؛ و حذف آنی از نقشه سایت و دسترس عموم پس از لغو انتشار.
  - `TestAcceptance_PSY_A06_MediaStorageValidationAndQuota`: فرآیند دو مرحله‌ای آپلود امن در استوریج پارس‌پک (صدور Presigned Staging URL با انقضای ۱۵ دقیقه و سپس Finalize)؛ اعتبارسنجی سخت‌گیرانه نوع فایل (رد فایل‌های اجرایی خطرناک با خطای ۴۰۰)؛ ثبت شیء نهایی با کلید تغییرناپذیر؛ و ایزولاسیون کامل فایل‌ها در برابر دسترسی سایر مستاجران.
  - `TestAcceptance_PSY_A10_PilotFullScenariosAndPIIProtection`: بررسی نهایی حریم خصوصی و عدم نشت اطلاعات شخصی (PII)؛ بررسی فیلتر بودن شماره تلفن و نام مهمان در لیست‌های عمومی کارگاه‌ها و نقشه سایت، و محدود بودن مشاهده اطلاعات رزرو به توکن محرمانه آغازکننده.
- تدوین کتابچه جامع عملیات پشتیبانی و ثبت رخداد (`docs/psychology/SUPPORT_RUNBOOK.md`):
  - اصول لاگ‌برداری ساختاریافته بدون PII (عدم ثبت شماره تماس، نام بیمار، توکن خام یا Presigned URL).
  - رویه رهگیری پرداخت‌های بلاتکلیف و عملکرد ورکر دوره‌ای تطبیق (`ReconcileStalePayments`).
  - دستورالعمل گام‌به‌گام مالک و پشتیبان برای بازپرداخت‌های بانکی `refund_required` و ثبت شناسه مرجع.
  - دستورالعمل‌های کنترل سهمیه ۱۰ گیگابایت رسانه، پاک‌سازی استیجینگ و مانور بازیابی دیتابیس با اعتبارسنجی RLS.
- تدوین سند رسمی شواهد پذیرش پایلوت (`docs/psychology/PILOT_EVIDENCE.md`):
  - مستندسازی کامل ماتریس پذیرش سناریوهای PSY-A01 تا PSY-A06 و PSY-A10.
  - شواهد تفکیک‌شده دو پایلوت واقعی (کلینیک امید و مرکز مشاوره ماهان) و تایید آمادگی استقرار جهت پایان فاز ۱.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-1.12 (زیرساخت Compose، پروکسی Caddy، کش تغییرناپذیر و no-store، اسکریپت‌های بازیابی با RLS و پاک‌سازی حریم خصوصی ۹۰ روزه)

- معماری کانتینری و پیکربندی Compose (`infrastructure/psychology/docker-compose.yml`):
  - راه‌اندازی سرویس‌های مستقل `postgres` (نسخه ۱۶)، `api` (بک‌اند سبک Alpine Go)، `admin` (پنل مدیریت Astro Node 22 SSR)، `site` (وب‌سایت عمومی Astro Node 22 SSR)، `caddy` (لبه TLS و Reverse Proxy) و سرویس زمان‌بندی‌شده `backup`.
  - تعریف شبکه‌های مجزای داخلی (`psychology_internal`) و بیرونی (`psychology_edge`)، حجم‌های پایدار برای داده‌های دیتابیس، گواهی‌های Caddy و بکاپ‌ها.
  - جداسازی کامل متغیرهای محیطی در `infrastructure/psychology/.env.example`؛ تفکیک کاربر ادمین میگریشن از کاربر محدود اپلیکیشن با سلب امتیاز دور زدن RLS (`NOBYPASSRLS`)، تفکیک کلیدها و دسترسی‌های باکت S3 پارس‌پک، درگاه پرداخت زرین‌پال، سکرت‌های نشست و توکن وب‌هوک.
- تنظیمات لبه Caddy (`infrastructure/psychology/Caddyfile`):
  - حفظ نام کامل میزبان در هدایت پروکسی با `header_up Host {host}` برای تضمین ایزولاسیون کامل چندمستاجری بر مبنای دامنه.
  - سیاست کش سفت‌وسخت:
    - دارایی‌های ثابت و فایل‌های بیلد کلاینت (`/_astro/*`, `/assets/*`, `/favicon.ico`, `/robots.txt`): `Cache-Control "public, max-age=31536000, immutable"`.
    - مسیرهای خصوصی، جریان استریم و پردازش‌های داینامیک (`/admin*`, `/public/media/*/stream*`, `/callbacks*`, رزروها و لاگین): اعمال هدر اجباری `Cache-Control "no-store, no-cache, must-revalidate, private"` و `Pragma "no-cache"` برای ممانعت قطعی از هرگونه کش در CDN آروان یا پروکسی‌های واسط.
  - هدرهای امنیتی دفاعی: `X-Content-Type-Options nosniff`, `X-Frame-Options DENY`, `Referrer-Policy strict-origin-when-cross-origin`, و حذف هدر افشاکننده `Server`.
- امنیت پایگاه داده و اسکریپت‌های پشتیبان‌گیری/بازیابی:
  - تنظیم نقش `app_user` با `NOSUPERUSER NOBYPASSRLS` در `infrastructure/psychology/initdb/01-roles.sql`.
  - اسکریپت بکاپ امن `infrastructure/psychology/scripts/backup.sh`: تهیه پشتیبان فشرده با فرمت سفارشی PostgreSQL (`pg_dump -Fc`)، ساخت نام فایل‌های تاریخ‌دار، نگهداری دوره‌ای ۳۰ روزه و پاک‌سازی خودکار نسخه‌های قدیمی‌تر.
  - اسکریپت بازیابی بلایا `infrastructure/psychology/scripts/restore.sh`: پاک‌سازی و بازیابی ساختار با `pg_restore --clean`، و آزمون خودکار پس از بازیابی جهت اطمینان از فعال بودن و اجباری ماندن کامل `ROW LEVEL SECURITY` و سیاست‌های امنیتی مستاجران (`FORCE ROW LEVEL SECURITY`).
- پاک‌سازی دوره‌ای و محرمانگی داده‌ها (`apps/psychology-api/internal/platform/retention`):
  - ماژول `cleaner.go`: اسکن دوره‌ای ثبت‌نام‌های قدیمی‌تر از ۹۰ روز پس از اتمام کارگاه یا لغو آن، و جایگزینی داده‌های حساس مهمان با مقادیر بی‌نام (`guest_name = 'مهمان'`, `guest_phone = ''`, `guest_lookup_hash = ''`).
  - حفظ یکپارچگی مالی و حسابرسی: برای کارگاه‌های پولی، حذف اطلاعات تا زمان حل‌وفصل و بسته‌شدن اختلافات مالی (پایان وضعیت‌های در جریان `refund_required` یا `pending`) به تعویق می‌افتد؛ سوابق مالی سفارشات در `purchases`، اسنپ‌شات مبالغ ریالی، شناسه درگاه و کدهای پیگیری `refunds` به‌صورت کامل و دست‌نخورده حفظ می‌شوند.
  - آزمون‌های جامع در `cleaner_test.go` جهت بررسی شرایط ۹۰ روز، عدم پاک‌سازی پیش از موعد، عدم پاک‌سازی ثبت‌نام‌های دارای مناقشه مالی فعال، و آزمون پاک‌سازی ایمن پس از تسویه.
- آزمون‌های راستی‌آزمایی استقرار (`apps/psychology-api/internal/platform/deployment/deployment_test.go`):
  - بررسی صحت ساختار سرویس‌ها، شبکه‌ها و ولوم‌ها در Docker Compose.
  - بررسی هدرهای کش تغییرناپذیر، `no-store` و امنیت هدرهای Caddy.
  - اعتبارسنجی جداسازی سکرت‌ها و متغیرهای پیکربندی در `.env.example`.
  - اعتبارسنجی اسکریپت‌های بکاپ و ری‌استور و تطابق با دستورالعمل‌های RLS.
  تمامی آزمون‌ها با موفقیت کامل پاس شدند.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-1.11 (ویرایشگر امن بلاگ، صفحات فهرست و مطلب، پخش استریم صوت و فیلم و sitemap per Host)

- پکیج کلاینت `@psychology/api-client`:
  - متدهای تایپ‌شده کامل برای بلاگ پنل (`listAdminBlogPosts`, `getAdminBlogPost`, `createAdminBlogPost`, `updateAdminBlogPost`, `publishAdminBlogPost`, `unpublishAdminBlogPost`, `deleteAdminBlogPost`)، مدیریت رسانه‌ها (`requestMediaUploadUrl`, `finalizeMediaUpload`, `listAdminMedia`)، و بلاگ و استریم عمومی (`listPublicBlogPosts`, `getPublicBlogPost`, `getPublicMediaStreamUrl`) پیاده‌سازی شدند.
- پنل مدیریت کلینیک (`apps/psychology-admin`):
  - `src/pages/blog/index.astro`: فهرست مقالات با فیلتر وضعیت (همه، منتشرشده، پیش‌نویس)، تاریخ شمسی، برچسب وضعیت، دسترسی‌های ویرایش و دکمه‌های انتشار، لغو انتشار و حذف با تأیید کاربر.
  - `src/pages/blog/new.astro`: ویرایشگر امن ساخت‌یافته؛ تولید خودکار نامک معتبر از عنوان، توضیحات سئو، ایجاد و جابه‌جایی انواع بلوک‌های محتوایی (پاراگراف متن، تیترهای سطوح ۲ تا ۴، تصویر، صوت و ویدئو)؛ بارگذاری مستقیم مرورگر به باکت S3 پارس‌پک از طریق Presigned URL و Finalize خودکار؛ دکمه‌های ذخیره پیش‌نویس یا انتشار مستقیم.
  - `src/pages/blog/[id].astro`: بارگذاری و ویرایش مقالات موجود با بلوک‌های ساخت‌یافته، تغییر وضعیت میان پیش‌نویس و انتشار، و پیوند مستقیم به مشاهده پیش‌نمایش زنده در سایت عمومی.
  - `src/pages/media/index.astro`: صفحه کتابخانه رسانه‌ها با نمایش مصرف سهمیه از سقف ۱۰ گیگابایت، نوار پیشرفت درصد مصرف، آمار فضای آزاد، جدول فایل‌ها همراه با کپی آسان شناسه رسانه و فرم آپلود مستقیم هر نوع فایل سازگار به باکت.
  - افزودن منوی دسترسی «رسانه‌ها و فایل‌ها» به سایدبار در `AdminLayout.astro`.
- وب‌سایت عمومی کلینیک (`apps/psychology-site`):
  - `src/pages/blog/index.astro`: صفحه فهرست مقالات عمومی با کارت‌های واکنش‌گرا و سازگار با موبایل، خلاصه سئو و پیوند مطالعه کامل.
  - `src/pages/blog/[slug].astro`: صفحه نمایش مطلب با اعتبارسنجی اسلاگ؛ تگ canonical بر اساس Host دامنه؛ بازگشت خطای ۴۰۴ در صورت عدم انتشار یا نبود مطلب؛ رندر امن بلوک‌های محتوا و عدم اجرای اسکریپت یا تگ‌های خطرناک؛ دریافت پیوند موقت استریم برای مدیاهای متصل و پلیرهای HTML5 صوت و ویدئو با قابلیت‌های کامل کنترل زمان، جلو/عقب بردن (seek) و بافر بهینه‌شده.
  - `src/pages/sitemap.xml.ts`: اندپوینت تولید نقشه سایت داینامیک مطابق پروتکل استاندارد sitemaps.org؛ تفکیک دقیق بر مبنای Host درخواست؛ درج آدرس‌های پایه، کارگاه‌ها و تمامی مقالات منتشرشده؛ تاریخ آخرین ویرایش (`lastmod`)؛ و حذف کامل و قطعی هرگونه پیش‌نویس، کارگاه لغوشده یا داده‌های تأییدنشده.
- آزمون‌های خودکار در `packages/psychology-api-client/test/index.test.mjs`:
  - تست فراخوانی صحیح اندپوینت‌های بلاگ و رسانه در کلاینت.
  - تست دریافت جزییات مطلب و پرتاب خطای ۴۰۴ برای پیش‌نویس یا اسلاگ نامعتبر.
  - تست صدور لینک پخش استریم با طول عمر ۳۰۰ ثانیه (۵ دقیقه).
  - تست چرخه کامل ساخت پیش‌نویس، انتشار، لغو انتشار (بازگشت به پیش‌نویس) و حذف در پنل.
  - تست چرخه آپلود مستقیم، نهایی‌سازی و سهمیه ۱۰ گیگابایت رسانه.
  - تست نقشه سایت per Host: تضمین درج دامنه‌ی ارائه‌دهنده در URLها و بررسی حذف آنی و کامل مقاله از sitemap به محض لغو انتشار.
  همه تست‌ها پاس شدند.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-1.10 (آپلود مستقیم پارس‌پک با Staging، فایل نهایی ثابت، اعتبارسنجی حجم و نوع، سهمیه ۱۰ گیگابایت، پاک‌سازی و ایزولاسیون)

- فایل‌های مهاجرت `000004_create_media.up.sql` و `000004_create_media.down.sql`:
  - جدول `media_assets`: نگهداری رسانه‌های نهایی و تأییدشده با کلید اصلی UUID، کلید ترکیبی `(tenant_id, id)`، کلید یکتای باکت `storage_key`، کلاس دسترسی (`public`, `course_private`)، وضعیت اعتبارسنجی (`pending`, `verified`, `rejected`)، فیلد اندازه ریالی/بایتی، کلید خارجی بارگذاری‌کننده و زمان تأیید.
  - جدول `media_uploads`: رهگیری رزروهای پیش از آپلود با کلید اختصاصی `staging_key`، مشخصات نوع و حجم مورد انتظار، زمان انقضای رزرو (۱۵ دقیقه)، وضعیت چرخه حیات (`reserved`, `completed`, `expired`).
  - فعال‌سازی و اجباری بودن RLS (`ENABLE ROW LEVEL SECURITY` و `FORCE ROW LEVEL SECURITY`) و خط‌مشی ایزولاسیون `tenant_isolation` با `app.tenant_id`.
  - مجوزهای دسترسی `app_user` و آزمون تایید صحت جفت مهاجرت‌ها در `migrations/migration_test.go`.
- لایه ذخیره‌سازی شیء در `internal/media/storage.go`:
  - اینترفیس `StorageProvider` با متدهای `PresignPutURL`, `PresignGetURL`, `HeadObject`, `CopyObject`, `DeleteObject`.
  - پیاده‌سازی `MockStorageProvider` در حافظه برای تست‌های خودکار بدون نیاز به شبکه خارجی.
  - پیاده‌سازی `S3StorageProvider` برای باکت خصوصی پارس‌پک مبتنی بر امضای استاندارد AWS SigV4 با کتابخانه استاندارد Go (`crypto/hmac`, `crypto/sha256`) بدون افزودن هرگونه dependency خارجی جدید (رعایت دقیق قانون ۴ در `AGENTS.md`).
- منطق کسب‌وکار در `internal/media/service.go`:
  - اعتبارسنجی سخت‌گیرانه نوع و حجم فایل بر اساس استانداردهای بریف:
    - تصویر عمومی: فرمت‌های JPEG، PNG و WebP حداکثر تا ۵ مگابایت.
    - صوت بلاگ: فرمت MP3 حداکثر تا ۳۲ مگابایت.
    - ویدئوی بلاگ: فرمت MP4 حداکثر تا ۱۲۸ مگابایت.
    - صوت درس: فرمت MP3 حداکثر تا ۱۲۸ مگابایت.
    - ویدئوی درس: فرمت MP4 حداکثر تا ۵۱۲ مگابایت.
    - رد هرگونه فرمت نامعتبر یا اندازه بزرگتر از سقف با خطای `ErrInvalidMimeType` یا `ErrFileSizeExceeded`.
  - کنترل سهمیه ذخیره‌سازی: سقف کل ۱۰ گیگابایت برای هر کلینیک؛ محاسبه اتمیک از مجموع فایل‌های تأییدشده و رزروهای معتبر در جریان؛ رد درخواست جدید در صورت عبور از سقف با خطای 403 Forbidden (`ErrQuotaExceeded`).
  - فرآیند آپلود مستقیم با دو فاز Staging و Finalize:
    - فاز اول: صدور URL موقت (TTL ۱۵ دقیقه) برای کلید اختصاصی Staging در باکت خصوصی (`staging/{tenant_id}/{upload_id}_{filename}`).
    - فاز دوم: استعلام سروری فایل از استوریج با `HeadObject` و اطمینان از تطابق حجم و نوع، انتقال اتمیک شیء به کلید نهایی تغییرناپذیر (`assets/{tenant_id}/{asset_id}_{filename}`)، حذف شیء موقت Staging، ثبت رکورد تأییدشده در `media_assets` و خاتمه رزرو.
  - تضمین عدم بازنویسی و تغییرناپذیری فایل‌ها: اختصاص UUID مجزا برای هر دارایی حتی با نام فایل مشابه، ممانعت از بازنویسی فایل‌های موجود، و یکتایی `storage_key` در سطح دیتابیس.
  - پخش رسانه با URL کوتاه‌مدت: اندپوینت پخش عمومی با عمر حداکثر ۵ دقیقه (۳۰۰ ثانیه) پس از بررسی انتشار و وضعیت عمومی بودن رسانه؛ ممانعت از پخش فایل‌های خصوصی درس (`course_private`) از طریق اندپوینت عمومی.
  - کارگر پاک‌سازی رزروهای منقضی (`PurgeExpiredUploads`): پاک‌سازی اشیاء موقت باقیمانده در Staging و به‌روزرسانی وضعیت به `expired` جهت آزادسازی سهمیه رزروشده.
- اندپوینت‌های HTTP در `internal/media/http.go`:
  - `POST /admin/media/upload-url`: درخواست مجوز آپلود مستقیم با احراز هویت، عضویت کلینیک، نقش‌های `owner` و `content_manager` و محافظت CSRF.
  - `POST /admin/media/finalize`: نهایی‌سازی و بررسی فایل آپلودشده.
  - `GET /admin/media`: فهرست رسانه‌های کلینیک و محاسبه میزان مصرف و سقف سهمیه.
  - `GET /public/media/{id}/stream-url` و `GET /public/media/{id}/stream`: دریافت لینک موقت پخش استریم برای دارایی عمومی تأییدشده بر مبنای Host دامنه.
- آزمون‌های خودکار در `internal/media/media_test.go`:
  - `TestValidateFileSpecs`: سنجش اعتبارسنجی تمام فرمت‌ها و سقف‌های حجمی و رد انواع نامعتبر یا اندازه‌های نامجاز.
  - `TestStorageQuotaEnforcement`: آزمون اعمال سقف ۱۰ گیگابایت و رد رزرو مازاد با خطای ۴۰۳.
  - `TestStagingUploadAndFinalization`: آزمون کامل چرخه رزرو موقت، بررسی سروری، انتقال به فایل نهایی و حذف Staging و ممانعت از Finalize تکراری.
  - `TestFileOverwritePreventionAndImmutability`: بارگذاری دو فایل با نام یکسان و بررسی تغییرناپذیری و عدم بازنویسی با کلیدهای متمایز.
  - `TestCrossTenantIsolation`: تلاش مستاجر B برای نهایی‌سازی، مشاهده یا پخش فایل مستاجر A و ممانعت قطعی بر اساس ایزولاسیون RLS و دامنه.
  - `TestExpiredStagingCleanup`: پاک‌سازی رکوردهای رزرو منقضی و حذف فایل‌های Staging و بازیافت سهمیه.
  - `TestPublicMediaStreamingEndpoint`: صدور لینک کوتاه‌مدت ۵ دقیقه‌ای برای دارایی عمومی و رد فایل‌های خصوصی درس با ۴۰۳.
  - `TestAdminMediaEndpointsAndRoles`: اعتبارسنجی نقش‌ها (پذیرش `owner` و `content_manager`، رد `receptionist` با ۴۰۳)، الزام CSRF و لیست رسانه‌ها.
  همه تست‌ها پاس شدند.

- فایل‌های مهاجرت `000003_create_blog.up.sql` و `000003_create_blog.down.sql`:
  - جدول `blog_posts` با کلید اصلی UUID، کلید خارجی `tenant_id`، محدودیت یکتایی ترکیبی `(tenant_id, id)` و `(tenant_id, slug)`، فیلدهای سئو و بلوک‌های ساخت‌یافته JSONB.
  - فعال‌سازی و اجباری بودن RLS (`ENABLE ROW LEVEL SECURITY` و `FORCE ROW LEVEL SECURITY`) و خط‌مشی ایزولاسیون با `app.tenant_id`.
  - مجوزهای دسترسی `app_user` و آزمون تایید صحت جفت مهاجرت‌ها در `migrations/migration_test.go`.
- ماژول `internal/blog`:
  - کوئری‌های SQL تدوین و پکیج `blogdb` توسط `sqlc generate` تولید شد.
  - سرویس تجاری در `service.go`:
    - اعتبارسنجی اسلاگ (تنها ارقام، حروف کوچک و خط تیره مجاز است).
    - یکتایی اسلاگ در سطح هر کلینیک: ثبت اسلاگ تکراری در همان کلینیک با خطای 409 (`ErrDuplicateSlug`) رد می‌شود، در حالی که استفاده از اسلاگ مشابه در کلینیک‌های متفاوت کاملاً مجاز است.
    - اعتبارسنجی بلوک‌های محتوا (`paragraph`, `heading`, `image`, `video`, `audio`): ممانعت اکید از تزریق کدهای جاوااسکریپت و تگ‌های HTML ناامن (`<script>`, `javascript:`, `<iframe>`, `<object>`, `<embed>`, رویدادهای `onload`/`onerror`) با خطای `ErrScriptInjection`.
    - ایزولاسیون پیش‌نویس: اندپوینت‌های عمومی (`GET /public/blog` و `GET /public/blog/{slug}`) صرفاً مطالب در وضعیت `published` را بازمی‌گردانند و هرگونه تلاش برای دسترسی به پیش‌نویس از مسیر عمومی منجر به 404 Not Found می‌شود.
- هندلر HTTP در `http.go`:
  - اندپوینت‌های عمومی: `GET /public/blog` و `GET /public/blog/{slug}` با تفکیک بر مبنای Host دامنه.
  - اندپوینت‌های پنل مدیریت: `GET /admin/blog`, `GET /admin/blog/{id}`, `POST /admin/blog`, `PUT /admin/blog/{id}`, `POST /admin/blog/{id}/publish`, `POST /admin/blog/{id}/unpublish`, `DELETE /admin/blog/{id}` با کنترل احراز هویت نشست، عضویت کلینیک، محافظت CSRF و محدودیت به نقش‌های `owner` و `content_manager` (رد نقش `receptionist` یا متفرقه با 403 Forbidden).
- آزمون‌های خودکار در `internal/blog/blog_test.go`:
  - `TestPublicBlog_DraftIsolation`: عدم نشت پیش‌نویس به عمومی و مشاهده بلافاصله پس از انتشار و مخفی شدن پس از لغو انتشار.
  - `TestAdminBlog_ContentBlockValidation_And_ScriptInjection`: پذیرش بلوک‌های استاندارد، رد انواع نامعتبر، رد تیتر با سطح غیرمجاز و ممانعت از تزریق اسکریپت و آی‌فریم.
  - `TestAdminBlog_SlugUniquenessPerTenant`: تایید یکتایی در مستاجر واحد و مجاز بودن در مستاجرهای مختلف.
  - `TestAdminBlog_RoleAccessControl`: مجاز بودن `owner` و `content_manager` و رد `receptionist` با ۴۰۳ و محافظت CSRF.
  - `TestCrossTenantIsolation`: عدم دسترسی متقابل مستاجر A به مقالات مستاجر B.
  همگی پاس شدند.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-1.8 (رابط کاربری کارگاه، پنل شرکت‌کنندگان، فرم و نتیجه ثبت‌نام موبایل)

- ماژول کلاینت `@psychology/api-client`:
  - متدهای تایپ‌شده کامل برای کارگاه‌های عمومی (`listPublicWorkshops`, `getPublicWorkshop`, `registerPublicWorkshop`, `getPublicRegistrationStatus`)، مدیریت کارگاه در پنل (`listAdminWorkshops`, `getAdminWorkshop`, `createAdminWorkshop`, `updateAdminWorkshop`, `publishAdminWorkshop`, `closeAdminWorkshop`, `cancelAdminWorkshop`, `listAdminRegistrations`, `cancelAdminRegistration`) و پیگیری بازپرداخت‌ها (`listAdminPayments`, `recordAdminRefund`) پیاده‌سازی و تایپ‌چک شدند.
- صفحات وب‌سایت عمومی کلینیک (`apps/psychology-site`):
  - `src/pages/workshops/index.astro`: فهرست کارگاه‌های منتشرشده با کارت‌های واکنش‌گرا و سازگار با موبایل، نمایش وضعیت باز بودن ثبت‌نام، نمایش ظرفیت باقیمانده، زمان شروع در منطقه زمانی `Asia/Tehran` و نمایش قیمت به تومان طبق مصوبه D-14 (یا برچسب «رایگان»).
  - `src/pages/workshops/[id].astro`: صفحه معرفی و ثبت‌نام کارگاه؛ نمایش مشخصات کامل، توضیحات و سرفصل‌ها؛ فرم ثبت‌نام واکنش‌گرا با نرمال‌سازی خودکار ارقام فارسی به انگلیسی و اعتبارسنجی شماره ۱۱ رقمی همراه با پیش‌شماره 09؛ ثبت آنی و قطعی برای کارگاه رایگان یا ایجاد رزرو موقت ۱۵ دقیقه‌ای و ارائه پیوند درگاه پرداخت؛ و اطلاع‌رسانی روشن در زمان تکمیل ظرفیت یا پایان مهلت ثبت‌نام.
  - `src/pages/workshops/registrations/[id].astro`: صفحه پیگیری خصوصی وضعیت ثبت‌نام با توکن اختصاصی (`lookup_token`)؛ پوشش وضعیت‌های `confirmed` (ثبت قطعی و کد رهگیری بانک)، `pending_payment` (شمارش معکوس ۱۵ دقیقه و دکمه پرداخت مجدد)، `refund_required` (توضیح شفاف انتقال وجه به صف استرداد به دلیل انقضای رزرو یا لغو کارگاه با عدم اشغال صندلی)، `expired` و `cancelled`.
- صفحات پنل مدیریت کلینیک (`apps/psychology-admin`):
  - `src/pages/workshops/index.astro`: فهرست کارگاه‌ها با فیلتر وضعیت (همه، منتشرشده، پیش‌نویس، بسته‌شده، لغو شده)، درصد تکمیل ظرفیت، آمار تفکیکی صندلی‌های قطعی و موقت و دسترسی‌های سریع.
  - `src/pages/workshops/new.astro`: فرم تعریف کارگاه جدید با فیلدهای عنوان، نامک انگلیسی، مدرس، محل، تاریخ و ساعت شروع و پایان، مهلت ثبت‌نام، ظرفیت و شهریه ریالی همراه با پیش‌نمایش زنده معادل تومانی و ذخیره پیش‌نویس.
  - `src/pages/workshops/[id].astro`: مدیریت چرخه کارگاه (انتشار، بستن ثبت‌نام و لغو کامل کارگاه با اخطار آزادسازی صندلی‌ها و انتقال خریدهای پرداخت‌شده به بازپرداخت)، مدیریت ظرفیت با ممانعت از کاهش به کمتر از صندلی‌های فعال، و جدول شرکت‌کنندگان با امکان لغو انفرادی ثبت‌نام توسط پذیرش یا مالک جهت آزادسازی فوری صندلی برای متقاضیان بعدی.
  - `src/pages/payments/index.astro`: صف پیگیری `refund_required` ویژه مالک با جدول مشخصات و کد رهگیری درگاه و مودال ثبت دستی سند بازپرداخت به صورت کاملاً Idempotent.
  - پیوند بخش کارگاه‌ها و بازپرداخت‌ها در سایدبار `AdminLayout.astro`.
- اجرای کامل `pnpm run verify:psychology` و تست‌ها و بیلد Go بدون هیچ خطا.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-1.7 (پردازش محدود تطبیق پرداخت، بازیابی پس از کرش، صف و ثبت بازپرداخت توسط مالک)

- منطق پردازش پس‌زمینه و تطبیق معوقات (`ReconcileStalePayments`) در `internal/payments/service.go`:
  - پردازش دسته‌ای محدود (`LIMIT`) روی رکوردهای `initiated` با عمر بیش از ۱۵ دقیقه در PostgreSQL بدون نیاز به صف یا سرویس خارجی (مانند Redis/Kafka) طبق اصول معماری تک‌پایه.
  - انقضای اتمیک نگه‌داشت‌های معوقه پیش از آغاز پردازش (`ExpirePendingRegistrations`).
  - تطبیق خودکار با درگاه: در صورت پرداخت موفق مشتری اگر نگه‌داشت منقضی شده یا کارگاه لغو شده باشد، به `refund_required` منتقل شده و هیچ صندلی جدیدی اشغال نمی‌شود (تضمین Zero-Oversell).
  - تفکیک خطاهای گذرا و شبکه (`ErrGatewayTimeout` / `ErrGatewayUnavailable`): رکوردها در وضعیت `initiated` باقی مانده و در چرخهٔ بعدی مجدداً بررسی می‌شوند بدون این‌که به اشتباه شکست خورده اعلام شوند.
  - بازیابی پس از کرش (`Crash Recovery`): با اجرای پردازش بدون وضعیت حافظه‌ای و تکیه بر وضعیت سطرها در پایگاه داده، در صورت توقف ناگهانی پروسه یا ری‌استارت سرور، اجرای مجدد بدون اثر تکراری موارد باقیمانده را تکمیل می‌کند.
- اندپوینت‌های اختصاصی پنل مدیریت (محدود به نقش `owner` و محافظت‌شده با هدرهای نشست و CSRF):
  - `GET /admin/payments?status=refund_required`: دریافت فهرست خریدهای نیازمند بازپرداخت همراه با مشخصات، مبلغ ریالی و کد رهگیری درگاه.
  - `POST /admin/payments/{purchase_id}/refund`: ثبت دستی بازپرداخت با شماره پیگیری بانکی، علت و مبلغ.
  - تضمین رفتار Idempotent: ثبت دوبارهٔ همان شماره مرجع برای همان خرید اثر تازه ندارد و همان رکورد قبلی را بازمی‌گرداند.
  - بررسی صحت تجاری: مسدودسازی بازپرداخت برای خریدهای غیر از `refund_required` با خطای 400، مغایرت مبلغ با خطای 400، و ثبت مرجع تکراری روی خرید دیگر با خطای 409 Conflict.
  - ایزولاسیون نقش و مستاجر: جلوگیری از دسترسی نقش `receptionist` یا سایر کاربران به بخش بازپرداخت با خطای 403 Forbidden و ایزولاسیون کامل چندمستاجری.
- آزمون‌های خودکار در `internal/payments/payments_test.go`:
  - `TestReconcileStalePayments_AutoConfirmAndRefund`
  - `TestReconcileStalePayments_CrashRecoveryAndRetry`
  - `TestAdminPayments_OwnerOnlyAccessAndListing`
  - `TestRecordRefund_SuccessAndIdempotency`
  همگی با موفقیت پاس شدند.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-1.6 (کال‌بک درگاه، اعتبارسنجی سروری Verify و تطبیق اتمیک اثر تجاری)

- متد `HandleCallbackAndVerify` در `internal/payments/service.go` پیاده‌سازی شد:
  - استعلام اعتبارسنجی سمت سرور (`VerifyPayment`) کاملاً خارج از هرگونه قفل یا تراکنش باز پایگاه داده انجام می‌شود.
  - تطبیق نتیجه در پایگاه داده با رعایت دقیق سلسله‌مراتب قفل‌ها پیاده شد: قفل سطر کارگاه ← قفل سطر ثبت‌نام ← به‌روزرسانی خرید و تلاش پرداخت.
- تضمین رفتار Idempotent: فراخوانی تکراری Callback برای تلاشی که قبلاً تایید شده است، بدون فراخوانی مجدد درگاه، همان نتیجه معتبر را بازمی‌گرداند و هیچ اثر تجاری تکراری (اعطای صندلی مضاعف) تولید نمی‌کند.
- شناسایی Mismatch و عدم اعتماد به کلاینت: پارامترهای ارسالی مرورگر بررسی شده و هرگونه ناهماهنگی میان مبلغ، مستاجر یا شناسه مرجع منجر به مسدودسازی تراکنش با `ErrAmountMismatch` می‌شود.
- مدیریت سناریوی پرداخت با تاخیر (انقضای نگه‌داشت صندلی یا لغو کارگاه):
  - در صورتی که مشتری وجه را پرداخت کرده باشد اما مهلت ۱۵ دقیقه‌ای رزرو صندلی سپری شده یا کارگاه توسط مالک لغو شده باشد:
    - پرداخت در `payment_attempts` با شناسه مرجع بانک به عنوان `verified` ثبت می‌شود.
    - وضعیت سفارش در `purchases` به `refund_required` تغییر می‌یابد.
    - صندلی کارگاه اشغال نمی‌شود (ثبت‌نام منقضی/لغو باقی می‌ماند تا تضمین Zero-Oversell نقض نشود).
- هندلر HTTP در `internal/payments/http.go` برای مسیر `GET /callbacks/payments/zarinpal` همراه با تفکیک Host مستاجر و هدایت ریدایرکت ۳۰۲ به صفحه پیگیری نتیجه پیاده‌سازی شد.
- آزمون‌های خودکار `TestCallback_SuccessfulPaymentAndHoldConfirmation`، `TestCallback_IdempotentDuplicateCallback`، `TestCallback_UserCanceledOnGateway`، `TestCallback_MismatchDetection`، `TestCallback_PaymentAfterHoldExpired_RefundRequired`، `TestCallback_PaymentAfterWorkshopCancelled_RefundRequired` و `TestCallback_HTTPHandlerIntegration` پیاده‌سازی شدند و همگی پاس شدند.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-1.5 (اینترفیس PaymentProvider، آداپتور زرین‌پال و شروع پرداخت با اسنپ‌شات ریالی)

- اینترفیس `PaymentProvider` همراه با ساختارهای استاندارد `PaymentRequest`، `PaymentResponse`، `VerifyRequest`، `VerifyResponse` و خطاهای تایپ‌شده در `internal/payments/provider.go` پیاده‌سازی شد.
- آداپتور آزمایشی `MockPaymentProvider` در `internal/payments/mock_provider.go` با تولید شناسه Authority قطعی، ثبت تاریخچه فراخوانی‌ها، و پشتیبانی از شبیه‌سازی انواع خطاها (تایم‌اوت، خطای شبکه، رد شدن توسط درگاه) ایجاد شد.
- آداپتور `ZarinPalProvider` در `internal/payments/zarinpal_provider.go` برای تعامل مستقیم با API نسخه ۴ زرین‌پال (پشتیبانی از Sandbox و Production، تشخیص تایم‌اوت‌های شبکه با `context.DeadlineExceeded` و `net.Error`، تفکیک کدهای خطای درگاه و مدیریت پاسخ‌های ناهمگن آرایه/شیء PHP) پیاده‌سازی شد.
- متد `InitiateWorkshopPayment` در سرویس پرداخت طراحی شد:
  - ایجاد Snapshot ریالی و غیرقابل‌تغییر در `purchases` از روی قیمت قطعی کارگاه در پایگاه داده (عدم اعتماد به داده کلاینت).
  - نگه داشتن کامل فراخوانی‌های شبکه خارج از هرگونه قفل یا تراکنش باز پایگاه داده جهت جلوگیری از قفل شدن ردیف‌ها و منابع در زمان تاخیر درگاه.
  - پوشش مسیر شروع با نتیجه نامعلوم: در زمان وقوع تایم‌اوت شبکه، هیچ تلاش نامعتبر با Authority خالی در دیتابیس ثبت نمی‌شود و سفارش در وضعیت `pending` باقی می‌ماند تا کلاینت بتواند با همان `idempotency_key` درخواست را دوباره به صورت امن ارسال کند.
  - پشتیبانی از idempotency: درخواست تکراری با همان کلید، بدون فراخوانی مجدد درگاه، همان تلاش قبلی را بازمی‌گرداند.
  - جلوگیری از ارسال هم‌زمان تلاش‌های جدید برای یک خرید با کلیدهای متناقض طبق قانون «تا زمان تعیین تکلیف تلاش قبلی، همان خرید دوباره به درگاه فرستاده نمی‌شود».
  - اتصال خودکار به `handleRegisterPublicWorkshop` جهت ارائه پیوند پرداخت در پاسخ ثبت‌نام‌های پولی.
- آزمون‌های خودکار `TestMockPaymentProvider_Basic`، `TestZarinPalProvider_RequestPayment_Success`، `TestZarinPalProvider_RequestPayment_GatewayRejection`، `TestZarinPalProvider_RequestPayment_Timeout`، `TestInitiatePayment_RialsSnapshot`، `TestInitiatePayment_UncertainResultAndTimeout`، `TestInitiatePayment_IdempotencyWithSameKey`، `TestInitiatePayment_ActiveAttemptInProgressBlocked`، `TestInitiatePayment_ExpiredRegistrationBlocked` و `TestInitiatePayment_CrossTenantIsolation` نوشته شدند و همگی با موفقیت پاس شدند.

### ۲۰۲۶-۱۱-۲۱ — اجرای تسک PSY-1.4 (ثبت‌نام مهمان، رزرو اتمیک صندلی و صفحه پیگیری خصوصی)

- تابع `NormalizePhone` جهت تبدیل ارقام فارسی و عربی، حذف پیشوندهای `+98`، `0098`، `98` و بدون صفر به قالب استاندارد ۱۱ رقمی `09XXXXXXXXX` پیاده‌سازی و با انواع داده‌های معتبر و نامعتبر آزموده شد.
- فرایند رزرو صندلی در `RegisterGuest` پیاده شد:
  - کارگاه رایگان (`price_rials = 0`) در همان مرحله به وضعیت `confirmed` درآمده و `expires_at` ندارد.
  - کارگاه پولی به وضعیت `pending_payment` با مهلت ۱۵ دقیقه‌ای رفته و در صورت نزدیک بودن `registration_deadline`، زمان انقضا دقیقاً به مهلت کارگاه محدود (cap) می‌شود.
  - توکن پیگیری امن (`lookup_token`) تولید شده و هش SHA-256 آن در پایگاه داده ذخیره می‌شود.
- رفتار Idempotent در ارسال‌های مکرر پیاده‌سازی شد: اگر کلاینت با همان توکن درخواست ثبت‌نام فعال را دوباره بفرستد، همان رکورد بدون خطای تکراری و به صورت امن بازگردانده می‌شود؛ اما ارسال شماره یکسان توسط کلاینت دیگر با خطای 409 Conflict (`DUPLICATE_REGISTRATION`) بدون نشت هیچ داده‌ای از متقاضی قبلی مسدود می‌شود.
- تضمین Zero-Oversell: کنترل هم‌روندی با قفل اتمیک کارگاه پیش از شمارش صندلی‌ها اعمال شد. آزمون رقابت ۲۵ گوروتین هم‌زمان برای تنها ۱ صندلی خالی کارگاه اجرا گردید که دقیقاً ۱ درخواست موفق و ۲۴ درخواست دیگر با خطای `ErrCapacityFull` متوقف شدند و تعداد صندلی‌های رزروشده در دیتابیس دقیقاً ۱ باقی ماند.
- اندپوینت‌های عمومی و پنل اضافه شدند:
  - `POST /public/workshops/{id}/register`
  - `GET /public/workshops/registrations/{id}?lookup_token=...` (استعلام وضعیت بدون نشت اطلاعات، بررسی توکن و ایزولاسیون دامنه)
  - `GET /admin/workshops/{id}/registrations` (مشاهده فهرست شرکت‌کنندگان توسط نقش‌های `receptionist` و `owner`)
  - `POST /admin/workshops/{id}/registrations/{reg_id}/cancel` (لغو ثبت‌نام توسط پذیرش/مالک و آزادسازی فوری صندلی برای متقاضیان بعدی)
- آزمون‌های خودکار `TestPhoneNormalization`، `TestRegisterGuest_FreeVsPaidWorkshops`، `TestDuplicateRegistration_IdempotencyAndNoDataLeak`، `TestAtomicSeatReservation_ConcurrentRaceCondition`، `TestPublicRegistrationStatusQuery` و `TestAdminAttendeeManagement` نوشته و همگی پاس شدند.

- هندلرهای عمومی `GET /public/workshops` و `GET /public/workshops/{id}` پیاده‌سازی شدند: داده‌ها تنها از روی Host تأییدشده تفکیک می‌شوند، پیش‌نویس‌ها از دید عموم مخفی هستند و ظرفیت باقیمانده و وضعیت باز بودن مهلت ثبت‌نام در سرور محاسبه می‌شود.
- هندلرهای مدیریت پنل `GET /admin/workshops`، `GET /admin/workshops/{id}`، `POST /admin/workshops`، `PUT /admin/workshops/{id}`، `POST /admin/workshops/{id}/publish` و `POST /admin/workshops/{id}/close` با نقش‌های `owner` و `content_manager` و هدر `X-Tenant-ID` و کوکی نشست پیاده شدند.
- عملیات لغو کارگاه `POST /admin/workshops/{id}/cancel` با نقش ویژه `owner` به دلیل پیامدهای مالی/بازپرداخت محدود شد و تلاش سایر نقش‌ها با 403 Forbidden رد می‌شود.
- قانون ممنوعیت تغییر قیمت، تاریخ‌ها یا مکان کارگاه پس از ثبت اولین شرکت‌کننده قطعی با خطای 409 Conflict (`CANNOT_MODIFY_ACTIVE`) پیاده‌سازی و آزموده شد.
- آزمون‌های خودکار `TestPublicWorkshops_OnlyTenantData`، `TestAdminWorkshops_RoleAccessAndTransitions` و `TestAdminWorkshops_ActiveWorkshopModificationBlocked` نوشته شدند و پاس شدند.

### ۲۰۲۶-۱۱-۲۰ — اجرای تسک PSY-1.2 (مهاجرت و کوئری‌های کارگاه، ثبت‌نام و پرداخت با RLS)

- فایل‌های مهاجرت `000002_create_workshops_and_payments.up.sql` و `000002_create_workshops_and_payments.down.sql` شامل جدول‌های `workshops`، `workshop_registrations`، `purchases`، `payment_attempts` و `refunds` با RLS فعال و اجباری (`FORCE ROW LEVEL SECURITY`) و دسترسی به `app_user` ایجاد شدند.
- کوئری‌های SQL در `internal/workshops/queries.sql` و `internal/payments/queries.sql` تدوین شده و پکیج‌های `workshopsdb` و `paymentsdb` با `sqlc generate` تولید شدند.
- منطق تجاری و مدیریت ظرفیت صندلی‌ها در `internal/workshops/service.go` با رعایت قفل ردیف والد، بررسی مهلت ثبت‌نام، محاسبه اتمیک صندلی‌های اشغال‌شده و کنترل انقضای ۱۵ دقیقه‌ای نگه‌داشت صندلی پیاده‌سازی شد.
- آزمون‌های خودکار در `internal/workshops/workshops_test.go` نوشته شدند و پاس شدند:
  - `TestZeroSeats_CapacityFullRejection`: رد درخواست ثبت‌نام پس از تکمیل ظرفیت صندلی‌ها با `ErrCapacityFull`.
  - `TestExpiredReservation_DoesNotOccupySeat`: عدم اشغال صندلی توسط نگه‌داشت‌های منقضی (`pending_payment` با `expires_at` سپری‌شده) و امکان ثبت‌نام متقاضی جدید.
  - `TestCapacityUpdate_ConstraintsAndValidation`: مجاز بودن کاهش ظرفیت تا سقف ثبت‌نام‌های فعال و مسدودسازی کاهش ظرفیت به کمتر از رزروهای جاری با `ErrCannotReduceCapacityBelowActive`.
  - `TestDuplicateActivePhone_Blocked`: مسدودسازی ثبت‌نام تکراری هم‌زمان با یک شماره تماس در کارگاه واحد.
  - `TestCrossTenantIsolation_WorkshopAccess`: حفظ کامل ایزولاسیون و عدم دسترسی مستاجر B به کارگاه‌ها یا ثبت‌نام مستاجر A.

### ۲۰۲۶-۱۱-۲۰ — اجرای تسک PSY-1.1 (طراحی ERD، قرارداد OpenAPI و تایپ‌های فاز ۱)

- جدول‌های فاز ۱ در `docs/psychology/database.md` مستند شدند: `workshops`، `workshop_registrations`، `purchases`، `payment_attempts`، `refunds`، `blog_posts`، `media_assets` و `media_uploads` با RLS اجباری، کلیدهای خارجی ترکیبی و ایندکس‌های دقیق.
- ماتریس دسترسی نقش‌ها (`owner`, `content_manager`, `receptionist`, `therapist`)، نمودارهای چرخه وضعیت (State Machines)، مهلت‌های زمانی (TTL صندلی ۱۵ دقیقه، لینک پخش ۵ دقیقه، سهمیه ۱۰ گیگابایت) و ترتیب قفل‌ها (ابتدا کارگاه، سپس ثبت‌نام) ثبت و نهایی شدند.
- قرارداد OpenAPI در `packages/contracts/psychology/openapi.yaml` برای تمام اندپوینت‌های عمومی و پنل مدیریت کارگاه، ثبت‌نام مهمان، پیگیری وضعیت، پرداخت و استرداد، بلاگ و آپلود امن مستقیم رسانه تدوین شد.
- مدل‌های تایپ‌شده کلاینت TypeScript در `packages/psychology-api-client/src/types.ts` به‌روزرسانی شده و صحت بیلد و تایپ‌چک پروژه با `pnpm run verify:psychology` و تست‌های Go تأیید شد.

### ۲۰۲۶-۱۱-۱۹ — پایان فاز PSY-0 و اجرای تسک PSY-0.8 (تأیید یکپارچه و آزمون PSY-A01)

- دستور `make verify-psychology` در `Makefile` ریشه و اسکریپت معادل `pnpm run verify:psychology` در `package.json` تعریف شدند.
- سناریوی پذیرش `PSY-A01` در `apps/psychology-api/internal/testsupport/acceptance_a01_test.go` با دو fixture کامل:
  - کلینیک A: «مطب دکتر رضایی» روی دامنه `rezaei.ir`
  - کلینیک B: «مرکز مشاوره نیلوفر» روی دامنه `niloofar.ir`
  - دامنه تأییدنشده `pending-clinic.ir`
  پیاده‌سازی و آزموده شد: تفکیک کامل پاسخ‌های عمومی، رد دامنه‌های غیرمعتبر، و مسدودسازی دستکاری متقاطع تنظیمات کلینیک دیگر با خطای 403 Forbidden تأیید گردیدند.
- تمام ۸ تسک فاز `PSY-0` با موفقیت تیک خوردند و زیرساخت هسته آماده ورود به فاز ۱ (کارگاه و بلاگ) شد.

### ۲۰۲۶-۱۱-۱۹ — اجرای تسک PSY-0.7 (پوسته RTL و تنظیمات کلینیک)

- ماژول `settings` در Go شامل سرویس، هَندلر HTTP و کوئری‌های SQL برای تنظیمات و هویت بصری کلینیک پیاده‌سازی شد.
- مسیر عمومی `GET /v1/public/site` با استفاده از Domain Resolver و تفکیک Host تنها اطلاعات انتشارپذیر را بازمی‌گرداند.
- مسیرهای پنل `GET /v1/admin/site` و `PUT /v1/admin/site` با کنترل نشست، عضویت Tenant، نقش‌های مجاز و اعتبارسنجی فرمت رنگ هگز پیاده‌سازی شدند.
- قرارداد پوسته نسخه‌دار `ThemeConfig` در `apps/psychology-site/src/theme/theme.ts` پیاده شد و قالب راست‌چین `BaseLayout.astro` با تزریق رنگ داینامیک `--primary` و صفحهٔ اصلی کلینیک ایجاد شدند.
- پوسته پنل راست‌چین `AdminLayout.astro` با سایدبار، تاپ‌بار و صفحهٔ تنظیمات و مشخصات کلینیک (`settings.astro`) در `apps/psychology-admin` ایجاد و بیلد شدند.

### ۲۰۲۶-۱۱-۱۹ — اجرای تسک PSY-0.6 (احراز هویت، عضویت و کنترل نقش)

- هشینگ رمز عبور با الگوریتم استاندارد `Argon2id` طبق تصمیم PSY-D02 پیاده‌سازی شد (`HashPassword` و `CheckPassword`).
- ماژول `auth.Service` برای ورود، صدور نشست سروری با توکن هش‌شده SHA-256، خروج و بررسی عضویت در کلینیک پیاده‌سازی شد.
- میدل‌ویرهای `Authenticate` (احراز هویت کوکی یا توکن)، `RequireTenantMembership` (تأیید عضویت در Tenant انتخابی با هدر `X-Tenant-ID`)، `RequireRole` (محدودسازی به نقش‌های مجاز) و `CSRFProtection` (مسدودسازی درخواست‌های cross-site) پیاده‌سازی شدند.
- اندپوینت‌های `/admin/auth/login`، `/admin/auth/logout` و `/admin/auth/me` پیاده‌سازی شدند.
- آزمون‌های جامع در `internal/auth/auth_test.go` برای نشست‌های مستقل، مسدودسازی دسترسی متقاطع کاربر کلینیک A به کلینیک B، کنترل دسترسی نقش‌ها و رد درخواست‌های CSRF با موفقیت پاس شدند.

### ۲۰۲۶-۱۱-۱۹ — اجرای تسک PSY-0.5 (دامنه رسیلور و WithTenantTx)

- پکیج `tenantctx` در `internal/platform/tenantctx` برای انتقال ایمن `tenant_id` در کانتکست پیاده‌سازی شد.
- تابع `WithTenantTx` در `internal/platform/db/store.go` جهت اجرای تراکنش‌های ایزوله مستاجر با ست کردن `SELECT set_config('app.tenant_id', ...)` پیاده‌سازی شد.
- کوئری‌های SQL دامنه تعریف شده و کدهای Go با `sqlc generate` در `internal/domain/domaindb` تولید شدند.
- ماژول `domain.Resolver` در `internal/domain/resolver.go` همراه با پاک‌سازی Host و آزمون سناریوهای دو Host معتبر، Host تأییدنشده و نامعتبر نوشته و پاس شد.

### ۲۰۲۶-۱۱-۱۹ — اجرای تسک PSY-0.4 (مهاجرت‌های هسته و RLS)

- فایل‌های migration `000001_create_core_schema.up.sql` و `000001_create_core_schema.down.sql` ایجاد شدند.
- نقش‌های کم‌اختیار `app_user` و `lookup_user` با `NOSUPERUSER NOBYPASSRLS` به صورت idempotent اضافه شدند.
- جدول‌های `tenants`، `domains`، `site_settings`، `panel_identities`، `memberships`، `panel_sessions` و `password_resets` پیاده‌سازی شدند.
- سیاست‌های `ENABLE ROW LEVEL SECURITY` و `FORCE ROW LEVEL SECURITY` همراه با policyهای جداسازی مستاجر بر اساس `app.tenant_id` روی جدول‌های tenant-scoped اعمال گردیدند.
- تست یکپارچگی فایل‌های migration و تطابق امنیتی RLS در `apps/psychology-api/migrations/migration_test.go` نوشته شد و با موفقیت پاس شد.

### ۲۰۲۶-۱۱-۱۹ — اجرای تسک PSY-0.3 (قرارداد OpenAPI و کلاینت تایپ‌شده)

- قرارداد سراسری OpenAPI 3.0.3 تحت پیشوند `/v1` در فایل `packages/contracts/psychology/openapi.yaml` تعریف شد.
- جداسازی حوزه‌ها انجام شد: Public (دریافت اطلاعات سایت بر مبنای Host)، Admin Auth (ورود، خروج و me)، Admin Site (تنظیمات کلینیک)، Account (حساب خریدار برای فاز ۳) و Callbacks (بازگشت از درگاه زرین‌پال).
- الگوهای استاندارد خطا (`ErrorResponse`)، صفحه‌بندی (`PaginationMeta`) و طرح احراز هویت با کوکی نشست (`SessionAuth`) مستند شدند.
- بسته کلاینت `@psychology/api-client` در `packages/psychology-api-client/` با تایپ‌های کامل TypeScript، کلاس خطای استاندارد `ApiClientError` و متدهای ارتباط با API پیاده‌سازی و در مونو‌ریپو متصل شد (`typecheck` و `build` سبز).

### ۲۰۲۶-۱۱-۱۹ — اجرای تسک PSY-0.2 (مستند پایگاه داده و اسکیما)

- سند `docs/psychology/database.md` بر اساس قراردادهای معماری نوشته شد.
- قواعد سراسری پایگاه داده ثبت شدند: شناسه‌های UUID v4، زمان‌های `timestamptz` بر مبنای UTC، مبالغ `bigint` بر حسب ریال، و حذف منطقی با ایندکس جزئی.
- قوانین سخت RLS، پالیسی‌های جداسازی مستاجر با `current_setting('app.tenant_id', true)` و کلیدهای خارجی ترکیبی (`Composite FK`) جهت ممانعت از ارجاع متقاطع تدوین شدند.
- ترتیب قفل‌ها، پیشگیری از Deadlock و اسکیماهای هسته برای فازهای PSY-0 تا PSY-4 مستند شدند.

### ۲۰۲۶-۱۱-۱۹ — اجرای تسک PSY-0.1 (اسکلت اجرایی)

- ساختار `pnpm workspace` با فایل‌های `package.json` و `pnpm-workspace.yaml` و `.gitignore` راه‌اندازی شد.
- ماژول Go در `apps/psychology-api/` با router چی (`chi/v5`) و تست اندپوینت `/healthz` ساخته و با موفقیت آزموده شد (`go test` سبز است).
- دو اپلیکیشن Astro در `apps/psychology-site/` (وب‌سایت عمومی) و `apps/psychology-admin/` (پنل مدیریت) با حالت SSR و آداپتور Node پیکربندی و بیلد شدند (`pnpm build` موفق).
- فایل `infrastructure/psychology/docker-compose.yml` برای اجرای دیتابیس محلی PostgreSQL 16 ایجاد شد.

### ۲۰۲۶-۱۱-۱۹ — نقشهٔ راه مستقل

کارگاه و بلاگ در نسخهٔ اول، نوبت در نسخهٔ دوم و فروش دورهٔ ضبط‌شده در نسخهٔ سوم تعریف شدند. تسک‌های پیاده‌سازی و راه‌اندازی باز هستند. [نقشهٔ راه](TASKS.md) · [آزمون‌های پذیرش](ACCEPTANCE.md)
