import { describe, expect, it, vi } from 'vitest';
import { render } from 'vitest-browser-svelte';
import { page, userEvent } from 'vitest/browser';
import CompleteSprint from './CompleteSprint.svelte';

const status = (id: string, key: string, notDelivered: boolean, hidden = false) => ({
  id,
  key,
  name: key,
  category: 'done',
  notDelivered,
  isGlobal: false,
  hidden,
});

const statuses = [
  status('done', 'done', false),
  status('canceled', 'canceled', true),
  status('wont-do', 'wont-do', true),
  status('old', 'old', true, true),
];

const open = (offered: object[] = statuses, dropByDefault = false, extra: object = {}) => {
  const onComplete = vi.fn();
  const xfetch = vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data: { subItems: 3 } }) }));
  render(CompleteSprint, {
    props: {
      xfetch,
      projectPrefix: '/api/projects/p1',
      sprint: { id: 's1', name: 'Sprint 1', progress: { toDo: 2, inProgress: 0, done: 1 } },
      targets: [],
      statuses: offered,
      dropByDefault,
      toggleClose: vi.fn(),
      onComplete,
      ...extra,
    } as any,
  });
  return { onComplete, xfetch };
};

describe('CompleteSprint', () => {
  it("drops unfinished work as Won't Do unless told otherwise", async () => {
    const { onComplete, xfetch } = open();

    await userEvent.click(page.getByRole('radio', { name: 'Drop them as' }));
    await expect.element(page.getByTestId('sprint-drop-sub-items')).toHaveTextContent('3 unfinished sub-items');
    await userEvent.click(page.getByTestId('sprint-complete-confirm'));

    expect(xfetch).toHaveBeenCalledWith('/api/projects/p1/sprints/s1/drop-preview');
    expect(onComplete).toHaveBeenCalledWith({ unfinished: 'drop', targetSprintId: '', statusId: 'wont-do' });
  });

  it('has nowhere unplanned to send work without a backlog, and picks nothing itself', async () => {
    const { onComplete } = open(statuses, false, { backlogged: false });

    expect(page.getByRole('radio', { name: 'Back to the backlog' }).query()).toBeNull();
    await expect.element(page.getByTestId('sprint-complete-confirm')).toBeDisabled();

    await userEvent.click(page.getByRole('radio', { name: 'Drop them as' }));
    await userEvent.click(page.getByTestId('sprint-complete-confirm'));

    expect(onComplete).toHaveBeenCalledWith(expect.objectContaining({ unfinished: 'drop' }));
  });

  it('can still be completed without a backlog when there is nowhere to move or drop to', async () => {
    const { onComplete } = open([], false, { backlogged: false });

    await userEvent.click(page.getByRole('radio', { name: 'Take them out of the sprint' }));
    await userEvent.click(page.getByTestId('sprint-complete-confirm'));

    expect(onComplete).toHaveBeenCalledWith({ unfinished: 'backlog', targetSprintId: '' });
  });

  it('starts on dropping when asked to', async () => {
    const { onComplete } = open(statuses, true);

    await userEvent.click(page.getByTestId('sprint-complete-confirm'));

    expect(onComplete).toHaveBeenCalledWith({ unfinished: 'drop', targetSprintId: '', statusId: 'wont-do' });
  });

  it('drops into the status picked, offering only those in use that do not deliver', async () => {
    const { onComplete } = open();
    const select = page.getByRole('combobox', { name: 'Status for dropped items' });

    expect(select.getByRole('option').elements()).toHaveLength(2);
    await userEvent.selectOptions(select, 'canceled');
    await userEvent.click(page.getByRole('radio', { name: 'Drop them as' }));
    await userEvent.click(page.getByTestId('sprint-complete-confirm'));

    expect(onComplete).toHaveBeenCalledWith({ unfinished: 'drop', targetSprintId: '', statusId: 'canceled' });
  });

  it('does not offer dropping without a status that does not deliver', async () => {
    const { onComplete, xfetch } = open([status('done', 'done', false)]);

    expect(page.getByRole('radio', { name: 'Drop them as' }).query()).toBeNull();
    await userEvent.click(page.getByTestId('sprint-complete-confirm'));

    expect(onComplete).toHaveBeenCalledWith({ unfinished: 'backlog', targetSprintId: '' });
  });

  it('drops unfinished bets unless one is extended into a sprint of the same team', async () => {
    const onComplete = vi.fn();
    const bets = [
      { id: 'b1', itemKey: 'PIT-1', title: 'Search' },
      { id: 'b2', itemKey: 'PIT-2', title: 'Imports' },
    ];
    render(CompleteSprint, {
      props: {
        xfetch: vi.fn(() => Promise.resolve({ json: () => Promise.resolve({ data: { subItems: 0, bets } }) })),
        projectPrefix: '/api/projects/p1',
        sprint: { id: 's1', name: 'Cycle 1', teamId: 'red', progress: { toDo: 2, inProgress: 0, done: 0 } },
        targets: [
          { id: 's2', name: 'Cycle 2', teamId: 'red' },
          { id: 's3', name: 'Theirs', teamId: 'blue' },
        ],
        statuses,
        toggleClose: vi.fn(),
        onComplete,
      } as any,
    });
    const choice = page.getByRole('combobox', { name: 'PIT-2' });

    await expect.element(choice).toHaveValue('');
    expect(choice.getByRole('option').elements()).toHaveLength(2);
    await userEvent.selectOptions(choice, 's2');
    await userEvent.click(page.getByTestId('sprint-complete-confirm'));

    expect(onComplete).toHaveBeenCalledWith({
      unfinished: 'move',
      targetSprintId: 's2',
      extend: [{ itemId: 'b2', targetSprintId: 's2' }],
    });
  });
});
