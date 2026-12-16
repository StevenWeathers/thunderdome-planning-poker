import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import ItemIncident from './ItemIncident.svelte';

const incident = (extra: Record<string, unknown> = {}) => ({
  itemId: 'i1',
  severity: 'sev2',
  startedAt: '2026-12-15T10:00:00Z',
  detectedAt: '2026-12-15T10:10:00Z',
  resolvedAt: '2026-12-15T12:10:00Z',
  leadId: 'u1',
  leadName: 'Ada',
  services: [{ id: 's1', name: 'Checkout', lifecycle: 'production' }],
  postmortem: null,
  runbooks: [],
  timeToDetectSeconds: 600,
  timeToResolveSeconds: 7200,
  ...extra,
});
const events = [
  {
    id: 'e1',
    itemId: 'i1',
    occurredAt: '2026-12-15T10:15:00Z',
    note: 'Paged the on call',
    createdBy: 'u1',
    createdByName: 'Ada',
    createdAt: '2026-12-15T10:16:00Z',
  },
];
const action = {
  item: {
    id: 'a1',
    projectId: 'p1',
    projectName: 'App',
    itemKey: 'APP-9',
    title: 'Add a canary',
    status: { name: 'To do', key: 'to-do', isGlobal: true, color: 'blue', category: 'todo' },
    archived: false,
    restricted: false,
  },
};

const base = '/api/projects/p1/items/i1/incident';

function setup({ data = incident(), readOnly = false, wikiEnabled = true, failure = '' } = {}) {
  const xfetch = vi.fn((url: string, config?: any) => {
    if (config?.method && failure) {
      return Promise.reject([new Error(), { status: 400, json: () => Promise.resolve({ error: failure }) }]);
    }
    const responses: Record<string, any> = {
      [base]: data,
      [`${base}/events`]: events,
      [`${base}/actions`]: [action],
      [`${base}/runbooks`]: [
        {
          id: 'r1',
          title: 'Restart checkout',
          severity: 'sev2',
          lastTestedOn: '2026-12-01',
          verification: 'verified',
          wikiOwner: '/team/t1',
          forServices: true,
        },
      ],
      '/api/projects/p1/incident-services': [
        { id: 's1', name: 'Checkout', lifecycle: 'production' },
        { id: 's2', name: 'Payments', lifecycle: 'production' },
      ],
      '/api/projects/p1/assignable-users': [{ id: 'u1', name: 'Ada' }],
      '/api/projects/p1/wiki/pages': { id: 'w1' },
    };

    return Promise.resolve({ json: () => Promise.resolve({ data: responses[url] }) } as Response);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const onChange = vi.fn();
  render(ItemIncident, {
    xfetch,
    notifications,
    projectPrefix: '/api/projects/p1',
    projectId: 'p1',
    itemId: 'i1',
    itemKey: 'INC-1',
    itemTitle: 'Checkout is down',
    readOnly,
    wikiEnabled,
    onChange,
  });

  return { xfetch, notifications, onChange };
}

describe('ItemIncident', () => {
  it('shows the severity, the durations, the services and the timeline', async () => {
    setup();

    await expect.element(page.getByTestId('incident-severity')).toHaveValue('sev2');
    await expect.element(page.getByTestId('incident-time-to-detect')).toHaveTextContent('10m');
    await expect.element(page.getByTestId('incident-time-to-resolve')).toHaveTextContent('2h');
    await expect.element(page.getByRole('checkbox', { name: 'Checkout' })).toBeChecked();
    await expect.element(page.getByRole('checkbox', { name: 'Payments' })).not.toBeChecked();
    await expect.element(page.getByTestId('incident-event')).toHaveTextContent('Paged the on call');
    await expect.element(page.getByTestId('incident-action')).toHaveTextContent('APP-9 Add a canary');
  });

  it('lists the runbooks used, and saves the one chosen with the rest', async () => {
    const { xfetch } = setup({
      data: incident({
        runbooks: [
          {
            id: 'r0',
            title: 'Flush the cache',
            severity: '',
            lastTestedOn: '',
            verification: 'unverified',
            wikiOwner: '/projects/p1',
            forServices: false,
          },
        ],
      }),
    });

    await expect.element(page.getByTestId('incident-runbook')).toHaveTextContent('Flush the cache');
    await userEvent.selectOptions(page.getByTestId('incident-runbook-select'), 'r1');

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(base, { method: 'PUT', body: { runbookIds: ['r0', 'r1'] } }),
    );
  });

  it('says an unresolved incident is open', async () => {
    setup({ data: incident({ resolvedAt: null, timeToResolveSeconds: null }) });

    await expect.element(page.getByTestId('incident-time-to-resolve')).toHaveTextContent('Open');
  });

  it('saves a new severity', async () => {
    const { xfetch, onChange } = setup();

    await userEvent.selectOptions(page.getByTestId('incident-severity'), 'sev1');

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(base, { method: 'PUT', body: { severity: 'sev1' } }));
    await vi.waitFor(() => expect(onChange).toHaveBeenCalled());
  });

  it('saves the services that are checked', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByRole('checkbox', { name: 'Payments' }));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(base, { method: 'PUT', body: { serviceIds: ['s1', 's2'] } }),
    );
  });

  it('adds a note to the timeline', async () => {
    const { xfetch } = setup();

    await userEvent.fill(page.getByTestId('incident-event-note'), 'Rolled back');
    await userEvent.click(page.getByTestId('incident-event-add'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(
        `${base}/events`,
        expect.objectContaining({ method: 'POST', body: expect.objectContaining({ note: 'Rolled back' }) }),
      ),
    );
  });

  it('removes a note from the timeline', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByTestId('incident-event-remove'));

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledWith(`${base}/events/e1`, { method: 'DELETE' }));
  });

  it('makes an action item', async () => {
    const { xfetch } = setup();

    await userEvent.fill(page.getByPlaceholder('Add a canary to checkout deploys'), 'Page the owner sooner');
    await userEvent.click(page.getByTestId('incident-action-add'));

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(`${base}/actions`, {
        method: 'POST',
        body: { title: 'Page the owner sooner' },
      }),
    );
  });

  it('creates a postmortem page from the incident and links it', async () => {
    const { xfetch } = setup();

    await userEvent.click(page.getByTestId('incident-postmortem-create'));

    await vi.waitFor(() => {
      const created = xfetch.mock.calls.find(([url]) => url === '/api/projects/p1/wiki/pages');
      expect(created?.[1].body.title).toBe('Postmortem: Checkout is down');
      expect(created?.[1].body.format).toBe('markdown');
      expect(created?.[1].body.markdown).toContain('INC-1 Checkout is down');
      expect(created?.[1].body.markdown).toContain('Paged the on call');
    });
    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(base, { method: 'PUT', body: { postmortemPageId: 'w1' } }),
    );
  });

  it('links the postmortem that was written', async () => {
    setup({ data: incident({ postmortem: { id: 'w9', title: 'Postmortem: Checkout is down' } }) });

    await expect.element(page.getByTestId('incident-postmortem-link')).toHaveAttribute('href', '/projects/p1/wiki/w9');
    expect(page.getByTestId('incident-postmortem-create').elements()).toHaveLength(0);
  });

  it('offers no postmortem without a wiki', async () => {
    setup({ wikiEnabled: false });

    await expect.element(page.getByTestId('incident-postmortem')).toHaveTextContent('No postmortem was written.');
    expect(page.getByTestId('incident-postmortem-create').elements()).toHaveLength(0);
  });

  it('can only be read when the item is locked', async () => {
    setup({ readOnly: true });

    await expect.element(page.getByTestId('incident-severity')).toBeDisabled();
    expect(page.getByTestId('incident-event-add').elements()).toHaveLength(0);
    expect(page.getByTestId('incident-action-add').elements()).toHaveLength(0);
  });

  it('says why a save failed', async () => {
    const { notifications } = setup({ failure: 'INCIDENT_INVALID' });

    await userEvent.selectOptions(page.getByTestId('incident-severity'), 'sev1');

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith(expect.stringContaining('The incident was not saved')),
    );
  });
});
