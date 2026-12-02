import type { APIRoute } from 'astro';
import type { AppointmentStatus } from '@psychology/api-client';
import {
  createVerifiedAdminClient,
  jsonNoStore,
  mapAdminUpstreamErrorResponse,
} from '../../../../lib/admin-context.js';

const VALID_STATUSES = new Set<AppointmentStatus>([
  'pending',
  'confirmed',
  'completed',
  'cancelled',
  'expired',
]);
const UUID_RE = /^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$/i;

export const GET: APIRoute = async ({ request, locals, url }) => {
  const client = createVerifiedAdminClient(request, locals);
  if (!client) {
    return jsonNoStore(
      { code: 'UNAUTHORIZED', message: 'نشست کاربری یا مطب فعال معتبر نیست.' },
      401
    );
  }

  const rawStatus = url.searchParams.get('status');
  if (rawStatus !== null && rawStatus !== '' && !VALID_STATUSES.has(rawStatus as AppointmentStatus)) {
    return jsonNoStore({ code: 'INVALID_STATUS', message: 'فیلتر وضعیت نوبت نامعتبر است.' }, 400);
  }
  const statusFilter =
    rawStatus && VALID_STATUSES.has(rawStatus as AppointmentStatus)
      ? (rawStatus as AppointmentStatus)
      : undefined;

  const rawTherapistId = url.searchParams.get('therapist_id');
  if (rawTherapistId !== null && rawTherapistId !== '' && !UUID_RE.test(rawTherapistId)) {
    return jsonNoStore({ code: 'INVALID_THERAPIST_ID', message: 'شناسه درمانگر نامعتبر است.' }, 400);
  }
  const therapistId = rawTherapistId && UUID_RE.test(rawTherapistId) ? rawTherapistId : undefined;

  try {
    const data = await client.listAdminAppointments(therapistId, statusFilter);
    return jsonNoStore(data, 200);
  } catch (err: unknown) {
    return mapAdminUpstreamErrorResponse(err);
  }
};
