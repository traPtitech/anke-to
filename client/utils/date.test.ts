import { describe, expect, it, vi } from 'vitest';
import { addDays, formatDate, formatRelativeDate, setTime, toISOStringWithTZ } from './date';

describe('締切日時', () => {
  it('時刻指定で現在時刻のミリ秒を持ち越さず、翌年のプリセットを作れる', () => {
    const now = new Date(2025, 11, 31, 12, 34, 56, 789);
    const tomorrow = addDays(setTime(now, 23, 59, 0), 1);
    expect(tomorrow).toEqual(new Date(2026, 0, 1, 23, 59));
    expect(formatDate(tomorrow)).toBe('2026/01/01 23:59');
    expect(now).toEqual(new Date(2025, 11, 31, 12, 34, 56, 789));
  });

  it.each([
    [-345, '+05:45'],
    [210, '-03:30'],
    [0, '+00:00'],
  ] as const)('UTCとの時差が%s分でも符号と分を保持する', (offset, suffix) => {
    const date = new Date(2026, 0, 2, 3, 4, 5);
    vi.spyOn(date, 'getTimezoneOffset').mockReturnValue(offset);
    expect(toISOStringWithTZ(date)).toBe('2026-01-02T03:04:05' + suffix);
  });

  it('画面を開いたまま締切を通過すると過去の表記に変わる', () => {
    vi.useFakeTimers();
    try {
      const due = new Date(Date.now() + 61000);
      formatRelativeDate(due);
      vi.advanceTimersByTime(1000);
      expect(formatRelativeDate(due)).toBe('1分後');
      vi.advanceTimersByTime(1000);
      expect(formatRelativeDate(due)).toBe('1分以内');
      vi.advanceTimersByTime(60000);
      expect(formatRelativeDate(due)).toBe('今さっき');
      vi.advanceTimersByTime(59000);
      expect(formatRelativeDate(due)).toBe('1分前');
    } finally {
      vi.useRealTimers();
    }
  });
});
