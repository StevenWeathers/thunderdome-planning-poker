/** the choices of the guided search */
export interface GitLabFilters {
  /** whether the issues of one project or of a group are searched */
  scope: 'project' | 'group';
  /** a project as group/project, empty for none */
  project: string;
  /** a group as group or group/subgroup, empty for none */
  group: string;
  state: 'opened' | 'closed' | 'all';
  assignee: 'any' | 'me' | 'none';
  /** the names of labels, separated by commas */
  labels: string;
  milestone: string;
  /** words to find */
  text: string;
  sort: 'created_at' | 'updated_at';
}

export const defaultGitLabFilters = (): GitLabFilters => ({
  scope: 'project',
  project: '',
  group: '',
  state: 'opened',
  assignee: 'any',
  labels: '',
  milestone: '',
  text: '',
  sort: 'created_at',
});

/** the labels a text names, each once. GitLab reads them separated by commas. */
export const parseLabels = (text: string): string[] => [
  ...new Set(
    text
      .split(',')
      .map(label => label.trim())
      .filter(label => label !== ''),
  ),
];

/**
 * The search for what is chosen, written as the parts of a query string, which is what the server reads. Empty when
 * nothing says where to look, as GitLab is searched in a project or a group.
 */
export function buildGitLabQuery(filters: GitLabFilters): string {
  const path = (filters.scope === 'project' ? filters.project : filters.group).trim().replace(/^\/+|\/+$/g, '');
  if (path === '') {
    return '';
  }

  const query = new URLSearchParams();
  query.set(filters.scope, path);
  query.set('state', filters.state);
  if (filters.assignee !== 'any') {
    query.set('assignee', filters.assignee);
  }
  const labels = parseLabels(filters.labels);
  if (labels.length > 0) {
    query.set('labels', labels.join(','));
  }
  if (filters.milestone.trim() !== '') {
    query.set('milestone', filters.milestone.trim());
  }
  if (filters.text.trim() !== '') {
    query.set('text', filters.text.trim());
  }
  query.set('sort', filters.sort);

  return query.toString();
}
