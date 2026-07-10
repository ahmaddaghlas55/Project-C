import styles from './Features.module.css';

const FEATURES = [
  {
    tag: 'HDL',
    title: 'A language built for clarity',
    body: 'Write logic, not boilerplate. Chand\u2019s HDL is designed so students can read their own circuits back a week later and still understand them.',
  },
  {
    tag: 'CANVAS',
    title: 'Wire it by hand',
    body: 'Drop gates, connect pins, watch values move. IEEE-accurate symbols, grid-snapped, drawn to be read like a real schematic.',
  },
  {
    tag: 'COMPILER',
    title: 'A real toolchain underneath',
    body: 'Lexer, parser, and code generation power every circuit you build \u2014 not a toy simulator, an actual compiler pipeline.',
  },
];

export function Features() {
  return (
    <section id="offers" className={styles.section}>
      <h2 className={styles.heading}>What Chand offers</h2>
      <div className={styles.grid}>
        {FEATURES.map((f) => (
          <div className={styles.card} key={f.tag}>
            <span className={styles.tag}>{f.tag}</span>
            <h3 className={styles.cardTitle}>{f.title}</h3>
            <p className={styles.cardBody}>{f.body}</p>
          </div>
        ))}
      </div>
    </section>
  );
}
