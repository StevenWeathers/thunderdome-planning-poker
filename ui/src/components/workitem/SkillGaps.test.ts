import { describe, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';
import SkillGaps from './SkillGaps.svelte';

const gap = (name: string, coverage: string, retired = false) => ({
  id: name,
  name,
  category: '',
  retired,
  coverage,
  items: [{ id: `item-${name}`, itemKey: 'TD-1', title: `Needs ${name}` }],
});

const answering = (data: unknown) => vi.fn().mockResolvedValue({ json: () => Promise.resolve({ data }) });

const show = (xfetch: ReturnType<typeof answering>, notifications = { danger: vi.fn() }) =>
  render(SkillGaps, { xfetch, notifications, path: '/api/projects/p/releases/r', projectId: 'p' });

describe('SkillGaps', () => {
  it('flags each thinly held skill with the items that need it', async () => {
    const xfetch = answering({
      enabled: true,
      needed: 4,
      gaps: [gap('Go', 'none'), gap('SQL', 'learners'), gap('COBOL', 'one', true)],
    });
    show(xfetch);

    await expect.element(page.getByRole('heading', { name: 'Skill gaps' })).toBeVisible();
    const rows = page.getByTestId('skill-gap');
    await expect.element(rows.nth(0)).toHaveTextContent('Go Nobody has it');
    await expect.element(rows.nth(1)).toHaveTextContent('SQL Only learners');
    await expect.element(rows.nth(2)).toHaveTextContent('COBOL (retired) One person has it');
    await expect
      .element(page.getByRole('link', { name: 'TD-1 Needs Go' }))
      .toHaveAttribute('href', '/projects/p/items/item-Go');
    expect(xfetch).toHaveBeenCalledWith('/api/projects/p/releases/r/skill-gaps');
  });

  it('says so when every needed skill is well held', async () => {
    show(answering({ enabled: true, needed: 2, gaps: [] }));

    await expect.element(page.getByText('At least two people have every skill')).toBeVisible();
  });

  it.each([
    ['while skills are hidden', { enabled: false, needed: 0, gaps: [] }],
    ['when no unfinished work needs a skill', { enabled: true, needed: 0, gaps: [] }],
  ])('shows nothing %s', async (_, data) => {
    const xfetch = answering(data);
    show(xfetch);

    await vi.waitFor(() => expect(xfetch).toHaveBeenCalled());
    await expect.element(page.getByTestId('skill-gaps')).not.toBeInTheDocument();
  });

  it('reads them again when the work changes, and reports a failure', async () => {
    const xfetch = answering({ enabled: true, needed: 1, gaps: [] });
    const notifications = { danger: vi.fn() };
    const screen = await show(xfetch, notifications);
    await vi.waitFor(() => expect(xfetch).toHaveBeenCalledTimes(1));

    xfetch.mockRejectedValue([new Error(), { status: 500 }]);
    await screen.rerender({ revision: 1 });

    await vi.waitFor(() => expect(notifications.danger).toHaveBeenCalledWith("Couldn't load the skill gaps."));
  });
});
