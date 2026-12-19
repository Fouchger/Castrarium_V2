// Top bar layout ported structurally from Seerr's
// src/components/Layout/index.tsx searchbar + src/components/Layout/
// SearchInput and UserDropdown (MIT), reshaped into Castrarium's unified
// shell order: logo/home far left, global search centered, icon cluster +
// user menu far right (wiki: UI-UX-and-Functionality-Rules rule 2).
import { useState } from 'react';
import { Link } from 'react-router-dom';
import logoWordmark from '../../assets/brand/logo-wordmark-dark.svg';
import { SearchIcon } from './icons';
import UserMenu from './UserMenu';
import styles from './TopBar.module.css';

export default function TopBar() {
  const [searchValue, setSearchValue] = useState('');

  return (
    <header className={styles.topBar}>
      <Link to="/" className={styles.brand} aria-label="Castrarium home">
        <img src={logoWordmark} alt="" className={styles.logo} />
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
