import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiApproval from './WikiApproval.svelte';

import type { WikiApproval as Approval } from '../../types/wiki';

const ok = (data: unknown = {}) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const wiki = '/api/teams/1/wiki';
const path = `${wiki}/pages/p/approval`;

const approval = (overrides: Partial<Approval> = {}): Approval => ({
  status: 'in_review',
  rule: 'all',
  min: 1,
  tolerance: 0,
  requested: true,
  changed: false,
  version: 3,
  reviewers: [
    { userId: 'u1', name: 'Alice', decision: '', stale: false },
    { userId: 'u2', name: 'Bob', decision: 'approved', stale: false },
  ],
  history: [
    {
      id: 'd1',
      userId: 'u2',
      name: 'Bob',
      version: 3,
      decision: 'approved',
      comment: 'Reads well',
      createdAt: '2026-12-15T10:00:00Z',
      current: true,
    },
  ],
  ...overrides,
});

function setup(
  current: Approval,
  options: { userId?: string; canManage?: boolean; canSetup?: boolean; canApprove?: boolean; fail?: number } = {},
) {
  const xfetch = vi.fn((url: string, init?: any) => {
    if (url === `${wiki}/mentionable`) {
      return ok([
        { id: 'u1', name: 'Alice' },
        { id: 'u2', name: 'Bob' },
        { id: 'u3', name: 'Carol' },
      ]);
    }
    if (init?.method && options.fail) {
      return Promise.reject([new Error('x'), { status: options.fail }]);
    }
    if (init?.method) {
      return ok();
    }
    return ok(current);
  });
  const onChange = vi.fn();
  const onStale = vi.fn();
  const notifications = { danger: vi.fn(), success: vi.fn() };
  render(WikiApproval, {
    path,
    peoplePath: `${wiki}/mentionable`,
    version: 3,
    userId: options.userId ?? 'u1',
    canManage: options.canManage ?? true,
    canSetup: options.canSetup,
    canApprove: options.canApprove,
    xfetch: xfetch as any,
    notifications: notifications as any,
    onChange,
    onStale,
  });

  return { xfetch, onChange, onStale, notifications };
}

describe('signing off a wiki page', () => {
  it('shows where the page stands, who decided and the history', async () => {
    setup(approval());

    await expect.element(page.getByTestId('wiki-approval-status')).toHaveTextContent('In review');
    await expect.element(page.getByText('Not decided')).toBeVisible();
    await expect.element(page.getByText('Approved').first()).toBeVisible();
    await page.getByText('Sign-off history').click();
    await expect.element(page.getByTestId('wiki-approval-history-entry')).toHaveTextContent('Reads well');
    await expect.element(page.getByTestId('wiki-approval-history-entry')).toHaveTextContent('Version 3');
  });

  it('shows a page changed since it was approved, and decisions that no longer count', async () => {
    setup(
      approval({
        changed: true,
        reviewers: [{ userId: 'u2', name: 'Bob', decision: 'approved', stale: true }],
        history: [
          {
            id: 'd1',
            userId: 'u2',
            name: 'Bob',
            version: 2,
            decision: 'approved',
            comment: '',
            createdAt: '2026-12-15T10:00:00Z',
            current: false,
          },
        ],
      }),
    );

    await expect.element(page.getByTestId('wiki-approval-changed')).toHaveTextContent('Changed since approval');
    await expect.element(page.getByTestId('wiki-approval-reviewer-row')).toHaveTextContent('Not decided');
    await page.getByText('Sign-off history').click();
    await expect.element(page.getByText('No longer counts, the page changed since')).toBeVisible();
  });

  it('lets a reviewer approve the version they read', async () => {
    const { xfetch, onChange, notifications } = setup(approval());

    await page.getByTestId('wiki-approval-approve').click();
    await page.getByTestId('wiki-approval-comment').fill('Good to go');
    await page.getByTestId('wiki-approval-submit').click();

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Your decision was saved.'));
    expect(xfetch).toHaveBeenCalledWith(`${path}/decision`, {
      method: 'POST',
      body: { version: 3, decision: 'approved', comment: 'Good to go' },
    });
    expect(onChange).toHaveBeenCalled();
  });

  it('needs a reason to ask for changes', async () => {
    const { xfetch } = setup(approval());

    await page.getByTestId('wiki-approval-changes').click();
    await page.getByTestId('wiki-approval-submit').click();
    expect(xfetch).not.toHaveBeenCalledWith(`${path}/decision`, expect.anything());

    await page.getByTestId('wiki-approval-comment').fill('Add a diagram');
    await page.getByTestId('wiki-approval-submit').click();
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${path}/decision`, {
        method: 'POST',
        body: { version: 3, decision: 'changes_requested', comment: 'Add a diagram' },
      }),
    );
  });

  it('asks the page to be read again when it was saved since', async () => {
    const { onStale, notifications } = setup(approval(), { fail: 409 });

    await page.getByTestId('wiki-approval-approve').click();
    await page.getByTestId('wiki-approval-submit').click();

    await vi.waitFor(() => expect(onStale).toHaveBeenCalled());
    expect(notifications.danger).toHaveBeenCalledWith(
      'The page was saved since you read it. Reload it to read the new version.',
    );
  });

  it('does not offer a decision to those who are not reviewers, or who decided', async () => {
    setup(approval(), { userId: 'u9' });
    await expect.element(page.getByTestId('wiki-approval-status')).toBeVisible();
    await expect.element(page.getByTestId('wiki-approval-approve')).not.toBeInTheDocument();
  });

  it('chooses reviewers and the rule, which asks no one until it is asked', async () => {
    const { xfetch } = setup(approval({ status: '', reviewers: [], history: [], requested: false }));

    await page.getByTestId('wiki-approval-manage').click();
    await page.getByRole('checkbox', { name: 'Alice' }).click();
    await page.getByRole('checkbox', { name: 'Carol' }).click();
    await page.getByTestId('wiki-approval-rule-min').click();
    await page.getByTestId('wiki-approval-min').fill('2');
    await page.getByTestId('wiki-approval-tolerance').fill('40');
    await page.getByTestId('wiki-approval-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(path, {
        method: 'PUT',
        body: { reviewerIds: ['u1', 'u3'], rule: 'min', min: 2, tolerance: 40 },
      }),
    );
  });

  it('asks the reviewers', async () => {
    const { xfetch, notifications } = setup(approval({ status: 'draft', requested: false }));

    await page.getByTestId('wiki-approval-request').click();

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('The reviewers have been asked.'));
    expect(xfetch).toHaveBeenCalledWith(`${path}/request`, { method: 'POST' });
  });

  it('leaves approving a page to someone other than its owner', async () => {
    setup(approval(), { canApprove: false });

    await expect.element(page.getByTestId('wiki-approval-changes')).toBeVisible();
    await expect.element(page.getByText('You own this page, so someone else has to approve it.')).toBeVisible();
    expect(page.getByTestId('wiki-approval-approve').query()).toBeNull();
  });

  it('leaves who signs off to those who may choose, while others can still ask', async () => {
    setup(approval(), { canSetup: false });

    await expect.element(page.getByTestId('wiki-approval-request')).toBeVisible();
    expect(page.getByTestId('wiki-approval-manage').query()).toBeNull();
  });

  it('leaves the page alone when it has no sign-off and the person cannot start one', async () => {
    setup(approval({ status: '', reviewers: [], history: [], requested: false }), { canManage: false });

    await expect.element(page.getByTestId('wiki-approval')).not.toBeInTheDocument();
  });
});
