import { describe, expect, it } from 'vitest';
import { healthFromResponse } from './useHealth';

describe('healthFromResponse', () => {
  it('separates an unreachable API from a failing check', () => {
    expect(healthFromResponse(200)).toEqual({ connected: true, issues: 0 });
    expect(healthFromResponse(503)).toEqual({ connected: true, issues: 1 });
    expect(healthFromResponse(502)).toEqual({ connected: false, issues: 0 });
  });
});
