// Top bar layout ported structurally from Seerr's
// src/components/Layout/index.tsx searchbar + src/components/Layout/
// SearchInput and UserDropdown (MIT), reshaped into Castrarium's unified
// shell order: logo/home far left, global search centered, icon cluster +
// user menu far right (wiki: UI-UX-and-Functionality-Rules rule 2).
import { useState } from 'react';
import { Link } from 'react-router-dom';
import logoMark from '../../assets/brand/logo-mark.svg';
import useAppInfo from '../../hooks/useAppInfo';
import { MenuIcon, SearchIcon } from './icons';
import UserMenu from './UserMenu';
import styles from './TopBar.module.css';

export default function TopBar({ menuOpen, onToggleMenu }: { menuOpen: boolean; onToggleMenu: () => void }) {
  const [searchValue, setSearchValue] = useState('');
  const { appTitle } = useAppInfo();

  return (
    <header className={styles.topBar}>
      <button
        type="button"
        className={styles.menuButton}
        aria-label="Menu"
        aria-expanded={menuOpen}
        aria-controls="app-sidebar"
        onClick={onToggleMenu}
      >
        <MenuIcon width={22} height={22} />
      </button>
      <Link to="/" className={styles.brand} aria-label={`${appTitle} home`}>
        <img src={logoMark} alt="" className={styles.logo} />
        <span className={styles.brandName}>{appTitle}</span>
      </Link>

      <div className={styles.searchWrap}>
        <label htmlFor="global-search" className={styles.srOnly}>
          Search
        </label>
        <SearchIcon className={styles.searchIcon} />
        <input
          id="global-search"
          type="search"
          autoComplete="off"
          placeholder="Search"
          className={styles.searchInput}
          value={searchValue}
          onChange={(e) => setSearchValue(e.target.value)}
        />
      </div>

      <div className={styles.rightCluster}>
        <UserMenu />
      </div>
    </header>
  );
}
