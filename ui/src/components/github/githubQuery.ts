/** the choices of the guided search */
export interface GitHubFilters {
  /** a repository as owner/name, empty for none */
  repository: string;
  status: 'open' | 'closed' | 'all';
  assignee: 'any' | 'me' | 'none';
  /** the names of labels, separated by commas */
  labels: string;
  /** words to find */
  text: string;
  sort: 'created' | 'updated';
}

export const defaultGitHubFilters = (): GitHubFilters => ({
  repository: '',
  status: 'open',
  assignee: 'any',
  labels: '',
  text: '',
  sort: 'created',
});

/** a value in a search, which GitHub reads between double quotes and has no way to escape one in */
export const quote = (value: string) => `"${value.replace(/"/g, '')}"`;

/** the labels a text names, each once */
export const parseLabels = (text: string): string[] => [
  ...new Set(
    text
      .split(',')
      .map(label => label.replace(/"/g, '').trim())
      .filter(label => label !== ''),
  ),
];

/**
 * The search for what is chosen, or an empty one when nothing says where to look. Searching GitHub without a
 * repository looks through every public one, so words are needed then.
 */
export function buildGitHubQuery(filters: GitHubFilters): string {
  const text = filters.text.trim();
  if (filters.repository === '' && text === '') {
    return '';
  }

  const terms: string[] = [];
  if (filters.repository !== '') {
    terms.push(`repo:${filters.repository}`);
  }
  terms.push('is:issue');
  if (filters.status !== 'all') {
    terms.push(`is:${filters.status}`);
  }
  if (filters.assignee === 'me') {
    terms.push('assignee:@me');
  } else if (filters.assignee === 'none') {
    terms.push('no:assignee');
  }
  for (const label of parseLabels(filters.labels)) {
    terms.push(`label:${quote(label)}`);
  }
  if (text !== '') {
    terms.push(text);
  }
  terms.push(`sort:${filters.sort}-desc`);

  return terms.join(' ');
}
