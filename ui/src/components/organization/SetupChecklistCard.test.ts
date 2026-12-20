import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import SetupChecklistCard from './SetupChecklistCard.svelte';
import { AppConfig } from '../../config';

import type { NotificationService } from '../../types/notifications';
import type { OrganizationSetup } from '../../types/organization';

const fresh: OrganizationSetup = {
  departments: false,
  teams: false,
  invites: false,
  sso: false,
  roles: false,
  structureEnabled: true,
  dismissed: false,
};

type Options = { data?: Partial<OrganizationSetup>; subscribed?: boolean; failing?: string };

function setup({ data = {}, subscribed = true, failing = '' }: Options = {}) {
  const xfetch = vi.fn((_url: string, options?: { method?: string }) =>
    failing === (options?.method ?? 'GET')
      ? Promise.reject([new Error('nope'), { status: 500 }])
      : Promise.resolve({ json: () => Promise.resolve({ data: { ...fresh, ...data } }) } as Response),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() } as unknown as NotificationService;
  render(SetupChecklistCard, { xfetch, notifications, organizationId: 'o1', subscribed });

  return { xfetch, notifications };
}

const card = () => page.getByRole('region', { name: 'Set up your organization' });
const steps = () =>
  card()
    .getByRole('listitem')
    .elements()
    .map(item => item.textContent!.replace(/\s+/g, ' ').trim());
const settle = () => new Promise(resolve => setTimeout(resolve, 50));

describe('SetupChecklistCard', () => {
  const flags = { ...AppConfig };

  beforeEach(() => {
    Object.assign(AppConfig, { OrgSSOEnabled: true, SubscriptionsEnabled: true });
  });
  afterEach(() => {
    Object.assign(AppConfig, flags);
  });

  it('lists each step, linked, saying which are done', async () => {
    const { xfetch } = setup({ data: { teams: true } });

    await expect.element(card()).toHaveTextContent('1 of 5 done');
    expect(steps()).toEqual([
      'To do: Create departments',
      'Done: Create teams',
      'To do: Invite people',
      'To do: Set up single sign-on',
      'To do: Add roles or give members theirs',
    ]);
    for (const [name, path] of [
      ['Create departments', 'departments'],
      ['Create teams', 'teams'],
      ['Invite people', 'users'],
      ['Set up single sign-on', 'settings'],
      ['Add roles or give members theirs', 'roles'],
    ]) {
      await expect.element(page.getByRole('link', { name })).toHaveAttribute('href', `/organization/o1/${path}`);
    }
    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/setup-checklist');
  });

  it('leaves out single sign-on for an organization that has to subscribe for it', async () => {
    setup({ subscribed: false });

    await expect.element(card()).toHaveTextContent('0 of 4 done');
    expect(page.getByRole('link', { name: 'Set up single sign-on' }).query()).toBeNull();
  });

  it('leaves out what the instance or the organization has turned off', async () => {
    Object.assign(AppConfig, { OrgSSOEnabled: false });
    setup({ data: { structureEnabled: false } });

    await expect.element(card()).toHaveTextContent('0 of 3 done');
    expect(steps()).toHaveLength(3);
  });

  it('goes away once every step it has is done', async () => {
    Object.assign(AppConfig, { OrgSSOEnabled: false });
    const { xfetch } = setup({ data: { departments: true, teams: true, invites: true, roles: true } });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    await settle();
    expect(card().query()).toBeNull();
  });

  it('is not shown once dismissed', async () => {
    const { xfetch } = setup({ data: { dismissed: true } });

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    await settle();
    expect(card().query()).toBeNull();
  });

  it('can be dismissed', async () => {
    const { xfetch } = setup();

    await page.getByRole('button', { name: 'Dismiss checklist' }).click();

    await vi.waitFor(() => expect(card().query()).toBeNull());
    expect(xfetch).toHaveBeenCalledWith('/api/organizations/o1/setup-checklist', { method: 'DELETE' });
  });

  it('stays when it could not be dismissed, and says so', async () => {
    const { notifications } = setup({ failing: 'DELETE' });

    await page.getByRole('button', { name: 'Dismiss checklist' }).click();

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Failed to dismiss the setup checklist'));
    await expect.element(card()).toBeVisible();
  });

  it('says when it could not be loaded', async () => {
    const { notifications } = setup({ failing: 'GET' });

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith('Failed to get the setup checklist'));
    expect(card().query()).toBeNull();
  });
});
