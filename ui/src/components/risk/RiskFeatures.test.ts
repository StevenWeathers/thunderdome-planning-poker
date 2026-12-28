import { beforeEach, describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';

import CreateRiskFromItemHarness from './CreateRiskFromItemHarness.test.svelte';
import RiskDetail from './RiskDetail.svelte';
import RiskImport from './RiskImport.svelte';
import RiskLabels from './RiskLabels.svelte';
import RiskRegister from './RiskRegister.svelte';
import { AppConfig } from '../../config';
import { user } from '../../stores';

import type { Risk, RiskLabel } from '../../types/risk';

const label = (over: Partial<RiskLabel>): RiskLabel => ({
  id: 'l1',
  name: 'Security',
  color: 'red',
  kind: 'team',
  own: true,
  ...over,
});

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
  ownerId: '',
  ownerName: '',
  ownerHasAccess: false,
  reviewDate: '',
  closedAt: null,
  closedByName: '',
  createdAt: '2027-01-01T00:00:00Z',
  updatedAt: '2027-01-01T00:00:00Z',
  canEdit: false,
  canReopen: false,
  canDelete: false,
  canMove: false,
  source: { kind: 'team', id: 't1', name: 'Platform' },
  rolledUp: false,
  watching: false,
  labels: [],
  ...over,
});

const response = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });
const notifications = { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() };
const xfetch = vi.fn();

beforeEach(() => {
  user.create({ id: 'me', name: 'Sam', rank: 'REGISTERED' } as never);
  xfetch.mockReset();
});

describe('RiskDetail', () => {
  const show = (shown: Risk, onChanged = vi.fn()) =>
    render(RiskDetail, {
      risk: shown,
      apiPrefix: '/api/teams/t1',
      xfetch,
      notifications,
      onClose: vi.fn(),
      onEdit: vi.fn(),
      onChanged,
    });
  const answer = (origin: unknown) =>
    xfetch.mockImplementation((url: string) =>
      url.endsWith('/origin') ? response(origin) : response({ comments: [], items: [] }),
    );

  it('lets whoever sees it watch and stop', async () => {
    answer(null);
    const onChanged = vi.fn();
    show(risk({}), onChanged);

    await page.getByTestId('risk-watch').click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/risks/r1/watch', { method: 'PUT' });
    await vi.waitFor(() => expect(onChanged).toHaveBeenCalledWith(expect.objectContaining({ watching: true })));
  });

  it('stops watching where it is registered', async () => {
    answer(null);
    show(risk({ watching: true, rolledUp: true }));

    await page.getByRole('button', { name: 'Stop watching' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/risks/r1/watch', { method: 'DELETE' });
  });

  it('shows its labels, and links to where it was raised', async () => {
    answer({ type: 'retro', name: 'Sprint 4', path: '/retro/abc' });
    show(risk({ labels: [label({})] }));

    await expect.element(page.getByText('Security')).toBeInTheDocument();
    await expect.element(page.getByRole('link', { name: 'Sprint 4' })).toHaveAttribute('href', '/retro/abc');
  });
});

describe('RiskRegister labels and files', () => {
  const risks = [risk({ labels: [label({})] }), risk({ id: 'r2', title: 'Turnover' })];
  const show = (over = {}) => {
    xfetch.mockImplementation(() => response({ risks, canAdd: true, canManageLabels: true, ...over }));
    render(RiskRegister, { xfetch, notifications, apiPrefix: '/api/teams/t1' });
  };

  it('narrows the list and heat map by a label', async () => {
    show();
    await expect.element(page.getByTestId('risk-cell-4-5')).toHaveTextContent('2');

    await userEvent.selectOptions(page.getByLabelText('Label', { exact: true }), 'l1');

    await expect.element(page.getByText('Turnover')).not.toBeInTheDocument();
    await expect.element(page.getByTestId('risk-cell-4-5')).toHaveTextContent('1');
  });

  it('offers importing and label management only to those who may', async () => {
    show({ canAdd: false, canManageLabels: false });
    await expect.element(page.getByText('Outage')).toBeInTheDocument();

    await expect.element(page.getByTestId('risk-export')).toBeInTheDocument();
    expect(page.getByTestId('risk-import').query()).toBeNull();
    expect(page.getByTestId('risk-labels').query()).toBeNull();
  });
});

describe('RiskLabels', () => {
  const list = {
    canManage: true,
    labels: [label({}), label({ id: 'l2', name: 'Supplier', kind: 'organization', own: false })],
  };

  it('adds a label, and changes only the register own ones', async () => {
    xfetch.mockImplementation(() => response(list));
    const onChanged = vi.fn();
    render(RiskLabels, { xfetch, notifications, apiPrefix: '/api/teams/t1', onClose: vi.fn(), onChanged });

    await expect.element(page.getByText('Supplier')).toBeInTheDocument();
    expect(page.getByRole('button', { name: 'Edit Supplier' }).query()).toBeNull();

    await page.getByLabelText('Label name').fill('Staffing');
    await page.getByRole('button', { name: 'Add label' }).click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/risk-labels', {
      method: 'POST',
      body: { name: 'Staffing', color: 'gray' },
    });
    await vi.waitFor(() => expect(onChanged).toHaveBeenCalled());
  });
});

describe('RiskImport', () => {
  it('sends the file and reports the rows that failed', async () => {
    xfetch.mockImplementation(() =>
      response({ imported: 2, errors: [{ row: 4, code: 'UNKNOWN_OWNER', value: 'Nobody' }] }),
    );
    const onImported = vi.fn();
    render(RiskImport, { xfetch, notifications, apiPrefix: '/api/teams/t1', onClose: vi.fn(), onImported });

    await userEvent.upload(page.getByLabelText('CSV file'), new File(['Title\n'], 'risks.csv', { type: 'text/csv' }));
    await page.getByTestId('risk-import-confirm').click();

    expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/risks/import', { method: 'POST', body: expect.any(Blob) });
    await expect.element(page.getByText('2 risks imported.')).toBeInTheDocument();
    await expect.element(page.getByTestId('risk-import-error')).toHaveTextContent('Nobody');
    await expect.element(page.getByText('Rows not imported: 1')).toBeInTheDocument();
    expect(onImported).toHaveBeenCalled();
  });
});

describe('CreateRiskFromItem', () => {
  beforeEach(() => {
    AppConfig.FeatureRisks = true;
  });

  it('reports to notifications that arrive after the page does', async () => {
    xfetch.mockImplementation((url: string) =>
      url === '/api/risk-registers' ? response([{ kind: 'team', id: 't1', name: 'Platform' }]) : response(risk({})),
    );
    const view = render(CreateRiskFromItemHarness, {
      xfetch,
      notifications: undefined as never,
      itemId: 'i1',
      title: 'Flaky builds',
    });
    await view.rerender({ notifications });

    await page.getByTestId('item-create-risk').click();
    await page.getByTestId('risk-from-item-save').click();

    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalled());
  });

  it('makes a risk in the chosen register, titled from the item', async () => {
    xfetch.mockImplementation((url: string) =>
      url === '/api/risk-registers' ? response([{ kind: 'team', id: 't1', name: 'Platform' }]) : response(risk({})),
    );
    render(CreateRiskFromItemHarness, { xfetch, notifications, itemId: 'i1', title: 'Flaky builds' });

    await page.getByTestId('item-create-risk').click();
    await expect.element(page.getByLabelText('Title')).toHaveValue('Flaky builds');
    await userEvent.selectOptions(page.getByLabelText('Impact'), '5');
    await page.getByTestId('risk-from-item-save').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith('/api/teams/t1/risks', {
        method: 'POST',
        body: expect.objectContaining({
          title: 'Flaky builds',
          likelihood: 3,
          impact: 5,
          origin: { type: 'retro', sessionId: 's1', itemId: 'i1' },
        }),
      }),
    );
  });
});
