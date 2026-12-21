import { describe, expect, it } from 'vitest';
import { hasPermission, Permission } from './permissions';

describe('hasPermission', () => {
  it('grants everything to admins', () => {
    expect(hasPermission(Permission.ADMIN, Permission.MANAGE_USERS)).toBe(true);
  });

  it('checks the exact bit otherwise', () => {
    expect(hasPermission(Permission.REQUEST, Permission.REQUEST)).toBe(true);
    expect(hasPermission(Permission.REQUEST, Permission.MANAGE_USERS)).toBe(false);
    expect(hasPermission(0, Permission.REQUEST)).toBe(false);
  });
});
