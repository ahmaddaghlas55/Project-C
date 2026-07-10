#!/usr/bin/env bash
# Run this from ~/Project-C/frontend
set -e

echo "→ Installing react-router-dom"
npm install react-router-dom

echo "→ Removing old boilerplate"
rm -f src/App.css src/index.css
rm -f src/assets/react.svg src/assets/vite.svg

echo "→ Creating folder structure"
mkdir -p src/app
mkdir -p src/pages/landing/sections
mkdir -p src/components/logo
mkdir -p src/styles

# ---------------------------------------------------------------------------
# styles/tokens.css
# ---------------------------------------------------------------------------
cat > src/styles/tokens.css << 'EOF'
:root {
  /* Color */
  --color-paper: #F5F0E3;
  --color-panel: #EAE2CE;
  --color-ink: #1E1B16;
  --color-ink-soft: #6F6656;
  --color-trace: #2F5FE0;
  --color-trace-soft: rgba(47, 95, 224, 0.10);
  --color-hairline: #D8CFB8;

  /* Dark canvas colors — used only inside the workspace preview window */
  --color-canvas-bg: #14161b;
  --color-canvas-panel: #1b1e25;
  --color-canvas-border: #2b2f38;

  /* Type */
  --font-display: 'Space Grotesk', sans-serif;
  --font-body: 'Source Serif 4', serif;
  --font-mono: 'JetBrains Mono', monospace;

  --fs-eyebrow: 0.75rem;
  --fs-body: 1.0625rem;
  --fs-h1: clamp(2.5rem, 5vw, 4.25rem);
  --fs-h2: clamp(1.75rem, 3vw, 2.5rem);
  --fs-h3: 1.25rem;

  /* Spacing scale */
  --space-1: 4px;
  --space-2: 8px;
  --space-3: 16px;
  --space-4: 24px;
  --space-5: 40px;
  --space-6: 64px;
  --space-7: 96px;

  --radius-sm: 8px;
  --radius-md: 14px;
  --max-width: 1120px;
}
EOF

# ---------------------------------------------------------------------------
# styles/global.css
# ---------------------------------------------------------------------------
cat > src/styles/global.css << 'EOF'
@import './tokens.css';
@import url('https://fonts.googleapis.com/css2?family=Space+Grotesk:wght@500;600;700&family=Source+Serif+4:opsz,wght@8..60,400;8..60,500&family=JetBrains+Mono:wght@400;500;600&display=swap');

*, *::before, *::after { box-sizing: border-box; }

html, body, #root { height: 100%; }

body {
  margin: 0;
  background: var(--color-paper);
  color: var(--color-ink);
  font-family: var(--font-body);
  font-size: var(--fs-body);
  line-height: 1.6;
  -webkit-font-smoothing: antialiased;
}

h1, h2, h3, h4 {
  font-family: var(--font-display);
  margin: 0;
  line-height: 1.1;
  letter-spacing: -0.01em;
}

p { margin: 0; }

a { color: inherit; text-decoration: none; }

button { font-family: inherit; cursor: pointer; }

:focus-visible {
  outline: 2px solid var(--color-trace);
  outline-offset: 3px;
}

@media (prefers-reduced-motion: reduce) {
  *, *::before, *::after {
    animation-duration: 0.001ms !important;
    animation-iteration-count: 1 !important;
    transition-duration: 0.001ms !important;
  }
}
EOF

# ---------------------------------------------------------------------------
# components/logo/Logo.tsx
# ---------------------------------------------------------------------------
cat > src/components/logo/Logo.tsx << 'EOF'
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
EOF

cat > src/components/logo/Logo.module.css << 'EOF'
.lockup {
  display: flex;
  align-items: center;
  gap: 10px;
}

.wordmark {
  font-family: var(--font-display);
  font-weight: 600;
  font-size: 1.05rem;
  letter-spacing: -0.01em;
  color: var(--color-ink);
}
EOF

# ---------------------------------------------------------------------------
# pages/landing/sections/Nav
# ---------------------------------------------------------------------------
cat > src/pages/landing/sections/Nav.tsx << 'EOF'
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
EOF

cat > src/pages/landing/sections/Nav.module.css << 'EOF'
.nav {
  max-width: var(--max-width);
  margin: 0 auto;
  display: flex;
  align-items: center;
  gap: var(--space-4);
  padding: var(--space-4) var(--space-3);
}

.brand { display: flex; align-items: center; }

.links {
  display: flex;
  gap: var(--space-4);
  margin-left: var(--space-5);
  font-family: var(--font-mono);
  font-size: 0.8125rem;
  color: var(--color-ink-soft);
}

.links a:hover { color: var(--color-ink); }

.actions {
  margin-left: auto;
  display: flex;
  align-items: center;
  gap: var(--space-3);
}

.signIn {
  font-family: var(--font-mono);
  font-size: 0.8125rem;
  color: var(--color-ink-soft);
}
.signIn:hover { color: var(--color-ink); }

.tryBtn {
  font-family: var(--font-mono);
  font-size: 0.8125rem;
  font-weight: 500;
  background: var(--color-ink);
  color: var(--color-paper);
  padding: 9px 16px;
  border-radius: var(--radius-sm);
  transition: background 0.15s ease;
}
.tryBtn:hover { background: var(--color-trace); }

@media (max-width: 720px) {
  .links { display: none; }
}
EOF

# ---------------------------------------------------------------------------
# pages/landing/sections/Hero
# ---------------------------------------------------------------------------
cat > src/pages/landing/sections/Hero.tsx << 'EOF'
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
EOF

cat > src/pages/landing/sections/Hero.module.css << 'EOF'
.hero {
  max-width: var(--max-width);
  margin: 0 auto;
  padding: var(--space-7) var(--space-3) var(--space-6);
}

.eyebrow {
  font-family: var(--font-mono);
  font-size: var(--fs-eyebrow);
  letter-spacing: 0.14em;
  color: var(--color-trace);
  margin-bottom: var(--space-3);
}

.headline {
  font-size: var(--fs-h1);
  font-weight: 600;
  color: var(--color-ink);
  max-width: 820px;
}

.sub {
  margin-top: var(--space-4);
  max-width: 560px;
  font-size: 1.125rem;
  color: var(--color-ink-soft);
}

.ctaRow {
  margin-top: var(--space-5);
  display: flex;
  align-items: center;
  gap: var(--space-4);
  flex-wrap: wrap;
}

.primaryCta {
  font-family: var(--font-mono);
  font-size: 0.875rem;
  font-weight: 500;
  background: var(--color-trace);
  color: #fff;
  padding: 13px 22px;
  border-radius: var(--radius-sm);
  transition: background 0.15s ease;
}
.primaryCta:hover { background: #2450bd; }

.secondaryCta {
  font-family: var(--font-mono);
  font-size: 0.875rem;
  color: var(--color-ink-soft);
  border-bottom: 1px solid var(--color-hairline);
  padding-bottom: 2px;
}
.secondaryCta:hover { color: var(--color-ink); border-color: var(--color-ink); }
EOF

# ---------------------------------------------------------------------------
# pages/landing/sections/TryItDemo  (static circuit mockup — half adder)
# ---------------------------------------------------------------------------
cat > src/pages/landing/sections/TryItDemo.tsx << 'EOF'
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
EOF

cat > src/pages/landing/sections/TryItDemo.module.css << 'EOF'
.wrap {
  max-width: var(--max-width);
  margin: 0 auto;
  padding: 0 var(--space-3) var(--space-7);
}

.frame {
  background: var(--color-canvas-panel);
  border: 1px solid var(--color-canvas-border);
  border-radius: var(--radius-md);
  overflow: hidden;
  box-shadow: 0 30px 60px -20px rgba(30, 27, 22, 0.25);
}

.titlebar {
  display: flex;
  align-items: center;
  gap: 7px;
  padding: 12px 16px;
  background: #1b1e25;
  border-bottom: 1px solid var(--color-canvas-border);
}

.dot { width: 10px; height: 10px; border-radius: 50%; }

.filename {
  margin-left: 12px;
  font-family: var(--font-mono);
  font-size: 0.75rem;
  color: #6b7280;
}

.canvas {
  position: relative;
  background: var(--color-canvas-bg);
  background-image: radial-gradient(circle, #23262e 1px, transparent 1px);
  background-size: 22px 22px;
  padding: var(--space-5) var(--space-4);
}

.circuitSvg { width: 100%; height: auto; display: block; }

.badge {
  position: absolute;
  bottom: var(--space-3);
  right: var(--space-3);
  font-family: var(--font-mono);
  font-size: 0.6875rem;
  color: #8f96a3;
  background: #20232a;
  border: 1px solid var(--color-canvas-border);
  padding: 6px 10px;
  border-radius: 999px;
}

.caption {
  margin-top: var(--space-3);
  font-family: var(--font-mono);
  font-size: 0.8125rem;
  color: var(--color-ink-soft);
  text-align: center;
}
EOF

# ---------------------------------------------------------------------------
# pages/landing/sections/Features
# ---------------------------------------------------------------------------
cat > src/pages/landing/sections/Features.tsx << 'EOF'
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
EOF

cat > src/pages/landing/sections/Features.module.css << 'EOF'
.section {
  max-width: var(--max-width);
  margin: 0 auto;
  padding: var(--space-6) var(--space-3);
  border-top: 1px solid var(--color-hairline);
}

.heading {
  font-size: var(--fs-h2);
  margin-bottom: var(--space-5);
}

.grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: var(--space-4);
}

.card {
  background: var(--color-panel);
  border: 1px solid var(--color-hairline);
  border-radius: var(--radius-md);
  padding: var(--space-4);
}

.tag {
  font-family: var(--font-mono);
  font-size: 0.6875rem;
  letter-spacing: 0.1em;
  color: var(--color-trace);
}

.cardTitle {
  margin-top: var(--space-2);
  font-size: var(--fs-h3);
}

.cardBody {
  margin-top: var(--space-2);
  color: var(--color-ink-soft);
  font-size: 0.95rem;
}

@media (max-width: 860px) {
  .grid { grid-template-columns: 1fr; }
}
EOF

# ---------------------------------------------------------------------------
# pages/landing/sections/Footer
# ---------------------------------------------------------------------------
cat > src/pages/landing/sections/Footer.tsx << 'EOF'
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
EOF

cat > src/pages/landing/sections/Footer.module.css << 'EOF'
.footer {
  border-top: 1px solid var(--color-hairline);
  padding: var(--space-5) var(--space-3);
}

.inner {
  max-width: var(--max-width);
  margin: 0 auto;
  display: flex;
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
  gap: var(--space-3);
}

.meta {
  font-family: var(--font-mono);
  font-size: 0.75rem;
  color: var(--color-ink-soft);
}
EOF

# ---------------------------------------------------------------------------
# pages/landing/LandingPage.tsx
# ---------------------------------------------------------------------------
cat > src/pages/landing/LandingPage.tsx << 'EOF'
import { Nav } from './sections/Nav';
import { Hero } from './sections/Hero';
import { TryItDemo } from './sections/TryItDemo';
import { Features } from './sections/Features';
import { Footer } from './sections/Footer';

export function LandingPage() {
  return (
    <>
      <Nav />
      <main>
        <Hero />
        <TryItDemo />
        <Features />
      </main>
      <Footer />
    </>
  );
}
EOF

# ---------------------------------------------------------------------------
# app/router.tsx + app/App.tsx
# ---------------------------------------------------------------------------
cat > src/app/router.tsx << 'EOF'
import { createBrowserRouter } from 'react-router-dom';
import { LandingPage } from '../pages/landing/LandingPage';

export const router = createBrowserRouter([
  {
    path: '/',
    element: <LandingPage />,
  },
]);
EOF

cat > src/app/App.tsx << 'EOF'
import { RouterProvider } from 'react-router-dom';
import { router } from './router';
import '../styles/global.css';

function App() {
  return <RouterProvider router={router} />;
}

export default App;
EOF

# ---------------------------------------------------------------------------
# main.tsx
# ---------------------------------------------------------------------------
cat > src/main.tsx << 'EOF'
import { StrictMode } from 'react';
import { createRoot } from 'react-dom/client';
import App from './app/App';

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    <App />
  </StrictMode>,
);
EOF

echo ""
echo "Done. Structure created:"
echo ""
find src -type f | sort
echo ""
echo "Now run: npm run dev"