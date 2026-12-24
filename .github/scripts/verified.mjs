import { execFileSync } from 'node:child_process';
import { appendFileSync } from 'node:fs';
import { fileURLToPath } from 'node:url';

// 手動リリースの verify (main.yml) が実行する検査と、main への push で同じ検査をする workflow。
const checks = ['main.yml', 'e2e.yml'];

export function isVerified(sha, runs) {
  return checks.every((workflow) => {
    const [latest] = runs(workflow, sha);
    return latest?.head_sha === sha && latest.status === 'completed' && latest.conclusion === 'success';
  });
}

if (process.argv[1] === fileURLToPath(import.meta.url)) {
  const { GITHUB_REPOSITORY: repo, GITHUB_SHA: sha, GITHUB_OUTPUT: output } = process.env;
  let verified = false;
  try {
    verified = isVerified(sha, (workflow, head) => {
      const query = 'event=push&branch=main&per_page=1&head_sha=' + head;
      const path = 'repos/' + repo + '/actions/workflows/' + workflow + '/runs?' + query;
      return JSON.parse(execFileSync('gh', ['api', path], { encoding: 'utf8' })).workflow_runs;
    });
  } catch (error) {
    // 確認できないときは検査を省かず、verify を実行する。
    console.log('::warning::CI の結果を確認できないため、検査を実行します: ' + error.message);
  }
  console.log({ verified });
  appendFileSync(output, 'verified=' + verified + '\n');
}
