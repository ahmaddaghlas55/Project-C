import styles from './TryItDemo.module.css';

export function TryItDemo() {
  return (
    <section className={styles.wrap} aria-label="Workspace preview">
      <div className={styles.frame}>
        <div className={styles.titlebar}>
          <span className={styles.dot} style={{ background: '#ff6058' }} />
          <span className={styles.dot} style={{ background: '#ffbd2e' }} />
          <span className={styles.dot} style={{ background: '#27c93f' }} />
          <span className={styles.filename}>half_adder.chand — preview</span>
        </div>
        <div className={styles.canvas}>
          <svg viewBox="0 0 640 320" className={styles.circuitSvg}>
            <path d="M70 90 H170 M70 170 H130 V210 H170" stroke="#545b68" strokeWidth="2" fill="none" />
            <path d="M70 250 H130 V130 H170" stroke="#545b68" strokeWidth="2" fill="none" />
            <path d="M250 130 H320" stroke="#5ee6a0" strokeWidth="2" fill="none" />
            <path d="M250 210 H290 V250 H320" stroke="#545b68" strokeWidth="2" fill="none" />
            <path d="M400 130 H560" stroke="#5ee6a0" strokeWidth="2" fill="none" />
            <path d="M400 250 H560" stroke="#545b68" strokeWidth="2" fill="none" />

            <circle cx="70" cy="90" r="6" fill="#5ee6a0" />
            <text x="46" y="94" fill="#a7adb8" fontSize="13" fontFamily="JetBrains Mono">A</text>
            <circle cx="70" cy="250" r="6" fill="#3a3f4a" stroke="#8f96a3" strokeWidth="1.5" />
            <text x="46" y="254" fill="#a7adb8" fontSize="13" fontFamily="JetBrains Mono">B</text>

            <path d="M170 100 Q210 130 170 160 Q195 130 170 100 Z" fill="#20232a" stroke="#4f8cff" strokeWidth="1.6" />
            <text x="182" y="134" fill="#e9ebef" fontSize="11" fontFamily="JetBrains Mono" textAnchor="middle">XOR</text>

            <path d="M170 190 h30 a30 30 0 0 1 0 60 h-30 Z" fill="#20232a" stroke="#4f8cff" strokeWidth="1.6" />
            <text x="195" y="224" fill="#e9ebef" fontSize="11" fontFamily="JetBrains Mono" textAnchor="middle">AND</text>

            <circle cx="580" cy="130" r="14" fill="#5ee6a033" stroke="#5ee6a0" strokeWidth="2" />
            <text x="600" y="134" fill="#a7adb8" fontSize="13" fontFamily="JetBrains Mono">SUM</text>
            <circle cx="580" cy="250" r="14" fill="none" stroke="#8f96a3" strokeWidth="2" />
            <text x="600" y="254" fill="#a7adb8" fontSize="13" fontFamily="JetBrains Mono">CARRY</text>
          </svg>
          <div className={styles.badge}>Static preview — interactive workspace coming soon</div>
        </div>
      </div>
      <p className={styles.caption}>
        This is what a circuit looks like in the workspace. The real one runs live in your browser.
      </p>
    </section>
  );
}
