import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ProjectCodeStatusRules from './ProjectCodeStatusRules.svelte';

const status = (id: string, name: string, hidden = false) => ({
  id,
  name,
  key: id,
  isGlobal: false,
  hidden,
  category: 'todo',
});
const statuses = [status('s1', 'Ready'), status('s2', 'Reviewing'), status('s3', 'Shipped'), status('s4', 'Old', true)];
const url = '/api/projects/p1/code-webhook/status-rules';

function setup(rules: Record<string, string> = {}, { failSave = false } = {}) {
  const xfetch = vi.fn((path: string, options?: { method?: string; body?: unknown }) => {
    const reply = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
    if (path === url && options?.method === 'PUT') {
      return failSave ? Promise.reject([new Error(), { status: 400 }]) : reply(options.body);
    }
    if (path === url) {
      return reply(rules);
    }
    if (path === '/api/projects/p1/item-options') {
      return reply({ types: [], priorities: [], statuses });
    }

    return Promise.reject(new Error('unexpected ' + path));
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectCodeStatusRules, { xfetch, notifications, projectId: 'p1', projectKey: 'APP' });

  return { xfetch, notifications };
}

describe('ProjectCodeStatusRules', () => {
  it('starts with no rule for any event, naming a work item key as an example', async () => {
    setup();

    for (const event of ['opened', 'merged', 'closed']) {
      await expect.element(page.getByTestId(`code-rule-${event}`)).toHaveValue('');
    }
    await expect.element(page.getByTestId('project-code-rules')).toHaveTextContent('APP-12');
  });

  it('shows the rules that are set, and offers the statuses that are not hidden', async () => {
    setup({ merged: 's3' });

    await expect.element(page.getByTestId('code-rule-merged')).toHaveValue('s3');
    const options = page
      .getByTestId('code-rule-opened')
      .getByRole('option')
      .elements()
      .map(option => option.textContent);
    expect(options).toEqual(["Don't change the status", 'Ready', 'Reviewing', 'Shipped']);
  });

  it('keeps a hidden status that a rule still uses', async () => {
    setup({ closed: 's4' });

    await expect.element(page.getByTestId('code-rule-closed')).toHaveValue('s4');
  });

  it('saves all the rules when one is chosen', async () => {
    const { xfetch, notifications } = setup({ merged: 's3' });
    await expect.element(page.getByTestId('code-rule-merged')).toHaveValue('s3');

    await userEvent.selectOptions(page.getByTestId('code-rule-opened'), 's2');

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(url, { method: 'PUT', body: { merged: 's3', opened: 's2' } }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Status rules saved.'));
  });

  it('removes a rule that is cleared', async () => {
    const { xfetch } = setup({ merged: 's3', opened: 's1' });
    await expect.element(page.getByTestId('code-rule-opened')).toHaveValue('s1');

    await userEvent.selectOptions(page.getByTestId('code-rule-opened'), '');

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(url, { method: 'PUT', body: { merged: 's3' } }));
  });

  it('puts back what was there when it could not be saved', async () => {
    const { notifications } = setup({ merged: 's3' }, { failSave: true });
    await expect.element(page.getByTestId('code-rule-merged')).toHaveValue('s3');

    await userEvent.selectOptions(page.getByTestId('code-rule-merged'), 's1');

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith("Couldn't save the status rules."));
    await expect.element(page.getByTestId('code-rule-merged')).toHaveValue('s3');
  });
});
