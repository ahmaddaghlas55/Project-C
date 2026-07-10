import styles from './Hero.module.css';

export function Hero() {
  return (
    <section className={styles.hero}>
      <p className={styles.eyebrow}>PROJECT CHAND</p>
      <h1 className={styles.headline}>
        Design digital circuits,<br />write HDL, and simulate them —<br />in your browser.
      </h1>
      <p className={styles.sub}>
        A hardware emulation workspace built from the ground up: a custom HDL,
        a visual circuit builder, and a compiler toolchain underneath, all in one place.
      </p>
      <div className={styles.ctaRow}>
        <a href="/try" className={styles.primaryCta}>Try it now</a>
        <a href="/signup" className={styles.secondaryCta}>Sign up to save your work</a>
      </div>
    </section>
  );
}
