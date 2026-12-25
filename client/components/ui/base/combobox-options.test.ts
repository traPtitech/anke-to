import { expect, it } from 'vitest';
import { createOptionFilter, normalizeQuery } from './combobox-options';

it('IDの一致位置、短さ、辞書順で並べ、表示名だけの一致はその後に出す', () => {
  const choices = [
    { label: 'lisa', value: 'lisa', displayName: 'alice' },
    { label: 'alice', value: 'alice' },
    { label: 'bob', value: 'bob' },
    { label: 'cal', value: 'cal' },
    { label: 'alz', value: 'alz' },
    { label: 'alex', value: 'alex' },
    { label: 'al', value: 'al' },
    { label: 'ala', value: 'ala' },
  ];
  const search = createOptionFilter(choices);
  expect(search(normalizeQuery('  ＠ＡＬ ')).map((o) => o.label)).toEqual([
    'al',
    'ala',
    'alz',
    'alex',
    'alice',
    'cal',
    'lisa',
  ]);
  expect(search(normalizeQuery(' @ '))).toEqual(choices);
});

it('表記ゆれのある表示名とグループ名に一致し、返す値と表記は変えない', () => {
  const user = { label: 'alice', value: 'alice', displayName: 'ｱﾘｽ' };
  const group = { label: '１７Ｂ', value: '51fbdc02-55ea-41d7-a467-cee3e3501050' };
  const search = createOptionFilter([user, group]);
  expect(search(normalizeQuery('アリス'))).toEqual([user]);
  expect(search(normalizeQuery('@17b'))).toEqual([group]);
  expect(search(group.value)).toEqual([]);
  expect(search('51f')).toEqual([]);
});
