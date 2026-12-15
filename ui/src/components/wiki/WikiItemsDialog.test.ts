import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiItemsDialog from './WikiItemsDialog.svelte';

const ok = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const projects = [
  { key: 'TD', name: 'Tracker' },
  { key: 'OPS', name: 'Operations' },
];
const names = {
  statuses: [
    { name: 'to_do', key: 'to-do', isGlobal: true },
    { name: 'Blocked by ops', key: '', isGlobal: false },
  ],
  types: [
    { name: 'bug', key: 'bug', isGlobal: true },
    { name: 'Story', key: '', isGlobal: false },
  ],
  sprints: ['Sprint 1'],
  releases: ['1.0'],
  labels: ['ops'],
  assignees: ['Ada Lovelace'],
};

function setup(existing: string | null = null) {
  const xfetch = vi.fn((path: string) => {
    if (path.includes('/wiki/items/options')) {
      return ok(path.includes('project=') ? { projects, ...names } : { projects, ...empty });
    }
    return ok([]);
  });
  const empty = { statuses: [], types: [], sprints: [], releases: [], labels: [], assignees: [] };
  const onApply = vi.fn();
  const onClose = vi.fn();
  render(WikiItemsDialog, { apiPrefix: '/api/teams/t', xfetch: xfetch as any, existing, onApply, onClose } as any);

  return { xfetch, onApply, onClose };
}

describe('WikiItemsDialog', () => {
  it('builds a table from choices, offering what the chosen project has', async () => {
    const { xfetch, onApply } = setup();

    await expect.element(page.getByTestId('wiki-items-apply')).toBeDisabled();
    await expect.element(page.getByTestId('wiki-items-status')).toBeDisabled();
    await userEvent.selectOptions(page.getByTestId('wiki-items-project'), 'TD');

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith('/api/teams/t/wiki/items/options?project=TD'));
    // a global status reads as its translation, and is still matched by its name
    const statuses = page.getByTestId('wiki-items-status').element() as HTMLSelectElement;
    const global = [...statuses.options].find(option => option.value === 'to_do');
    expect(global?.textContent?.trim()).toBe('To do');
    await userEvent.selectOptions(page.getByTestId('wiki-items-status'), 'open');
    await userEvent.selectOptions(page.getByTestId('wiki-items-sprint'), 'current');
    await userEvent.selectOptions(page.getByTestId('wiki-items-assignee'), 'Ada Lovelace');
    await userEvent.click(page.getByTestId('wiki-items-column-priority'));
    // the table to be put in the page is shown as it will be
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(
        '/api/teams/t/wiki/items?project=TD&status=open&sprint=current&assignee=Ada+Lovelace',
      ),
    );

    await userEvent.click(page.getByTestId('wiki-items-apply'));
    expect(onApply).toHaveBeenCalledWith(
      'project: TD\nstatus: open\nsprint: current\nassignee: Ada Lovelace\ncolumns: key, title, status, priority, assignee',
    );
  });

  it('starts from the table it is changing, and keeps what the project does not offer', async () => {
    const { onApply } = setup('project: TD\nstatus: Blocked\nlimit: 5\ncolumns: key, title');

    await expect.element(page.getByTestId('wiki-items-project')).toHaveValue('TD');
    await expect.element(page.getByTestId('wiki-items-status')).toHaveValue('Blocked');
    await expect.element(page.getByTestId('wiki-items-column-assignee')).not.toBeChecked();
    await userEvent.click(page.getByTestId('wiki-items-column-status'));
    await userEvent.click(page.getByTestId('wiki-items-apply'));

    expect(onApply).toHaveBeenCalledWith('project: TD\nstatus: Blocked\nlimit: 5\ncolumns: key, title, status');
  });

  it('clears the filters when another project is chosen, as they are of the first', async () => {
    const { onApply } = setup('project: TD\nstatus: open\nlabel: ops');

    await userEvent.selectOptions(page.getByTestId('wiki-items-project'), 'OPS');
    await userEvent.click(page.getByTestId('wiki-items-apply'));

    expect(onApply).toHaveBeenCalledWith('project: OPS\ncolumns: key, title, status, assignee');
  });

  it('needs a project and a column', async () => {
    setup('project: TD\ncolumns: key');

    await expect.element(page.getByTestId('wiki-items-apply')).toBeEnabled();
    await userEvent.click(page.getByTestId('wiki-items-column-key'));
    await expect.element(page.getByTestId('wiki-items-apply')).toBeDisabled();
  });

  it('says so when the choices can not be loaded', async () => {
    const xfetch = vi.fn(() => Promise.reject([new Error('no'), {}]));
    render(WikiItemsDialog, {
      apiPrefix: '/api/teams/t',
      xfetch: xfetch as any,
      existing: null,
      onApply: vi.fn(),
      onClose: vi.fn(),
    } as any);

    await expect.element(page.getByRole('alert')).toHaveTextContent('could not be loaded');
  });
});
