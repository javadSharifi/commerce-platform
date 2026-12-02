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

export const GET: APIRoute = async ({ request, locals, params, url }) => {
  const client = createVerifiedAdminClient(request, locals);
  if (!client) {
    return jsonNoStore(
      { code: 'UNAUTHORIZED', message: 'نشست کاربری یا مطب فعال معتبر نیست.' },
      401
    );
  }

  const segments = parseSegments(params.path);
  if (!segments) {
    return jsonNoStore({ code: 'NOT_FOUND', message: 'مسیر نوبت نامعتبر است.' }, 404);
  }

  try {
    if (segments.length === 1) {
      const data = await client.getAdminAppointment(segments[0]);
      return jsonNoStore(data, 200);
    }
    if (segments.length === 2 && segments[1] === 'history') {
      const data = await client.getAdminAppointmentHistory(segments[0]);
      return jsonNoStore(data, 200);
    }
    if (segments.length === 3 && segments[0] === 'therapists' && segments[2] === 'slots') {
      const from = url.searchParams.get('from') || undefined;
      const to = url.searchParams.get('to') || undefined;
      const data = await client.listAdminAppointmentSlots(segments[1], from, to);
      return jsonNoStore(data, 200);
    }
    return jsonNoStore({ code: 'NOT_FOUND', message: 'مسیر نوبت یافت نشد.' }, 404);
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
  if (!segments || segments.length !== 2) {
    return jsonNoStore({ code: 'NOT_FOUND', message: 'عملیات نوبت یافت نشد.' }, 404);
  }

  const [appointmentId, action] = segments;

  try {
    if (action === 'confirm') {
      const data = await client.confirmAdminAppointment(appointmentId);
      return jsonNoStore(data, 200);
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
    const payload = body as Record<string, unknown>;

    if (action === 'cancel') {
      const reason = typeof payload.reason === 'string' ? payload.reason.trim() : undefined;
      const data = await client.cancelAdminAppointment(appointmentId, { reason });
      return jsonNoStore(data, 200);
    }

    if (action === 'reschedule') {
      const newSlotId = typeof payload.new_slot_id === 'string' ? payload.new_slot_id.trim() : '';
      if (!newSlotId) {
        return jsonNoStore(
          { code: 'INVALID_NEW_SLOT_ID', message: 'انتخاب سانس جدید الزامی است.' },
          400
        );
      }
      const reason = typeof payload.reason === 'string' ? payload.reason.trim() : undefined;
      const data = await client.rescheduleAdminAppointment(appointmentId, {
        new_slot_id: newSlotId,
        reason,
      });
      return jsonNoStore(data, 200);
    }

    return jsonNoStore({ code: 'NOT_FOUND', message: 'عملیات نوبت یافت نشد.' }, 404);
  } catch (err: unknown) {
    return mapAdminUpstreamErrorResponse(err);
  }
};
