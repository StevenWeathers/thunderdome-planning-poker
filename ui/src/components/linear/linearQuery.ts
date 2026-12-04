/** the choices of the guided search */
export interface LinearFilters {
  /** a team's key such as ENG, empty for none */
  team: string;
  state: 'open' | 'closed' | 'all';
  assignee: 'any' | 'me' | 'none';
  /** the names of labels, separated by commas */
  labels: string;
  /** part of the name of a project */
  project: string;
  /** words to find */
  text: string;
  sort: 'createdAt' | 'updatedAt';
}

export const defaultLinearFilters = (): LinearFilters => ({
  team: '',
  state: 'open',
  assignee: 'any',
  labels: '',
  project: '',
  text: '',
  sort: 'createdAt',
});

/** the labels a text names, each once */
export const parseLabels = (text: string): string[] => [
  ...new Set(
    text
      .split(',')
      .map(label => label.trim())
      .filter(label => label !== ''),
  ),
];

/**
 * The search for what is chosen, written as the parts of a query string, which is what the server reads. Empty when no
 * team is chosen, as issues are searched in one.
 */
export function buildLinearQuery(filters: LinearFilters): string {
  if (filters.team === '') {
    return '';
  }

  const query = new URLSearchParams();
  query.set('team', filters.team);
  query.set('state', filters.state);
  if (filters.assignee !== 'any') {
    query.set('assignee', filters.assignee);
  }
  const labels = parseLabels(filters.labels);
  if (labels.length > 0) {
    query.set('labels', labels.join(','));
  }
  if (filters.project.trim() !== '') {
    query.set('project', filters.project.trim());
  }
  if (filters.text.trim() !== '') {
    query.set('text', filters.text.trim());
  }
  query.set('sort', filters.sort);

  return query.toString();
}
