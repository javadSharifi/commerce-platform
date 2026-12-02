import type { APIRoute } from 'astro';
import type { PurchaseStatus } from '@psychology/api-client';
import {
  createVerifiedAdminClient,
  jsonNoStore,
  mapAdminUpstreamErrorResponse,
} from '../../../../lib/admin-context.js';

const VALID_STATUSES = new Set<PurchaseStatus>([
  'pending',
  'completed',
  'refund_required',
  'refunded',
  'failed',
]);

export const GET: APIRoute = async ({ request, locals, url }) => {
  const client = createVerifiedAdminClient(request, locals);
  if (!client) {
    return jsonNoStore(
      { code: 'UNAUTHORIZED', message: 'نشست کاربری یا مطب فعال معتبر نیست.' },
      401
    );
  }

  const rawStatus = url.searchParams.get('status');
  if (rawStatus !== null && rawStatus !== '' && !VALID_STATUSES.has(rawStatus as PurchaseStatus)) {
    return jsonNoStore({ code: 'INVALID_STATUS', message: 'فیلتر وضعیت پرداخت نامعتبر است.' }, 400);
  }
  const statusFilter =
    rawStatus && VALID_STATUSES.has(rawStatus as PurchaseStatus) ? rawStatus : undefined;

  try {
    const data = await client.listAdminPayments(statusFilter);
    return jsonNoStore(data, 200);
  } catch (err: unknown) {
    return mapAdminUpstreamErrorResponse(err);
  }
};
