import type { APIRoute } from 'astro';
import type { UpdateBlogPostRequest } from '@psychology/api-client';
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
  if (!segments || segments.length !== 1) {
    return jsonNoStore({ code: 'NOT_FOUND', message: 'مسیر مقاله نامعتبر است.' }, 404);
  }

  try {
    const data = await client.getAdminBlogPost(segments[0]);
    return jsonNoStore(data, 200);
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
    return jsonNoStore({ code: 'NOT_FOUND', message: 'مسیر ویرایش مقاله یافت نشد.' }, 404);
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
    const data = await client.updateAdminBlogPost(segments[0], body as UpdateBlogPostRequest);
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
  if (!segments || segments.length !== 2) {
    return jsonNoStore({ code: 'NOT_FOUND', message: 'مسیر عملیات مقاله یافت نشد.' }, 404);
  }

  const [postId, action] = segments;

  try {
    if (action === 'publish') {
      const data = await client.publishAdminBlogPost(postId);
      return jsonNoStore(data, 200);
    }
    if (action === 'unpublish') {
      const data = await client.unpublishAdminBlogPost(postId);
      return jsonNoStore(data, 200);
    }
    return jsonNoStore({ code: 'NOT_FOUND', message: 'عملیات مقاله یافت نشد.' }, 404);
  } catch (err: unknown) {
    return mapAdminUpstreamErrorResponse(err);
  }
};

export const DELETE: APIRoute = async ({ request, locals, params }) => {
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
    return jsonNoStore({ code: 'NOT_FOUND', message: 'مسیر حذف مقاله یافت نشد.' }, 404);
  }

  try {
    const data = await client.deleteAdminBlogPost(segments[0]);
    return jsonNoStore(data, 200);
  } catch (err: unknown) {
    return mapAdminUpstreamErrorResponse(err);
  }
};
