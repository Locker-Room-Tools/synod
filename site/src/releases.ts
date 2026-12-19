import { readFileSync } from 'node:fs';
import { micromark } from 'micromark';

export const repo = 'https://github.com/Locker-Room-Tools/synod';

// Editorial headlines for the original archive. New versions use the release notes directly.
const highlights: Record<string, { title: string; summary?: string }> = {
  'v0.1.0': { title: 'A shared installation for two plugins', summary: 'Codex and Claude Code can bootstrap and verify the same Synod installation. Opt in to background update checks when the MCP server starts.' },
  'v0.0.2': { title: 'Compact role catalogs', summary: 'Use the --compact flag to cache adaptive responses from the role catalog. The release also updates the Go toolchain used for builds.' },
  'v0.0.1': { title: 'Model preferences for coding agents', summary: 'Define roles in TOML and rank candidates by provider, model and reasoning effort. One synod_roles call reads the catalog.' },
};

function plain(text: string) {
  return text.replace(/\[([^\]]+)\]\([^)]+\)/g, '$1').replace(/[*\x60]/g, '').replace(/\s+/g, ' ').trim();
}

function release(tag: string, published: string, prerelease: boolean, markdown: string, name?: string, archive = false) {
  const highlight = highlights[tag];
  const heading = markdown.match(/^#{2,3} (.+)$/m)?.[1];
  const paragraph = markdown.replace(/^#{1,6} .+$/gm, '').trim()
    .split(/\r?\n\s*\r?\n|\r?\n(?=[-*] )/).find(p => !/^(?:\x60\x60\x60|<!--)/.test(p));
  const lead = plain((paragraph || '').replace(/^[-*>] /, ''));
  const summary = highlight?.summary ?? (lead.length <= 220 ? lead : lead.slice(0, 217).replace(/\s+\S*$/, '') + '…');
  const title = highlight?.title ?? plain(name || (heading && !/^(Changed|Added|Fixed|Removed|What's Changed|Upgrading from .*)$/i.test(heading) && heading) || 'Synod ' + tag);
  const date = published.slice(0, 10);
  const when = new Date(date).toLocaleDateString('en-GB', { day: 'numeric', month: 'short', year: 'numeric', timeZone: 'UTC' });
  return {
    tag, date, when, prerelease, archive, title, summary,
    breaking: /\*\*Breaking:\*\*|^#{2,3} Breaking changes/im.test(markdown),
    html: micromark(markdown.trim()),
  };
}

interface Published { tag: string; published: string; prerelease: boolean; body: string; name: string | null }
const published: Published[] = JSON.parse(readFileSync('.releases.json', 'utf8'));
published.sort((a, b) => b.published.localeCompare(a.published));

export const releases = published.map(({ tag, published, prerelease, body, name }) => {
  const title = name && name !== tag ? name : undefined;
  const markdown = body.replace(/(^|\s)(https:\/\/github\.com\/\S+)/gm, '$1<$2>');
  return release(tag, published, prerelease, markdown, title);
});

export const changelog = import.meta.env.BASE_URL + 'changelog/';
export const pageSize = 3;
export const pagePath = (page: number, all: boolean) =>
  [all ? 'all' : '', page > 1 ? String(page) : ''].filter(Boolean).join('/');
export const pageUrl = (page: number, all: boolean) => {
  const path = pagePath(page, all);
  return path ? changelog + path + '/' : changelog;
};
export const notesUrl = (tag: string) => changelog + 'release/' + tag + '/';
export const stable = releases.filter(r => !r.prerelease && !r.archive);
export type Release = typeof releases[number];
