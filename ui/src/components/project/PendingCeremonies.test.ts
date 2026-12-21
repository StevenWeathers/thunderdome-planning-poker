import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import PendingCeremonies from './PendingCeremonies.svelte';

const item = (date: string, extra: object = {}) => ({
  ceremonyId: 'r1',
  title: 'Daily standup',
  categoryId: 'c1',
  categoryName: 'Standup',
  categoryColor: 'blue',
  durationMinutes: 15,
  date,
  startsAt: `${date}T14:00:00Z`,
  endsAt: `${date}T14:15:00Z`,
  ...extra,
});

function setup(options: { pending?: object[]; failWith?: string } = {}) {
  const xfetch = vi.fn((url: string, init?: { method?: string; body?: any }) => {
    const reply = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
    if (init?.method) {
      if (options.failWith) {
        return Promise.reject([new Error(), { status: 409, json: () => Promise.resolve({ error: options.failWith }) }]);
      }
      return reply({});
    }

    return reply(options.pending ?? []);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const onconfirmed = vi.fn();
  render(PendingCeremonies, { xfetch, notifications, projectId: 'p1', onconfirmed });

  return { xfetch, notifications, onconfirmed };
}

const answerUrl = (date: string, action: string) => `/api/projects/p1/ceremonies/r1/occurrences/${date}/${action}`;

describe('PendingCeremonies', () => {
  it('shows nothing when nothing is waiting', async () => {
    setup();

    await expect.element(page.getByTestId('pending-ceremonies')).not.toBeInTheDocument();
  });

  it('lists what is waiting with the length of the ceremony filled in', async () => {
    setup({ pending: [item('2026-12-17'), item('2026-12-16')] });

    await expect.element(page.getByTestId('pending-ceremony').first()).toBeVisible();
    await expect.element(page.getByLabelText('Time attended').first()).toHaveValue('15m');
  });

  it('confirms with the minutes as they are and tells the page', async () => {
    const { xfetch, notifications, onconfirmed } = setup({ pending: [item('2026-12-17')] });

    await page.getByTestId('pending-confirm').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(answerUrl('2026-12-17', 'confirm'), {
        method: 'POST',
        body: { minutes: 15 },
      }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Time logged.'));
    expect(onconfirmed).toHaveBeenCalled();
    await expect.element(page.getByTestId('pending-ceremony')).not.toBeInTheDocument();
  });

  it('confirms with the minutes typed', async () => {
    const { xfetch } = setup({ pending: [item('2026-12-17')] });

    await page.getByLabelText('Time attended').fill('1h 5m');
    await page.getByTestId('pending-confirm').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(answerUrl('2026-12-17', 'confirm'), {
        method: 'POST',
        body: { minutes: 65 },
      }),
    );
  });

  it("can't confirm a time that is nothing or more than a day", async () => {
    setup({ pending: [item('2026-12-17')] });

    await page.getByLabelText('Time attended').fill('25h');
    await expect.element(page.getByTestId('pending-confirm')).toBeDisabled();
    await page.getByLabelText('Time attended').fill('soon');
    await expect.element(page.getByTestId('pending-confirm')).toBeDisabled();
  });

  it('skips without logging anything', async () => {
    const { xfetch, notifications, onconfirmed } = setup({ pending: [item('2026-12-17')] });

    await page.getByTestId('pending-skip').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(answerUrl('2026-12-17', 'skip'), { method: 'POST', body: undefined }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Skipped.'));
    expect(onconfirmed).not.toHaveBeenCalled();
  });

  it('reads the list again when it was answered elsewhere', async () => {
    const { xfetch, notifications } = setup({
      pending: [item('2026-12-17')],
      failWith: 'CEREMONY_OCCURRENCE_NOT_PENDING',
    });

    await page.getByTestId('pending-skip').click();

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('This ceremony was already answered or is no longer listed.'),
    );
    expect(xfetch.mock.calls.filter(([, init]) => !init).length).toBe(2);
  });
});
