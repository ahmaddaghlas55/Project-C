import { renderLogo } from './logo.js';

function hydrateLogoSlots() {
  document.querySelectorAll('[data-logo-slot]').forEach((slot) => {
    const size = Number(slot.dataset.size || 24);
    const showWordmark = slot.dataset.wordmark !== 'false';
    const wordmark = slot.dataset.wordmarkText || 'Chand';
    slot.innerHTML = renderLogo({ size, showWordmark, wordmark });
  });
}

hydrateLogoSlots();

window.renderLogo = renderLogo;
