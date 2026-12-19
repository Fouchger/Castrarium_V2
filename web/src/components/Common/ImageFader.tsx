// Ported from Seerr's src/components/Common/ImageFader/index.tsx (MIT): a
// stack of full-bleed background images that cross-fade on a timer, each
// with a dark gradient overlay on top for text readability. Used for the
// Login page's backdrop (web/src/pages/login/LoginPage.tsx) once
// GET /api/v1/backdrops returns images; CachedImage/Next's `fill` aren't
// ported (no image-proxy/caching layer exists yet) - plain <img>s instead.
import { useEffect, useState } from 'react';
import styles from './ImageFader.module.css';

interface ImageFaderProps {
  images: string[];
  rotationSpeedMs?: number;
}

export default function ImageFader({ images, rotationSpeedMs = 6000 }: ImageFaderProps) {
  const [activeIndex, setActiveIndex] = useState(0);

  useEffect(() => {
    if (images.length < 2) return;

    const interval = setInterval(() => {
      setActiveIndex((i) => (i + 1) % images.length);
    }, rotationSpeedMs);

    return () => clearInterval(interval);
  }, [images, rotationSpeedMs]);

  return (
    <div className={styles.fader}>
      {images.map((src, i) => (
        <div key={src} className={`${styles.slide} ${i === activeIndex ? styles.active : ''}`}>
          <img src={src} alt="" className={styles.image} />
          <div className={styles.overlay} />
        </div>
      ))}
    </div>
  );
}
