import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import TimeSuggestions from './TimeSuggestions.svelte';

const categories = [
  { id: 'c1', name: 'Planning', color: 'blue', sortOrder: 1, archived: false, entryCount: 0 },
  { id: 'c2', name: 'Meeting', color: 'gray', sortOrder: 2, archived: false, entryCount: 0 },
];

const suggestion = (id: string, extra: object = {}) => ({
  sourceType: 'POKER',
  sourceId: id,
  name: 'Sprint planning',
  categoryId: 'c1',
  minutes: 30,
  startedAt: '2026-12-17T14:00:00Z',
  endedAt: '2026-12-17T15:00:00Z',
  ceremonyId: '',
  ceremonyTitle: '',
  occurrenceDate: '',
  ...extra,
});

function setup(options: { suggestions?: object[]; failWith?: string } = {}) {
  const xfetch = vi.fn((url: string, init?: { method?: string; body?: any }) => {
    const reply = (data: unknown) => Promise.resolve({ json: () => Promise.resolve({ data }) } as Response);
    if (init?.method) {
      if (options.failWith) {
        return Promise.reject([new Error(), { status: 404, json: () => Promise.resolve({ error: options.failWith }) }]);
      }
      return reply({});
    }

    return reply(options.suggestions ?? []);
  });
  const notifications = { success: vi.fn(), danger: vi.fn() } as any;
  const onconfirmed = vi.fn();
  render(TimeSuggestions, { xfetch, notifications, projectId: 'p1', categories, onconfirmed });

  return { xfetch, notifications, onconfirmed };
}

const url = (type: string, id: string, action: string) => `/api/projects/p1/time-suggestions/${type}/${id}/${action}`;

describe('TimeSuggestions', () => {
  it('shows nothing when nothing is suggested', async () => {
    setup();

    await expect.element(page.getByTestId('time-suggestions')).not.toBeInTheDocument();
  });

  it('fills in the category and minutes that were suggested', async () => {
    setup({ suggestions: [suggestion('g1')] });

    await expect.element(page.getByLabelText('Category')).toHaveValue('c1');
    await expect.element(page.getByLabelText('Time attended')).toHaveValue('30m');
    await expect.element(page.getByText('Sprint planning')).toBeVisible();
  });

  it('confirms the suggestion as it is and tells the page', async () => {
    const { xfetch, onconfirmed } = setup({ suggestions: [suggestion('g1')] });

    await page.getByTestId('suggestion-confirm').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(url('poker', 'g1', 'confirm'), {
        method: 'POST',
        body: { categoryId: 'c1', minutes: 30 },
      }),
    );
    expect(onconfirmed).toHaveBeenCalled();
    await expect.element(page.getByTestId('time-suggestion')).not.toBeInTheDocument();
  });

  it('confirms with another category and minutes', async () => {
    const { xfetch } = setup({ suggestions: [suggestion('g1')] });

    await page.getByLabelText('Category').selectOptions('c2');
    await page.getByLabelText('Time attended').fill('1h 15m');
    await page.getByTestId('suggestion-confirm').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(url('poker', 'g1', 'confirm'), {
        method: 'POST',
        body: { categoryId: 'c2', minutes: 75 },
      }),
    );
  });

  it('says when it was held in a scheduled ceremony', async () => {
    setup({
      suggestions: [
        suggestion('g1', { ceremonyId: 'r1', ceremonyTitle: 'Sprint retro', occurrenceDate: '2026-12-17' }),
      ],
    });

    await expect.element(page.getByTestId('suggestion-ceremony')).toHaveTextContent('Held in Sprint retro');
  });

  it('says nothing of ceremonies when it was not held in one', async () => {
    setup({ suggestions: [suggestion('g1')] });

    await expect.element(page.getByTestId('time-suggestion')).toBeVisible();
    await expect.element(page.getByTestId('suggestion-ceremony')).not.toBeInTheDocument();
  });

  it('needs minutes when none could be worked out, and a category when none fits', async () => {
    setup({ suggestions: [suggestion('b1', { sourceType: 'STORYBOARD', minutes: null, categoryId: '' })] });

    await expect.element(page.getByLabelText('Time attended')).toHaveValue('');
    await expect.element(page.getByTestId('suggestion-confirm')).toBeDisabled();
    await page.getByLabelText('Time attended').fill('45m');
    await expect.element(page.getByTestId('suggestion-confirm')).toBeDisabled();
    await page.getByLabelText('Category').selectOptions('c2');
    await expect.element(page.getByTestId('suggestion-confirm')).toBeEnabled();
  });

  it("can't confirm more than a day", async () => {
    setup({ suggestions: [suggestion('g1')] });

    await page.getByLabelText('Time attended').fill('25h');

    await expect.element(page.getByTestId('suggestion-confirm')).toBeDisabled();
  });

  it('dismisses without logging anything', async () => {
    const { xfetch, notifications, onconfirmed } = setup({ suggestions: [suggestion('g1', { sourceType: 'RETRO' })] });

    await page.getByTestId('suggestion-dismiss').click();

    await vi.waitFor(() =>
      expect(xfetch).toHaveBeenCalledWith(url('retro', 'g1', 'dismiss'), { method: 'POST', body: undefined }),
    );
    await vi.waitFor(() => expect(notifications.success).toHaveBeenCalledWith('Dismissed.'));
    expect(onconfirmed).not.toHaveBeenCalled();
  });

  it('reads the list again when it was answered elsewhere', async () => {
    const { xfetch, notifications } = setup({ suggestions: [suggestion('g1')], failWith: 'TIME_SUGGESTION_NOT_FOUND' });

    await page.getByTestId('suggestion-dismiss').click();

    await vi.waitFor(() =>
      expect(notifications.danger).toHaveBeenCalledWith('This suggestion was already answered or is no longer listed.'),
    );
    expect(xfetch.mock.calls.filter(([, init]) => !init).length).toBe(2);
  });
});
