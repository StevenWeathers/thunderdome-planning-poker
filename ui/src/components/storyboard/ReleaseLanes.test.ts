import { describe, expect, it, vi } from 'vitest';
import { page, userEvent } from 'vitest/browser';
import { render } from 'vitest-browser-svelte';

import ReleaseLanes from './ReleaseLanes.svelte';
import type { StoryboardGoal, StoryboardRelease, StoryboardStory } from '../../types/storyboard';

const story = (id: string, over: Partial<StoryboardStory> = {}): StoryboardStory => ({
  id,
  name: `Story ${id}`,
  content: '',
  color: 'gray',
  points: '',
  closed: false,
  link: '',
  status: 'todo',
  notes: [],
  sort_order: 'a',
  comments: [],
  release_id: null,
  ...over,
});

const column = (id: string, stories: StoryboardStory[]) => ({
  id,
  name: `Column ${id}`,
  sort_order: 'a',
  personas: [],
  stories,
});

const goals: StoryboardGoal[] = [
  {
    id: 'g1',
    name: 'Sign up',
    sort_order: 'a',
    personas: [],
    columns: [
      column('c1', [story('s1', { release_id: 'r1', points: '3' }), story('s2', { points: '2' })]),
      column('c2', [story('s3', { release_id: 'r1', points: '5', closed: true, status: 'done' })]),
    ],
  },
  {
    id: 'g2',
    name: 'Checkout',
    sort_order: 'b',
    personas: [],
    columns: [column('c3', [story('s4', { release_id: 'r2' }), story('s5', { release_id: 'gone' })])],
  },
] as StoryboardGoal[];

const releases: StoryboardRelease[] = [
  { id: 'r1', name: 'MVP', description: 'Prove the idea', targetDate: '2027-03-01', sortOrder: 'a0' },
  { id: 'r2', name: 'Later', description: '', targetDate: '', sortOrder: 'a1' },
];

const renderLanes = (over: object = {}) => {
  const sendSocketEvent = vi.fn();
  const manageReleases = vi.fn();
  render(ReleaseLanes, {
    goals,
    releases,
    scale: 1,
    sendSocketEvent,
    notifications: { success: vi.fn(), danger: vi.fn(), warning: vi.fn(), info: vi.fn() },
    colorLegend: [],
    users: [],
    manageReleases,
    ...over,
  });
  return { sendSocketEvent, manageReleases };
};

const lane = (name: string) => page.getByRole('region', { name });

describe('ReleaseLanes', () => {
  it('names the activity of a story between its goal and column', async () => {
    const [first, ...rest] = goals;
    const grouped = {
      ...first,
      activities: [{ id: 'a1', name: 'Join' }],
      columns: [{ ...first.columns[0], activity_id: 'a1' }, first.columns[1]],
    };
    renderLanes({ goals: [grouped, ...rest] });

    await expect.element(page.getByTitle('Sign up › Join › Column c1').first()).toBeInTheDocument();
    await expect.element(page.getByTitle('Sign up › Column c2').first()).toBeInTheDocument();
  });

  it('shows a lane for each release and one for the unscheduled stories', async () => {
    renderLanes();

    await expect.element(page.getByTestId('release-lane-name').nth(0)).toHaveTextContent('MVP');
    await expect.element(page.getByTestId('release-lane-name').nth(1)).toHaveTextContent('Later');
    await expect.element(page.getByTestId('release-lane-name').nth(2)).toHaveTextContent('Unscheduled');
    await expect.element(page.getByText('Prove the idea')).toBeVisible();
  });

  it('puts stories from across the goals in the lane of their release', async () => {
    renderLanes();

    // s1 and s3 are MVP, from two columns of one goal
    await expect.element(lane('MVP').getByText('Story s1')).toBeVisible();
    await expect.element(lane('MVP').getByText('Story s3')).toBeVisible();
    await expect.element(lane('Later').getByText('Story s4')).toBeVisible();
    expect(lane('MVP').getByText('Story s2').query()).toBeNull();
  });

  it('shows stories that have no release, or one that is gone, as unscheduled', async () => {
    renderLanes();

    await expect.element(lane('Unscheduled').getByText('Story s2')).toBeVisible();
    await expect.element(lane('Unscheduled').getByText('Story s5')).toBeVisible();
  });

  it('names the goal and column of each story', async () => {
    renderLanes();

    await expect.element(lane('Later').getByText('Checkout › Column c3')).toBeVisible();
  });

  it('adds up the points and counts the open and closed stories of each lane', async () => {
    renderLanes();
    const mvp = lane('MVP');

    await expect.element(mvp.getByTestId('rollup-points').first()).toHaveTextContent('8 pts');
    await expect.element(mvp.getByTestId('rollup-open').first()).toHaveTextContent('1 open');
    await expect.element(mvp.getByTestId('rollup-closed').first()).toHaveTextContent('1 closed');
    await expect.element(mvp.getByTestId('release-lane-count')).toHaveTextContent('2 stories');
  });

  it('breaks a lane down by goal', async () => {
    renderLanes();
    const breakdown = lane('Unscheduled').getByTestId('release-lane-goals');

    await expect.element(breakdown.getByText('Sign up')).toBeVisible();
    await expect.element(breakdown.getByText('Checkout')).toBeVisible();
  });

  it('opens the story form from a card', async () => {
    renderLanes();

    await userEvent.click(lane('MVP').getByText('Story s1'));

    await expect.element(page.getByLabelText('Story Status')).toBeVisible();
  });

  it('invites adding a release when there are none', async () => {
    const { manageReleases } = renderLanes({ releases: [] });

    await expect.element(page.getByTestId('release-lanes-empty')).toBeVisible();
    await userEvent.click(page.getByTestId('release-add-empty'));

    expect(manageReleases).toHaveBeenCalledOnce();
    // everything is waiting to be scheduled
    await expect.element(lane('Unscheduled').getByText('Story s1')).toBeVisible();
  });

  describe('scheduling by dropping a story into a lane', () => {
    const item = (id: string, releaseId: string | null) => ({
      id,
      story: story(id, { release_id: releaseId }),
      goal: goals[0],
      column: goals[0].columns[0],
    });
    const drop = (laneId: string, id: string, releaseId: string | null, trigger = 'droppedIntoZone') => {
      const zone = page
        .getByTestId('release-lane-dropzone')
        .elements()
        .find(el => el.getAttribute('data-laneid') === laneId)!;
      zone.dispatchEvent(
        new CustomEvent('finalize', {
          detail: { items: [item(id, releaseId)], info: { trigger, id, source: 'pointer' } },
        }),
      );
    };

    it('schedules a story into the release', async () => {
      const { sendSocketEvent } = renderLanes();

      drop('r2', 's2', null);

      expect(sendSocketEvent).toHaveBeenCalledWith(
        'assign_story_release',
        JSON.stringify({ storyId: 's2', releaseId: 'r2' }),
      );
    });

    it('unschedules a story dropped into the unscheduled lane', async () => {
      const { sendSocketEvent } = renderLanes();

      drop('unscheduled', 's1', 'r1');

      expect(sendSocketEvent).toHaveBeenCalledWith(
        'assign_story_release',
        JSON.stringify({ storyId: 's1', releaseId: '' }),
      );
    });

    it('does nothing for a story dropped back into its own lane', async () => {
      const { sendSocketEvent } = renderLanes();

      drop('r1', 's1', 'r1');

      expect(sendSocketEvent).not.toHaveBeenCalled();
      await expect.element(lane('MVP').getByText('Story s3')).toBeVisible();
    });

    it('does nothing in the lane a story was dragged out of', async () => {
      const { sendSocketEvent } = renderLanes();

      drop('r1', 's1', 'r1', 'droppedIntoAnother');

      expect(sendSocketEvent).not.toHaveBeenCalled();
    });
  });
});
