// Ported from Seerr's src/components/UserProfile/UserSettings/
// UserPermissions/index.tsx (MIT): a nested, labeled-and-described checkbox
// list of PERMISSION_TREE (web/src/lib/permissions.ts). Shared between
// Profile > Permissions (readOnly, driven by the viewer's own bits) and
// Users Management's edit/bulk-edit modals (editable, admin-only).
import { hasPermission, Permission, PERMISSION_TREE, type PermissionNode } from '../../lib/permissions';
import styles from './PermissionTree.module.css';

interface PermissionTreeProps {
  value: number;
  onChange?: (next: number) => void;
  readOnly?: boolean;
  disableAdmin?: boolean;
}

function PermissionNodeRow({
  node,
  value,
  onChange,
  readOnly,
  disableAdmin,
}: {
  node: PermissionNode;
  value: number;
  onChange?: (next: number) => void;
  readOnly: boolean;
  disableAdmin: boolean;
}) {
  const checked = hasPermission(value, node.bit);
  const disabled = readOnly || (node.bit === Permission.ADMIN && disableAdmin);

  const toggle = () => {
    if (disabled || !onChange) return;
    onChange(value & node.bit ? value & ~node.bit : value | node.bit);
  };

  return (
    <div className={styles.node}>
      <label className={`${styles.row} ${readOnly ? styles.readOnly : ''}`}>
        <input
          type="checkbox"
          className={styles.checkbox}
          checked={checked}
          disabled={disabled}
          onChange={toggle}
        />
        <span className={styles.text}>
          <span className={styles.label}>{node.label}</span>
          <p className={styles.description}>{node.description}</p>
        </span>
      </label>
      {node.children && (
        <div className={styles.children}>
          {node.children.map((child) => (
            <PermissionNodeRow
              key={child.bit}
              node={child}
              value={value}
              onChange={onChange}
              readOnly={readOnly}
              disableAdmin={disableAdmin}
            />
          ))}
        </div>
      )}
    </div>
  );
}

export default function PermissionTree({ value, onChange, readOnly = false, disableAdmin = false }: PermissionTreeProps) {
  return (
    <div className={styles.tree}>
      {PERMISSION_TREE.map((node) => (
        <PermissionNodeRow
          key={node.bit}
          node={node}
          value={value}
          onChange={onChange}
          readOnly={readOnly}
          disableAdmin={disableAdmin}
        />
      ))}
    </div>
  );
}
