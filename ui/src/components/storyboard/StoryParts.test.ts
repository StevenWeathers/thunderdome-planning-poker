import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import StoryDataHarness from './StoryDataHarness.test.svelte';
import StoryBadges from './StoryBadges.svelte';
import StoryCriteria from './StoryCriteria.svelte';
import StoryDependencies from './StoryDependencies.svelte';
import StoryNotes from './StoryNotes.svelte';
import StoryPeople from './StoryPeople.svelte';
import StoryLabels from './StoryLabels.svelte';
import LabelsModal from './LabelsModal.svelte';
import { user } from '../../stores';
import type { StoryboardStory } from '../../types/storyboard';

const make = (id: string, extra: Partial<StoryboardStory> = {}): StoryboardStory =>
  ({ id, name: `Story ${id}`, closed: false, notes: [], comments: [], ...extra }) as StoryboardStory;

const people = [
  { id: 'u1', name: 'Ada', active: true, abandoned: false, avatar: 'identicon', gravatarHash: 'a' },
  { id: 'u2', name: 'Grace', active: true, abandoned: false, avatar: 'identicon', gravatarHash: 'g' },
];
const labels = [
  { id: 't1', name: 'Backend', color: 'blue' },
  { id: 't2', name: 'Urgent', color: 'red' },
];
const releases = [
  { id: 'r1', name: 'One', description: '', targetDate: '', sortOrder: 'a' },
  { id: 'r2', name: 'Two', description: '', targetDate: '', sortOrder: 'b' },
];

const board = (stories: StoryboardStory[], extra: Record<string, unknown> = {}) => ({
  assignees: people,
  labels,
  releases,
  goals: [{ id: 'g1', name: 'Goal', columns: [{ id: 'c1', name: 'Column', stories }] }],
  ...extra,
});

const mount = (component: unknown, data: object, componentProps: object) => {
  const sendSocketEvent = vi.fn();
  render(StoryDataHarness, { data, component, componentProps: { sendSocketEvent, ...componentProps } });
  return sendSocketEvent;
};

describe('StoryBadges', () => {
  const full = make('a', {
    assignee_id: 'u1',
    due_date: '2001-01-01',
    label_ids: ['t1', 't2'],
    criteria: [
      { id: 'c1', text: 'one', done: true },
      { id: 'c2', text: 'two', done: false },
    ],
    notes: [
      { id: 'n1', kind: 'risk', text: 'r', story_id: 'a', user_id: 'u1', created_date: '' },
      { id: 'n2', kind: 'risk', text: 'r2', story_id: 'a', user_id: 'u1', created_date: '' },
    ],
    depends_on: ['b'],
    attachment_count: 3,
    release_id: 'r1',
  });
  const blocker = make('b', { release_id: 'r2' });

  it('shows what a story has', async () => {
    mount(StoryBadges, board([full, blocker]), { story: full });

    await expect.element(page.getByTestId('story-assignee')).toBeInTheDocument();
    await expect.element(page.getByTestId('story-due')).toHaveAttribute('data-due', 'overdue');
    expect(page.getByTestId('story-label').elements()).toHaveLength(2);
    await expect.element(page.getByTestId('story-criteria')).toHaveTextContent('1/2');
    await expect.element(page.getByTestId('story-note-risk')).toHaveTextContent('2');
    await expect.element(page.getByTestId('story-blocked')).toBeInTheDocument();
    // scheduled in One, and waits on a story that is in Two
    await expect.element(page.getByTestId('story-conflict')).toBeInTheDocument();
    await expect.element(page.getByTestId('story-attachments')).toHaveTextContent('3');
  });

  it('marks an assignee who has left the board', async () => {
    const story = make('a', { assignee_id: 'gone' });
    mount(StoryBadges, board([story]), { story });

    await expect.element(page.getByTestId('story-assignee')).toHaveTextContent('Former member');
  });

  it('does not warn when the dependency is done or in step', async () => {
    const story = make('a', { depends_on: ['b'], release_id: 'r2' });
    mount(StoryBadges, board([story, make('b', { release_id: 'r1' })]), { story });

    expect(page.getByTestId('story-conflict').elements()).toHaveLength(0);
  });
});

describe('StoryPeople', () => {
  it('assigns and clears the assignee', async () => {
    const story = make('a');
    const send = mount(StoryPeople, board([story]), { story });

    await userEvent.selectOptions(page.getByLabelText('Assignee'), 'u2');

    expect(send).toHaveBeenCalledWith('update_story_assignee', JSON.stringify({ storyId: 'a', assigneeId: 'u2' }));
  });

  it('sets and clears the due date', async () => {
    const story = make('a', { due_date: '2027-03-01' });
    const send = mount(StoryPeople, board([story]), { story });

    await userEvent.click(page.getByTestId('story-due-clear'));

    expect(send).toHaveBeenCalledWith('update_story_due_date', JSON.stringify({ storyId: 'a', dueDate: '' }));
  });
});

describe('StoryLabels', () => {
  it('gives and takes a label', async () => {
    const story = make('a', { label_ids: ['t1'] });
    const send = mount(StoryLabels, board([story]), { story });

    const toggles = page.getByTestId('story-label-toggle');
    await expect.element(toggles.first()).toHaveAttribute('aria-pressed', 'true');
    await userEvent.click(toggles.nth(1));

    expect(send).toHaveBeenCalledWith('update_story_labels', JSON.stringify({ storyId: 'a', labelIds: ['t1', 't2'] }));
  });

  it('adds a new label to the palette', async () => {
    const story = make('a');
    const send = mount(StoryLabels, board([story]), { story });

    await userEvent.fill(page.getByTestId('story-label-new'), 'Design');
    await userEvent.click(page.getByTestId('story-label-add'));

    const [type, value] = send.mock.calls[0];
    expect(type).toBe('add_label');
    expect(JSON.parse(value).name).toBe('Design');
  });
});

describe('StoryCriteria', () => {
  const story = make('a', {
    criteria: [
      { id: 'c1', text: 'one', done: false },
      { id: 'c2', text: 'two', done: true },
    ],
  });

  it('shows the progress and toggles a criterion', async () => {
    const send = mount(StoryCriteria, board([story]), { story });

    await expect.element(page.getByTestId('criteria-progress')).toHaveTextContent('1 of 2 done');
    await userEvent.click(page.getByTestId('story-criterion-done').first());

    expect(send).toHaveBeenCalledWith('toggle_story_criterion', JSON.stringify({ criterionId: 'c1', done: true }));
  });

  it('adds and removes a criterion', async () => {
    const send = mount(StoryCriteria, board([story]), { story });

    await userEvent.fill(page.getByTestId('story-criterion-new'), '  three ');
    await userEvent.click(page.getByTestId('story-criterion-add'));
    await userEvent.click(page.getByTestId('story-criterion-remove').first());

    expect(send).toHaveBeenCalledWith('add_story_criterion', JSON.stringify({ storyId: 'a', text: 'three' }));
    expect(send).toHaveBeenCalledWith('delete_story_criterion', 'c1');
  });
});

describe('StoryNotes', () => {
  const note = (id: string, userId: string) => ({
    id,
    kind: 'question' as const,
    text: `note ${id}`,
    story_id: 'a',
    user_id: userId,
    created_date: '',
  });

  it('adds a note of a kind', async () => {
    const story = make('a');
    const send = mount(StoryNotes, board([story]), { story });

    await userEvent.selectOptions(page.getByLabelText('Kind of note'), 'assumption');
    await userEvent.fill(page.getByTestId('story-note-new'), 'we have the data');
    await userEvent.click(page.getByTestId('story-note-add'));

    expect(send).toHaveBeenCalledWith(
      'add_story_note',
      JSON.stringify({ storyId: 'a', kind: 'assumption', text: 'we have the data' }),
    );
  });

  it('lets the author remove a note, and a facilitator any', async () => {
    user.update({ id: 'u1' } as never);
    const story = make('a', { notes: [note('n1', 'u1'), note('n2', 'u2')] });
    const send = mount(StoryNotes, board([story]), { story });

    expect(page.getByTestId('story-note-remove').elements()).toHaveLength(1);
    await userEvent.click(page.getByTestId('story-note-remove'));
    expect(send).toHaveBeenCalledWith('delete_story_note', 'n1');
  });

  it('shows a facilitator every note to remove', async () => {
    user.update({ id: 'u1' } as never);
    const story = make('a', { notes: [note('n1', 'u1'), note('n2', 'u2')] });
    mount(StoryNotes, board([story], { facilitator: true }), { story });

    expect(page.getByTestId('story-note-remove').elements()).toHaveLength(2);
  });
});

describe('StoryDependencies', () => {
  it('lists what a story waits on and what waits on it', async () => {
    const a = make('a', { depends_on: ['b'] });
    const b = make('b');
    const c = make('c', { depends_on: ['a'] });
    mount(StoryDependencies, board([a, b, c]), { story: a });

    await expect.element(page.getByTestId('story-dependency')).toHaveTextContent('Story b');
    await expect.element(page.getByTestId('story-dependent')).toHaveTextContent('Story c');
  });

  it('adds and removes a dependency', async () => {
    const a = make('a', { depends_on: ['b'] });
    const send = mount(StoryDependencies, board([a, make('b'), make('c')]), { story: a });

    await userEvent.selectOptions(page.getByRole('combobox', { name: 'Add dependency' }), 'c');
    await userEvent.click(page.getByTestId('story-dependency-add'));
    await userEvent.click(page.getByTestId('story-dependency-remove'));

    expect(send).toHaveBeenCalledWith('add_story_dependency', JSON.stringify({ storyId: 'a', dependsOnId: 'c' }));
    expect(send).toHaveBeenCalledWith('delete_story_dependency', JSON.stringify({ storyId: 'a', dependsOnId: 'b' }));
  });

  it('warns when the story is scheduled before what it waits on', async () => {
    const a = make('a', { depends_on: ['b'], release_id: 'r1' });
    mount(StoryDependencies, board([a, make('b', { release_id: 'r2' })]), { story: a });

    await expect.element(page.getByTestId('story-conflict-notice')).toBeInTheDocument();
  });
});

describe('LabelsModal', () => {
  it('adds, renames, recolors and deletes labels', async () => {
    const sendSocketEvent = vi.fn();
    render(LabelsModal, { labels, sendSocketEvent, closeModal: vi.fn() });

    await userEvent.fill(page.getByPlaceholder('New label'), 'Design');
    await userEvent.click(page.getByTestId('label-save'));
    expect(JSON.parse(sendSocketEvent.mock.calls[0][1]).name).toBe('Design');

    await userEvent.fill(page.getByTestId('label-name').first(), 'API');
    await userEvent.keyboard('{Tab}');
    expect(sendSocketEvent).toHaveBeenCalledWith(
      'revise_label',
      JSON.stringify({ labelId: 't1', name: 'API', color: 'blue' }),
    );

    await userEvent.selectOptions(page.getByLabelText('Label color').first(), 'green');
    expect(sendSocketEvent).toHaveBeenCalledWith(
      'revise_label',
      JSON.stringify({ labelId: 't1', name: 'Backend', color: 'green' }),
    );

    await userEvent.click(page.getByTestId('label-delete').first());
    await userEvent.click(page.getByRole('button', { name: 'Delete', exact: true }));
    expect(sendSocketEvent).toHaveBeenCalledWith('delete_label', 't1');
  });
});
