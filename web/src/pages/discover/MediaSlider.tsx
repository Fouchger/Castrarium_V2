// Horizontal poster row, ported from Seerr's src/components/Slider and
// MediaSlider (MIT). Cards are not links yet: detail pages arrive with
// Phase 3 (Search & Request).
import { useEffect, useRef, useState } from 'react';
import { ChevronRightIcon } from '../../components/Layout/icons';
import styles from './MediaSlider.module.css';

interface MediaResult {
  id: number;
  mediaType: 'movie' | 'tv';
  title?: string;
  name?: string;
  posterPath?: string;
  releaseDate?: string;
  firstAirDate?: string;
}

const POSTER_BASE = 'https://image.tmdb.org/t/p/w300_and_h450_face';

export default function MediaSlider({ title, url }: { title: string; url: string }) {
  const [items, setItems] = useState<MediaResult[] | null>(null);
  const [error, setError] = useState<string | null>(null);
  const row = useRef<HTMLDivElement>(null);

  useEffect(() => {
    let cancelled = false;
    fetch(url, { credentials: 'include' })
      .then(async (res) => {
        const body = await res.json().catch(() => ({}));
        if (cancelled) return;
        if (!res.ok) setError(body.error ?? 'Unable to load this list.');
        else setItems(body.results);
      })
      .catch(() => {
        if (!cancelled) setError('Unable to load this list.');
      });
    return () => {
      cancelled = true;
    };
  }, [url]);

  const scroll = (direction: 1 | -1) =>
    row.current?.scrollBy({ left: direction * row.current.clientWidth * 0.9, behavior: 'smooth' });

  return (
    <section className={styles.slider} aria-label={title}>
      <div className={styles.header}>
        <h3 className={styles.title}>{title}</h3>
        <div className={styles.arrows}>
          <button type="button" className={`${styles.arrow} ${styles.arrowLeft}`} aria-label={`Scroll ${title} left`} onClick={() => scroll(-1)}>
            <ChevronRightIcon />
          </button>
          <button type="button" className={styles.arrow} aria-label={`Scroll ${title} right`} onClick={() => scroll(1)}>
            <ChevronRightIcon />
          </button>
        </div>
      </div>
      {error ? (
        <p className={styles.message}>{error}</p>
      ) : (
        <div className={styles.row} ref={row}>
          {items === null
            ? Array.from({ length: 8 }, (_, i) => <div key={i} className={`${styles.card} ${styles.placeholder}`} />)
            : items.map((item) => {
                const name = item.title || item.name || '';
                const year = (item.releaseDate || item.firstAirDate || '').slice(0, 4);
                return (
                  <figure key={`${item.mediaType}-${item.id}`} className={styles.card} title={name}>
                    {item.posterPath ? (
                      <img src={POSTER_BASE + item.posterPath} alt={name} loading="lazy" className={styles.poster} />
                    ) : (
                      <div className={styles.noPoster}>{name}</div>
                    )}
                    <span className={styles.badge}>{item.mediaType === 'movie' ? 'Movie' : 'Series'}</span>
                    <figcaption className={styles.caption}>
                      {name}
                      {year && <span className={styles.year}> ({year})</span>}
                    </figcaption>
                  </figure>
                );
              })}
        </div>
      )}
    </section>
  );
}
