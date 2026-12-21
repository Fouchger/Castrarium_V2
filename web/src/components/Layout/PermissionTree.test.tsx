// @vitest-environment jsdom
import { cleanup, fireEvent, render, screen } from '@testing-library/react';
import { afterEach, describe, expect, it, vi } from 'vitest';
import { Permission } from '../../lib/permissions';
import PermissionTree from './PermissionTree';

afterEach(cleanup);

describe('PermissionTree', () => {
  it('reports the new bitmask when a box is toggled', () => {
    const onChange = vi.fn();
    render(<PermissionTree value={Permission.REQUEST} onChange={onChange} />);
    const boxes = screen.getAllByRole('checkbox') as HTMLInputElement[];
    const checked = boxes.filter((b) => b.checked);
    expect(checked.length).toBeGreaterThan(0);

    // Unchecking the only granted permission clears that bit.
    fireEvent.click(checked[0]);
    expect(onChange).toHaveBeenCalledWith(0);
  });

  it('disables every box when read-only', () => {
    render(<PermissionTree value={0} readOnly />);
    for (const box of screen.getAllByRole('checkbox') as HTMLInputElement[]) {
      expect(box.disabled).toBe(true);
    }
  });
});
