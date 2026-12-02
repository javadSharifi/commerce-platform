import { resolveTemplateMetaWithVersion, type TemplateVersionStatus } from '@psychology/ui';
import type { SiteTemplate } from './contract.js';
import { familyClinicTemplate } from './family-clinic/index.js';
import { soloTherapistTemplate } from './solo-therapist/index.js';
import { minimalTemplate } from './minimal/index.js';
import { clinicalTemplate } from './clinical/index.js';
import { mobileAppTemplate } from './mobile-app/index.js';
import { editorialTemplate } from './editorial/index.js';

export const TEMPLATES_REGISTRY: Record<string, SiteTemplate> = Object.freeze({
  'family-clinic': familyClinicTemplate,
  'solo-therapist': soloTherapistTemplate,
  minimal: minimalTemplate,
  clinical: clinicalTemplate,
  'mobile-app': mobileAppTemplate,
  editorial: editorialTemplate,
});

export const DEFAULT_TEMPLATE = familyClinicTemplate;

export interface ResolvedSiteTemplate {
  template: SiteTemplate;
  resolvedId: string;
  activeVersion: string;
  persistedVersion: string | null;
  versionStatus: TemplateVersionStatus;
}

/**
 * Checks whether a template ID is strictly registered as an own property.
 * Safely rejects inherited object prototype properties (e.g. toString, __proto__, valueOf, constructor).
 */
export function isTemplateRegistered(templateId?: string | null): boolean {
  if (typeof templateId !== 'string' || !templateId) {
    return false;
  }
  return Object.prototype.hasOwnProperty.call(TEMPLATES_REGISTRY, templateId);
}

/**
 * Resolves a SiteTemplate by ID with guaranteed safe fallback to minimalTemplate.
 * Only selects registered template IDs; inherited object prototype properties and
 * unknown IDs safely fall back to minimal without throwing or crashing SSR.
 */
export function resolveTemplate(templateId?: string | null): SiteTemplate {
  if (!isTemplateRegistered(templateId)) {
    return DEFAULT_TEMPLATE;
  }
  const resolved = TEMPLATES_REGISTRY[templateId!];
  return resolved && typeof resolved === 'object' && resolved.components ? resolved : DEFAULT_TEMPLATE;
}

/**
 * Resolves a SiteTemplate together with PSY-D09 audit-marker version status.
 * Renders the active implementation for valid template IDs even when persistedVersion
 * differs (upgraded), and safely falls back to minimal for unknown IDs.
 */
export function resolveTemplateWithVersion(
  templateId?: string | null,
  persistedVersion?: string | null
): ResolvedSiteTemplate {
  const registered = isTemplateRegistered(templateId);
  const template = registered ? resolveTemplate(templateId) : DEFAULT_TEMPLATE;
  const metaResolved = resolveTemplateMetaWithVersion(registered ? template.meta.id : null, persistedVersion);
  return {
    template,
    resolvedId: template.meta.id,
    activeVersion: template.meta.version,
    persistedVersion: metaResolved.persistedVersion,
    versionStatus: registered ? metaResolved.versionStatus : 'fallback',
  };
}
