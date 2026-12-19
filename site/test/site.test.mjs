import assert from 'node:assert/strict';
import { existsSync, readFileSync, readdirSync } from 'node:fs';
import test from 'node:test';

const origin = process.env.SITE_ORIGIN || 'https://synod.lockertools.org';
const base = (process.env.SITE_BASE || '/').replace(/\/$/, '') + '/';
const html = file => readFileSync('dist/' + file, 'utf8');

test('the overview leads to Quick start and the documentation is searchable', () => {
  assert.ok(html('index.html').includes('href="' + base + 'docs/"'));
  assert.ok(html('index.html').includes('rel="canonical" href="' + new URL(base, origin).href + '"'));
  assert.ok(html('docs/index.html').includes('href="https://lockertools.org/"'));
  assert.match(html('docs/index.html'), /<h1[^>]*>Quick start<\/h1>/);
  assert.ok(existsSync('dist/pagefind/pagefind.js'));
});

test('the overview and guides share the Character cover with page-specific metadata', () => {
  const cover = readFileSync('../assets/brand/synod-social-dark.png');
  for (const file of readdirSync('dist', { recursive: true })) {
    const route = file.replaceAll('\\', '/');
    if (route !== 'index.html' && !(route.startsWith('docs/') && route.endsWith('/index.html'))) continue;
    const page = html(file);
    const entries = [...page.matchAll(/<meta (?:name|property)="([^"]+)" content="([^"]*)"/g)];
    const meta = key => {
      const tags = entries.filter(([, name]) => name === key);
      assert.equal(tags.length, 1, file + ' must have one ' + key);
      return tags[0][2];
    };
    assert.equal(meta('og:type'), file === 'index.html' ? 'website' : 'article');
    assert.equal(meta('og:url'), new URL(base + route.replace(/index\.html$/, ''), origin).href);
    assert.ok(page.includes('<title>' + meta('og:title')));
    assert.ok(meta('og:description') && meta('og:image:alt'));
    assert.equal(meta('twitter:card'), 'summary_large_image');
    assert.equal(meta('og:image:width'), '1280');
    assert.equal(meta('og:image:height'), '640');
    const image = new URL(meta('og:image'));
    assert.equal(image.origin, new URL(origin).origin);
    assert.ok(image.pathname.startsWith(base));
    assert.deepEqual(readFileSync('dist/' + image.pathname.slice(base.length)), cover);
  }
});

test('local pages, fragments and assets resolve inside the deployment base', () => {
  for (const file of readdirSync('dist', { recursive: true }).filter(f => f.endsWith('.html'))) {
    const page = new URL(base + file, 'https://example.org');
    for (const [, ref] of html(file).matchAll(/\b(?:href|src)="([^"]+)"/g)) {
      const url = new URL(ref, page);
      if (url.origin !== page.origin) continue;
      assert.ok(url.pathname.startsWith(base), file + ' escapes the base with ' + ref);
      const target = url.pathname.slice(base.length).replace(/\/$/, '/index.html') || 'index.html';
      assert.ok(existsSync('dist/' + target), file + ' links to missing ' + ref);
      if (url.hash) {
        const id = decodeURIComponent(url.hash.slice(1));
        assert.ok(html(target).includes('id="' + id + '"'), file + ' links to missing ' + ref);
      }
    }
  }
});

test('both installer snippets match the repository guide', () => {
  const guide = readFileSync('../docs/installation.md', 'utf8');
  const page = readFileSync('src/content/docs/docs/installation.mdx', 'utf8');
  const installers = guide.split('\n').filter(line => line.includes('https://synod.lockertools.org/install.'));
  assert.equal(installers.length, 2);
  const readme = readFileSync('../README.md', 'utf8');
  for (const command of installers) {
    assert.ok(page.split('\n').includes(command), command);
    assert.ok(readme.split('\n').includes(command), command);
  }
  for (const name of ['install.sh', 'install.ps1']) {
    assert.equal(html(name), readFileSync('../plugins/synod/' + name, 'utf8'));
  }
});
