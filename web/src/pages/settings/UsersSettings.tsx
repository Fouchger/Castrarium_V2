// Ported from Seerr's src/pages/settings/users.tsx + src/components/
// UserList/index.tsx (MIT): a table of users with search, sortable
// headers, pagination, add/edit/delete, bulk permission edit, and
// import-from-Plex - the Users Management page (issue #25/#26). There's
// no generic data-table or route-guard hook in this codebase yet, so both
// are built locally to this page rather than factored out speculatively.
//
// Column order (User | Requests | Account Type | Role | Created) and the
// Create Local User / Import Plex Users button order/labels/icons were
// confirmed against a live Seerr instance's User table.
//
// Deviation (wiki rule 1): Seerr's Import-from-Plex modal lists the
// admin's Plex friends as a checkbox list before importing. The backend
// only exposes POST /users/import-from-plex (issue #26 didn't specify a
// GET to preview the friends list), so this is a single confirm-and-import
// action instead of a picker - already-imported friends are just
// refreshed, so importing "all" has no destructive effect to guard
// against.
//
// Deviation (wiki rule 1): the Requests column shows "—" - Castrarium has
// no request system yet, so there are no real per-user counts to show
// (Phase 3, #50 and friends).
//
// The clickable username (#200/#201) navigates to /profile for the
// current user's own row, and opens the Edit modal for every other row -
// Castrarium has no generic per-user profile route yet, so "/profile"
// only makes sense for yourself.
import { useCallback, useEffect, useMemo, useState, type FormEvent } from 'react';
import { useNavigate } from 'react-router-dom';
import PageHeading from '../../components/Layout/PageHeading';
import PermissionTree from '../../components/Layout/PermissionTree';
import { PersonPlusIcon, TrayDownloadIcon } from '../../components/Layout/icons';
import { accountTypeLabel, fetchCurrentUser, type CurrentUser } from '../../lib/user';
import { hasPermission, Permission } from '../../lib/permissions';
import styles from './UsersSettings.module.css';

type UserRow = CurrentUser;

interface PageInfo {
  pages: number;
  pageSize: number;
  results: number;
  page: number;
}

type SortKey = 'id' | 'created' | 'displayname';

function initials(name: string, email: string): string {
  const source = name.trim() || email.trim();
  if (!source) {
    return '?';
  }
  const parts = source.split(/\s+/).filter(Boolean);
  if (parts.length >= 2) {
    return (parts[0][0] + parts[1][0]).toUpperCase();
  }
  return source.slice(0, 2).toUpperCase();
}

function roleLabel(user: UserRow): string {
  if (user.isOwner) return 'Owner';
  if (hasPermission(user.permissions, Permission.ADMIN)) return 'Admin';
  return 'User';
}

async function readJSON(response: Response) {
  return response.json().catch(() => ({}));
}

export default function UsersSettings() {
  const navigate = useNavigate();
  const [currentUser, setCurrentUser] = useState<CurrentUser | null | undefined>(undefined);

  const [users, setUsers] = useState<UserRow[]>([]);
  const [pageInfo, setPageInfo] = useState<PageInfo | null>(null);
  const [loading, setLoading] = useState(true);
  const [query, setQuery] = useState('');
  const [searchInput, setSearchInput] = useState('');
  const [sort, setSort] = useState<SortKey>('id');
  const [sortDirection, setSortDirection] = useState<'ASC' | 'DESC'>('ASC');
  const [page, setPage] = useState(0);
  const take = 10;

  const [selected, setSelected] = useState<Set<string>>(new Set());

  const [addOpen, setAddOpen] = useState(false);
  const [editUser, setEditUser] = useState<UserRow | null>(null);
  const [deleteUserRow, setDeleteUserRow] = useState<UserRow | null>(null);
  const [bulkOpen, setBulkOpen] = useState(false);
  const [importOpen, setImportOpen] = useState(false);

  useEffect(() => {
    fetchCurrentUser().then(setCurrentUser);
  }, []);

  useEffect(() => {
    if (currentUser === null) {
      navigate('/settings/general', { replace: true });
      return;
    }
    if (currentUser && !hasPermission(currentUser.permissions, Permission.MANAGE_USERS)) {
      navigate('/settings/general', { replace: true });
    }
  }, [currentUser, navigate]);

  const canManage = currentUser && hasPermission(currentUser.permissions, Permission.MANAGE_USERS);

  const loadUsers = useCallback(async () => {
    if (!canManage) return;
    setLoading(true);
    try {
      const params = new URLSearchParams({
        take: String(take),
        skip: String(page * take),
        sort,
        sortDirection,
      });
      if (query) params.set('q', query);

      const response = await fetch(`/api/v1/users?${params.toString()}`, { credentials: 'include' });
      if (!response.ok) return;
      const body = await response.json();
      setUsers(body.results ?? []);
      setPageInfo(body.pageInfo ?? null);
    } finally {
      setLoading(false);
    }
  }, [canManage, page, query, sort, sortDirection]);

  useEffect(() => {
    loadUsers();
  }, [loadUsers]);

  const toggleSort = (key: SortKey) => {
    if (sort === key) {
      setSortDirection((d) => (d === 'ASC' ? 'DESC' : 'ASC'));
    } else {
      setSort(key);
      setSortDirection('ASC');
    }
    setPage(0);
  };

  const handleSearchSubmit = (e: FormEvent) => {
    e.preventDefault();
    setQuery(searchInput.trim());
    setPage(0);
  };

  const toggleSelected = (id: string) => {
    setSelected((prev) => {
      const next = new Set(prev);
      if (next.has(id)) next.delete(id);
      else next.add(id);
      return next;
    });
  };

  const selectedUsers = useMemo(() => users.filter((u) => selected.has(u.id)), [users, selected]);

  if (currentUser === undefined || (loading && users.length === 0)) {
    return <PageHeading scope="Settings" title="Users" />;
  }

  if (!canManage) {
    return null;
  }

  return (
    <div>
      <PageHeading scope="Settings" title="Users" />

      <div className={styles.content}>
        <div className={styles.toolbar}>
          <form onSubmit={handleSearchSubmit}>
            <input
              type="search"
              placeholder="Search users…"
              className={styles.searchInput}
              value={searchInput}
              onChange={(e) => setSearchInput(e.target.value)}
            />
          </form>
          <div className={styles.toolbarActions}>
            <button type="button" className={`${styles.button} ${styles.buttonPrimary}`} onClick={() => setAddOpen(true)}>
              <PersonPlusIcon width={16} height={16} />
              Create Local User
            </button>
            <button type="button" className={styles.button} onClick={() => setImportOpen(true)}>
              <TrayDownloadIcon width={16} height={16} />
              Import Plex Users
            </button>
          </div>
        </div>

        {selected.size > 0 && (
          <div className={styles.bulkBar}>
            <span>{selected.size} selected</span>
            <button type="button" className={styles.linkButton} onClick={() => setBulkOpen(true)}>
              Edit Permissions
            </button>
            <button type="button" className={styles.linkButton} onClick={() => setSelected(new Set())}>
              Clear
            </button>
          </div>
        )}

        <div className={styles.tableWrap}>
          <table className={styles.table}>
            <thead>
              <tr>
                <th style={{ width: 32 }}></th>
                <th className={styles.sortableHeader} onClick={() => toggleSort('displayname')}>
                  User {sort === 'displayname' && (sortDirection === 'ASC' ? '▲' : '▼')}
                </th>
                <th>Requests</th>
                <th>Account Type</th>
                <th>Role</th>
                <th className={styles.sortableHeader} onClick={() => toggleSort('created')}>
                  Created {sort === 'created' && (sortDirection === 'ASC' ? '▲' : '▼')}
                </th>
                <th></th>
              </tr>
            </thead>
            <tbody>
              {users.map((u) => {
                const targetIsAdminLocked =
                  hasPermission(u.permissions, Permission.ADMIN) && !currentUser?.isOwner && u.id !== currentUser?.id;
                return (
                  <tr key={u.id}>
                    <td>
                      <input type="checkbox" checked={selected.has(u.id)} onChange={() => toggleSelected(u.id)} />
                    </td>
                    <td>
                      <div className={styles.userCell}>
                        {u.avatar ? (
                          <img src={u.avatar} alt="" className={styles.rowAvatar} />
                        ) : (
                          <div className={styles.rowAvatarFallback} aria-hidden="true">
                            {initials(u.displayName, u.email)}
                          </div>
                        )}
                        <div className={styles.userCellText}>
                          <button
                            type="button"
                            className={styles.userCellName}
                            disabled={targetIsAdminLocked}
                            onClick={() => (u.id === currentUser?.id ? navigate('/profile') : setEditUser(u))}
                          >
                            {u.displayName || u.plexUsername || u.email}
                          </button>
                          {(u.displayName || u.plexUsername) && (u.displayName || u.plexUsername) !== u.email && (
                            <span className={styles.userCellEmail}>{u.email}</span>
                          )}
                        </div>
                      </div>
                    </td>
                    {/* Real per-user counts land with Phase 3's request system (#50 and friends). */}
                    <td>—</td>
                    <td>
                      <span className={styles.roleBadge}>{accountTypeLabel(u)}</span>
                    </td>
                    <td>{roleLabel(u)}</td>
                    <td>{new Date(u.createdAt).toLocaleDateString(undefined, { year: 'numeric', month: 'long', day: 'numeric' })}</td>
                    <td>
                      <div className={styles.rowActions}>
                        <button
                          type="button"
                          className={styles.linkButton}
                          disabled={targetIsAdminLocked}
                          onClick={() => setEditUser(u)}
                        >
                          Edit
                        </button>
                        <button
                          type="button"
                          className={`${styles.linkButton} ${styles.linkButtonDanger}`}
                          disabled={u.isOwner || targetIsAdminLocked}
                          onClick={() => setDeleteUserRow(u)}
                        >
                          Delete
                        </button>
                      </div>
                    </td>
                  </tr>
                );
              })}
              {users.length === 0 && !loading && (
                <tr>
                  <td colSpan={7} className={styles.emptyState}>
                    No users found.
                  </td>
                </tr>
              )}
            </tbody>
          </table>
        </div>

        {pageInfo && (
          <div className={styles.pagination}>
            <span>
              Page {pageInfo.page} of {pageInfo.pages} ({pageInfo.results} users)
            </span>
            <button
              type="button"
              className={styles.button}
              disabled={page === 0}
              onClick={() => setPage((p) => Math.max(0, p - 1))}
            >
              Previous
            </button>
            <button
              type="button"
              className={styles.button}
              disabled={page + 1 >= pageInfo.pages}
              onClick={() => setPage((p) => p + 1)}
            >
              Next
            </button>
          </div>
        )}
      </div>

      {addOpen && (
        <AddUserModal
          onClose={() => setAddOpen(false)}
          onCreated={() => {
            setAddOpen(false);
            loadUsers();
          }}
        />
      )}

      {editUser && (
        <EditUserModal
          user={editUser}
          currentUser={currentUser!}
          onClose={() => setEditUser(null)}
          onSaved={() => {
            setEditUser(null);
            loadUsers();
          }}
        />
      )}

      {deleteUserRow && (
        <DeleteUserModal
          user={deleteUserRow}
          onClose={() => setDeleteUserRow(null)}
          onDeleted={() => {
            setDeleteUserRow(null);
            loadUsers();
          }}
        />
      )}

      {bulkOpen && (
        <BulkPermissionsModal
          users={selectedUsers}
          currentUser={currentUser!}
          onClose={() => setBulkOpen(false)}
          onSaved={() => {
            setBulkOpen(false);
            setSelected(new Set());
            loadUsers();
          }}
        />
      )}

      {importOpen && (
        <ImportFromPlexModal
          onClose={() => setImportOpen(false)}
          onImported={() => {
            setImportOpen(false);
            loadUsers();
          }}
        />
      )}
    </div>
  );
}

interface ModalShellProps {
  title: string;
  onClose: () => void;
  children: React.ReactNode;
}

function ModalShell({ title, onClose, children }: ModalShellProps) {
  return (
    <div className={styles.overlay} onClick={onClose}>
      <div className={styles.modal} onClick={(e) => e.stopPropagation()}>
        <h2 className={styles.modalTitle}>{title}</h2>
        {children}
      </div>
    </div>
  );
}

function AddUserModal({ onClose, onCreated }: { onClose: () => void; onCreated: () => void }) {
  const [email, setEmail] = useState('');
  const [displayName, setDisplayName] = useState('');
  const [password, setPassword] = useState('');
  const [error, setError] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError(null);
    setIsSubmitting(true);
    try {
      const response = await fetch('/api/v1/users', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({ email, displayName, password }),
      });
      if (!response.ok) {
        const body = await readJSON(response);
        setError(body.error ?? 'Unable to create user.');
        return;
      }
      onCreated();
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <ModalShell title="Add User" onClose={onClose}>
      <form onSubmit={handleSubmit}>
        {error && <p className={styles.modalError}>{error}</p>}
        <div className={styles.formField}>
          <label className={styles.formLabel}>Email Address</label>
          <input type="email" className={styles.input} value={email} onChange={(e) => setEmail(e.target.value)} required />
        </div>
        <div className={styles.formField}>
          <label className={styles.formLabel}>Display Name</label>
          <input
            type="text"
            className={styles.input}
            value={displayName}
            onChange={(e) => setDisplayName(e.target.value)}
          />
        </div>
        <div className={styles.formField}>
          <label className={styles.formLabel}>Password</label>
          <input
            type="password"
            autoComplete="new-password"
            className={styles.input}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            minLength={8}
            required
          />
        </div>
        <div className={styles.modalActions}>
          <button type="button" className={styles.button} onClick={onClose}>
            Cancel
          </button>
          <button type="submit" className={`${styles.button} ${styles.buttonPrimary}`} disabled={isSubmitting}>
            {isSubmitting ? 'Creating…' : 'Create User'}
          </button>
        </div>
      </form>
    </ModalShell>
  );
}

function EditUserModal({
  user,
  currentUser,
  onClose,
  onSaved,
}: {
  user: UserRow;
  currentUser: CurrentUser;
  onClose: () => void;
  onSaved: () => void;
}) {
  const [displayName, setDisplayName] = useState(user.displayName);
  const [permissions, setPermissions] = useState(user.permissions);
  const [error, setError] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError(null);
    setIsSubmitting(true);
    try {
      const response = await fetch(`/api/v1/users/${user.id}`, {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({ displayName, permissions }),
      });
      if (!response.ok) {
        const body = await readJSON(response);
        setError(body.error ?? 'Unable to update user.');
        return;
      }
      onSaved();
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <ModalShell title={`Edit ${user.displayName || user.email}`} onClose={onClose}>
      <form onSubmit={handleSubmit}>
        {error && <p className={styles.modalError}>{error}</p>}
        <div className={styles.formField}>
          <label className={styles.formLabel}>Display Name</label>
          <input
            type="text"
            className={styles.input}
            value={displayName}
            onChange={(e) => setDisplayName(e.target.value)}
          />
        </div>
        <div className={styles.permissionTreeWrap}>
          <PermissionTree value={permissions} onChange={setPermissions} disableAdmin={!currentUser.isOwner} />
        </div>
        <div className={styles.modalActions}>
          <button type="button" className={styles.button} onClick={onClose}>
            Cancel
          </button>
          <button type="submit" className={`${styles.button} ${styles.buttonPrimary}`} disabled={isSubmitting}>
            {isSubmitting ? 'Saving…' : 'Save'}
          </button>
        </div>
      </form>
    </ModalShell>
  );
}

function DeleteUserModal({
  user,
  onClose,
  onDeleted,
}: {
  user: UserRow;
  onClose: () => void;
  onDeleted: () => void;
}) {
  const [error, setError] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleDelete = async () => {
    setError(null);
    setIsSubmitting(true);
    try {
      const response = await fetch(`/api/v1/users/${user.id}`, {
        method: 'DELETE',
        credentials: 'include',
      });
      if (!response.ok) {
        const body = await readJSON(response);
        setError(body.error ?? 'Unable to delete user.');
        return;
      }
      onDeleted();
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <ModalShell title="Delete User" onClose={onClose}>
      {error && <p className={styles.modalError}>{error}</p>}
      <p className={styles.modalNote}>
        Are you sure you want to delete <strong>{user.displayName || user.email}</strong>? This cannot be undone.
      </p>
      <div className={styles.modalActions}>
        <button type="button" className={styles.button} onClick={onClose}>
          Cancel
        </button>
        <button type="button" className={`${styles.button} ${styles.buttonDanger}`} disabled={isSubmitting} onClick={handleDelete}>
          {isSubmitting ? 'Deleting…' : 'Delete'}
        </button>
      </div>
    </ModalShell>
  );
}

function BulkPermissionsModal({
  users,
  currentUser,
  onClose,
  onSaved,
}: {
  users: UserRow[];
  currentUser: CurrentUser;
  onClose: () => void;
  onSaved: () => void;
}) {
  const [permissions, setPermissions] = useState(0);
  const [error, setError] = useState<string | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();
    setError(null);
    setIsSubmitting(true);
    try {
      const response = await fetch('/api/v1/users', {
        method: 'PUT',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({ ids: users.map((u) => u.id), permissions }),
      });
      if (!response.ok) {
        const body = await readJSON(response);
        setError(body.error ?? 'Unable to update permissions.');
        return;
      }
      onSaved();
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <ModalShell title={`Edit Permissions (${users.length} users)`} onClose={onClose}>
      <form onSubmit={handleSubmit}>
        {error && <p className={styles.modalError}>{error}</p>}
        <p className={styles.modalNote}>
          This replaces the selected users' permissions entirely. Users you can't modify (admins, if you aren't the
          owner) are skipped automatically.
        </p>
        <div className={styles.permissionTreeWrap}>
          <PermissionTree value={permissions} onChange={setPermissions} disableAdmin={!currentUser.isOwner} />
        </div>
        <div className={styles.modalActions}>
          <button type="button" className={styles.button} onClick={onClose}>
            Cancel
          </button>
          <button type="submit" className={`${styles.button} ${styles.buttonPrimary}`} disabled={isSubmitting}>
            {isSubmitting ? 'Saving…' : 'Save'}
          </button>
        </div>
      </form>
    </ModalShell>
  );
}

function ImportFromPlexModal({ onClose, onImported }: { onClose: () => void; onImported: () => void }) {
  const [error, setError] = useState<string | null>(null);
  const [result, setResult] = useState<{ createdUsers: UserRow[]; refreshedUsers: number } | null>(null);
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleImport = async () => {
    setError(null);
    setIsSubmitting(true);
    try {
      const response = await fetch('/api/v1/users/import-from-plex', {
        method: 'POST',
        headers: { 'Content-Type': 'application/json' },
        credentials: 'include',
        body: JSON.stringify({}),
      });
      const body = await readJSON(response);
      if (!response.ok) {
        setError(body.error ?? 'Unable to import users from Plex.');
        return;
      }
      setResult(body);
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <ModalShell title="Import from Plex" onClose={onClose}>
      {error && <p className={styles.modalError}>{error}</p>}
      {result ? (
        <p className={styles.modalNote}>
          Imported {result.createdUsers.length} new user(s) and refreshed {result.refreshedUsers} existing user(s).
        </p>
      ) : (
        <p className={styles.modalNote}>
          This imports every account from your Plex account's shared ("friends") list that has an email address,
          and refreshes the avatar/username of any that are already Castrarium users.
        </p>
      )}
      <div className={styles.modalActions}>
        <button type="button" className={styles.button} onClick={onClose}>
          {result ? 'Close' : 'Cancel'}
        </button>
        {!result && (
          <button type="button" className={`${styles.button} ${styles.buttonPrimary}`} disabled={isSubmitting} onClick={handleImport}>
            {isSubmitting ? 'Importing…' : 'Import'}
          </button>
        )}
        {result && (
          <button type="button" className={`${styles.button} ${styles.buttonPrimary}`} onClick={onImported}>
            Done
          </button>
        )}
      </div>
    </ModalShell>
  );
}
