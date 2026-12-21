import { execFileSync } from 'node:child_process';
import { appendFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

const images = ['anke-to', 'anke-to-ui'];
const stable = /^v(0|[1-9]\d*)\.(0|[1-9]\d*)\.(0|[1-9]\d*)$/;

export function nextTag(tags, bump) {
  const index = ['major', 'minor', 'patch'].indexOf(bump);
  if (index < 0) throw new Error('Unknown release type');
  const versions = tags.filter((tag) => stable.test(tag)).map((tag) => tag.slice(1).split('.').map(Number));
  const [latest] = versions.sort((a, b) => b[0] - a[0] || b[1] - a[1] || b[2] - a[2]);
  if (!latest) throw new Error('No stable release tag found');
  latest[index]++;
  return 'v' + latest.fill(0, index + 1).join('.');
}

export function imagesFor(paths) {
  if (paths.some((p) => p === '.github/workflows/release.yml' || p === '.github/scripts/release.mjs')) return images;
  const changed = [];
  if (paths.some((p) => !p.startsWith('client/'))) changed.push('anke-to');
  if (paths.some((p) => p.startsWith('client/'))) changed.push('anke-to-ui');
  return changed;
}

function git(...args) {
  return execFileSync('git', args, { encoding: 'utf8' }).trimEnd();
}

function plan() {
  const { GITHUB_EVENT_NAME: event, GITHUB_REF: ref, GITHUB_REF_NAME: name, BUMP, BEFORE, MERGED_SHA } = process.env;
  if (event === 'push' && ref.startsWith('refs/tags/')) {
    if (!/^v\d+\.\d+\.\d+(?:-[\w.-]+)?$/.test(name)) throw new Error('Invalid release tag');
    return { tag: name, images };
  }
  if (ref !== 'refs/heads/main') throw new Error('Select the main branch to release');
  if (event === 'workflow_dispatch') {
    if (
      git('tag', '--points-at', 'HEAD')
        .split('\n')
        .some((tag) => stable.test(tag))
    ) {
      throw new Error('This commit is already released');
    }
    return { tag: nextTag(git('tag', '--list', 'v*').split('\n'), BUMP), images };
  }
  // repository_dispatch は main の先端で動く。対象ファイルはマージした差分から求める。
  const merged = event === 'repository_dispatch';
  const sha = merged ? MERGED_SHA : BEFORE;
  if (!/^[a-f0-9]{40}$/.test(sha)) throw new Error('Invalid commit SHA');
  if (!merged && /^0+$/.test(sha)) return { tag: 'main', images };
  if (merged) git('merge-base', '--is-ancestor', sha, 'HEAD');
  const from = merged ? sha + '^1' : sha;
  const to = merged ? sha : 'HEAD';
  const paths = git('diff', '--no-renames', '--name-only', '-z', from, to).split('\0').filter(Boolean);
  return { tag: 'main', images: imagesFor(paths) };
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const { tag, images } = plan();
  // manifest はサーバーだけバージョンの先頭に v を付けない。
  const builds = images.map((image) => ({ image, tag: image === 'anke-to' ? tag.replace(/^v/, '') : tag }));
  console.log(tag, builds);
  appendFileSync(process.env.GITHUB_OUTPUT, 'tag=' + tag + '\nimages=' + JSON.stringify(builds) + '\n');
}
