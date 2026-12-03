import { defineConfig } from 'astro/config';
import node from '@astrojs/node';
import react from '@astrojs/react';
import tailwindcss from '@tailwindcss/vite';

export default defineConfig({
  output: 'server',
  server: {
    port: 3000,
    host: '127.0.0.1',
  },
  adapter: node({
    mode: 'standalone',
  }),
  integrations: [react()],
  vite: {
    plugins: [tailwindcss()],
    ...(process.env.INTERNAL_API_URL
      ? { server: { proxy: { '/v1': process.env.INTERNAL_API_URL } } }
      : {}),
  },
});
