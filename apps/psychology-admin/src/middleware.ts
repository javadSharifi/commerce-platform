import { defineMiddleware } from 'astro:middleware';
import {
  htmlAdminErrorResponse,
  jsonNoStore,
  PRIVATE_PAGE_NO_STORE,
  resolveAdminSession,
} from './lib/admin-context.js';

export const onRequest = defineMiddleware(async (context, next) => {
  const { url, request, cookies, redirect } = context;
  const pathname = url.pathname;

  // 1. Allow static assets
  if (
    pathname.startsWith('/_astro') ||
    pathname.startsWith('/assets') ||
    pathname === '/favicon.ico' ||
    pathname === '/robots.txt'
  ) {
    return next();
  }

  // 2. Handle /login cleanly without redirect loops on stale/revoked cookies
  if (pathname === '/login') {
    if (cookies.get('session_token')?.value) {
      const existing = await resolveAdminSession(request, cookies);
      if (existing.ok) {
        return redirect('/', 302);
      }
    }
    return next();
  }

  // 3. Enforce verified session + active clinic across HTML pages and /api/admin/*
  const session = await resolveAdminSession(request, cookies);
  if (!session.ok) {
    if (pathname.startsWith('/api/')) {
      return jsonNoStore({ code: session.code, message: session.message }, session.status);
    }
    if (session.kind === 'unauthenticated' || session.kind === 'revoked') {
      const res = redirect('/login', 302);
      res.headers.set('Cache-Control', PRIVATE_PAGE_NO_STORE);
      return res;
    }
    const title =
      session.status === 403
        ? 'دسترسی به مطب تایید نشد'
        : 'سرویس مدیریت موقتاً در دسترس نیست';
    return htmlAdminErrorResponse(session.status, title, session.message);
  }

  context.locals.sessionToken = session.sessionToken;
  context.locals.memberships = session.memberships;
  context.locals.activeTenant = session.activeTenant;
  context.locals.user = session.user;

  return next();
});
