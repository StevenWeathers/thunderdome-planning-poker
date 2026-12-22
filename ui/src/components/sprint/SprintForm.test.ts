import { render } from 'vitest-browser-svelte';
import { page } from 'vitest/browser';
import { describe, expect, it, vi } from 'vitest';
import SprintForm from './SprintForm.svelte';

function setup(props: Record<string, any> = {}) {
  render(SprintForm, {
    projectPrefix: '/api/projects/p1',
    toggleClose: vi.fn(),
    handleSaved: vi.fn(),
    xfetch: vi.fn(() => Promise.resolve(new Response(JSON.stringify({ data: [] })))),
    notifications: { success: vi.fn(), danger: vi.fn() } as any,
    ...props,
  });

  return { start: page.getByLabelText('Start date'), end: page.getByLabelText('End date') };
}

const sprint = (startDate = '', endDate = '') =>
  ({ id: 's1', name: 'Sprint 1', goal: '', state: 'planned', startDate, endDate }) as any;

describe('SprintForm', () => {
  it('suggests an end two weeks after the start, following it', async () => {
    const { start, end } = setup();
    await expect.element(end).toHaveValue('');

    await start.fill('2027-03-01');
    await expect.element(end).toHaveValue('2027-03-15');

    await start.fill('2027-03-08');
    await expect.element(end).toHaveValue('2027-03-22');
  });

  it('suggests the length it is given, such as that of a cycle', async () => {
    const { start, end } = setup({ defaultDays: 42 });

    await start.fill('2027-03-01');
    await expect.element(end).toHaveValue('2027-04-12');
  });

  it('suggests the length of the previous sprint', async () => {
    const { start, end } = setup({ previous: sprint('2027-01-04', '2027-01-11') });

    await start.fill('2027-03-01');
    await expect.element(end).toHaveValue('2027-03-08');
  });

  it('keeps an end date that was typed', async () => {
    const { start, end } = setup();

    await end.fill('2027-05-01');
    await start.fill('2027-03-01');
    await expect.element(end).toHaveValue('2027-05-01');
  });

  it('keeps a saved end date', async () => {
    const { start, end } = setup({ sprint: sprint('2027-03-01', '2027-03-10') });

    await start.fill('2027-03-02');
    await expect.element(end).toHaveValue('2027-03-10');
  });

  it('suggests an end for a saved sprint only once its start is changed', async () => {
    const { start, end } = setup({ sprint: sprint('2027-03-01') });
    await expect.element(end).toHaveValue('');

    await start.fill('2027-03-02');
    await expect.element(end).toHaveValue('2027-03-16');
  });
});
