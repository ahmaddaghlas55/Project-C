export function createDashboardView() {
  const grid = document.querySelector('[data-project-grid]');
  const emptyState = document.querySelector('[data-empty-state]');

  return {
    grid,
    emptyState,
    renderProjects(projects, selectedId) {
      if (!this.grid) return;

      this.grid.innerHTML = '';

      projects.forEach((project) => {
        const card = document.createElement('article');
        card.className = `card project-card ${selectedId === project.id ? 'is-selected' : ''}`;
        card.setAttribute('data-project-id', project.id);
        card.innerHTML = `
          <button type="button" data-project-button="${project.id}">
            <div class="project-topline">
              <span class="project-id">${project.id}</span>
              <span class="badge">${project.status}</span>
            </div>
            <h2>${project.name}</h2>
            <p>${project.type}</p>
            <div class="project-meta">
              <span>${project.lastEdited}</span>
              <span>Open</span>
            </div>
          </button>
        `;
        this.grid.appendChild(card);
      });

      if (this.emptyState) {
        this.emptyState.hidden = projects.length > 0;
      }
    },
  };
}
