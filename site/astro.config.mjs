import { defineConfig } from 'astro/config';
import starlight from '@astrojs/starlight';

export default defineConfig({
  site: process.env.SITE_ORIGIN || 'https://synod.lockertools.org',
  base: process.env.SITE_BASE || '/',
  trailingSlash: 'always',
  devToolbar: { enabled: false },
  integrations: [
    starlight({
      title: 'Synod',
      favicon: '/synod.svg',
      social: [{ icon: 'github', label: 'GitHub', href: 'https://github.com/Locker-Room-Tools/synod' }],
      customCss: ['./src/theme.css', './src/docs.css'],
      pagefind: {
        ranking: { metaWeights: { title: 12 }, termSimilarity: 15 },
      },
      components: {
        Header: './src/DocsHeader.astro',
        PageTitle: './src/DocsTitle.astro',
        MobileMenuFooter: './src/DocsFooter.astro',
        Head: './src/Head.astro',
        SiteTitle: './src/Brand.astro',
        ThemeProvider: '@locker-room-tools/web-kit/ThemeProvider.astro',
        ThemeSelect: '@locker-room-tools/web-kit/ThemeButton.astro',
      },
      sidebar: [
        { label: 'Getting started', items: ['docs', 'docs/installation', 'docs/integrations'] },
        { label: 'Configuration', items: ['docs/roles', 'docs/fallbacks'] },
        { label: 'Reference', items: ['docs/cli', 'docs/mcp', 'docs/troubleshooting'] },
      ],
    }),
  ],
});
