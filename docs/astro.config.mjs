import starlight from '@astrojs/starlight';
import { defineConfig } from 'astro/config';

export default defineConfig({
  site: 'https://curedbylethe.github.io',
  base: '/go-doctor/',
  trailingSlash: 'always',
  integrations: [
    starlight({
      title: 'go-doctor',
      favicon: '/favicon.png',
      sidebar: [
        { slug: 'index' },
        { slug: 'add-a-doctor-command' },
        { slug: 'render-and-route-output' },
        { slug: 'test-a-doctor-command' },
        { slug: 'go-api' },
        { slug: 'json-format' },
        { slug: 'compatibility' },
      ],
    }),
  ],
});
