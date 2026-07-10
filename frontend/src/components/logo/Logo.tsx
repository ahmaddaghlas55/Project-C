import styles from './Logo.module.css';

interface LogoProps {
  size?: number;
  showWordmark?: boolean;
}

export function Logo({ size = 28, showWordmark = true }: LogoProps) {
  return (
    <div className={styles.lockup}>
      <svg
        width={size}
        height={size}
        viewBox="0 0 48 48"
        fill="none"
        xmlns="http://www.w3.org/2000/svg"
        aria-hidden="true"
      >
        <path
          d="M14 8 L38 24 L14 40 Z"
          stroke="var(--color-trace)"
          strokeWidth="2.4"
          strokeLinejoin="round"
          fill="none"
        />
        <path d="M18 8 L18 3" stroke="var(--color-trace)" strokeWidth="2" strokeLinecap="round" />
        <path d="M28 13 L28 6" stroke="var(--color-trace)" strokeWidth="2" strokeLinecap="round" />
        <path d="M18 40 L18 45" stroke="var(--color-trace)" strokeWidth="2" strokeLinecap="round" />
        <path d="M28 35 L28 42" stroke="var(--color-trace)" strokeWidth="2" strokeLinecap="round" />
        <path d="M38 24 L45 24" stroke="var(--color-trace)" strokeWidth="2" strokeLinecap="round" />
        <circle cx="18" cy="3" r="2.4" fill="var(--color-trace)" />
        <circle cx="28" cy="6" r="2.4" fill="var(--color-trace)" />
        <circle cx="18" cy="45" r="2.4" fill="var(--color-trace)" />
        <circle cx="28" cy="42" r="2.4" fill="var(--color-trace)" />
        <circle cx="45" cy="24" r="2.4" fill="var(--color-trace)" />
      </svg>
      {showWordmark && <span className={styles.wordmark}>Chand</span>}
    </div>
  );
}
