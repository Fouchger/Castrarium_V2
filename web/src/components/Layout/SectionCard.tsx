// Ported from Sonarr's frontend/src/Components/FieldSet.tsx +
// SectionHeading.tsx (GPL-3.0): a settings section is a title/description
// pair above a bordered card, confirmed against a live Sonarr instance's
// General settings page ("Host" / "Security" sections).
import type { ReactNode } from 'react';
import styles from './SectionCard.module.css';

interface SectionCardProps {
  title: string;
  description?: string;
  children: ReactNode;
}

export default function SectionCard({ title, description, children }: SectionCardProps) {
  return (
    <div className={styles.section}>
      <hgroup className={styles.heading}>
        <h2 className={styles.title}>{title}</h2>
        {description && <p className={styles.description}>{description}</p>}
      </hgroup>
      <section className={styles.card}>{children}</section>
    </div>
  );
}
