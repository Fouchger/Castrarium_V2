// Settings is unified and app-wide (wiki: Pages-and-Subpages, rule 4) - one
// page with subsections navigated from the left-hand sidebar (see
// Sidebar.tsx), matching Sonarr's PageSidebar expand-in-place pattern
// rather than a tab bar at the top of the content area. Exactly how
// later-phase domain settings (Quality Profiles, Media Management, etc.)
// nest in here is still open (wiki rule 7); this covers Phase 2's own
// subsections only.
import { Outlet } from 'react-router-dom';

export default function SettingsLayout() {
  return <Outlet />;
}
