/** the choices of the guided search */
export interface ForgejoFilters {
  /** a repository as owner/name, empty for none */
  repository: string;
  state: 'open' | 'closed' | 'all';
  assignee: 'any' | 'me';
  /** the names of labels, separated by commas */
  labels: string;
  milestone: string;
  /** words to find */
  text: string;
}

export const defaultForgejoFilters = (): ForgejoFilters => ({
  repository: '',
  state: 'open',
  assignee: 'any',
  labels: '',
  milestone: '',
  text: '',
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
 * repository is chosen, as issues are searched in one.
 */
export function buildForgejoQuery(filters: ForgejoFilters): string {
  if (filters.repository === '') {
    return '';
  }

  const query = new URLSearchParams();
  query.set('repo', filters.repository);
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

  return query.toString();
}
