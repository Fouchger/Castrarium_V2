// Ported from Seerr's src/components/UserProfile/UserSettings/
// UserPermissions/index.tsx (MIT): the nested permission tree, read-only
// here - editing is admin-only, in Users Management
// (web/src/pages/settings/UsersSettings.tsx), which uses the same
// PermissionTree component in editable mode.
import { useOutletContext } from 'react-router-dom';
import PermissionTree from '../../../components/Layout/PermissionTree';
import SectionCard from '../../../components/Layout/SectionCard';
import type { ProfileSettingsContext } from '../ProfileSettingsLayout';

export default function PermissionsTab() {
  const { user } = useOutletContext<ProfileSettingsContext>();

  return (
    <SectionCard title="Permissions" description="Granted by an administrator in Settings > Users.">
      <PermissionTree value={user.permissions} readOnly />
    </SectionCard>
  );
}
