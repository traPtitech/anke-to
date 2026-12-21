import { createHash } from 'node:crypto';

const INTERACTIVE = new Set([
  'button', 'link', 'textbox', 'searchbox', 'combobox', 'checkbox', 'radio', 'switch', 'slider',
  'spinbutton', 'tab', 'menuitem', 'menuitemcheckbox', 'menuitemradio', 'option', 'treeitem', 'listbox', 'row',
]);
const CONTAINER = new Set(['generic', 'group', 'none', 'presentation', 'img', 'separator']);
const OVERLAYS = new Set(['dialog', 'alertdialog', 'alert', 'status', 'menu', 'listbox', 'tooltip']);
const STATE = ['checked', 'disabled', 'expanded', 'selected', 'pressed', 'active', 'invalid', 'required', 'level'];
const interactive = (n) => INTERACTIVE.has(n.role) || n.cursor === 'pointer';
const clip = (s, max = 70) => s?.length > max ? s.slice(0, max) + '…' : s;
const attrs = (n) => STATE.filter((key) => n[key]).map((k) => n[k] === true ? `[${k}]` : `[${k}=${n[k]}]`).join('');
const group = (e) => e.path.findLast((a) => /^(row|listitem|article|dialog|alertdialog|form|region|group)$/.test(a.node.role));

export function describeTarget(entries, ref) {
  const entry = entries.find((e) => e.ref === ref);
  if (!entry) return;
  const box = group(entry);
  const label = (n) => n.role + (n.name ? ` "${clip(n.name, 50)}"` : '');
  if (!box) return label(entry.node);
  const title = box.node.name || entries.find((e) =>
    e !== entry && e.path.includes(box) && /^(heading|link|cell)$/.test(e.node.role) && e.node.name)?.node.name;
  return label(entry.node) + (title ? ` (${box.node.role} "${clip(title, 50)}")` : '');
}

export function compressSnapshot(tree) {
  const out = [];
  function visit(raw, path, priority) {
    const n = typeof raw === 'string' ? { role: 'text', text: raw } : raw;
    const prio = OVERLAYS.has(n.role) ? 0 : n.role === 'main' ? Math.min(priority, 1) : priority;
    const plain = n.role === 'text' || (CONTAINER.has(n.role) && !n.name && !interactive(n));
    const parent = path.findLast((a) => a.node.name && (interactive(a.node) || a.node.role === 'heading'));
    const repeat = plain && n.text && parent?.node.name.includes(n.text.trim());
    const line = plain ? clip(n.text) : [
      n.role, n.name && JSON.stringify(clip(n.name)), attrs(n),
      n.text && n.name !== n.text && `: ${clip(n.text)}`, n.ref && interactive(n) && `[${n.ref}]`,
    ].filter(Boolean).join(' ').replace(' : ', ': ');
    if (line && !repeat && (n.children?.length || line !== n.role || interactive(n))) {
      const entry = { line, depth: path.length, prio, ref: n.ref, node: n, path };
      out.push(entry);
      path = [...path, entry];
    }
    for (const child of n.children ?? []) visit(child, path, prio);
  }
  for (const n of tree) visit(n, [], 2);
  return out.sort((a, b) => a.prio - b.prio);
}

export function renderScreen(entries, budget, term) {
  const offset = /^\+\d+$/.test(term) ? Number(term.slice(1)) : 0;
  if (term && !offset) {
    const hits = new Set();
    const boxes = new Set();
    for (const e of entries) {
      if (!e.line.toLowerCase().includes(term.toLowerCase())) continue;
      for (const ancestor of e.path) hits.add(ancestor);
      hits.add(e);
      boxes.add(group(e) ?? e);
    }
    entries = entries.filter((e) => hits.has(e) || e.path.some((a) => boxes.has(a)));
    if (!entries.length) return `「${term}」に一致する要素はありません`;
  }
  let text = '';
  for (let i = offset; i < entries.length; i++) {
    const { line, depth, node } = entries[i];
    if (!term && /^(listitem|row|option|treeitem|article)$/.test(node.role)) {
      const siblings = entries[i].path.at(-1);
      const index = siblings && siblings.node.children?.indexOf(node);
      if (index >= 6 && siblings.node.children[0]?.role === node.role) {
        if (index === 6) text += `…${node.role} ほか${siblings.node.children.length - index}件 (look +${i} / look <語>)\n`;
        while (entries[i+1]?.depth > depth) i++;
        continue;
      }
    }
    if (text.length + depth + line.length > budget) {
      return text + `…(残り${entries.length - i}行。${term && !offset ? 'look <語> で絞り込み' : 'look +' + i + ' / look <語>'})`;
    }
    text += ' '.repeat(depth) + line + '\n';
  }
  return text.trimEnd();
}

export function normalizePath(urlString) {
  const u = new URL(urlString);
  const p = u.pathname
    .replace(/\/[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}(?=\/|$)/gi, '/:uuid')
    .replace(/\/\d+(?=\/|$)/g, '/:id');
  const keys = [...new Set(u.searchParams.keys())].sort();
  return keys.length ? `${p}?${keys.join('&')}` : p;
}

// 時刻、件数、参照番号や入力途中の文字列で新しい画面として数えない。
export function fingerprint({ user, url, entries }) {
  const hash = createHash('sha256');
  for (const { node: n } of entries) {
    if (!interactive(n) && !OVERLAYS.has(n.role) && !['heading', 'tabpanel'].includes(n.role)) continue;
    hash.update(`${n.role}:${n.name ?? ''}:${attrs(n)}\n`.replace(/\d+|\?/g, '#'));
  }
  return `${user} ${normalizePath(url)} ${hash.digest('hex').slice(0, 10)}`;
}
