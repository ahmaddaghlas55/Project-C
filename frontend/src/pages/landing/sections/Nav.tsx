import { Logo } from '../../../components/logo/Logo';
import styles from './Nav.module.css';

export function Nav() {
  return (
    <header className={styles.nav}>
      <a href="/" className={styles.brand} aria-label="Chand home">
        <Logo size={26} />
      </a>
      <nav className={styles.links}>
        <a href="#offers">What it offers</a>
        <a href="#docs">Docs</a>
      </nav>
      <div className={styles.actions}>
        <a href="/login" className={styles.signIn}>Sign in</a>
        <a href="/try" className={styles.tryBtn}>Try it now</a>
      </div>
    </header>
  );
}
