import { Logo } from '../../../components/logo/Logo';
import styles from './Footer.module.css';

export function Footer() {
  return (
    <footer className={styles.footer}>
      <div className={styles.inner}>
        <Logo size={20} showWordmark />
        <p className={styles.meta}>Built as a graduation project \u00b7 An-Najah National University</p>
      </div>
    </footer>
  );
}
