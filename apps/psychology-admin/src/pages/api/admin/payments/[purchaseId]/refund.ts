import type { APIRoute } from 'astro';
import {
  createVerifiedAdminClient,
  jsonNoStore,
  mapAdminUpstreamErrorResponse,
  validateSameOriginMutation,
} from '../../../../../lib/admin-context.js';

const SAFE_ID_RE = /^[a-zA-Z0-9-]+$/;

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

  const purchaseId = params.purchaseId;
  if (!purchaseId || !SAFE_ID_RE.test(purchaseId)) {
    return jsonNoStore({ code: 'INVALID_ID', message: 'شناسه خرید نامعتبر است.' }, 400);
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
  const referenceNumber =
    typeof payload.reference_number === 'string' ? payload.reference_number.trim() : '';
  const reason = typeof payload.reason === 'string' ? payload.reason.trim() : '';
  const amountRials = typeof payload.amount_rials === 'number' ? payload.amount_rials : NaN;

  if (referenceNumber.length < 3) {
    return jsonNoStore(
      { code: 'VALIDATION_ERROR', message: 'شماره مرجع بازپرداخت باید حداقل ۳ کاراکتر باشد.' },
      400
    );
  }
  if (!reason) {
    return jsonNoStore(
      { code: 'VALIDATION_ERROR', message: 'دلیل ثبت بازپرداخت الزامی است.' },
      400
    );
  }
  if (!Number.isSafeInteger(amountRials) || amountRials <= 0) {
    return jsonNoStore(
      { code: 'VALIDATION_ERROR', message: 'مبلغ بازپرداخت نامعتبر است.' },
      400
    );
  }

  try {
    const data = await client.recordAdminRefund(purchaseId, {
      reference_number: referenceNumber,
      reason,
      amount_rials: amountRials,
    });
    return jsonNoStore(data, 200);
  } catch (err: unknown) {
    return mapAdminUpstreamErrorResponse(err);
  }
};
