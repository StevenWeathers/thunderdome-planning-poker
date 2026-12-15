import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { beforeEach, describe, expect, it, vi } from 'vitest';
import Services from './Services.svelte';
import { user } from '../../stores';

vi.mock('../../components/project/projectLive', () => ({ watchProject: vi.fn(() => () => {}) }));

const service = (id: string, name: string, extra: Record<string, any> = {}) => ({
  id,
  name,
  description: '',
  lifecycle: 'production',
  tier: 1,
  ownerTeamId: 't1',
  ownerTeamName: 'Core',
  labels: ['edge'],
  teamId: 't1',
  dependsOnCount: 0,
  usedByCount: 0,
  ...extra,
});

const detail = (extra: Record<string, any> = {}) => ({
  ...service('s1', 'Billing'),
  description: 'Takes the payments',
  links: [{ kind: 'repository', name: 'Code', url: 'https://example.com/billing' }],
  dependsOn: [{ id: 's2', name: 'Ledger', lifecycle: 'production' }],
  usedBy: [{ id: 's3', name: 'Checkout', lifecycle: 'production' }],
  projects: [{ id: 'p1', title: 'Storefront' }],
  wikiPages: [{ id: 'w1', title: 'Billing runbook', wikiOwner: '/team/t1' }],
  items: [],
  releases: [],
  ...extra,
});

const ok = (body: any) => Promise.resolve({ json: () => Promise.resolve(body) } as Response);

function setup(teamRole: string, props: Record<string, any>, responses: Record<string, any>) {
  const xfetch = vi.fn((url: string, config?: any) => {
    const base: Record<string, any> = {
      '/api/teams/t1': { data: { team: { name: 'Core' }, teamRole } },
      ...responses,
    };

    return ok(config?.method ? (base[`${config.method} ${url}`] ?? { data: service('s9', 'Created') }) : base[url]);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  render(Services, { xfetch, notifications, router: { route: vi.fn() }, teamId: 't1', ...props });

  return { xfetch, notifications };
}

describe('Services', () => {
  beforeEach(() => {
    user.create({ id: 'u1', name: 'Sam', rank: 'REGISTERED' } as any);
  });

  it('lists the services of an owner, without the controls for members', async () => {
    setup('MEMBER', {}, { '/api/teams/t1/services': { data: [service('s1', 'Billing'), service('s2', 'Ledger')] } });

    await expect.element(page.getByRole('link', { name: 'Billing' })).toHaveAttribute('href', '/team/t1/services/s1');
    await expect.element(page.getByRole('link', { name: 'Ledger' })).toBeVisible();
    expect(page.getByTestId('service-create').query()).toBeNull();
    expect(page.getByTestId('service-delete').query()).toBeNull();
  });

  it('filters by what is typed and chosen', async () => {
    const { xfetch } = setup('MEMBER', {}, { '/api/teams/t1/services': { data: [service('s1', 'Billing')] } });
    await expect.element(page.getByRole('link', { name: 'Billing' })).toBeVisible();

    await userEvent.selectOptions(page.getByTestId('services-filter-tier'), '1');
    await userEvent.selectOptions(page.getByTestId('services-filter-lifecycle'), 'deprecated');
    await userEvent.click(page.getByTestId('services-filter-unowned'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/services?tier=1&lifecycle=deprecated&unowned=true'),
    );
  });

  it('says when nothing matches', async () => {
    setup('MEMBER', {}, { '/api/teams/t1/services': { data: [] } });

    await expect.element(page.getByTestId('services-none')).toHaveTextContent('No services yet.');
  });

  it('lets an admin create one', async () => {
    const { xfetch } = setup('ADMIN', {}, { '/api/teams/t1/services': { data: [] } });

    await expect.element(page.getByTestId('services-none')).toBeVisible();
    await userEvent.click(page.getByTestId('service-create'));
    await userEvent.fill(page.getByRole('dialog').getByLabelText('Service name'), 'Billing');
    await userEvent.fill(page.getByRole('dialog').getByLabelText('Labels'), 'Edge, payments');
    await userEvent.selectOptions(page.getByRole('dialog').getByLabelText('Lifecycle'), 'production');
    await userEvent.click(page.getByTestId('service-save'));

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/services', {
      method: 'POST',
      body: {
        name: 'Billing',
        description: '',
        lifecycle: 'production',
        tier: 0,
        ownerTeamId: '',
        labels: ['Edge', 'payments'],
        links: [],
        dependsOn: [],
      },
    });
  });

  it('tells a name that is taken', async () => {
    const xfetch = vi.fn((url: string, config?: any) =>
      config?.method
        ? Promise.reject([
            new Error(),
            { status: 409, json: () => Promise.resolve({ error: 'CATALOG_SERVICE_EXISTS' }) },
          ])
        : ok(url === '/api/teams/t1' ? { data: { team: { name: 'Core' }, teamRole: 'ADMIN' } } : { data: [] }),
    );
    const notifications = { success: vi.fn(), danger: vi.fn() } as any;
    render(Services, { xfetch, notifications, router: { route: vi.fn() }, teamId: 't1' });

    await userEvent.click(page.getByTestId('service-create'));
    await userEvent.fill(page.getByRole('dialog').getByLabelText('Service name'), 'Billing');
    await userEvent.click(page.getByTestId('service-save'));

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('There is already a service with that name.'),
    );
  });

  it('shows a service with its links, dependencies and what it is linked to', async () => {
    setup('MEMBER', { serviceId: 's1' }, { '/api/teams/t1/services/s1': { data: detail() } });

    await expect.element(page.getByTestId('service-lifecycle')).toHaveTextContent('Production');
    await expect
      .element(page.getByRole('link', { name: /Code/ }))
      .toHaveAttribute('href', 'https://example.com/billing');
    await expect.element(page.getByTestId('service-graph-self')).toHaveTextContent('Billing');
    await expect
      .element(page.getByTestId('service-depends-on').getByRole('link', { name: 'Ledger' }))
      .toHaveAttribute('href', '/team/t1/services/s2');
    await expect.element(page.getByTestId('service-used-by').getByRole('link', { name: 'Checkout' })).toBeVisible();
    await expect.element(page.getByRole('link', { name: 'Storefront' })).toHaveAttribute('href', '/projects/p1');
    await expect
      .element(page.getByRole('link', { name: 'Billing runbook' }))
      .toHaveAttribute('href', '/team/t1/wiki/w1');
    expect(page.getByTestId('service-related-add-projects').query()).toBeNull();
    expect(page.getByTestId('service-edit').query()).toBeNull();
  });

  it('lets an admin link and unlink', async () => {
    const { xfetch } = setup(
      'ADMIN',
      { serviceId: 's1' },
      {
        '/api/teams/t1/services/s1': { data: detail() },
        '/api/teams/t1/services/s1/candidates/items?q=': {
          data: [{ id: 'i1', key: 'APP-1', title: 'Fix the invoice' }],
        },
      },
    );

    await userEvent.click(page.getByTestId('service-related-add-items'));
    await userEvent.click(page.getByTestId('service-related-candidate'));
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/services/s1/related/items', {
      method: 'POST',
      body: { id: 'i1' },
    });

    await userEvent.click(page.getByRole('button', { name: 'Unlink Storefront' }));
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/services/s1/related/projects/p1', { method: 'DELETE' });
  });

  it('lists the services a project works on', async () => {
    const { xfetch } = setup(
      'MEMBER',
      { teamId: undefined, projectId: 'p1' },
      {
        '/api/projects/p1': { data: { name: 'Storefront' }, meta: { role: 'MEMBER' } },
        '/api/projects/p1/services': { data: [service('s1', 'Billing')] },
      },
    );

    await expect.element(page.getByRole('link', { name: 'Billing' })).toHaveAttribute('href', '/team/t1/services/s1');
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/services');
  });
});
