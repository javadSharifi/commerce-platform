import type { APIRoute } from 'astro';
import type { BlogPostStatus, CreateBlogPostRequest } from '@psychology/api-client';
import {
  createVerifiedAdminClient,
  jsonNoStore,
  mapAdminUpstreamErrorResponse,
  validateSameOriginMutation,
} from '../../../../lib/admin-context.js';

const VALID_STATUSES = new Set<BlogPostStatus>(['draft', 'published']);

export const GET: APIRoute = async ({ request, locals, url }) => {
  const client = createVerifiedAdminClient(request, locals);
  if (!client) {
    return jsonNoStore(
      { code: 'UNAUTHORIZED', message: 'نشست کاربری یا مطب فعال معتبر نیست.' },
      401
    );
  }

  const rawStatus = url.searchParams.get('status');
  if (rawStatus !== null && rawStatus !== '' && !VALID_STATUSES.has(rawStatus as BlogPostStatus)) {
    return jsonNoStore({ code: 'INVALID_STATUS', message: 'فیلتر وضعیت مقاله نامعتبر است.' }, 400);
  }

  try {
    const items = await client.listAdminBlogPosts();
    const filtered =
      rawStatus && VALID_STATUSES.has(rawStatus as BlogPostStatus)
        ? items.filter((item) => item.status === rawStatus)
        : items;
    return jsonNoStore(filtered, 200);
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
    const data = await client.createAdminBlogPost(body as CreateBlogPostRequest);
    return jsonNoStore(data, 201);
  } catch (err: unknown) {
    return mapAdminUpstreamErrorResponse(err);
  }
};
