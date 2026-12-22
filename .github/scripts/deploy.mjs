import { execFileSync } from 'node:child_process';
import { appendFileSync, readFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

import { latestStableTag } from './release.mjs';

// 導入時点で公開済みの版を再実行で本番に反映しない。
const lastReleaseBeforeAutomation = 'v3.6.1';

export function deploymentTag(run, api) {
  let tag = run.head_branch;
  if (tag === 'main') {
    if (['push', 'repository_dispatch'].includes(run.event)) return 'main';
    if (run.event !== 'workflow_dispatch') return null;
    tag = api.latestRelease();
  } else if (run.event !== 'push') return null;

  if (latestStableTag([lastReleaseBeforeAutomation, tag]) === lastReleaseBeforeAutomation) return null;

  // タグの直接 push には GitHub Release がない。両経路とも同じタグとコミットを照合する。
  const tags = api.tags();
  if (latestStableTag(tags.map(({ name }) => name)) !== tag) return null;
  if (tags.find(({ name }) => name === tag).commit.sha !== run.head_sha) {
    throw new Error('Release tag does not match the published commit');
  }
  return tag;
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const { workflow_run } = JSON.parse(readFileSync(process.env.GITHUB_EVENT_PATH, 'utf8'));
  const get = (path, ...options) =>
    JSON.parse(execFileSync('gh', ['api', 'repos/traPtitech/anke-to/' + path, ...options], { encoding: 'utf8' }));
  const tag = deploymentTag(workflow_run, {
    latestRelease: () => get('releases/latest').tag_name,
    tags: () => get('tags?per_page=100', '--paginate', '--slurp').flat(),
  });
  if (tag) appendFileSync(process.env.GITHUB_OUTPUT, 'tag=' + tag + '\n');
  else console.log('No eligible release');
}
