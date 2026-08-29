import { loadProjects, createProject, selectProject } from './dashboard.model.js';
import { createDashboardView } from './dashboard.view.js';

const view = createDashboardView();
let state = {
  projects: [],
  selectedId: null,
};

async function bootstrap() {
  const projects = await loadProjects();
  state = {
    projects,
    selectedId: projects[0]?.id || null,
  };
  view.renderProjects(state.projects, state.selectedId);
}

view.grid?.addEventListener('click', (event) => {
  const button = event.target.closest('[data-project-button]');
  if (!button) return;

  const projectId = button.dataset.projectButton;
  const selected = selectProject(projectId);
  if (!selected) return;

  state.selectedId = projectId;
  view.renderProjects(state.projects, state.selectedId);
});

const createButton = document.querySelector('[data-create-project]');
createButton?.addEventListener('click', async () => {
  const project = await createProject(`New prototype ${state.projects.length + 1}`);
  state.projects.unshift(project);
  state.selectedId = project.id;
  view.renderProjects(state.projects, state.selectedId);
});

bootstrap();
