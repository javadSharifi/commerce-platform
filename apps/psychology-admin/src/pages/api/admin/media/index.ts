import type { APIRoute } from 'astro';
import {
  createVerifiedAdminClient,
  jsonNoStore,
  mapAdminUpstreamErrorResponse,
} from '../../../../lib/admin-context.js';

export const GET: APIRoute = async ({ request, locals }) => {
  const client = createVerifiedAdminClient(request, locals);
  if (!client) {
    return jsonNoStore(
      { code: 'UNAUTHORIZED', message: 'نشست کاربری یا مطب فعال معتبر نیست.' },
      401
    );
  }

  try {
    const data = await client.listAdminMedia();
    return jsonNoStore(data, 200);
  } catch (err: unknown) {
    return mapAdminUpstreamErrorResponse(err);
  }
};
