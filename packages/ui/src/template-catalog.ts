/**
 * Template Catalog - Central Metadata for Platform Templates
 *
 * Provides shared metadata for both public sites and admin settings.
 * Complies with AGENTS.md rule 12 (versioned templates, no user arbitrary code).
 */

export interface TemplateMeta {
  id: string;
  version: string; // e.g. "1.0.0" (matching rule 12 of AGENTS.md)
  labelFa: string; // Persian display name in admin panel
  descriptionFa: string; // Short explanation for psychologist
  daisyTheme: string; // name of [data-theme] in theme.css for this template
}

export const DEFAULT_TEMPLATE_ID = 'family-clinic';

/**
 * PSY-D09 / P6-T07:
 * `template_version` records the active release marker at save time for auditability.
 * SSR always renders the active implementation registered for `template_id`;
 * compatible updates ship under the same ID while breaking layouts introduce a new ID.
 */
export const TEMPLATE_VERSION_POLICY = Object.freeze({
  mode: 'audit-marker',
  renderBy: 'template_id',
  breakingChangeRule: 'new-template-id',
});

const SEMVER_RE = /^[0-9]+\.[0-9]+\.[0-9]+$/;

export type TemplateVersionStatus = 'current' | 'upgraded' | 'fallback';

export interface ResolvedTemplateMeta {
  meta: TemplateMeta;
  resolvedId: string;
  activeVersion: string;
  persistedVersion: string | null;
  versionStatus: TemplateVersionStatus;
}

export const EDITORIAL_TEMPLATE_META: TemplateMeta = {
  id: 'editorial',
  version: '1.0.0',
  labelFa: 'ادیتوریال',
  descriptionFa: 'طراحی آرامش‌بخش، گرم و مبتنی بر روانشناسی با چیدمان ژورنالی و فونت خوانا',
  daisyTheme: 'editorial',
};

export const TEMPLATE_CATALOG: readonly TemplateMeta[] = [
  {
    id: 'family-clinic',
    version: '1.0.0',
    labelFa: 'کلینیک خانواده (پیش‌فرض)',
    descriptionFa: 'چیدمان مدرن و اعتمادساز مناسب کلینیک‌های روان‌شناسی با نوار نوبت‌دهی سریع و معرفی درمانگران',
    daisyTheme: 'family-clinic',
  },
  {
    id: 'solo-therapist',
    version: '1.0.0',
    labelFa: 'وب‌سایت شخصی درمانگر',
    descriptionFa: 'چیدمان مدرن و اعتمادساز ویژهٔ روان‌شناسان و درمانگران مستقل با تمرکز بر پرتره، رزومه و نوبت‌دهی مستقیم',
    daisyTheme: 'solo-therapist',
  },
  {
    id: 'minimal',
    version: '1.0.0',
    labelFa: 'مینیمال',
    descriptionFa: 'طراحی خلوت، ساده و آرامش‌بخش مناسب مطب و درمانگران فردی',
    daisyTheme: 'minimal',
  },
  {
    id: 'clinical',
    version: '1.0.0',
    labelFa: 'کلینیکال',
    descriptionFa: 'طراحی ساختاریافته، معتبر و مدرن با تمرکز بر خدمات کلینیک و درمانگران متعدد',
    daisyTheme: 'clinical',
  },
  {
    id: 'mobile-app',
    version: '1.0.0',
    labelFa: 'اپلیکیشن موبایل',
    descriptionFa: 'چیدمان بهینه و ناوبری اپ‌گونه با نوار دسترسی پایین صفحه مناسب تعامل لمسی موبایل',
    daisyTheme: 'mobile-app',
  },
  EDITORIAL_TEMPLATE_META,
] as const;

export const VALID_TEMPLATE_IDS = TEMPLATE_CATALOG.map((t) => t.id) as readonly string[];
export type SupportedTemplateId =
  | 'family-clinic'
  | 'solo-therapist'
  | 'minimal'
  | 'clinical'
  | 'mobile-app'
  | 'editorial';

export function isValidTemplateId(id: string): id is SupportedTemplateId {
  return VALID_TEMPLATE_IDS.includes(id);
}

export function getTemplateMeta(id: string): TemplateMeta | undefined {
  if (id === EDITORIAL_TEMPLATE_META.id) {
    return EDITORIAL_TEMPLATE_META;
  }
  return TEMPLATE_CATALOG.find((t) => t.id === id);
}

export function isValidTemplateVersion(version?: string | null): boolean {
  return typeof version === 'string' && SEMVER_RE.test(version.trim());
}

/**
 * Resolves template metadata with safe fallback to DEFAULT_TEMPLATE_ID.
 * Never throws or crashes on unknown or missing template IDs.
 */
export function resolveTemplateMeta(id?: string | null): TemplateMeta {
  if (!id) {
    return TEMPLATE_CATALOG[0];
  }
  const found = getTemplateMeta(id);
  return found || TEMPLATE_CATALOG[0];
}

/**
 * Resolves template metadata together with PSY-D09 audit-marker version status:
 * - 'current': registered template ID with matching or omitted persisted version
 * - 'upgraded': registered template ID whose persisted version differs from active catalog version
 * - 'fallback': unknown or invalid template ID falling back to DEFAULT_TEMPLATE_ID
 */
export function resolveTemplateMetaWithVersion(
  id?: string | null,
  persistedVersion?: string | null
): ResolvedTemplateMeta {
  const cleanPersisted = typeof persistedVersion === 'string' && persistedVersion.trim() !== ''
    ? persistedVersion.trim()
    : null;
  const found = id ? getTemplateMeta(id) : undefined;
  if (!found) {
    const fallbackMeta = TEMPLATE_CATALOG[0];
    return {
      meta: fallbackMeta,
      resolvedId: fallbackMeta.id,
      activeVersion: fallbackMeta.version,
      persistedVersion: cleanPersisted,
      versionStatus: 'fallback',
    };
  }
  return {
    meta: found,
    resolvedId: found.id,
    activeVersion: found.version,
    persistedVersion: cleanPersisted,
    versionStatus: cleanPersisted && cleanPersisted !== found.version ? 'upgraded' : 'current',
  };
}
