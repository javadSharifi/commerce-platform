import type { APIRoute } from 'astro';
import type {
  FinalizeMediaUploadRequest,
  RequestMediaUploadRequest,
  RequestMediaUploadResponse,
} from '@psychology/api-client';
import {
  createVerifiedAdminClient,
  jsonNoStore,
  mapAdminUpstreamErrorResponse,
  validateSameOriginMutation,
} from '../../../../lib/admin-context.js';

interface RawUploadUrlResponse {
  upload_id?: unknown;
  upload_url?: unknown;
  staging_key?: unknown;
  expires_at?: unknown;
  UploadID?: unknown;
  UploadURL?: unknown;
  StagingKey?: unknown;
  ExpiresAt?: unknown;
}

function normalizeUploadUrlResponse(raw: unknown): RequestMediaUploadResponse | null {
  if (!raw || typeof raw !== 'object') return null;
  const r = raw as RawUploadUrlResponse;
  const upload_id = typeof r.upload_id === 'string' ? r.upload_id : typeof r.UploadID === 'string' ? r.UploadID : '';
  const upload_url = typeof r.upload_url === 'string' ? r.upload_url : typeof r.UploadURL === 'string' ? r.UploadURL : '';
  const staging_key =
    typeof r.staging_key === 'string' ? r.staging_key : typeof r.StagingKey === 'string' ? r.StagingKey : '';
  const expires_at =
    typeof r.expires_at === 'string' ? r.expires_at : typeof r.ExpiresAt === 'string' ? r.ExpiresAt : '';
  if (!upload_id || !upload_url) return null;
  return { upload_id, upload_url, staging_key, expires_at };
}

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

  const action = params.action;
  if (action !== 'upload-url' && action !== 'finalize') {
    return jsonNoStore({ code: 'NOT_FOUND', message: 'مسیر عملیات رسانه یافت نشد.' }, 404);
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
    if (action === 'upload-url') {
      const payload = body as RequestMediaUploadRequest;
      const raw = await client.requestMediaUploadUrl(payload);
      const normalized = normalizeUploadUrlResponse(raw);
      if (!normalized) {
        return jsonNoStore(
          { code: 'BAD_GATEWAY', message: 'پاسخ صدور آدرس آپلود از سرویس اصلی ناقص است.' },
          502
        );
      }
      return jsonNoStore(normalized, 201);
    }

    const payload = body as FinalizeMediaUploadRequest;
    const data = await client.finalizeMediaUpload(payload);
    return jsonNoStore(data, 200);
  } catch (err: unknown) {
    return mapAdminUpstreamErrorResponse(err);
  }
};
