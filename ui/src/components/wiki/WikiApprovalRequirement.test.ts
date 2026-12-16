import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import WikiApproval from './WikiApproval.svelte';

import type { WikiApproval as Approval } from '../../types/wiki';

const ok = (data: unknown = {}) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const path = '/api/projects/1/items/2/approval';

const approval = (overrides: Partial<Approval> = {}): Approval => ({
  enabled: true,
  status: 'in_review',
  rule: 'all',
  min: 1,
  tolerance: 0,
  requested: true,
  changed: false,
  version: 4,
  reviewers: [{ userId: 'u1', name: 'Alice', decision: '', stale: false }],
  history: [],
  ...overrides,
});

function setup(current: Approval, options: { fail?: number } = {}) {
  const xfetch = vi.fn((_url: string, init?: any) => {
    if (init?.method && options.fail) {
      return Promise.reject([new Error('x'), { status: options.fail }]);
    }
    return init?.method ? ok() : ok(current);
  });
  const onStale = vi.fn();
  const notifications = { danger: vi.fn(), success: vi.fn() };
  render(WikiApproval, {
    path,
    peoplePath: '/api/projects/1/assignable-users',
    kind: 'requirement',
    userId: 'u1',
    canManage: true,
    xfetch: xfetch as any,
    notifications: notifications as any,
    onChange: vi.fn(),
    onStale,
  });

  return { xfetch, onStale, notifications };
}

describe('signing off a requirement', () => {
  it('decides on the version the requirement reports', async () => {
    const { xfetch } = setup(approval());

    await page.getByTestId('wiki-approval-approve').click();
    await page.getByTestId('wiki-approval-submit').click();

    await vi.waitFor(() => {
      const call = xfetch.mock.calls.find(([, init]) => init?.method === 'POST');
      expect(call?.[0]).toBe(`${path}/decision`);
      expect(call?.[1].body).toEqual({ version: 4, decision: 'approved', comment: '' });
    });
  });

  it('says the requirement changed when the version is out of date', async () => {
    const { onStale, notifications } = setup(approval(), { fail: 409 });

    await page.getByTestId('wiki-approval-approve').click();
    await page.getByTestId('wiki-approval-submit').click();

    await vi.waitFor(() => expect(onStale).toHaveBeenCalled());
    expect(notifications.danger).toHaveBeenCalledWith(expect.stringContaining('requirement'));
  });

  it('is left out where the project does not ask for sign-off', async () => {
    setup(approval({ enabled: false, status: '', reviewers: [] }));

    await new Promise(resolve => setTimeout(resolve, 100));
    expect(page.getByTestId('wiki-approval').elements()).toHaveLength(0);
  });
});
