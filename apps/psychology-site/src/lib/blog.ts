import { ApiClientError, type ContentBlock, type PublicBlogPostItem } from '@psychology/api-client';
import { formatDate, publicImagePath, publicPlaybackPath } from './home.js';
import { publicSiteClient, type PublicSiteClientOptions } from './site.js';

export const publicBlogCache = 'public, max-age=0, s-maxage=3600, stale-while-revalidate=60';

function isPublished(post: PublicBlogPostItem): boolean {
  return !('status' in post) || post.status === 'published';
}

export async function readBlogIndex(request: Request, clientOptions?: PublicSiteClientOptions) {
  const api = publicSiteClient(request, clientOptions);
  if (!api) return { posts: [], unavailable: true };
  try {
    const posts = await api.listPublicBlogPosts();
    if (!Array.isArray(posts)) throw new Error('Unexpected blog list response');
    return { posts: posts.filter(isPublished), unavailable: false };
  } catch (err) {
    console.error('Public blog list unavailable', err instanceof Error ? err.name : 'UnknownError');
    return { posts: [], unavailable: true };
  }
}

export async function readBlogPost(request: Request, slug: string) {
  const api = publicSiteClient(request);
  if (!api) return { status: 503 as const };
  try {
    const post = await api.getPublicBlogPost(slug);
    if (!isPublished(post)) return { status: 404 as const };
    if (!Array.isArray(post.content_blocks)) throw new Error('Unexpected blog detail response');
    return { status: 200 as const, post };
  } catch (err) {
    if (err instanceof ApiClientError && err.status === 404) return { status: 404 as const };
    console.error('Public blog post unavailable', err instanceof Error ? err.name : 'UnknownError');
    return { status: 503 as const };
  }
}

export function normalizeBlogSearch(value: string): string {
  return value.normalize('NFKC').toLocaleLowerCase('fa-IR').replace(/[يى]/g, 'ی').replace(/ك/g, 'ک')
    .replace(/\u200c/g, ' ').replace(/\s+/g, ' ').trim();
}

export function blogCard(post: PublicBlogPostItem) {
  const encodedSlug = encodeURIComponent(post.slug);
  return {
    id: post.id, slug: encodedSlug, href: `/blog/${encodedSlug}`, title: post.title, excerpt: post.seo_description,
    dateLabel: formatDate(post.published_at), coverUrl: publicImagePath(post.cover_media_id),
    category: post.category,
  };
}

export type RenderedBlogBlock =
  | { type: 'heading'; text: string; level: number; src?: undefined; caption?: undefined }
  | { type: 'paragraph'; text: string; level?: undefined; src?: undefined; caption?: undefined }
  | { type: 'image' | 'audio' | 'video'; src: string; caption: string; text?: undefined; level?: undefined };

export function blogBlocks(blocks: ContentBlock[]): RenderedBlogBlock[] {
  const rendered: RenderedBlogBlock[] = [];
  for (const { type, data } of blocks) {
    if (!data) continue;
    const text = typeof data.text === 'string' ? data.text : '';
    if (type === 'heading' && text) {
      rendered.push({ type: 'heading', text, level: Number(data.level) || 2 });
      continue;
    }
    if (type === 'paragraph' && text) {
      rendered.push({ type: 'paragraph', text });
      continue;
    }
    if (type === 'image' || type === 'audio' || type === 'video') {
      const id = typeof data.media_id === 'string' ? data.media_id : undefined;
      const src = type === 'image' ? publicImagePath(id) : publicPlaybackPath(id);
      if (!src) continue;
      const caption = typeof data.caption === 'string' ? data.caption : '';
      rendered.push({ type, src, caption });
    }
  }
  return rendered;
}
