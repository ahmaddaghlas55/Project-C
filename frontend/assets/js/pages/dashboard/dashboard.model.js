const projects = [
  {
    id: 'p-014',
    name: 'Half Adder Lab',
    lastEdited: '2 hours ago',
    type: 'Circuit',
    status: 'Ready',
  },
  {
    id: 'p-219',
    name: 'ALU Debug',
    lastEdited: 'Today',
    type: 'Prototype',
    status: 'Draft',
  },
  {
    id: 'p-882',
    name: 'FPGA Clock',
    lastEdited: 'Yesterday',
    type: 'System',
    status: 'Stable',
  },
];

export async function loadProjects() {
  await new Promise((resolve) => setTimeout(resolve, 200));
  return projects.map((project) => ({ ...project }));
}

export async function createProject(name) {
  await new Promise((resolve) => setTimeout(resolve, 200));
  const nextId = `p-${Math.floor(1000 + Math.random() * 9000)}`;
  const project = {
    id: nextId,
    name: name || 'New project',
    lastEdited: 'Just now',
    type: 'New',
    status: 'Draft',
  };

  projects.unshift(project);
  return project;
}

export function selectProject(projectId) {
  return projects.find((project) => project.id === projectId) || null;
}
