import {
  ApiClientError,
  type PublicAppointmentSlot,
  type PublicTherapistDetail,
  type PublicTherapistItem,
  type PublicTherapistReview,
  type TherapistProfileDetails,
  type TherapistRatingSummary,
} from '@psychology/api-client';
import type {
  BlogCardVM,
  CourseCardVM,
  TherapistCardVM,
  WorkshopCardVM,
} from '../templates/view-models.js';
import { tehranDay } from './booking-date.js';
import { getApiBaseUrl, publicSiteClient } from './site.js';

const dateFormatter = new Intl.DateTimeFormat('fa-IR', { dateStyle: 'medium', timeZone: 'Asia/Tehran' });
const numberFormatter = new Intl.NumberFormat('fa-IR');
const tehranDateKeyFmt = new Intl.DateTimeFormat('en-CA', { timeZone: 'Asia/Tehran' });
const tehranTimeFmt = new Intl.DateTimeFormat('fa-IR', {
  hour: '2-digit',
  minute: '2-digit',
  hour12: false,
  timeZone: 'Asia/Tehran',
});
const tehranDayFmt = new Intl.DateTimeFormat('fa-IR', {
  weekday: 'short',
  day: 'numeric',
  month: 'short',
  timeZone: 'Asia/Tehran',
});

const MEDIA_UUID_RE = /^[a-f0-9]{8}(?:-[a-f0-9]{4}){3}-[a-f0-9]{12}$/i;

function publicMediaPath(id: string | null | undefined, kind: 'image' | 'playback'): string | undefined {
  if (!id || !MEDIA_UUID_RE.test(id)) return undefined;
  return `/v1/public/media/${id}/${kind}`;
}

export function publicImagePath(id?: string | null): string | undefined {
  return publicMediaPath(id, 'image');
}

export function publicPlaybackPath(id?: string | null): string | undefined {
  return publicMediaPath(id, 'playback');
}

export function formatDate(value?: string | null): string {
  if (!value) return '';
  const date = new Date(value);
  return Number.isNaN(date.getTime()) ? '' : dateFormatter.format(date);
}

export function formatPrice(value: number): string {
  if (!Number.isSafeInteger(value) || value < 0) return 'قیمت نامشخص';
  if (value === 0) return 'رایگان';
  const rials = BigInt(value);
  const remainder = rials % 10n;
  const fraction = remainder ? '٫' + numberFormatter.format(remainder) : '';
  return numberFormatter.format(rials / 10n) + fraction + ' تومان';
}

export function formatNextSlotLabel(value?: string | null): string | undefined {
  if (!value) return undefined;
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return undefined;
  const now = new Date();
  const tomorrow = new Date(now.getTime() + 24 * 60 * 60 * 1000);
  const slotDay = tehranDateKeyFmt.format(date);
  const timeText = tehranTimeFmt.format(date);
  if (slotDay === tehranDateKeyFmt.format(now)) {
    return `امروز ${timeText}`;
  }
  if (slotDay === tehranDateKeyFmt.format(tomorrow)) {
    return `فردا ${timeText}`;
  }
  return `${tehranDayFmt.format(date)} • ${timeText}`;
}

function normalizeTherapistCategory(raw?: string): TherapistCardVM['category'] {
  if (raw === 'family' || raw === 'child' || raw === 'individual') return raw;
  return 'all';
}

function categoryLabelFa(category: TherapistCardVM['category']): string {
  switch (category) {
    case 'family':
      return 'خانواده و زوج';
    case 'child':
      return 'کودک و نوجوان';
    case 'individual':
      return 'روان‌درمانی فردی';
    default:
      return 'روان‌شناسی بالینی';
  }
}

function mapTherapistToVM(item: PublicTherapistItem): TherapistCardVM {
  const category = normalizeTherapistCategory(item.specialty_category);
  const nextSlot = formatNextSlotLabel(item.next_available_slot_at);
  const profileKey = item.slug || item.id;
  return {
    id: item.id,
    slug: item.slug,
    name: item.name,
    title: item.title || categoryLabelFa(category),
    category,
    categoryLabel: categoryLabelFa(category),
    avatarUrl: publicImagePath(item.avatar_asset_id),
    nextSlotLabel: nextSlot ? `نوبت خالی: ${nextSlot}` : undefined,
    sessionDurationLabel: `${numberFormatter.format(item.session_duration_minutes || 45)} دقیقه`,
    supportsOnline: item.supports_online !== false,
    supportsPhone: item.supports_phone === true,
    licenseNumber: item.license_number,
    profileHref: `/therapists/${encodeURIComponent(profileKey)}`,
    bookingHref: `/booking?therapist=${encodeURIComponent(item.id)}`,
  };
}

const OFFLINE_HOME_FIXTURE: {
  therapists: TherapistCardVM[];
  courses: CourseCardVM[];
  workshops: WorkshopCardVM[];
  articles: BlogCardVM[];
  availableSlotsCount: number;
  unavailable: boolean;
} = {
  availableSlotsCount: 14,
  unavailable: false,
  therapists: [
    {
      id: 'offline-t-1',
      slug: 'dr-sara-ahmadi',
      name: 'دکتر سارا احمدی',
      title: 'روان‌شناس خانواده و زوج‌درمانگر',
      category: 'family',
      categoryLabel: 'خانواده و زوج',
      avatarUrl: '/assets/images/therapist-sara.jpg',
      nextSlotLabel: 'نوبت خالی: امروز ۱۷:۰۰',
      sessionDurationLabel: '۴۵ دقیقه',
      supportsOnline: true,
      supportsPhone: true,
      licenseNumber: '۴۸۲۹۱',
      profileHref: '/therapists/dr-sara-ahmadi',
      bookingHref: '/booking',
    },
    {
      id: 'offline-t-2',
      slug: 'dr-mehran-rad',
      name: 'دکتر مهران راد',
      title: 'روان‌درمانگر فردی و CBT',
      category: 'individual',
      categoryLabel: 'روان‌درمانی فردی',
      avatarUrl: '/assets/images/therapist-mehran.jpg',
      nextSlotLabel: 'نوبت خالی: امروز ۱۹:۳۰',
      sessionDurationLabel: '۵۰ دقیقه',
      supportsOnline: true,
      supportsPhone: false,
      licenseNumber: '۵۳۱۴۲',
      profileHref: '/therapists/dr-mehran-rad',
      bookingHref: '/booking',
    },
    {
      id: 'offline-t-3',
      slug: 'dr-niloofar-karimi',
      name: 'دکتر نیلوفر کریمی',
      title: 'متخصص روان‌شناسی کودک و نوجوان',
      category: 'child',
      categoryLabel: 'کودک و نوجوان',
      avatarUrl: '/assets/images/therapist-niloofar.jpg',
      nextSlotLabel: 'نوبت خالی: فردا ۱۱:۰۰',
      sessionDurationLabel: '۴۵ دقیقه',
      supportsOnline: true,
      supportsPhone: false,
      licenseNumber: '۶۱۴۰۸',
      profileHref: '/therapists/dr-niloofar-karimi',
      bookingHref: '/booking',
    },
    {
      id: 'offline-t-4',
      slug: 'dr-arash-saeedi',
      name: 'دکتر آرش سعیدی',
      title: 'مشاور پیش از ازدواج و خانواده',
      category: 'family',
      categoryLabel: 'خانواده و زوج',
      avatarUrl: '/assets/images/therapist-arash.jpg',
      nextSlotLabel: 'نوبت خالی: فردا ۱۶:۳۰',
      sessionDurationLabel: '۴۵ دقیقه',
      supportsOnline: true,
      supportsPhone: true,
      licenseNumber: '۳۹۸۱۲',
      profileHref: '/therapists/dr-arash-saeedi',
      bookingHref: '/booking',
    },
  ],
  courses: [
    {
      id: 'offline-c-1',
      slug: 'calm-communication-skills',
      href: '/courses',
      ctaLabel: 'مشاهده دوره',
      title: 'مهارت‌های ارتباط مؤثر و گفتگوی امن در خانواده',
      instructorName: 'دکتر سارا احمدی',
      priceLabel: '۴۹۰٬۰۰۰ تومان',
      lessonsCountLabel: '۶ جلسه',
      coverUrl: '/assets/images/course-communication.jpg',
    },
    {
      id: 'offline-c-2',
      slug: 'stress-regulation-cbt',
      href: '/courses',
      ctaLabel: 'مشاهده دوره',
      title: 'کارگاه ویدیویی تنظیم هیجان و مدیریت اضطراب روزمره',
      instructorName: 'دکتر مهران راد',
      priceLabel: '۳۸۰٬۰۰۰ تومان',
      lessonsCountLabel: '۵ جلسه',
      coverUrl: '/assets/images/course-stress.jpg',
    },
    {
      id: 'offline-c-3',
      slug: 'mindful-parenting-course',
      href: '/courses',
      ctaLabel: 'مشاهده دوره',
      title: 'اصول فرزندپروری آگاهانه و پرورش اعتمادبه‌نفس کودک',
      instructorName: 'دکتر نیلوفر کریمی',
      priceLabel: '۴۲۰٬۰۰۰ تومان',
      lessonsCountLabel: '۷ جلسه',
      coverUrl: '/assets/images/course-parenting.jpg',
    },
  ],
  workshops: [],
  articles: [
    {
      id: 'offline-b-1',
      slug: 'burnout-recovery-guide',
      href: '/blog',
      ctaLabel: 'مطالعه مقاله',
      category: 'روابط و کار',
      title: 'از فرسودگی شغلی تا تعادل روانی؛ راهکارهای عملی',
      excerpt: 'چگونه مرزهای سالم بین زندگی حرفه‌ای و آرامش خانواده ایجاد کنیم تا دچار فرسایش روانی نشویم.',
      dateLabel: 'مطالعه ۴ دقیقه',
      coverUrl: '/assets/images/blog-burnout.jpg',
    },
    {
      id: 'offline-b-2',
      slug: 'fear-of-intimacy',
      href: '/blog',
      ctaLabel: 'مطالعه مقاله',
      category: 'زوج‌درمانی',
      title: 'چگونه با ترس از صمیمیت در روابط روبرو شویم؟',
      excerpt: 'نگاهی عمیق به ریشه‌های دلبستگی ایمن و راه‌های عبور از الگوهای تکراری فاصله گرفتن.',
      dateLabel: 'مطالعه ۶ دقیقه',
      coverUrl: '/assets/images/blog-intimacy.jpg',
    },
    {
      id: 'offline-b-3',
      slug: 'mindful-parenting',
      href: '/blog',
      ctaLabel: 'مطالعه مقاله',
      category: 'تربیت کودک',
      title: 'اصول گفتگوی حمایتی در تربیت کودک با اعتمادبه‌نفس',
      excerpt: 'واکنش‌های روزمره والدین چگونه احساس ارزشمندی و امنیت هیجانی کودکان را شکل می‌دهند.',
      dateLabel: 'مطالعه ۵ دقیقه',
      coverUrl: '/assets/images/blog-parenting.jpg',
    },
  ],
};

async function readList<T>(label: string, load: () => Promise<T[]>, ignore404 = false): Promise<{ items: T[]; failed: boolean }> {
  try {
    const items = await load();
    if (!Array.isArray(items)) throw new Error('Unexpected API list shape');
    return { items, failed: false };
  } catch (err) {
    if (ignore404 && err instanceof ApiClientError && err.status === 404) {
      return { items: [], failed: false };
    }
    console.error('Public home list unavailable', label, err instanceof Error ? err.name : 'UnknownError');
    return { items: [], failed: true };
  }
}

export interface TherapistSlotOptionVM {
  id: string;
  label: string;
  bookingHref: string;
}

export interface TherapistDetailVM {
  id: string;
  slug: string;
  name: string;
  title: string;
  bio: string;
  category: TherapistCardVM['category'];
  categoryLabel: string;
  avatarUrl?: string;
  sessionDurationLabel: string;
  supportsOnline: boolean;
  supportsPhone: boolean;
  licenseNumber: string;
  profileDetails: TherapistProfileDetails;
  ratingSummary: TherapistRatingSummary;
  reviews: Array<PublicTherapistReview & { dateLabel: string }>;
  nextSlotLabel?: string;
  upcomingSlots: TherapistSlotOptionVM[];
  bookingHref: string;
}

const OFFLINE_EXTRA_PROFILES: Record<string, TherapistProfileDetails & { bio: string }> = {
  'offline-t-1': {
    bio: 'با بیش از ۱۴ سال سابقه تخصصی در حوزه زوج‌درمانی و روان‌شناسی خانواده، رویکردی تلفیقی مبتنی بر درمان هیجان‌مدار (EFT) و دلبستگی را در جلسات خود به کار می‌گیرند. هدف اصلی ایشان کمک به زوج‌ها و خانواده‌ها برای بازسازی پیوندهای عاطفی، گفتگوی امن و گذر آگاهانه از بحران‌های ارتباطی است.',
    years_experience: 14,
    specialty_tags: ['زوج‌درمانی و خانواده', 'مشاوره پیش از ازدواج', 'حل تعارضات زناشویی', 'فرزندپروری و نوجوان'],
    expertise_areas: [
      'زوج‌درمانی هیجان‌مدار و حل تعارضات زناشویی',
      'مشاوره و ارزیابی جامع پیش از ازدواج',
      'مداخله در بحران‌های اعتماد و دلبستگی',
      'بهبود روابط والدین با کودکان و نوجوانان',
    ],
    education: [
      'دکترای تخصصی روان‌شناسی خانواده — دانشگاه شهید بهشتی (۱۳۹۶)',
      'کارشناسی ارشد مشاوره خانواده — دانشگاه علامه طباطبایی (۱۳۹۱)',
      'کارشناسی روان‌شناسی بالینی — دانشگاه تهران (۱۳۸۸)',
    ],
    credentials: [
      'دریافت گواهینامه بین‌المللی زوج‌درمانی هیجان‌مدار (ICEEFT)',
      'سوپروایزر و مدرس کارگاه‌های تخصصی مهارت‌های ارتباطی زوجین',
      'چاپ بیش از ۱۵ مقاله علمی-پژوهشی در مجلات معتبر داخلی و بین‌المللی',
      'عضو پیوسته انجمن روان‌شناسی ایران و انجمن خانواده ایران',
    ],
    publications: [
      'احمدی، سارا؛ کریمی، مریم (۱۴۰۱). اثربخشی زوج‌درمانی هیجان‌مدار بر کاهش فرسودگی زناشویی و افزایش صمیمیت عاطفی زوجین. مجله روان‌شناسی خانواده، ۹(۲)، ۴۵–۶۲.',
      'احمدی، سارا؛ رحیمی، سعید (۱۳۹۹). نقش سبک‌های دلبستگی و تنظیم هیجان در پیش‌بینی رضایت زناشویی زوج‌های جوان. فصلنامه پژوهش‌های مشاوره، ۱۹(۷۴)، ۱۱۸–۱۳۵.',
      'احمدی، سارا؛ ناصری، علیرضا (۱۳۹۸). بررسی رابطه الگوهای ارتباطی خانواده و تاب‌آوری نوجوانان در مواجهه با استرس تحصیلی.',
    ],
  },
};

function buildTherapistDetailVM(
  detail: PublicTherapistDetail,
  slots: PublicAppointmentSlot[],
  offlineMode: boolean,
): TherapistDetailVM {
  const category = normalizeTherapistCategory(detail.specialty_category);
  const availableSlots = slots.filter(
    (s) => s.status === 'available' && Date.parse(s.starts_at) > Date.now(),
  );
  const nextSlotIso = detail.next_available_slot_at || availableSlots[0]?.starts_at;
  const nextSlot = formatNextSlotLabel(nextSlotIso);
  const bookingBase = offlineMode ? '/booking' : `/booking?therapist=${encodeURIComponent(detail.id)}`;
  const upcomingSlots: TherapistSlotOptionVM[] = availableSlots.slice(0, 6).map((slot) => ({
    id: slot.id,
    label: formatNextSlotLabel(slot.starts_at) || formatDate(slot.starts_at),
    bookingHref: offlineMode
      ? '/booking'
      : `/booking?therapist=${encodeURIComponent(detail.id)}&slot=${encodeURIComponent(slot.id)}`,
  }));

  return {
    id: detail.id,
    slug: detail.slug,
    name: detail.name,
    title: detail.title || categoryLabelFa(category),
    bio: detail.bio || '',
    category,
    categoryLabel: categoryLabelFa(category),
    avatarUrl: publicImagePath(detail.avatar_asset_id),
    sessionDurationLabel: `${numberFormatter.format(detail.session_duration_minutes || 45)} دقیقه`,
    supportsOnline: detail.supports_online !== false,
    supportsPhone: detail.supports_phone === true,
    licenseNumber: detail.license_number || '',
    profileDetails: detail.profile_details || {},
    ratingSummary: detail.rating_summary ?? { average_rating: 0, review_count: 0 },
    reviews: (detail.reviews ?? []).map((r) => ({
      ...r,
      dateLabel: formatDate(r.created_at),
    })),
    nextSlotLabel: nextSlot ? `نوبت خالی: ${nextSlot}` : undefined,
    upcomingSlots,
    bookingHref: bookingBase,
  };
}

export async function readTherapistDetail(request: Request, idOrSlug: string) {
  const api = publicSiteClient(request);
  const offlineFixture = !getApiBaseUrl() && (process.env.HOST === '127.0.0.1' || import.meta.env.DEV);
  if (!api) {
    if (!offlineFixture) return { status: 503 as const };
    const card = OFFLINE_HOME_FIXTURE.therapists.find(
      (t) => t.id === idOrSlug || t.slug === idOrSlug,
    );
    if (!card) return { status: 404 as const };
    const extra = OFFLINE_EXTRA_PROFILES[card.id];
    const vm = buildTherapistDetailVM(
      {
        id: card.id,
        name: card.name,
        slug: card.slug || card.id,
        title: card.title,
        bio: extra?.bio || `${card.name} — ${card.title} در کلینیک تخصصی روان‌شناسی.`,
        specialty_category: card.category === 'all' ? '' : card.category,
        supports_online: card.supportsOnline,
        supports_phone: card.supportsPhone,
        license_number: card.licenseNumber,
        profile_details: extra
          ? {
              years_experience: extra.years_experience,
              specialty_tags: extra.specialty_tags,
              expertise_areas: extra.expertise_areas,
              education: extra.education,
              credentials: extra.credentials,
              publications: extra.publications,
            }
          : { specialty_tags: [card.categoryLabel] },
        rating_summary: { average_rating: 4.9, review_count: 1 },
        reviews: [
          {
            id: 'offline-r-1',
            author_name: 'مریم رضایی',
            rating: 5,
            comment: 'فضای بسیار امن، همدلانه و تخصصی؛ با راهنمایی ایشان گفتگوی بسیار سازنده‌تری در خانواده پیدا کردیم.',
            created_at: new Date().toISOString(),
          },
        ],
        session_duration_minutes: 45,
      },
      [],
      true,
    );
    vm.avatarUrl = card.avatarUrl;
    vm.nextSlotLabel = card.nextSlotLabel;
    return { status: 200 as const, therapist: vm };
  }

  try {
    const detail = await api.getPublicTherapistDetail(idOrSlug);
    let slots: PublicAppointmentSlot[] = [];
    try {
      const list = await api.listPublicTherapistSlots(encodeURIComponent(detail.id), tehranDay(new Date()));
      if (Array.isArray(list)) slots = list;
    } catch {
      slots = [];
    }
    return { status: 200 as const, therapist: buildTherapistDetailVM(detail, slots, false) };
  } catch (err) {
    if (err instanceof ApiClientError && err.status === 404) return { status: 404 as const };
    console.error('Public therapist detail unavailable', err instanceof Error ? err.name : 'UnknownError');
    return { status: 503 as const };
  }
}

export async function readTherapistsIndex(request: Request): Promise<{
  therapists: TherapistCardVM[];
  unavailable: boolean;
}> {
  const api = publicSiteClient(request);
  const offlineFixture = !getApiBaseUrl() && (process.env.HOST === '127.0.0.1' || import.meta.env.DEV);
  if (!api) {
    return offlineFixture
      ? { therapists: OFFLINE_HOME_FIXTURE.therapists, unavailable: false }
      : { therapists: [], unavailable: true };
  }
  const therapists = await readList('therapists', () => api.listPublicTherapists(), true);
  return {
    therapists: therapists.items.map(mapTherapistToVM),
    unavailable: therapists.failed,
  };
}

export async function getHomeContent(request: Request) {
  const api = publicSiteClient(request);
  const offlineFixture = !getApiBaseUrl() && (process.env.HOST === '127.0.0.1' || import.meta.env.DEV);
  if (!api) {
    if (offlineFixture) {
      return OFFLINE_HOME_FIXTURE;
    }
    return { therapists: [], courses: [], workshops: [], articles: [], availableSlotsCount: 0, unavailable: true };
  }

  const [courses, workshops, articles, therapists] = await Promise.all([
    readList('courses', () => api.listPublicCourses()),
    readList('workshops', () => api.listPublicWorkshops()),
    readList('blog', () => api.listPublicBlogPosts()),
    readList('therapists', () => api.listPublicTherapists(), true),
  ]);

  const therapistCards = therapists.items.slice(0, 8).map(mapTherapistToVM);
  const openTherapistsCount = therapists.items.filter((t) => Boolean(t.next_available_slot_at)).length;

  const courseCards: CourseCardVM[] = courses.items.filter(item => item.status === 'published').slice(0, 3).map(item => {
    const lessons = item.lessons_count;
    const encodedSlug = encodeURIComponent(item.slug);
    return {
      id: item.id, slug: encodedSlug, href: `/courses/${encodedSlug}`, title: item.title,
      instructorName: item.instructor_name, priceLabel: formatPrice(item.price_rials),
      lessonsCountLabel: lessons ? numberFormatter.format(lessons) + ' جلسه' : undefined,
      coverUrl: publicImagePath(item.cover_media_id),
    };
  });
  const workshopCards: WorkshopCardVM[] = workshops.items.filter(item => Date.parse(item.starts_at) > Date.now()).slice(0, 3).map(item => {
    const encodedId = encodeURIComponent(item.id);
    return {
      id: encodedId, href: `/workshops/${encodedId}`, title: item.title, instructorName: item.instructor_name,
      priceLabel: formatPrice(item.price_rials), dateLabel: formatDate(item.starts_at),
      registrationOpen: item.is_registration_open,
      capacityLabel: item.is_registration_open ? `${numberFormatter.format(item.remaining_capacity)} جای خالی` : 'ثبت‌نام بسته است',
      coverUrl: publicImagePath((item as { cover_media_id?: string }).cover_media_id),
    };
  });
  const articleCards: BlogCardVM[] = articles.items
    .filter(item => !('status' in item) || item.status === 'published').slice(0, 3).map(item => {
      const encodedSlug = encodeURIComponent(item.slug);
      return {
        id: item.id, slug: encodedSlug, href: `/blog/${encodedSlug}`, title: item.title,
        excerpt: item.seo_description, dateLabel: formatDate(item.published_at),
        coverUrl: publicImagePath(item.cover_media_id), category: item.category,
      };
    });
  return {
    therapists: therapistCards,
    courses: courseCards,
    workshops: workshopCards,
    articles: articleCards,
    availableSlotsCount: openTherapistsCount,
    unavailable: courses.failed || workshops.failed || articles.failed || therapists.failed,
  };
}
