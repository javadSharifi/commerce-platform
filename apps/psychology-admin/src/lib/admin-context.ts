import { ApiClientError, PsychologyApiClient } from '@psychology/api-client';
import type { AstroCookies } from 'astro';

export const ADMIN_API_TIMEOUT_MS = 3000;
export const PRIVATE_NO_STORE = 'private, no-store';
export const PRIVATE_PAGE_NO_STORE = 'no-store, no-cache, must-revalidate, private';

export interface AdminMembership {
  id: string;
  tenant_id: string;
  tenant_name: string;
  tenant_slug: string;
  role: string;
}

export interface AdminSessionUser {
  id?: string;
  full_name: string;
  email?: string;
  role: string;
}

export interface AdminActiveTenant {
  id: string;
  name: string;
  slug: string;
  role: string;
}

export type ResolveAdminSessionResult =
  | {
      ok: true;
      sessionToken: string;
      user: AdminSessionUser;
      activeTenant: AdminActiveTenant;
      memberships: AdminMembership[];
    }
  | {
      ok: false;
      kind: 'unauthenticated' | 'revoked' | 'forbidden' | 'upstream_error';
      status: number;
      code: string;
      message: string;
    };

export function getRuntimeApiBaseUrl(): string {
  return process.env.INTERNAL_API_URL || process.env.PUBLIC_API_URL || 'http://localhost:8080';
}

export function getRuntimePublicSiteBaseUrl(): string {
  return process.env.PUBLIC_SITE_URL || 'http://localhost:3000';
}

export function isUpstreamTimeoutError(err: unknown): boolean {
  return (
    err instanceof Error &&
    (err.name === 'TimeoutError' || err.name === 'AbortError')
  );
}

const fetchAdminApi: typeof fetch = (input, init) => {
  const timeout = AbortSignal.timeout(ADMIN_API_TIMEOUT_MS);
  const signal = init?.signal ? AbortSignal.any([init.signal, timeout]) : timeout;
  return fetch(input, { ...init, signal });
};

export function jsonNoStore(body: unknown, status = 200): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: {
      'Content-Type': 'application/json; charset=utf-8',
      'Cache-Control': PRIVATE_NO_STORE,
    },
  });
}

export function mapAdminUpstreamError(err: unknown): {
  status: number;
  code: string;
  message: string;
  details?: unknown;
} {
  if (err instanceof ApiClientError) {
    return {
      status: err.status || 502,
      code: err.code || 'API_ERROR',
      message: err.message || 'خطا در ارتباط با سرویس اصلی.',
      details: err.details,
    };
  }
  if (isUpstreamTimeoutError(err)) {
    return {
      status: 504,
      code: 'GATEWAY_TIMEOUT',
      message: 'پاسخ سرویس اصلی در زمان مجاز دریافت نشد.',
    };
  }
  return {
    status: 502,
    code: 'BAD_GATEWAY',
    message: 'عدم دسترسی به سرویس اصلی.',
  };
}

export function mapAdminUpstreamErrorResponse(err: unknown): Response {
  const mapped = mapAdminUpstreamError(err);
  return jsonNoStore(
    {
      code: mapped.code,
      message: mapped.message,
      ...(mapped.details !== undefined ? { details: mapped.details } : {}),
    },
    mapped.status
  );
}

export function validateSameOriginMutation(
  request: Request
): { ok: true } | { ok: false; status: number; code: string; message: string } {
  const secFetchSite = request.headers.get('sec-fetch-site');
  if (secFetchSite && secFetchSite !== 'same-origin') {
    return {
      ok: false,
      status: 403,
      code: 'CSRF_DETECTED',
      message: 'درخواست تغییر بین‌دامنه‌ای مجاز نیست.',
    };
  }

  const requestHost = request.headers.get('host')?.toLowerCase();
  const origin = request.headers.get('origin');
  if (origin !== null) {
    if (!requestHost || !URL.canParse(origin) || new URL(origin).host.toLowerCase() !== requestHost) {
      return {
        ok: false,
        status: 403,
        code: 'CSRF_DETECTED',
        message: 'مبدا درخواست با دامنهٔ پنل هم‌خوانی ندارد.',
      };
    }
  }

  const referer = request.headers.get('referer');
  if (referer !== null) {
    if (!requestHost || !URL.canParse(referer) || new URL(referer).host.toLowerCase() !== requestHost) {
      return {
        ok: false,
        status: 403,
        code: 'CSRF_DETECTED',
        message: 'ارجاع‌دهندهٔ درخواست معتبر نیست.',
      };
    }
  }

  const contentType = request.headers.get('content-type') || '';
  if (!contentType.toLowerCase().startsWith('application/json')) {
    return {
      ok: false,
      status: 415,
      code: 'INVALID_CONTENT_TYPE',
      message: 'نوع محتوای درخواست باید application/json باشد.',
    };
  }

  return { ok: true };
}

export function createVerifiedAdminClient(
  request: Request,
  locals: Pick<App.Locals, 'sessionToken' | 'activeTenant'>
): PsychologyApiClient | undefined {
  if (!locals.sessionToken || !locals.activeTenant?.id) {
    return undefined;
  }
  const host = request.headers.get('host') || 'localhost:3001';
  return new PsychologyApiClient({
    baseUrl: getRuntimeApiBaseUrl(),
    headers: {
      Cookie: `session_token=${locals.sessionToken}`,
      'X-Tenant-ID': locals.activeTenant.id,
      Host: host,
      'X-Forwarded-Host': host,
    },
    fetch: fetchAdminApi,
  });
}

export async function resolveAdminSession(
  request: Request,
  cookies: AstroCookies
): Promise<ResolveAdminSessionResult> {
  const sessionToken = cookies.get('session_token')?.value;
  if (!sessionToken) {
    return {
      ok: false,
      kind: 'unauthenticated',
      status: 401,
      code: 'UNAUTHORIZED',
      message: 'احراز هویت الزامی است.',
    };
  }

  const host = request.headers.get('host') || 'localhost:3001';
  let meRes: Response;
  try {
    meRes = await fetchAdminApi(`${getRuntimeApiBaseUrl()}/v1/admin/auth/me`, {
      headers: {
        Host: host,
        'X-Forwarded-Host': host,
        Cookie: `session_token=${sessionToken}`,
      },
    });
  } catch (err) {
    const timedOut = isUpstreamTimeoutError(err);
    return {
      ok: false,
      kind: 'upstream_error',
      status: timedOut ? 504 : 502,
      code: timedOut ? 'GATEWAY_TIMEOUT' : 'BAD_GATEWAY',
      message: timedOut
        ? 'زمان انتظار برای بررسی نشست به پایان رسید.'
        : 'ارتباط با سرویس احراز هویت برقرار نشد.',
    };
  }

  if (meRes.status === 401) {
    cookies.delete('session_token', { path: '/' });
    cookies.delete('tenant_id', { path: '/' });
    return {
      ok: false,
      kind: 'revoked',
      status: 401,
      code: 'UNAUTHORIZED',
      message: 'نشست کاربری معتبر نیست یا منقضی شده است.',
    };
  }

  if (!meRes.ok) {
    return {
      ok: false,
      kind: meRes.status === 403 ? 'forbidden' : 'upstream_error',
      status: meRes.status === 403 ? 403 : 502,
      code: meRes.status === 403 ? 'FORBIDDEN' : 'BAD_GATEWAY',
      message: 'بررسی نشست کاربری با خطا مواجه شد.',
    };
  }

  let data: {
    user?: { id?: string; full_name?: string; email?: string };
    memberships?: AdminMembership[];
  } | null = null;
  try {
    data = await meRes.json();
  } catch {
    data = null;
  }

  if (!data?.user?.full_name || !Array.isArray(data.memberships)) {
    return {
      ok: false,
      kind: 'upstream_error',
      status: 502,
      code: 'BAD_GATEWAY',
      message: 'پاسخ سرویس احراز هویت نامعتبر است.',
    };
  }

  const memberships = data.memberships.filter(
    (m): m is AdminMembership =>
      Boolean(m && typeof m.tenant_id === 'string' && m.tenant_id && typeof m.role === 'string' && m.role)
  );
  const requestedTenantId = cookies.get('tenant_id')?.value;
  const matched = requestedTenantId ? memberships.find((m) => m.tenant_id === requestedTenantId) : undefined;
  const active = matched || memberships[0];
  if (!active) {
    return {
      ok: false,
      kind: 'forbidden',
      status: 403,
      code: 'NO_TENANT_MEMBERSHIP',
      message: 'هیچ مطب مجاز و فعالی برای این حساب یافت نشد.',
    };
  }

  if (cookies.get('tenant_id')?.value !== active.tenant_id) {
    cookies.set('tenant_id', active.tenant_id, {
      path: '/',
      httpOnly: false,
      sameSite: 'lax',
    });
  }

  return {
    ok: true,
    sessionToken,
    memberships,
    activeTenant: {
      id: active.tenant_id,
      name: active.tenant_name || active.tenant_slug || active.tenant_id,
      slug: active.tenant_slug || '',
      role: active.role,
    },
    user: {
      id: data.user.id,
      full_name: data.user.full_name,
      email: data.user.email,
      role: active.role,
    },
  };
}

export function htmlAdminErrorResponse(status: number, title: string, message: string): Response {
  const esc = (s: string) =>
    s.replaceAll('&', '&amp;').replaceAll('<', '&lt;').replaceAll('>', '&gt;');
  return new Response(
    `<!doctype html>
<html lang="fa" dir="rtl">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0" />
  <meta name="robots" content="noindex, nofollow" />
  <title>${esc(title)}</title>
  <style>
    body { font-family: system-ui, sans-serif; display: flex; align-items: center; justify-content: center; min-height: 100vh; margin: 0; background: #f8fafc; color: #1e293b; text-align: center; }
    main { background: #fff; padding: 2rem; border-radius: 1rem; max-width: 28rem; margin: 1rem; box-shadow: 0 2px 10px rgb(0 0 0 / 0.08); }
    h1 { font-size: 1.25rem; margin: 0 0 0.75rem; color: #b91c1c; }
    p { margin: 0 0 1.25rem; color: #475569; line-height: 1.7; }
    a { color: #0369a1; text-decoration: none; font-weight: 600; }
  </style>
</head>
<body>
  <main>
    <h1>${esc(title)}</h1>
    <p>${esc(message)}</p>
    <a href="/login">بازگشت به صفحه ورود</a>
  </main>
</body>
</html>`,
    {
      status,
      headers: {
        'Content-Type': 'text/html; charset=utf-8',
        'Cache-Control': PRIVATE_PAGE_NO_STORE,
      },
    }
  );
}
