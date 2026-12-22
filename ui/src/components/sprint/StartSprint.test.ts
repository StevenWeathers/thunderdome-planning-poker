import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import StartSprint from './StartSprint.svelte';

const sprint = (startDate = '', endDate = '') => ({ id: 's2', name: 'Sprint 2', startDate, endDate }) as any;

function setup(next = sprint(), previous?: any) {
  const onStart = vi.fn();
  render(StartSprint, { sprint: next, previous, toggleClose: vi.fn(), onStart });

  return async (startDate: string, endDate: string) => {
    await expect.element(page.getByLabelText('Start date')).toHaveValue(startDate);
    await expect.element(page.getByLabelText('End date')).toHaveValue(endDate);
    await userEvent.click(page.getByTestId('sprint-start-confirm'));
    expect(onStart).toHaveBeenCalledWith(startDate, endDate);
  };
}

describe('StartSprint', () => {
  beforeEach(() => {
    vi.useFakeTimers({ toFake: ['Date'] });
    vi.setSystemTime(new Date(2027, 2, 1, 12));
  });

  afterEach(() => {
    vi.useRealTimers();
  });

  it("suggests two weeks for a project's first sprint", async () => {
    await setup()('2027-03-01', '2027-03-15');
  });

  it('suggests the length it is given for a first sprint', async () => {
    const onStart = vi.fn();
    render(StartSprint, { sprint: sprint(), defaultDays: 42, toggleClose: vi.fn(), onStart });

    await expect.element(page.getByLabelText('End date')).toHaveValue('2027-04-12');
  });

  it('suggests the length of the previous sprint', async () => {
    // six weeks, across a change of clocks in much of the world
    await setup(sprint(), sprint('2026-03-02', '2026-04-13'))('2027-03-01', '2027-04-12');
  });

  it('counts from the start date a sprint already has', async () => {
    await setup(sprint('2027-04-05'), sprint('2027-01-04', '2027-01-11'))('2027-04-05', '2027-04-12');
  });

  it('moves the end date with the start date, until one is typed', async () => {
    setup();
    const start = page.getByLabelText('Start date');
    const end = page.getByLabelText('End date');

    await start.fill('2027-03-08');
    await expect.element(end).toHaveValue('2027-03-22');

    await end.fill('2027-03-31');
    await start.fill('2027-03-09');
    await expect.element(end).toHaveValue('2027-03-31');
  });

  it('keeps the dates a sprint already has', async () => {
    await setup(sprint('2027-04-05', '2027-04-30'), sprint('2027-01-04', '2027-01-11'))('2027-04-05', '2027-04-30');
  });
});
