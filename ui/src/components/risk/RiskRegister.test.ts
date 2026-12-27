import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import RiskRegister from './RiskRegister.svelte';

import type { Risk } from '../../types/risk';

const risk = (over: Partial<Risk>): Risk => ({
  id: 'r1',
  title: 'Outage',
  description: '',
  likelihood: 4,
  impact: 5,
  score: 20,
  band: 'high',
  response: '',
  mitigationPlan: '',
  ownerId: 'u1',
  ownerName: 'Thor',
  ownerHasAccess: true,
  reviewDate: '',
  closedAt: null,
  closedByName: '',
  createdAt: '2027-01-01T00:00:00Z',
  updatedAt: '2027-01-01T00:00:00Z',
  canEdit: true,
  canReopen: true,
  canDelete: true,
  canMove: true,
  source: { kind: 'team', id: 't1', name: 'Platform' },
  rolledUp: false,
  watching: false,
  labels: [],
  ...over,
});

const risks = [
  risk({}),
  risk({ id: 'r2', title: 'Turnover', likelihood: 2, impact: 2, score: 4, band: 'low', ownerId: '', ownerName: '' }),
  risk({ id: 'r3', title: 'Budget', likelihood: 3, impact: 3, score: 9, band: 'medium', ownerHasAccess: false }),
];

const response = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

describe('RiskRegister', () => {
  const xfetch = vi.fn();
  const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() };
  let canAdd = true;

  beforeEach(() => {
    canAdd = true;
    xfetch.mockReset();
    xfetch.mockImplementation((url: string) => {
      if (url.endsWith('/risk-owners')) {
        return response([{ id: 'u1', name: 'Thor' }]);
      }
      if (url.includes('state=closed')) {
        return response({ risks: [], canAdd });
      }

      return response({ risks, canAdd });
    });
  });

  const show = () => render(RiskRegister, { xfetch, notifications, apiPrefix: '/api/teams/t1' });
  const rows = () => page.getByTestId('risk-row').elements();

  it('lists open risks, and asks again for closed ones', async () => {
    show();
    await expect.element(page.getByText('Outage')).toBeInTheDocument();
    expect(rows()).toHaveLength(3);
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/risks?state=open');

    await userEvent.selectOptions(page.getByLabelText('Show'), 'closed');
    await expect.element(page.getByText('No risks here.')).toBeInTheDocument();
    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/risks?state=closed');
  });

  it('narrows the list by a cell of the heat map, and back', async () => {
    show();
    await expect.element(page.getByTestId('risk-cell-4-5')).toHaveTextContent('1');

    await page.getByTestId('risk-cell-2-2').click();
    await expect.element(page.getByText('Outage')).not.toBeInTheDocument();
    expect(rows()).toHaveLength(1);

    await page.getByTestId('risk-cell-2-2').click();
    await expect.element(page.getByText('Outage')).toBeInTheDocument();
    expect(rows()).toHaveLength(3);
  });

  it('shows those who need an owner, which the heat map counts too', async () => {
    show();
    await page.getByText('Needs an owner').click();

    await expect.element(page.getByText('Outage')).not.toBeInTheDocument();
    expect(rows()).toHaveLength(2);
    await expect.element(page.getByTestId('risk-cell-4-5')).toHaveTextContent('');
    await expect.element(page.getByTestId('risk-cell-3-3')).toHaveTextContent('1');
  });

  it('adds a risk', async () => {
    show();
    await page.getByTestId('risk-add').click();
    await page.getByLabelText('Title').fill('New risk');
    xfetch.mockImplementationOnce(() => response(risk({ id: 'r4', title: 'New risk' })));
    await page.getByTestId('risk-save').click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/risks', {
      method: 'POST',
      body: expect.objectContaining({ title: 'New risk', likelihood: 3, impact: 3, ownerId: '' }),
    });
  });

  it('offers no adding to those who may not', async () => {
    canAdd = false;
    show();
    await expect.element(page.getByText('Outage')).toBeInTheDocument();
    expect(page.getByTestId('risk-add').query()).toBeNull();
  });

  it('closes a risk from its details, offering only what may be done', async () => {
    show();
    await page.getByRole('button', { name: 'Outage' }).click();
    await expect.element(page.getByTestId('risk-detail')).toBeInTheDocument();
    xfetch.mockImplementationOnce(() => response(risk({ closedAt: '2027-02-01T00:00:00Z', closedByName: 'Thor' })));

    await page.getByTestId('risk-close').click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/risks/r1/close', { method: 'POST' });
    await expect.element(page.getByTestId('risk-reopen')).toBeInTheDocument();
  });

  const below = risk({
    id: 'r4',
    title: 'Vendor',
    rolledUp: true,
    canEdit: false,
    canReopen: false,
    canDelete: false,
    canMove: false,
    source: { kind: 'project', id: 'p1', name: 'Apollo' },
  });

  it('says where rolled up risks come from, and can leave them out', async () => {
    xfetch.mockImplementation(() => response({ risks: [...risks, below], canAdd }));
    show();
    await expect.element(page.getByRole('link', { name: 'Apollo' })).toHaveAttribute('href', '/projects/p1/risks/r4');

    await page.getByText('Owned here only').click();

    await expect.element(page.getByText('Vendor')).not.toBeInTheDocument();
    expect(rows()).toHaveLength(3);
    await expect.element(page.getByTestId('risk-cell-4-5')).toHaveTextContent('1');
  });

  it('offers no filter for where risks come from when all are owned here', async () => {
    show();
    await expect.element(page.getByText('Outage')).toBeInTheDocument();
    expect(page.getByText('Owned here only').query()).toBeNull();
  });

  it('moves a risk to one of the places offered', async () => {
    xfetch.mockImplementation((url: string) => {
      if (url.endsWith('/move-targets')) {
        return response([{ kind: 'department', id: 'd1', name: 'Engineering', linksRemoved: 2 }]);
      }

      return response({ risks, canAdd });
    });
    show();
    await page.getByRole('button', { name: 'Outage' }).click();
    await page.getByTestId('risk-move').click();
    await userEvent.selectOptions(page.getByLabelText('Move to'), 'department:d1');
    await expect.element(page.getByText('2 linked work items will be removed.')).toBeInTheDocument();
    await page.getByTestId('risk-move-confirm').click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/risks/r1/move', {
      method: 'POST',
      body: { kind: 'department', id: 'd1' },
    });
    await expect.element(page.getByTestId('risk-detail')).not.toBeInTheDocument();
  });
});
