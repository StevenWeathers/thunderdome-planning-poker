import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import Harness from './IssueLinksHarness.test.svelte';
import { htmlToText } from './htmlToText';
import { user } from '../../stores';
import type { SessionUser } from '../../types/user';

const json = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const failure = (error: string) => Promise.reject([new Error(), { json: () => Promise.resolve({ error }) }]);

const link = (over: object = {}) => ({
  id: 'l1',
  recordId: 'a1',
  key: 'ABC-1',
  url: 'https://a.atlassian.net/browse/ABC-1',
  title: 'Fix the build',
  state: 'linked',
  ...over,
});

const connections = [
  { id: 'c1', provider: 'jira_cloud', name: 'Work', access: 'write', status: 'ok' },
  { id: 'c2', provider: 'jira_cloud', name: 'Reads', access: 'read', status: 'ok' },
];

function show(
  links: object[],
  answer: () => Promise<unknown> = () => json({ key: 'ABC-2' }),
  rank = 'REGISTERED',
  late = false,
) {
  user.create({ id: 'user-1', rank, subscribed: true } as SessionUser);
  const xfetch = vi.fn((url: string, config?: any) => {
    if (url === '/api/retros/r1/issue-links') return json(links);
    if (url === '/api/users/user-1/connections') return json(connections);
    if (url.includes('/containers?')) return json([{ key: 'ABC', name: 'Apples' }]);
    if (url.endsWith('/issue-types')) return json([{ id: '1', name: 'Task' }]);
    if (config) return answer();
    return json({});
  });
  const notifications = { success: vi.fn(), danger: vi.fn() };

  const view = render(Harness, { xfetch, notifications: late ? (undefined as never) : notifications });

  /** as on a page that starts before the app's notifications are there */
  const arrive = () => view.rerender({ notifications });

  return { xfetch, notifications, arrive };
}

const called = (xfetch: ReturnType<typeof vi.fn>, url: string) =>
  (xfetch.mock.calls as any[]).find(call => call[0] === url && call[1])?.[1];

async function fillForm() {
  await userEvent.click(page.getByTestId('issue-new'));
  await userEvent.selectOptions(page.getByLabelText('Project', { exact: true }), 'ABC');
}

describe('IssueLinks component', () => {
  it('sends exactly what is shown, with a connection that allows updates', async () => {
    const { xfetch, notifications } = show([]);

    await fillForm();
    expect(page.getByRole('option', { name: 'Reads' }).query()).toBeNull();
    await userEvent.fill(page.getByLabelText('Issue description'), 'Edited');
    await userEvent.click(page.getByTestId('issue-create'));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('ABC-2 created'));
    expect(called(xfetch, '/api/retros/r1/actions/a1/issues')?.body).toEqual({
      connectionId: 'c1',
      containerKey: 'ABC',
      issueTypeId: '1',
      title: 'Fix the build',
      description: 'Edited',
      allowAnother: false,
    });
  });

  it('reports to notifications that arrive after the page does, and closes the form', async () => {
    const { notifications, arrive } = show([], undefined, undefined, true);
    await arrive();

    await fillForm();
    await userEvent.click(page.getByTestId('issue-create'));

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('ABC-2 created'));
    await expect.element(page.getByTestId('issue-create')).not.toBeInTheDocument();
  });

  it('asks before making another', async () => {
    show([link()]);

    await expect.element(page.getByRole('link', { name: 'ABC-1' })).toHaveAttribute('target', '_blank');
    await fillForm();
    await expect.element(page.getByTestId('issue-create')).toBeDisabled();
    await userEvent.click(page.getByLabelText('There is already an issue. Create another'));
    await expect.element(page.getByTestId('issue-create')).toBeEnabled();
  });

  it('starts clean when the form is opened again', async () => {
    show([]);

    await fillForm();
    await userEvent.click(page.getByTestId('issue-cancel'));
    await fillForm();

    await expect.element(page.getByLabelText('Project', { exact: true })).toHaveValue('ABC');
    await expect.element(page.getByTestId('issue-create')).toBeEnabled();
  });

  it('says to check before trying again when the outcome is unknown', async () => {
    show([], () => failure('ISSUE_OUTCOME_UNKNOWN'));

    await fillForm();
    await userEvent.click(page.getByTestId('issue-create'));

    await expect.element(page.getByRole('alert')).toHaveTextContent('check there before trying again');
  });

  it('lets a checked unknown issue be dismissed', async () => {
    const { xfetch } = show([link({ state: 'unknown', key: '' })]);

    await userEvent.click(page.getByTestId('issue-dismiss'));

    await vi.waitFor(() => expect(called(xfetch, '/api/retros/r1/issue-links/l1')).toEqual({ method: 'DELETE' }));
  });

  it('shows guests the issues without letting them make one', async () => {
    show([link()], undefined, 'GUEST');

    await expect.element(page.getByRole('link', { name: 'ABC-1' })).toBeInTheDocument();
    expect(page.getByTestId('issue-new').query()).toBeNull();
  });
});

describe('htmlToText', () => {
  it('keeps paragraphs and lists readable and drops markup', () => {
    expect(
      htmlToText(
        '<h2>Title</h2><p>One <b>two</b><br>three</p><ul><li>a</li><li>b</li></ul><img src="x"><script>x</script>',
      ),
    ).toBe('Title\n\nOne two\nthree\n\n- a\n- b\n\nx');
  });
});
