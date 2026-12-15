import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ProjectDefinition from './ProjectDefinition.svelte';

const lookup = (id: string, name: string, extra = {}) => ({ id, name, hidden: false, ...extra });
const lookups = {
  types: [lookup('t1', 'Task'), lookup('t2', 'Bug')],
  statuses: [lookup('s1', 'To do', { category: 'todo' }), lookup('s2', 'Finished', { category: 'done' })],
  priorities: [],
};

function setup(options: { definition?: object; failWith?: string } = {}) {
  const xfetch = vi.fn((path: string, init?: { method?: string; body?: any }) => {
    const reply = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
    if (init?.method && options.failWith) {
      return Promise.reject([new Error(), { status: 409, json: () => Promise.resolve({ error: options.failWith }) }]);
    }
    if (init?.method === 'POST')
      return reply({ id: 'new', kind: init.body.kind, typeId: init.body.typeId, text: init.body.text, position: 9 });
    if (init?.method) return reply(null);
    if (path.endsWith('/item-options')) return reply(lookups);
    return reply(options.definition ?? { criteria: [], rules: [] });
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(ProjectDefinition, { xfetch, notifications, projectId: 'p1' });

  return { xfetch, notifications };
}

const url = '/api/projects/p1/definition';

describe('ProjectDefinition', () => {
  it('lists the criteria of each definition with the type they are for', async () => {
    setup({
      definition: {
        criteria: [
          { id: 'c1', kind: 'done', typeId: '', text: 'Tests pass', position: 0 },
          { id: 'c2', kind: 'ready', typeId: 't2', text: 'Reproduced', position: 0 },
        ],
        rules: [],
      },
    });

    await expect.element(page.getByText('Tests pass')).toBeVisible();
    await expect.element(page.getByTestId('definition-done')).toHaveTextContent('All types');
    await expect.element(page.getByTestId('definition-ready')).toHaveTextContent('Reproduced');
    await expect.element(page.getByTestId('definition-ready')).toHaveTextContent('Bug');
  });

  it('adds a criterion for a type', async () => {
    const { xfetch } = setup();

    await userEvent.fill(page.getByTestId('definition-done-text'), 'Docs updated');
    await userEvent.selectOptions(page.getByLabelText('Item type').first(), 't1');
    await userEvent.click(page.getByTestId('definition-done-add'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${url}/criteria`, {
        method: 'POST',
        body: { kind: 'done', typeId: 't1', text: 'Docs updated' },
      }),
    );
    await expect.element(page.getByText('Docs updated')).toBeVisible();
  });

  it('removes a criterion', async () => {
    const { xfetch } = setup({
      definition: { criteria: [{ id: 'c1', kind: 'done', typeId: '', text: 'Tests pass', position: 0 }], rules: [] },
    });

    await userEvent.click(page.getByRole('button', { name: 'Remove Tests pass' }));

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${url}/criteria/c1`, { method: 'DELETE' }));
    await vi.waitFor(() => expect(page.getByText('Tests pass').query()).toBeNull());
  });

  it('sets what happens moving to a status, and when planned into a sprint', async () => {
    const { xfetch } = setup();

    await userEvent.selectOptions(page.getByTestId('definition-rule-s2'), 'block');
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${url}/rules`, {
        method: 'PUT',
        body: { rules: [{ kind: 'done', statusId: 's2', mode: 'block' }] },
      }),
    );

    await userEvent.selectOptions(page.getByTestId('definition-rule-ready'), 'warn');
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenLastCalledWith(`${url}/rules`, {
        method: 'PUT',
        body: {
          rules: [
            { kind: 'done', statusId: 's2', mode: 'block' },
            { kind: 'ready', statusId: '', mode: 'warn' },
          ],
        },
      }),
    );
  });

  it('says when a definition is full', async () => {
    const { notifications } = setup({ failWith: 'DEFINITION_LIMIT_REACHED' });

    await userEvent.fill(page.getByTestId('definition-ready-text'), 'One more');
    await userEvent.click(page.getByTestId('definition-ready-add'));

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('A definition has at most 50 criteria'));
  });
});
