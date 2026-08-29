export function renderLogo({ size = 28, showWordmark = true, wordmark = 'Chand' } = {}) {
  const svg = `
    <svg
      width="${size}"
      height="${size}"
      viewBox="0 0 48 48"
      fill="none"
      xmlns="http://www.w3.org/2000/svg"
      aria-hidden="true"
      role="img"
    >
      <path d="M14 8 L38 24 L14 40 Z" stroke="var(--color-circuit-blue)" stroke-width="2.4" stroke-linejoin="round" fill="none" />
      <path d="M18 8 L18 3" stroke="var(--color-circuit-blue)" stroke-width="2" stroke-linecap="round" />
      <path d="M28 13 L28 6" stroke="var(--color-circuit-blue)" stroke-width="2" stroke-linecap="round" />
      <path d="M18 40 L18 45" stroke="var(--color-circuit-blue)" stroke-width="2" stroke-linecap="round" />
      <path d="M28 35 L28 42" stroke="var(--color-circuit-blue)" stroke-width="2" stroke-linecap="round" />
      <path d="M38 24 L45 24" stroke="var(--color-circuit-blue)" stroke-width="2" stroke-linecap="round" />
      <circle cx="18" cy="3" r="2.4" fill="var(--color-circuit-blue)" />
      <circle cx="28" cy="6" r="2.4" fill="var(--color-circuit-blue)" />
      <circle cx="18" cy="45" r="2.4" fill="var(--color-circuit-blue)" />
      <circle cx="28" cy="42" r="2.4" fill="var(--color-circuit-blue)" />
      <circle cx="45" cy="24" r="2.4" fill="var(--color-circuit-blue)" />
    </svg>
  `;

  if (!showWordmark) {
    return svg.trim();
  }

  return `
    <div class="brand-lockup" style="display:inline-flex;align-items:center;gap:8px;">
      ${svg.trim()}
      <span class="brand-wordmark" style="font-family:var(--font-display);font-weight:700;letter-spacing:-0.04em;color:var(--color-ink);">${wordmark}</span>
    </div>
  `;
}
