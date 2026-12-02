import type { APIRoute } from 'astro';
import {
  createVerifiedAdminClient,
  jsonNoStore,
  mapAdminUpstreamErrorResponse,
  validateSameOriginMutation,
} from '../../../../lib/admin-context.js';

const SAFE_SEGMENT_RE = /^[a-zA-Z0-9-]+$/;

function parseSegments(rawPath: string | undefined): string[] | null {
  if (!rawPath) return null;
  const parts = rawPath.split('/');
  if (parts.some((p) => !p || !SAFE_SEGMENT_RE.test(p))) {
    return null;
  }
  return parts;
}

export const GET: APIRoute = async ({ request, locals, params }) => {
  const client = createVerifiedAdminClient(request, locals);
  if (!client) {
    return jsonNoStore(
      { code: 'UNAUTHORIZED', message: 'نشست کاربری یا مطب فعال معتبر نیست.' },
      401
    );
  }

  const segments = parseSegments(params.path);
  if (!segments) {
    return jsonNoStore({ code: 'NOT_FOUND', message: 'مسیر کارگاه نامعتبر است.' }, 404);
  }

  try {
    if (segments.length === 1) {
      const data = await client.getAdminWorkshop(segments[0]);
      return jsonNoStore(data, 200);
    }
    if (segments.length === 2 && segments[1] === 'registrations') {
      const data = await client.listAdminRegistrations(segments[0]);
      return jsonNoStore(data, 200);
    }
    return jsonNoStore({ code: 'NOT_FOUND', message: 'مسیر کارگاه یافت نشد.' }, 404);
  } catch (err: unknown) {
    return mapAdminUpstreamErrorResponse(err);
  }
};

export const PUT: APIRoute = async ({ request, locals, params }) => {
  const client = createVerifiedAdminClient(request, locals);
  if (!client) {
    return jsonNoStore(
      { code: 'UNAUTHORIZED', message: 'نشست کاربری یا مطب فعال معتبر نیست.' },
      401
    );
  }

  const originCheck = validateSameOriginMutation(request);
  if (!originCheck.ok) {
    return jsonNoStore({ code: originCheck.code, message: originCheck.message }, originCheck.status);
  }

  const segments = parseSegments(params.path);
  if (!segments || segments.length !== 1) {
    return jsonNoStore({ code: 'NOT_FOUND', message: 'مسیر ویرایش کارگاه یافت نشد.' }, 404);
  }

  let body: unknown;
  try {
    body = await request.json();
  } catch {
    return jsonNoStore({ code: 'INVALID_JSON', message: 'فرمت درخواست نامعتبر است.' }, 400);
  }
  if (!body || typeof body !== 'object' || Array.isArray(body)) {
    return jsonNoStore({ code: 'INVALID_JSON', message: 'بدنهٔ درخواست باید شیء JSON باشد.' }, 400);
  }

  try {
    const data = await client.updateAdminWorkshop(
      segments[0],
      body as Parameters<typeof client.updateAdminWorkshop>[1]
    );
    return jsonNoStore(data, 200);
  } catch (err: unknown) {
    return mapAdminUpstreamErrorResponse(err);
  }
};

export const POST: APIRoute = async ({ request, locals, params }) => {
  const client = createVerifiedAdminClient(request, locals);
  if (!client) {
    return jsonNoStore(
      { code: 'UNAUTHORIZED', message: 'نشست کاربری یا مطب فعال معتبر نیست.' },
      401
    );
  }

  const originCheck = validateSameOriginMutation(request);
  if (!originCheck.ok) {
    return jsonNoStore({ code: originCheck.code, message: originCheck.message }, originCheck.status);
  }

  const segments = parseSegments(params.path);
  if (!segments) {
    return jsonNoStore({ code: 'NOT_FOUND', message: 'مسیر عملیات کارگاه یافت نشد.' }, 404);
  }

  try {
    if (segments.length === 2) {
      const [workshopId, action] = segments;
      if (action === 'publish') {
        const data = await client.publishAdminWorkshop(workshopId);
        return jsonNoStore(data, 200);
      }
      if (action === 'close') {
        const data = await client.closeAdminWorkshop(workshopId);
        return jsonNoStore(data, 200);
      }
      if (action === 'cancel') {
        const data = await client.cancelAdminWorkshop(workshopId);
        return jsonNoStore(data, 200);
      }
    }

    if (
      segments.length === 4 &&
      segments[1] === 'registrations' &&
      segments[3] === 'cancel'
    ) {
      const data = await client.cancelAdminRegistration(segments[0], segments[2]);
      return jsonNoStore(data, 200);
    }

    return jsonNoStore({ code: 'NOT_FOUND', message: 'عملیات کارگاه یافت نشد.' }, 404);
  } catch (err: unknown) {
    return mapAdminUpstreamErrorResponse(err);
  }
};
