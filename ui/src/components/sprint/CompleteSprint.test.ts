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

const open = (offered: object[] = statuses, dropByDefault = false) => {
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

    expect(xfetch).not.toHaveBeenCalled();
    expect(onComplete).toHaveBeenCalledWith({ unfinished: 'backlog', targetSprintId: '' });
  });
});
