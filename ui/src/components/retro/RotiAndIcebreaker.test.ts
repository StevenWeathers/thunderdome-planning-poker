import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import Icebreaker from './Icebreaker.svelte';
import NextRetro from './NextRetro.svelte';
import RotiPrompt from './RotiPrompt.svelte';
import { retroToMarkdown } from './retroMarkdown';

describe('RotiPrompt', () => {
  it('sends the score that is chosen', async () => {
    const onScore = vi.fn();
    render(RotiPrompt, { roti: { counts: [], mine: 0 }, onScore });

    await userEvent.click(page.getByRole('button', { name: '4 out of 5' }));

    expect(onScore).toHaveBeenCalledExactlyOnceWith(4);
  });

  it('marks the score the user gave, and shows how the scores add up to everyone', async () => {
    render(RotiPrompt, { roti: { counts: [0, 0, 1, 2, 0], mine: 4 } });

    await expect.element(page.getByRole('button', { name: '4 out of 5' })).toHaveAttribute('aria-pressed', 'true');
    await expect.element(page.getByRole('button', { name: '3 out of 5' })).toHaveAttribute('aria-pressed', 'false');
    await expect.element(page.getByTestId('retro-roti-average')).toHaveTextContent('Average 3.7 from 3 responses');
  });

  it('says so when nobody has scored', async () => {
    render(RotiPrompt, { roti: { counts: [0, 0, 0, 0, 0], mine: 0 } });

    await expect.element(page.getByTestId('retro-roti-none')).toBeVisible();
  });
});

describe('Icebreaker', () => {
  it('shows everyone the question', async () => {
    render(Icebreaker, { index: 0 });

    await expect
      .element(page.getByTestId('retro-icebreaker-question'))
      .toHaveTextContent('What is one word for how you are feeling today?');
    expect(page.getByTestId('retro-icebreaker-shuffle').elements()).toHaveLength(0);
  });

  it('shows nothing to others when no question is shown', () => {
    const { container } = render(Icebreaker, { index: -1 });

    expect(container.querySelector('[data-testid="retro-icebreaker"]')).toBeNull();
  });

  it('lets a facilitator show, shuffle and hide a question', async () => {
    const sendSocketEvent = vi.fn();
    const { rerender } = render(Icebreaker, { index: -1, isFacilitator: true, sendSocketEvent });

    await userEvent.click(page.getByRole('button', { name: 'Show an icebreaker' }));
    const first = JSON.parse(sendSocketEvent.mock.calls[0][1]);
    expect(sendSocketEvent.mock.calls[0][0]).toBe('icebreaker_show');
    expect(first.index).toBeGreaterThanOrEqual(0);

    await rerender({ index: first.index, isFacilitator: true, sendSocketEvent });
    await userEvent.click(page.getByRole('button', { name: 'Shuffle' }));
    expect(JSON.parse(sendSocketEvent.mock.calls[1][1]).index).not.toBe(first.index);

    await userEvent.click(page.getByRole('button', { name: 'Hide' }));
    expect(sendSocketEvent).toHaveBeenLastCalledWith('icebreaker_show', JSON.stringify({ index: -1 }));
  });
});

describe('NextRetro', () => {
  const setup = (xfetch: ReturnType<typeof vi.fn>) => {
    const router = { route: vi.fn() };
    const notifications = { danger: vi.fn(), success: vi.fn(), warning: vi.fn() };
    render(NextRetro, { retroId: 'r1', retroName: 'Sprint 11', xfetch, notifications, router } as any);

    return { router, notifications };
  };

  it('offers a name and starts the retro, going to it', async () => {
    const xfetch = vi.fn().mockResolvedValue({ json: () => Promise.resolve({ data: { id: 'r2' } }) });
    const { router } = setup(xfetch);

    await userEvent.click(page.getByTestId('retro-next'));
    const name = page.getByTestId('retro-next-name');
    await expect.element(name).toHaveValue('Sprint 12');
    await userEvent.fill(name, 'Sprint 12 retro');
    await userEvent.click(page.getByTestId('retro-next-create'));

    await vi.waitFor(() => expect(router.route).toHaveBeenCalledWith('/retro/r2'));
    expect(xfetch).toHaveBeenCalledWith('/api/retros/r1/next', { body: { retroName: 'Sprint 12 retro' } });
  });

  it('says when it could not', async () => {
    const xfetch = vi.fn().mockRejectedValue([new Error('no'), {}]);
    const { router, notifications } = setup(xfetch);

    await userEvent.click(page.getByTestId('retro-next'));
    await userEvent.click(page.getByTestId('retro-next-create'));

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith("Couldn't start the next retro."));
    expect(router.route).not.toHaveBeenCalled();
  });
});

describe('retroToMarkdown with a ROTI', () => {
  const retro = {
    name: 'Sprint 12',
    items: [],
    actionItems: [],
    template: { format: { columns: [] } },
  };
  const labels = {
    dueDate: 'Due',
    fromGroup: 'From',
    rotiTitle: 'ROTI',
    rotiSummary: (average: string, count: number) => `Average ${average} from ${count}`,
  };

  it('adds the scores once there are some', () => {
    const markdown = retroToMarkdown({ ...retro, roti: { counts: [0, 0, 1, 2, 0] } }, 'Actions', labels);

    expect(markdown).toContain('## ROTI\n\nAverage 3.7 from 3\n');
  });

  it('leaves the section out without scores', () => {
    expect(retroToMarkdown({ ...retro, roti: { counts: [0, 0, 0, 0, 0] } }, 'Actions', labels)).not.toContain('ROTI');
    expect(retroToMarkdown(retro, 'Actions', labels)).not.toContain('ROTI');
  });
});
