import { getCollection } from 'astro:content';

export const matches: [string, string][] = [
  ['synod_roles', 'docs/mcp/#call-synod_roles'],
  ['synod --compact', 'docs/mcp/#compact-responses'],
  ['synod config path', 'docs/cli/'],
  ['synod version', 'docs/cli/'],
  ['synod reload', 'docs/cli/'],
  ['synod update', 'docs/cli/'],
  ['synod cleanup', 'docs/cli/#retain-a-rollback-copy'],
];

for (const page of await getCollection('docs')) {
  if (page.data.draft || !page.data.pagefind) continue;
  matches.push([page.data.title.toLowerCase(), page.id + '/']);
}
