/** the choices of the guided search */
export interface SearchFilters {
  /** a project key, empty for all */
  project: string;
  /** names of issue types, none for all */
  types: string[];
  status: 'open' | 'all' | 'todo' | 'inprogress' | 'done';
  assignee: 'any' | 'me' | 'none';
  /** words to find, or the keys or addresses of issues */
  text: string;
  sort: 'created' | 'updated' | 'priority';
}

export const defaultFilters = (): SearchFilters => ({
  project: '',
  types: [],
  status: 'open',
  assignee: 'any',
  text: '',
  sort: 'created',
});

const keyPattern = /\b[A-Za-z][A-Za-z0-9_]*-\d+\b/g;

/**
 * The keys of the issues a text is made of, such as "ABC-1, ABC-2" or the addresses of issues, empty when it is
 * anything else, as words to search for.
 */
export function parseKeys(text: string): string[] {
  const keys = [...text.matchAll(keyPattern)].map(match => match[0].toUpperCase());
  if (keys.length === 0) {
    return [];
  }
  const rest = text
    .replace(/https?:\/\/\S+/gi, ' ')
    .replace(keyPattern, ' ')
    .replace(/[\s,;]+/g, '');
  if (rest !== '') {
    return [];
  }

  return [...new Set(keys)];
}

/** a value in a JQL string, which Jira reads between double quotes */
export const quote = (value: string) => `"${value.replace(/\\/g, '\\\\').replace(/"/g, '\\"')}"`;

const statusClauses: Record<SearchFilters['status'], string> = {
  open: 'statusCategory != Done',
  all: '',
  todo: 'statusCategory = "To Do"',
  inprogress: 'statusCategory = "In Progress"',
  done: 'statusCategory = Done',
};

const orders: Record<SearchFilters['sort'], string> = {
  created: 'ORDER BY created DESC',
  updated: 'ORDER BY updated DESC',
  priority: 'ORDER BY priority DESC, created DESC',
};

/**
 * The query for what is chosen, or an empty one when nothing says what to look for. Keys given are exactly what is
 * asked for, so the other choices don't narrow them.
 */
export function buildJql(filters: SearchFilters): string {
  const text = filters.text.trim();
  const keys = parseKeys(text);
  if (keys.length > 0) {
    return `key in (${keys.join(', ')}) ORDER BY key ASC`;
  }
  if (filters.project === '' && text === '') {
    return '';
  }

  const clauses: string[] = [];
  if (filters.project !== '') {
    clauses.push(`project = ${quote(filters.project)}`);
  }
  if (filters.types.length > 0) {
    clauses.push(`issuetype in (${filters.types.map(quote).join(', ')})`);
  }
  if (statusClauses[filters.status] !== '') {
    clauses.push(statusClauses[filters.status]);
  }
  if (filters.assignee === 'me') {
    clauses.push('assignee = currentUser()');
  } else if (filters.assignee === 'none') {
    clauses.push('assignee is EMPTY');
  }
  if (text !== '') {
    clauses.push(`text ~ ${quote(text)}`);
  }

  return `${clauses.join(' AND ')} ${orders[filters.sort]}`;
}
