import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

export default defineConfig({
  site: process.env.SITE_ORIGIN || 'https://locker-room-tools.github.io',
  base: process.env.SITE_BASE ?? '/synod',
  trailingSlash: 'always',
  devToolbar: { enabled: false },
  integrations: [
    starlight({
      title: 'Synod',
      favicon: '/synod.svg',
      social: [{ icon: 'github', label: 'GitHub', href: 'https://github.com/Locker-Room-Tools/synod' }],
      customCss: ['./src/theme.css'],
      components: {
        SiteTitle: './src/Brand.astro',
        ThemeProvider: './src/ThemeProvider.astro',
        ThemeSelect: './src/ThemeButton.astro',
      },
      sidebar: [
        { label: 'Getting started', items: ['docs', 'docs/installation', 'docs/integrations'] },
        { label: 'Configuration', items: ['docs/roles', 'docs/fallbacks'] },
        { label: 'Reference', items: ['docs/cli', 'docs/mcp', 'docs/troubleshooting'] },
      ],
    }),
  ],
});
