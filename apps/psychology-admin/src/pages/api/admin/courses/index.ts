import type { APIRoute } from 'astro';
import type { CourseStatus, CreateCourseRequest } from '@psychology/api-client';
import {
  createVerifiedAdminClient,
  jsonNoStore,
  mapAdminUpstreamErrorResponse,
  validateSameOriginMutation,
} from '../../../../lib/admin-context.js';

const VALID_STATUSES = new Set<CourseStatus>(['draft', 'published', 'archived']);

export const GET: APIRoute = async ({ request, locals, url }) => {
  const client = createVerifiedAdminClient(request, locals);
  if (!client) {
    return jsonNoStore(
      { code: 'UNAUTHORIZED', message: 'نشست کاربری یا مطب فعال معتبر نیست.' },
      401
    );
  }

  const rawStatus = url.searchParams.get('status');
  if (rawStatus !== null && rawStatus !== '' && !VALID_STATUSES.has(rawStatus as CourseStatus)) {
    return jsonNoStore({ code: 'INVALID_STATUS', message: 'فیلتر وضعیت دوره نامعتبر است.' }, 400);
  }
  const statusFilter =
    rawStatus && VALID_STATUSES.has(rawStatus as CourseStatus)
      ? (rawStatus as CourseStatus)
      : undefined;

  try {
    const data = await client.listAdminCourses(statusFilter);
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
    const data = await client.createAdminCourse(body as CreateCourseRequest);
    return jsonNoStore(data, 201);
  } catch (err: unknown) {
    return mapAdminUpstreamErrorResponse(err);
  }
};
