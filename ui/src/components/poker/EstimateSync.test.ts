import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import EstimateSync from './EstimateSync.svelte';

const json = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) });

const estimate = (over: object = {}) => ({
  storyId: 's1',
  externalKey: 'ABC-1',
  url: 'https://a.atlassian.net/browse/ABC-1',
  state: '',
  reason: '',
  detail: '',
  value: '',
  ...over,
});

function show(enabled: boolean, estimates: object[], points = '5') {
  const xfetch = vi.fn((url: string, config?: any) => {
    if (url === '/api/battles/g1/estimate-sync' && !config) return json({ enabled, stories: estimates });
    if (url.endsWith('/fields')) {
      return json({ fields: [{ id: 'customfield_1', name: 'Budget' }], chosen: '' });
    }
    return json({});
  });

  render(EstimateSync, {
    gameId: 'g1',
    stories: [{ id: 's1', points }],
    xfetch: xfetch as any,
    notifications: { danger: vi.fn() } as any,
  });

  return xfetch;
}

const called = (xfetch: ReturnType<typeof vi.fn>, url: string, method: string) =>
  (xfetch.mock.calls as any[]).find(call => call[0] === url && call[1]?.method === method);

describe('EstimateSync component', () => {
  it('is hidden for a game with no imported stories', async () => {
    const xfetch = show(true, []);

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    expect(page.getByTestId('estimate-sync').query()).toBeNull();
  });

  it('is off until turned on', async () => {
    const xfetch = show(false, [estimate()]);

    const toggle = page.getByLabelText('Send estimates back when a story is pointed');
    await expect.element(toggle).not.toBeChecked();
    expect(page.getByTestId('estimate-story').query()).toBeNull();

    await userEvent.click(toggle);

    await vi.waitFor(() =>
      expect(called(xfetch, '/api/battles/g1/estimate-sync', 'PUT')?.[1].body).toEqual({ enabled: true }),
    );
  });

  it('lists a story only once it is pointed', async () => {
    show(true, [estimate()], '');

    await expect.element(page.getByText('Stories appear here once they are pointed.')).toBeInTheDocument();
    expect(page.getByTestId('estimate-story').query()).toBeNull();
  });

  it('keeps listing a story that was sent when it is being voted on again', async () => {
    show(true, [estimate({ state: 'sent', value: '5' })], '');

    await expect.element(page.getByTestId('estimate-state')).toHaveTextContent('Sent 5');
    expect(page.getByTestId('estimate-send').query()).toBeNull();
  });

  it('shows why an estimate was not sent and sends it again', async () => {
    const xfetch = show(true, [estimate({ state: 'skipped', reason: 'read_only', value: '5' })]);

    await expect.element(page.getByTestId('estimate-state')).toHaveTextContent('read only');
    await userEvent.click(page.getByTestId('estimate-send'));

    await vi.waitFor(() =>
      expect(called(xfetch, '/api/battles/g1/estimate-sync/stories/s1/send', 'POST')).toBeDefined(),
    );
  });

  it('offers nothing more once the current points are sent', async () => {
    show(true, [estimate({ state: 'sent', value: '5' })]);

    await expect.element(page.getByTestId('estimate-state')).toHaveTextContent('Sent 5');
    expect(page.getByTestId('estimate-send').query()).toBeNull();
  });

  it('offers to send points that changed since', async () => {
    show(true, [estimate({ state: 'sent', value: '3' })]);

    await expect.element(page.getByTestId('estimate-send')).toBeInTheDocument();
  });

  it('lets a field be chosen, then sends', async () => {
    const xfetch = show(true, [estimate({ state: 'failed', reason: 'needs_field', value: '5' })]);

    await userEvent.click(page.getByTestId('estimate-field'));
    await userEvent.click(page.getByTestId('estimate-use-field'));

    await vi.waitFor(() =>
      expect(called(xfetch, '/api/battles/g1/estimate-sync/stories/s1/send', 'POST')).toBeDefined(),
    );
    expect(called(xfetch, '/api/battles/g1/estimate-sync/stories/s1/field', 'PUT')?.[1].body).toEqual({
      fieldId: 'customfield_1',
    });
  });
});
