/**
 * ViewModels for Site Templates (Phase 5 - PSY-5.4)
 *
 * Rules:
 * - Templates are purely visual and dumb (80/20 rule, Pattern 04).
 * - No API imports, no fetch, no raw dates or financial logic inside templates.
 * - All data is passed as pre-formatted ViewModels from pages.
 */

export interface NavItemVM {
  label: string;
  href: string;
  isActive?: boolean;
}

export interface SiteHeaderVM {
  clinicTitle: string;
  navItems: NavItemVM[];
  primaryAction?: {
    label: string;
    href: string;
  };
}

export interface SiteShellVM {
  clinicTitle: string;
  headerVM: SiteHeaderVM;
  footerVM: FooterVM;
  currentPath: string;
  hideHeaderFooter?: boolean;
}

export interface FooterVM {
  clinicName: string;
  copyrightYear: string;
  phone?: string;
  address?: string;
  description?: string;
  officeHours?: string;
}

export interface HomeSpecialtyCardVM {
  title: string;
  description?: string;
  icon: 'family' | 'couple' | 'child' | 'individual' | 'academic' | 'medical' | 'psychology';
  badge?: string;
  tags?: string[];
  topic?: string;
  featured?: boolean;
}

export interface HomeStatItemVM {
  value: string;
  label: string;
}

export interface TherapistCardVM {
  id: string;
  slug?: string;
  name: string;
  title: string;
  category: 'family' | 'child' | 'individual' | 'all';
  categoryLabel: string;
  avatarUrl?: string;
  nextSlotLabel?: string;
  sessionDurationLabel: string;
  supportsOnline: boolean;
  supportsPhone?: boolean;
  licenseNumber?: string;
  profileHref?: string;
  bookingHref: string;
}

export interface HomeHeroVM {
  badgeText?: string;
  title: string;
  description: string;
  portraitUrl?: string;
  portraitAlt?: string;
  highlights?: string[];
  availableSlotsCount?: number;
  topicOptions?: { label: string; value: string }[];
  modeOptions?: { label: string; value: string }[];
  primaryCta: {
    label: string;
    href: string;
  };
  secondaryCta?: {
    label: string;
    href: string;
  };
}

export interface CourseCardVM {
  id: string;
  slug: string;
  href?: string;
  ctaLabel?: string;
  title: string;
  instructorName: string;
  priceLabel: string;
  lessonsCountLabel?: string;
  coverUrl?: string | null;
}

export interface WorkshopCardVM {
  id: string;
  href?: string;
  ctaLabel?: string;
  title: string;
  instructorName: string;
  priceLabel: string;
  dateLabel: string;
  capacityLabel: string;
  registrationOpen?: boolean;
  coverUrl?: string | null;
}

export interface BlogCardVM {
  category?: string;
  id: string;
  slug: string;
  href?: string;
  ctaLabel?: string;
  title: string;
  excerpt: string;
  dateLabel: string;
  coverUrl?: string | null;
}

const PUBLIC_MEDIA_IMAGE_RE = /^\/v1\/public\/media\/[a-f0-9]{8}(?:-[a-f0-9]{4}){3}-[a-f0-9]{12}\/image$/i;
const LOCAL_ASSET_IMAGE_RE = /^\/assets\/images\/[a-z0-9-]+\.(?:jpg|jpeg|png|webp|svg)$/i;

export function safeInternalHref(href: string | null | undefined, fallback: string): string {
  const candidate = (href ?? '').trim();
  if (candidate.startsWith('/') && !candidate.startsWith('//')) return candidate;
  return fallback;
}

export function safeMediaUrl(url: string | null | undefined): string | null {
  const candidate = (url ?? '').trim();
  if (!candidate) return null;
  if (PUBLIC_MEDIA_IMAGE_RE.test(candidate) || LOCAL_ASSET_IMAGE_RE.test(candidate)) return candidate;
  return null;
}

export function safeExternalHref(url: string | null | undefined, allowedDomains: readonly string[] = []): string | null {
  const candidate = (url ?? '').trim();
  if (!candidate) return null;
  try {
    const parsed = new URL(candidate);
    if (parsed.protocol !== 'https:' || !parsed.hostname) return null;
    if (parsed.username || parsed.password) return null;
    const host = parsed.hostname.toLowerCase();
    if (allowedDomains.length > 0 && !allowedDomains.some((d) => host === d || host.endsWith(`.${d}`))) {
      return null;
    }
    return parsed.toString();
  } catch {
    return null;
  }
}

export function safeTelHref(phone: string | null | undefined): string | undefined {
  const candidate = (phone ?? '').trim();
  if (!candidate) return undefined;
  const ascii = candidate
    .replace(/[۰-۹]/g, (d) => String(d.charCodeAt(0) - 0x06f0))
    .replace(/[٠-٩]/g, (d) => String(d.charCodeAt(0) - 0x0660))
    .replace(/[^+\d]/g, '');
  return ascii.length >= 3 ? `tel:${ascii}` : undefined;
}

export function safeWhatsappHref(contact: string | null | undefined): string | null {
  const candidate = (contact ?? '').trim();
  if (!candidate) return null;
  if (candidate.includes(':') || candidate.startsWith('//')) {
    return safeExternalHref(candidate, ['wa.me', 'whatsapp.com']);
  }
  const normalizedDigits = candidate
    .replace(/[۰-۹]/g, (d) => String(d.charCodeAt(0) - 0x06f0))
    .replace(/[٠-٩]/g, (d) => String(d.charCodeAt(0) - 0x0660))
    .replace(/[^\d]/g, '');
  if (normalizedDigits.length < 7 || normalizedDigits.length > 16) return null;
  const international = normalizedDigits.startsWith('0')
    ? `98${normalizedDigits.slice(1)}`
    : normalizedDigits;
  return `https://wa.me/${international}`;
}
