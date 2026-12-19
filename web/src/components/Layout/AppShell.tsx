// Shell composition ported structurally from Seerr's
// src/components/Layout/index.tsx (MIT) - fixed sidebar + fixed top bar
// around a scrolling content area - reshaped per wiki rule 2 into
// Castrarium's unified shell (see Sidebar.tsx and TopBar.tsx).
import { Outlet } from 'react-router-dom';
import Sidebar from './Sidebar';
import TopBar from './TopBar';
import styles from './AppShell.module.css';

export default function AppShell() {
  return (
    <div className={styles.shell}>
      <Sidebar />
      <TopBar />
      <main className={styles.main}>
        <Outlet />
      </main>
    </div>
  );
}
