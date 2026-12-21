import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';

import { user } from '../../stores';
import Alerts from './Alerts.svelte';

const alert = (overrides = {}) => ({
  id: 'a1',
  name: 'Maintenance',
  type: 'INFO',
  content: 'soon',
  active: true,
  registeredOnly: false,
  allowDismiss: true,
  startsAt: null,
  endsAt: null,
  updatedDate: '2026-12-01T00:00:00Z',
  ...overrides,
});

const show = (alerts: unknown[] = []) => {
  user.create({ id: 'u1', name: 'Admin', rank: 'ADMIN' } as any);
  const xfetch = vi.fn((_endpoint: string, _options?: any) =>
    Promise.resolve(new Response(JSON.stringify({ data: alerts, meta: { count: alerts.length } }))),
  );
  const notifications = { success: vi.fn(), danger: vi.fn() };
  render(Alerts, { xfetch: xfetch as any, router: { route: vi.fn() }, notifications: notifications as any });

  return xfetch;
};

const sentBody = async (xfetch: ReturnType<typeof show>, method?: string) => {
  const sent = () => xfetch.mock.calls.find(([, options]) => options?.body && options.method === method);
  await vi.waitFor(() => expect(sent()).toBeDefined());

  return sent()![1].body;
};

const startsInput = () => page.getByLabelText('Starts', { exact: true });
const endsInput = () => page.getByLabelText('Ends', { exact: true });
const save = () => page.getByRole('button', { name: 'Save Alert' });

const fillRequired = async () => {
  await page.getByTestId('alert-create').click();
  await page.getByLabelText('Name').fill('Upgrade');
  await page.getByLabelText('Type').selectOptions('WARNING');
  await page.getByLabelText('Alert Content').fill('Back soon');
};

describe('Admin Alerts', () => {
  it('labels each alert scheduled, live, ended or off and names the time zone', async () => {
    show([
      alert({ id: 'a1', name: 'One', startsAt: '2099-01-01T00:00:00Z' }),
      alert({ id: 'a2', name: 'Two', startsAt: '2000-01-01T00:00:00Z', endsAt: '2099-01-01T00:00:00Z' }),
      alert({ id: 'a3', name: 'Three', endsAt: '2000-01-01T00:00:00Z' }),
      alert({ id: 'a4', name: 'Four', active: false, startsAt: '2099-01-01T00:00:00Z' }),
    ]);

    for (const [name, status] of [
      ['One', 'Scheduled'],
      ['Two', 'Live'],
      ['Three', 'Ended'],
      ['Four', 'Off'],
    ]) {
      await expect.element(page.getByRole('row', { name }).getByTestId('alert-status')).toHaveTextContent(status);
    }
    await expect
      .element(page.getByText(Intl.DateTimeFormat().resolvedOptions().timeZone, { exact: false }))
      .toBeVisible();
  });

  it('sends the times entered in the local zone', async () => {
    const xfetch = show();
    await fillRequired();
    await expect.element(page.getByText(/Times are in your time zone/).last()).toBeVisible();
    await startsInput().fill('2099-01-10T12:00');
    await endsInput().fill('2099-01-10T14:30');
    await save().click();

    expect(await sentBody(xfetch)).toMatchObject({
      startsAt: new Date(2099, 0, 10, 12, 0).toISOString(),
      endsAt: new Date(2099, 0, 10, 14, 30).toISOString(),
    });
  });

  it('sends no times when none are entered', async () => {
    const xfetch = show();
    await fillRequired();
    await save().click();

    expect(await sentBody(xfetch)).toMatchObject({ startsAt: null, endsAt: null });
  });

  it('will not save an end that is not after the start', async () => {
    show();
    await fillRequired();
    await startsInput().fill('2099-01-10T12:00');
    await endsInput().fill('2099-01-10T12:00');

    await expect.element(page.getByText('The end must be after the start.')).toBeVisible();
    await expect.element(save()).toBeDisabled();

    await endsInput().fill('2099-01-10T12:01');
    await expect.element(save()).toBeEnabled();
  });

  it('keeps times it was not asked to change, to the second', async () => {
    const xfetch = show([alert({ startsAt: '2099-01-10T12:00:30Z', endsAt: '2099-01-10T14:00:45Z' })]);
    await page.getByRole('button', { name: 'Edit' }).click();
    await endsInput().fill('');
    await save().click();

    expect(await sentBody(xfetch, 'PUT')).toMatchObject({ startsAt: '2099-01-10T12:00:30Z', endsAt: null });
  });
});
