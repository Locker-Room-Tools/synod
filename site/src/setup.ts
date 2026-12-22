import installation from './content/docs/docs/installation.mdx?raw';
import integrations from './content/docs/docs/integrations.mdx?raw';
import { examples } from './roles';

function snippet(source: string, label: string) {
  const block = source.split('<TabItem label="' + label + '">')[1]?.split('</TabItem>')[0];
  const code = block?.match(/```\w+\r?\n([\s\S]*?)\r?\n```/)?.[1];
  if (!code) throw new Error('Missing setup example for ' + label);
  return code;
}

export const groups = {
  install: {
    label: 'Installation method',
    options: [
      { id: 'codex', name: 'Codex', file: 'Plugin · Terminal',
        code: 'codex plugin marketplace add Locker-Room-Tools/synod --ref main\ncodex plugin add synod@synod-local',
        hint: 'Create a role catalog before starting Codex. The plugin registers the server.',
        check: 'Run codex mcp list and look for Synod.' },
      { id: 'claude-code', name: 'Claude Code', file: 'Plugin · Terminal',
        code: "claude plugin marketplace add 'Locker-Room-Tools/synod#main'\nclaude plugin install synod@synod-local",
        hint: 'Create a role catalog before starting Claude Code. The plugin registers the server.',
        check: 'Open /mcp in a fresh Claude Code session and look for Synod.' },
      ...['macOS and Linux', 'Windows'].map((name, i) => ({
        id: i ? 'windows' : 'unix', name: i ? 'Windows' : 'macOS / Linux', file: i ? 'Standalone · PowerShell' : 'Standalone · Terminal',
        code: snippet(installation, name),
        hint: 'Review the installer first. Follow its PATH instructions, then register a direct connection.',
        check: 'Run synod version in a new terminal. Use the full executable path if needed.',
      })),
    ],
  },
  role: {
    label: 'Catalog role',
    options: examples.map(({title, toml, note}) => ({
      id: title.toLowerCase(), name: title, file: 'synod.toml', code: toml, hint: note,
      check: 'Use model IDs available in your client. Keep one table per role and list your preferred model first.',
    })),
  },
  client: {
    label: 'Direct MCP connection',
    options: ['Codex', 'Claude Code', 'OpenCode', 'Kimi Code'].map(name => ({
      name, id: name.toLowerCase().replace(' ', '-'), code: snippet(integrations, name),
      file: name === 'Kimi Code' ? '~/.kimi-code/mcp.json' : 'Terminal',
      hint: name === 'Kimi Code' ? 'Merge into the existing file. Preserve other servers and replace the example path.' : 'If needed, replace the final executable name with its full path.',
      check: 'Start a fresh session in ' + name + ' and check that Synod appears once in the MCP server list.',
    })),
  },
};
