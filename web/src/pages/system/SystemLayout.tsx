// System is unified and app-wide (wiki: Pages-and-Subpages, rule 4) - one
// page with subsections navigated from the left-hand sidebar (see
// Sidebar.tsx), matching Sonarr's PageSidebar expand-in-place pattern
// rather than a tab bar at the top of the content area.
import { Outlet } from 'react-router-dom';

export default function SystemLayout() {
  return <Outlet />;
}
