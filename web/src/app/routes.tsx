// Route tree for Phase 2 (wiki: Pages-and-Subpages). Login and First-run
// setup stand alone outside AppShell, matching Seerr's own pages/login and
// pages/setup not mounting its main Layout either; everything else mounts
// inside the unified shell.
import { createBrowserRouter, Navigate } from 'react-router-dom';
import AppShell from '../components/Layout/AppShell';
import LoginPage from '../pages/login/LoginPage';
import PlexLoadingPage from '../pages/login/PlexLoadingPage';
import SetupPage from '../pages/setup/SetupPage';
import DashboardPage from '../pages/dashboard/DashboardPage';
import ProfilePage from '../pages/profile/ProfilePage';
import ProfileSettingsLayout from '../pages/profile/ProfileSettingsLayout';
import GeneralTab from '../pages/profile/settings/GeneralTab';
import PasswordTab from '../pages/profile/settings/PasswordTab';
import LinkedAccountsTab from '../pages/profile/settings/LinkedAccountsTab';
import NotificationsTab from '../pages/profile/settings/NotificationsTab';
import PermissionsTab from '../pages/profile/settings/PermissionsTab';
import ResetPasswordPage from '../pages/resetpassword/ResetPasswordPage';
import SettingsLayout from '../pages/settings/SettingsLayout';
import GeneralSettings from '../pages/settings/GeneralSettings';
import UsersSettings from '../pages/settings/UsersSettings';
import NotificationsSettings from '../pages/settings/NotificationsSettings';
import MediaServersSettings from '../pages/settings/MediaServersSettings';
import AboutSettings from '../pages/settings/AboutSettings';
import SystemLayout from '../pages/system/SystemLayout';
import StatusPage from '../pages/system/StatusPage';
import TasksPage from '../pages/system/TasksPage';
import BackupPage from '../pages/system/BackupPage';
import UpdatesPage from '../pages/system/UpdatesPage';
import EventsPage from '../pages/system/EventsPage';
import LogsPage from '../pages/system/LogsPage';

export const router = createBrowserRouter([
  { path: '/login', element: <LoginPage /> },
  { path: '/login/plex/loading', element: <PlexLoadingPage /> },
  { path: '/setup', element: <SetupPage /> },
  { path: '/resetpassword', element: <ResetPasswordPage /> },
  { path: '/resetpassword/:guid', element: <ResetPasswordPage /> },
  {
    path: '/',
    element: <AppShell />,
    children: [
      { index: true, element: <DashboardPage /> },
      { path: 'profile', element: <ProfilePage /> },
      {
        path: 'profile/settings',
        element: <ProfileSettingsLayout />,
        children: [
          { index: true, element: <GeneralTab /> },
          { path: 'password', element: <PasswordTab /> },
          { path: 'linked-accounts', element: <LinkedAccountsTab /> },
          { path: 'notifications', element: <NotificationsTab /> },
          { path: 'permissions', element: <PermissionsTab /> },
        ],
      },
      {
        path: 'settings',
        element: <SettingsLayout />,
        children: [
          { index: true, element: <Navigate to="general" replace /> },
          { path: 'general', element: <GeneralSettings /> },
          { path: 'users', element: <UsersSettings /> },
          { path: 'notifications', element: <NotificationsSettings /> },
          { path: 'media-servers', element: <MediaServersSettings /> },
          { path: 'about', element: <AboutSettings /> },
        ],
      },
      {
        path: 'system',
        element: <SystemLayout />,
        children: [
          { index: true, element: <Navigate to="status" replace /> },
          { path: 'status', element: <StatusPage /> },
          { path: 'tasks', element: <TasksPage /> },
          { path: 'backup', element: <BackupPage /> },
          { path: 'updates', element: <UpdatesPage /> },
          { path: 'events', element: <EventsPage /> },
          { path: 'logs', element: <LogsPage /> },
        ],
      },
    ],
  },
]);
