import type { APIRoute } from 'astro';
import type { WorkshopStatus } from '@psychology/api-client';
import {
  createVerifiedAdminClient,
  jsonNoStore,
  mapAdminUpstreamErrorResponse,
  validateSameOriginMutation,
} from '../../../../lib/admin-context.js';

const VALID_STATUSES = new Set<WorkshopStatus>(['draft', 'published', 'closed', 'cancelled']);

export const GET: APIRoute = async ({ request, locals, url }) => {
  const client = createVerifiedAdminClient(request, locals);
  if (!client) {
    return jsonNoStore(
      { code: 'UNAUTHORIZED', message: 'نشست کاربری یا مطب فعال معتبر نیست.' },
      401
    );
  }

  const rawStatus = url.searchParams.get('status');
  if (rawStatus !== null && rawStatus !== '' && !VALID_STATUSES.has(rawStatus as WorkshopStatus)) {
    return jsonNoStore({ code: 'INVALID_STATUS', message: 'فیلتر وضعیت کارگاه نامعتبر است.' }, 400);
  }
  const statusFilter = rawStatus && VALID_STATUSES.has(rawStatus as WorkshopStatus)
    ? (rawStatus as WorkshopStatus)
    : undefined;

  try {
    const data = await client.listAdminWorkshops(statusFilter);
    return jsonNoStore(data, 200);
  } catch (err: unknown) {
    return mapAdminUpstreamErrorResponse(err);
  }
};

export const POST: APIRoute = async ({ request, locals }) => {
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
    const data = await client.createAdminWorkshop(body as Parameters<typeof client.createAdminWorkshop>[0]);
    return jsonNoStore(data, 201);
  } catch (err: unknown) {
    return mapAdminUpstreamErrorResponse(err);
  }
};
