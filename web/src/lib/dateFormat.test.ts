import { describe, expect, it } from 'vitest';
import { formatDate } from './dateFormat';

describe('formatDate', () => {
  it('formats ISO dates from local date parts', () => {
    expect(formatDate(new Date(2026, 0, 5), 'iso')).toBe('2026-01-05');
  });
});
