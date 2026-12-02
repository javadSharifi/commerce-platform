import type { APIRoute } from 'astro';
import type {
  CreateLessonRequest,
  UpdateCourseRequest,
  UpdateLessonRequest,
} from '@psychology/api-client';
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

async function parseJsonObject(
  request: Request
): Promise<{ ok: true; body: Record<string, unknown> } | { ok: false; response: Response }> {
  let body: unknown;
  try {
    body = await request.json();
  } catch {
    return {
      ok: false,
      response: jsonNoStore({ code: 'INVALID_JSON', message: 'فرمت درخواست نامعتبر است.' }, 400),
    };
  }
  if (!body || typeof body !== 'object' || Array.isArray(body)) {
    return {
      ok: false,
      response: jsonNoStore(
        { code: 'INVALID_JSON', message: 'بدنهٔ درخواست باید شیء JSON باشد.' },
        400
      ),
    };
  }
  return { ok: true, body: body as Record<string, unknown> };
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
    return jsonNoStore({ code: 'NOT_FOUND', message: 'مسیر دوره نامعتبر است.' }, 404);
  }

  try {
    if (segments.length === 1) {
      const data = await client.getAdminCourse(segments[0]);
      return jsonNoStore(data, 200);
    }
    if (segments.length === 2 && segments[1] === 'lessons') {
      const data = await client.listAdminCourseLessons(segments[0]);
      return jsonNoStore(data, 200);
    }
    if (segments.length === 3 && segments[1] === 'lessons') {
      const data = await client.getAdminCourseLesson(segments[0], segments[2]);
      return jsonNoStore(data, 200);
    }
    if (segments.length === 2 && segments[1] === 'entitlements') {
      const data = await client.listAdminCourseEntitlements(segments[0]);
      return jsonNoStore(data, 200);
    }
    return jsonNoStore({ code: 'NOT_FOUND', message: 'مسیر دوره یافت نشد.' }, 404);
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
  if (!segments) {
    return jsonNoStore({ code: 'NOT_FOUND', message: 'مسیر ویرایش دوره یافت نشد.' }, 404);
  }

  const parsed = await parseJsonObject(request);
  if (!parsed.ok) return parsed.response;

  try {
    if (segments.length === 1) {
      const data = await client.updateAdminCourse(
        segments[0],
        parsed.body as unknown as UpdateCourseRequest
      );
      return jsonNoStore(data, 200);
    }
    if (segments.length === 3 && segments[1] === 'lessons') {
      const data = await client.updateAdminCourseLesson(
        segments[0],
        segments[2],
        parsed.body as unknown as UpdateLessonRequest
      );
      return jsonNoStore(data, 200);
    }
    return jsonNoStore({ code: 'NOT_FOUND', message: 'مسیر ویرایش یافت نشد.' }, 404);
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
    return jsonNoStore({ code: 'NOT_FOUND', message: 'مسیر عملیات دوره یافت نشد.' }, 404);
  }

  const [courseId, action] = segments;

  try {
    if (action === 'publish') {
      const data = await client.publishAdminCourse(courseId);
      return jsonNoStore(data, 200);
    }
    if (action === 'archive') {
      const data = await client.archiveAdminCourse(courseId);
      return jsonNoStore(data, 200);
    }
    if (action === 'lessons') {
      const parsed = await parseJsonObject(request);
      if (!parsed.ok) return parsed.response;
      const data = await client.createAdminCourseLesson(
        courseId,
        parsed.body as unknown as CreateLessonRequest
      );
      return jsonNoStore(data, 201);
    }
    return jsonNoStore({ code: 'NOT_FOUND', message: 'عملیات دوره یافت نشد.' }, 404);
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
  if (!segments) {
    return jsonNoStore({ code: 'NOT_FOUND', message: 'مسیر حذف نامعتبر است.' }, 404);
  }

  try {
    if (segments.length === 1) {
      const data = await client.deleteAdminCourse(segments[0]);
      return jsonNoStore(data, 200);
    }
    if (segments.length === 3 && segments[1] === 'lessons') {
      const data = await client.deleteAdminCourseLesson(segments[0], segments[2]);
      return jsonNoStore(data, 200);
    }
    return jsonNoStore({ code: 'NOT_FOUND', message: 'مسیر حذف یافت نشد.' }, 404);
  } catch (err: unknown) {
    return mapAdminUpstreamErrorResponse(err);
  }
};
