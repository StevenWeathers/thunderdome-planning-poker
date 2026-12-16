import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemAcceptance from './ItemAcceptance.svelte';
import AcceptanceBadge from './AcceptanceBadge.svelte';

const criterion = (id: string, text: string, extra: Record<string, unknown> = {}) => ({
  id,
  itemId: 'i1',
  text,
  given: '',
  when: '',
  then: '',
  met: false,
  metBy: null,
  metByName: '',
  metAt: null,
  position: 0,
  createdAt: new Date().toISOString(),
  ...extra,
});

const criteria = [
  criterion('c1', 'Sign in', {
    given: 'a registered user',
    when: 'they send the form',
    then: 'they see their dashboard',
    met: true,
    metBy: 'u1',
    metByName: 'Ada',
    metAt: '2026-12-01T10:00:00Z',
  }),
  criterion('c2', 'Sign out', { position: 1 }),
  criterion('c3', 'Reset password', { position: 2 }),
];

function setup({ data = criteria, readOnly = false, failure = '' } = {}) {
  const xfetch = vi.fn((_: string, config?: any) => {
    if (config?.method && failure) {
      return Promise.reject([new Error(), { status: 409, json: () => Promise.resolve({ error: failure }) }]);
    }

    return Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const onChange = vi.fn();
  render(ItemAcceptance, {
    xfetch,
    notifications,
    projectPrefix: '/api/projects/p1',
    itemId: 'i1',
    readOnly,
    onChange,
  });

  return { xfetch, notifications, onChange };
}

const base = '/api/projects/p1/items/i1/acceptance-criteria';

describe('ItemAcceptance', () => {
  it('lists the criteria with how many are met, the steps and who met one', async () => {
    setup();

    await expect.element(page.getByTestId('acceptance-count')).toHaveTextContent('1/3');
    expect(page.getByTestId('acceptance-criterion').elements()).toHaveLength(3);
    await expect.element(page.getByRole('checkbox', { name: 'Mark Sign in as met' })).toBeChecked();
    await expect.element(page.getByTestId('acceptance-steps')).toHaveTextContent('a registered user');
    await expect.element(page.getByTestId('acceptance-steps')).toHaveTextContent('they see their dashboard');
    await expect.element(page.getByTestId('acceptance-met-by')).toHaveTextContent('Met by Ada');
    await expect.element(page.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '1');
  });

  it('adds a criterion on Enter', async () => {
    const { xfetch, onChange } = setup();

    await userEvent.fill(page.getByPlaceholder('Add an acceptance criterion'), 'Export works');
    await userEvent.keyboard('{Enter}');

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(base, { method: 'POST', body: { text: 'Export works' } }),
    );
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
  });

  it('adds a criterion with its Given, When and Then on request', async () => {
    const { xfetch } = setup();

    await userEvent.fill(page.getByPlaceholder('Add an acceptance criterion'), 'Export works');
    await userEvent.click(page.getByTestId('acceptance-steps-toggle'));
    await userEvent.fill(page.getByTestId('acceptance-new-given'), 'a report');
    await userEvent.fill(page.getByTestId('acceptance-new-then'), 'a file downloads');
    await userEvent.click(page.getByTestId('acceptance-add'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(base, {
        method: 'POST',
        body: { text: 'Export works', given: 'a report', when: '', then: 'a file downloads' },
      }),
    );
  });

  it('meets a criterion at once and tells the server', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByRole('checkbox', { name: 'Mark Sign out as met' }));

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${base}/c2`, { method: 'PUT', body: { met: true } }));
  });

  it('edits the text and the steps of a criterion', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByRole('button', { name: 'Edit Sign out' }));
    await userEvent.fill(page.getByTestId('acceptance-edit-text'), 'Sign out everywhere');
    await userEvent.click(page.getByRole('button', { name: 'Save' }));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${base}/c2`, {
        method: 'PUT',
        body: { text: 'Sign out everywhere', given: '', when: '', then: '' },
      }),
    );
  });

  it('moves a criterion with the buttons', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByRole('button', { name: 'Move Reset password up' }));

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${base}/c3`, { method: 'PUT', body: { position: 1 } }));
    await expect.element(page.getByRole('button', { name: 'Move Sign in up' })).toBeDisabled();
  });

  it('removes a criterion', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByRole('button', { name: 'Remove Sign out' }));

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${base}/c2`, { method: 'DELETE' }));
  });

  it('says why a change was refused', async () => {
    const { notifications } = setup({ failure: 'ACCEPTANCE_LIMIT_REACHED' });

    await userEvent.click(page.getByRole('checkbox', { name: 'Mark Sign out as met' }));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('An item has at most 50 acceptance criteria'),
    );
  });

  it('is only read when the item is archived or the person a viewer', async () => {
    setup({ readOnly: true });

    await expect.element(page.getByTestId('acceptance-count')).toHaveTextContent('1/3');
    await expect.element(page.getByRole('checkbox', { name: 'Mark Sign out as met' })).toBeDisabled();
    expect(page.getByPlaceholder('Add an acceptance criterion').query()).toBeNull();
    expect(page.getByRole('button', { name: 'Remove Sign out' }).query()).toBeNull();
  });

  it('is left out of a read only item that has none', async () => {
    setup({ data: [], readOnly: true });

    await vi.waitFor(() => expect(page.getByTestId('item-acceptance').query()).toBeNull());
  });
});

describe('AcceptanceBadge', () => {
  it('shows met and total', async () => {
    render(AcceptanceBadge, { met: 2, total: 5 });
    await expect.element(page.getByTestId('item-acceptance-progress')).toHaveTextContent('2/5');
  });

  it('is left out with no criteria', async () => {
    render(AcceptanceBadge, { met: 0, total: 0 });
    expect(page.getByTestId('item-acceptance-progress').query()).toBeNull();
  });
});
