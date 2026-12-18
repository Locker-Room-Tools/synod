import { readFileSync } from 'node:fs';

export function getStaticPaths() {
  return ['sh', 'ps1'].map(ext => ({
    params: { ext },
    props: { script: readFileSync(`../plugins/synod/install.${ext}`, 'utf8') },
  }));
}

export function GET({ props }: { props: { script: string } }) {
  return new Response(props.script);
}
