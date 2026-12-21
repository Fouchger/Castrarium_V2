import { describe, expect, it } from 'vitest';
import { accountTypeLabel } from './user';

describe('accountTypeLabel', () => {
  it('prefers Plex, then media server, then local', () => {
    expect(accountTypeLabel({ plexUsername: 'p', jellyfinUsername: 'j' })).toBe('Plex User');
    expect(accountTypeLabel({ plexUsername: null, jellyfinUsername: 'j' })).toBe('Media Server User');
    expect(accountTypeLabel({ plexUsername: null, jellyfinUsername: null })).toBe('Local User');
  });
});
