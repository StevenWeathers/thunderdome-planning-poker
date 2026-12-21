import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import AccountSubscriptions from './AccountSubscriptions.svelte';
import { AppConfig } from '../../config';

const days = (count: number) => new Date(Date.now() + count * 24 * 60 * 60 * 1000).toISOString();

const subscription = (overrides: Record<string, unknown> = {}) => ({
  id: 's1',
  user_id: 'u1',
  team_id: '',
  organization_id: '',
  type: 'user',
  active: true,
  expires: days(90),
  ...overrides,
});

function setup(props: Record<string, unknown>, data: unknown[] = []) {
  const xfetch = vi.fn((_url: string) => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response));
  const notifications = { danger: vi.fn(), success: vi.fn() };
  render(AccountSubscriptions, { xfetch, notifications, ...props } as any);

  return { xfetch, notifications };
}

describe('AccountSubscriptions component', () => {
  beforeEach(() => {
    (AppConfig as any).SubscriptionsEnabled = true;
  });

  it('shows the status, type, expiry and a link of each subscription', async () => {
    const expiring = days(5);
    const { xfetch } = setup({ userId: 'u1' }, [
      subscription(),
      subscription({ id: 's2', type: 'team', expires: expiring }),
      subscription({ id: 's3', expires: days(-5) }),
      subscription({ id: 's4', active: false }),
    ]);

    await expect.element(page.getByTestId('account-subscription-s1')).toHaveTextContent('Active');
    await expect.element(page.getByTestId('account-subscription-s1')).toHaveTextContent('User');
    await expect.element(page.getByTestId('account-subscription-s2')).toHaveTextContent('Expires within 30 days');
    await expect.element(page.getByTestId('account-subscription-s2')).toHaveTextContent('Team');
    await expect
      .element(page.getByTestId('account-subscription-s2'))
      .toHaveTextContent(new Date(expiring).toLocaleString());
    await expect.element(page.getByTestId('account-subscription-s3')).toHaveTextContent('Expired');
    await expect.element(page.getByTestId('account-subscription-s4')).toHaveTextContent('Inactive');
    await expect
      .element(page.getByRole('link', { name: 'View subscription' }).first())
      .toHaveAttribute('href', expect.stringContaining('/admin/subscriptions/s1'));
    expect(xfetch).toHaveBeenCalledWith('/api/subscriptions?userId=u1&limit=100');
    expect(page.getByTestId('covered-by-organization').query()).toBeNull();
  });

  it('says when the organization covers a team', async () => {
    const { xfetch } = setup({ teamId: 't1' }, [subscription({ type: 'organization', organization_id: 'o1' })]);

    await expect.element(page.getByTestId('covered-by-organization')).toBeInTheDocument();
    expect(xfetch).toHaveBeenCalledWith('/api/subscriptions?teamId=t1&limit=100');
  });

  it('says when the organization covers a department', async () => {
    const { xfetch } = setup({ organizationId: 'o1', isDepartment: true }, [
      subscription({ type: 'organization', organization_id: 'o1' }),
    ]);

    await expect.element(page.getByTestId('covered-by-organization')).toBeInTheDocument();
    expect(xfetch).toHaveBeenCalledWith('/api/subscriptions?organizationId=o1&limit=100');
  });

  it('does not say an organization covers itself, or that an expired subscription covers a team', async () => {
    setup({ organizationId: 'o1' }, [subscription({ type: 'organization', organization_id: 'o1' })]);
    await expect.element(page.getByTestId('account-subscription-s1')).toBeInTheDocument();
    expect(page.getByTestId('covered-by-organization').query()).toBeNull();

    setup({ teamId: 't1' }, [subscription({ id: 'old', organization_id: 'o1', expires: days(-1) })]);
    await expect.element(page.getByTestId('account-subscription-old')).toBeInTheDocument();
    expect(page.getByTestId('covered-by-organization').query()).toBeNull();
  });

  it('says when there is no subscription', async () => {
    setup({ userId: 'u1' });

    await expect.element(page.getByText('No subscription', { exact: true })).toBeInTheDocument();
  });

  it('says when they cannot be read', async () => {
    const xfetch = vi.fn(() => Promise.reject([new Error('boom'), { status: 500 }]));
    const notifications = { danger: vi.fn() };
    render(AccountSubscriptions, { xfetch, notifications, userId: 'u1' } as any);

    await expect.poll(() => notifications.danger.mock.calls.length).toBe(1);
    expect(page.getByText('No subscription', { exact: true }).query()).toBeNull();
  });

  it('is hidden when subscriptions are off', () => {
    (AppConfig as any).SubscriptionsEnabled = false;
    const { xfetch } = setup({ userId: 'u1' });

    expect(xfetch).not.toHaveBeenCalled();
    expect(page.getByTestId('account-subscriptions').query()).toBeNull();
  });
});
