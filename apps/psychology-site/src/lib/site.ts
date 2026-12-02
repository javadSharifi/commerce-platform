import { ApiClientError, PsychologyApiClient, type PublicSiteResponse } from '@psychology/api-client';
import { request as httpRequest } from 'node:http';
import { request as httpsRequest } from 'node:https';

export const DEFAULT_SITE: PublicSiteResponse = {
  name: 'کلینیک روان‌شناسی و مشاوره مهر',
  title: 'فضایی امن برای آرامش خانواده و گفتگوی بیقضاوت',
  description: 'در کلینیک روان‌شناسی و مشاوره مهر، با بهره‌گیری از رویکردهای علمی روز و تیمی از درمانگران مجرب، در مسیر بهبود روابط و سلامت روان کنار شما هستیم.',
  phone: '۰۲۱-۸۸۸۸۸۸۸۸',
  address: 'تهران، خیابان ولیعصر، بالاتر از میدان ونک',
  primary_color: '#005C70',
  template_id: 'family-clinic',
  template_version: '1.0.0',
  theme_radius: 'md',
  theme_scale: 'md',
  palette_id: 'teal-emerald',
  home_profile: {
    hero_badge: 'کلینیک تخصصی روان‌شناسی و مشاوره خانواده',
    hero_highlights: ['مشاوره حضوری و آنلاین', 'تضمین محرمانگی کامل', 'درمانگران دارای پروانه تخصصی'],
    introduction:
      'باور ما این است که هر فرد و خانواده‌ای شایسته دریافت حمایت روانی استاندارد، دلسوزانه و کاملاً محرمانه است. تمامی جلسات بر پایه پروتکل‌های علمی روز و نظارت مستمر انجام می‌شود.',
    specialties: [
      'زوج‌درمانی و بهبود روابط عاطفی',
      'روان‌درمانی فردی',
      'مشاوره کودک و نوجوان',
      'مشاوره پیش از ازدواج',
    ],
    credentials: [
      'دارای مجوز رسمی فعالیت از سازمان نظام روان‌شناسی و مشاوره',
      'بهره‌گیری از رویکردهای شناختی‌رفتاری (CBT) و هیجان‌مدار (EFT)',
      'فضای اختصاصی و آرام برای جلسات فردی، زوج و بازی‌درمانی کودک',
    ],
    office_hours: 'شنبه تا پنجشنبه • ۰۹:۰۰ تا ۲۱:۰۰',
    about_heading: 'چرا کلینیک ما امن‌ترین انتخاب برای شماست؟',
    specialty_cards: [
      {
        title: 'زوج‌درمانی و بهبود روابط عاطفی',
        description: 'حل تعارضات زناشویی، بازسازی اعتماد و تقویت مهارت‌های ارتباطی با رویکرد علمی هیجان‌مدار (EFT).',
        icon: 'couple',
        badge: 'پرطرفدارترین خدمت',
        tags: ['بهبود ارتباط', 'مدیریت تعارض', 'مشاوره زوج'],
        topic: 'family',
        featured: true,
      },
      {
        title: 'روان‌درمانی فردی و سلامت روان',
        description: 'درمان تخصصی اضطراب، افسردگی، وسواس و فرسودگی شغلی با رویکردهای شناختی‌رفتاری و طرحواره‌درمانی.',
        icon: 'individual',
        tags: ['اضطراب و استرس', 'طرحواره‌درمانی', 'CBT'],
        topic: 'individual',
        featured: true,
      },
      {
        title: 'مشاوره کودک و نوجوان',
        description: 'بازی‌درمانی، رفع اختلالات یادگیری، بیش‌فعالی و همراهی والدین در تربیت امن و بدون تنش.',
        icon: 'child',
        topic: 'child',
      },
      {
        title: 'مشاوره پیش از ازدواج',
        description: 'ارزیابی شخصیت و تناسب زوجین پیش از تصمیم مهم ازدواج با تست‌های معتبر علمی.',
        icon: 'academic',
        topic: 'family',
      },
      {
        title: 'خانواده‌درمانی و فرزندپروری',
        description: 'بهبود پویایی روابط والد-فرزند، مدیریت تعارضات بین‌نسلی و تحکیم پیوند خانواده.',
        icon: 'family',
        topic: 'family',
      },
      {
        title: 'روان‌پزشکی و ارزیابی بالینی',
        description: 'تشخیص دقیق، ارزیابی جامع و همکاری بین‌رشته‌ای برای درمان‌های ترکیبی و اثربخش.',
        icon: 'medical',
        topic: 'individual',
      },
    ],
    stats: [
      { value: '+۱۲٬۰۰۰', label: 'جلسه مشاوره موفق' },
      { value: '۲۸', label: 'متخصص و درمانگر مجرب' },
      { value: '۹۶٪', label: 'رضایت مراجعین' },
    ],
    cta_heading: 'آماده برداشتن اولین قدم هستید؟',
    cta_description: 'مشاوره با متخصصین کلینیک مهر تنها چند کلیک با شما فاصله دارد. زمان خود را همین حالا به صورت حضوری یا آنلاین رزرو کنید.',
    mobile_phone: '۰۹۹۰۵۷۵۸۵۹۰',
    whatsapp: 'https://wa.me/989905758590',
    about_hero_badge: 'در مسیر آرامش، کنار شما هستیم',
    working_days_badge: 'بدون تعطیلی',
    address_hint: 'به‌آسانی ما را پیدا کنید',
    video_duration: '۰۱:۴۶',
    video_caption: 'آشنایی با محیط کلینیک',
    waze_url: 'https://waze.com/ul?q=Vanak+Square+Tehran&navigate=yes',
    google_maps_url: 'https://maps.google.com/?q=Vanak+Square+Tehran',
    neshan_url: 'https://neshan.org/maps/@35.7575,51.4099,16z',
  },
};

export function getApiBaseUrl(): string {
  if (typeof process !== 'undefined' && process.env) {
    if (process.env.INTERNAL_API_URL) return process.env.INTERNAL_API_URL;
    if (process.env.PUBLIC_API_URL) return process.env.PUBLIC_API_URL;
  }
  if (typeof import.meta !== 'undefined' && import.meta.env) {
    if (import.meta.env.INTERNAL_API_URL) return import.meta.env.INTERNAL_API_URL;
    if (import.meta.env.PUBLIC_API_URL) return import.meta.env.PUBLIC_API_URL;
  }
  return '';
}

export type PublicSiteResult =
  | { ok: true; site: PublicSiteResponse }
  | { ok: false; status: 404; code: 'HOST_NOT_FOUND'; message: string }
  | { ok: false; status: 502 | 503; code: 'API_UNAVAILABLE'; message: string };

// Keep the DNS authority rules aligned with Go's domain.CleanHost.
const hostAuthority = /^([a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?(?:\.[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?)*)\.?(?::([0-9]{1,5}))?$/;

export function publicRequestHost(request: Request): string | undefined {
  const authority = request.headers.get('host')?.toLowerCase();
  const match = authority && hostAuthority.exec(authority);
  if (!match || match[1].length > 253) return;
  const port = match[2];
  if (port && (Number(port) === 0 || Number(port) > 65535)) return;
  return match[1];
}

export interface PublicSiteClientOptions {
  signal?: AbortSignal;
}

const DEFAULT_PUBLIC_API_TIMEOUT_MS = 2000;

function createPublicApiFetch(budgetSignal?: AbortSignal): typeof fetch {
  return (input, options) => new Promise((resolve, reject) => {
    const signals: AbortSignal[] = [AbortSignal.timeout(DEFAULT_PUBLIC_API_TIMEOUT_MS)];
    if (budgetSignal) signals.push(budgetSignal);
    if (options?.signal) signals.push(options.signal);
    const signal = signals.length === 1 ? signals[0] : AbortSignal.any(signals);
    if (signal.aborted) {
      reject(signal.reason ?? new DOMException('The operation was aborted.', 'AbortError'));
      return;
    }

    const url = new URL(String(input));
    const request = url.protocol === 'https:' ? httpsRequest : httpRequest;
    // Node fetch substitutes the upstream URL's Host. Go resolves the public clinic from Host.
    const upstream = request(url, {
      method: options?.method ?? 'GET',
      headers: Object.fromEntries(new Headers(options?.headers)),
      signal,
    }, async response => {
      try {
        const body = Buffer.concat(await Array.fromAsync(response));
        resolve(new Response(body.byteLength ? new Uint8Array(body) : null, { status: response.statusCode }));
      } catch (err) {
        reject(err);
      }
    });
    upstream.on('error', reject).end(typeof options?.body === 'string' ? options.body : undefined);
  });
}

const fetchPublicApi: typeof fetch = createPublicApiFetch();

export function publicSiteClient(request: Request, clientOptions?: PublicSiteClientOptions): PsychologyApiClient | undefined {
  const baseUrl = getApiBaseUrl();
  const host = publicRequestHost(request);
  if (!baseUrl || !host) return undefined;
  return new PsychologyApiClient({
    baseUrl,
    headers: { Host: host },
    fetch: clientOptions?.signal ? createPublicApiFetch(clientOptions.signal) : fetchPublicApi,
  });
}

export async function fetchPublicSiteResult(request: Request, clientOptions?: PublicSiteClientOptions): Promise<PublicSiteResult> {
  if (!publicRequestHost(request)) {
    return { ok: false, status: 404, code: 'HOST_NOT_FOUND', message: 'دامنه یا مطب مورد نظر یافت نشد.' };
  }
  const client = publicSiteClient(request, clientOptions);
  if (!client) {
    // Offline sample content is only available on the loopback fixture listener and Astro dev server.
    if (process.env.HOST === '127.0.0.1' || import.meta.env.DEV) {
      return { ok: true, site: DEFAULT_SITE };
    }
    return { ok: false, status: 503, code: 'API_UNAVAILABLE', message: 'سرویس موقتاً در دسترس نیست.' };
  }

  try {
    const site = await client.getPublicSite();
    if (site && site.name) {
      return { ok: true, site };
    }
    return {
      ok: false,
      status: 404,
      code: 'HOST_NOT_FOUND',
      message: 'دامنه یا مطب مورد نظر یافت نشد.',
    };
  } catch (err: unknown) {
    if (err instanceof ApiClientError) {
      if (err.status === 404) {
        return {
          ok: false,
          status: 404,
          code: 'HOST_NOT_FOUND',
          message: err.message || 'دامنه یا مطب مورد نظر در سیستم ثبت نشده است.',
        };
      }
      return {
        ok: false,
        status: 502,
        code: 'API_UNAVAILABLE',
        message: 'خطا در ارتباط با سرویس پشتیبان.',
      };
    }

    return {
      ok: false,
      status: 503,
      code: 'API_UNAVAILABLE',
      message: 'سرویس موقتاً در دسترس نیست. لطفاً دقایقی دیگر تلاش کنید.',
    };
  }
}

export async function fetchPublicSite(request: Request): Promise<PublicSiteResponse> {
  const result = await fetchPublicSiteResult(request);
  if (result.ok) {
    return result.site;
  }
  throw new Error(`PublicSiteError (${result.status}): ${result.message}`);
}
