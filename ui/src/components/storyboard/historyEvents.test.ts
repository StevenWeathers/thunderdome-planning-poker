import { describe, expect, it } from 'vitest';

import { eventDetail, eventPhrase } from './historyEvents';

describe('eventPhrase', () => {
  it('names the phrase of an event', () => {
    expect(eventPhrase('add_goal', '').key).toBe('storyboardEventGoalAdded');
    expect(eventPhrase('move_story', '').key).toBe('storyboardEventStoryMoved');
    expect(eventPhrase('archive_stories', '').key).toBe('storyboardEventStoryArchived');
    expect(eventPhrase('snapshot_restored', '').key).toBe('storyboardEventSnapshotRestored');
    expect(eventPhrase('stories_imported', '').key).toBe('storyboardEventStoriesImported');
    expect(eventPhrase('stories_moved_out', '').key).toBe('storyboardEventStoriesMovedOut');
    expect(eventPhrase('stories_copied_in', '').key).toBe('storyboardEventStoriesCopiedIn');
  });

  it('calls any other change of a story a change', () => {
    expect(eventPhrase('update_story_color', 'red').key).toBe('storyboardEventStoryChanged');
    expect(eventPhrase('bulk_update_stories', '3').key).toBe('storyboardEventStoryChanged');
  });

  it('counts the stories of a bulk event from its detail', () => {
    expect(eventPhrase('delete_stories', '4').count).toBe(4);
    expect(eventPhrase('archive_stories', '').count).toBe(1);
    // a value that isn't a count is the value of an edit
    expect(eventPhrase('update_story_points', '3').count).toBe(1);
  });
});

describe('eventDetail', () => {
  it('shows the short value of an edit', () => {
    expect(eventDetail('update_story_points', '5')).toBe('5');
    expect(eventDetail('update_story_color', 'red')).toBe('red');
  });

  it('leaves out the count of a bulk event', () => {
    expect(eventDetail('delete_stories', '4')).toBe('');
  });
});
