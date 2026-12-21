// what the activity log says of each event, as the name of the translation to use. The subject, the name of what it was
// done to, and for several stories their count, fill it in.
const groups: Record<string, string> = {
  add_goal: 'storyboardEventGoalAdded',
  revise_goal: 'storyboardEventGoalChanged',
  move_goal: 'storyboardEventGoalChanged',
  delete_goal: 'storyboardEventGoalDeleted',
  add_column: 'storyboardEventColumnAdded',
  revise_column: 'storyboardEventColumnChanged',
  move_column: 'storyboardEventColumnChanged',
  column_persona_add: 'storyboardEventColumnChanged',
  column_persona_remove: 'storyboardEventColumnChanged',
  delete_column: 'storyboardEventColumnDeleted',
  delete_columns: 'storyboardEventColumnDeleted',
  add_activity: 'storyboardEventActivitiesChanged',
  revise_activity: 'storyboardEventActivitiesChanged',
  delete_activity: 'storyboardEventActivitiesChanged',
  move_activity: 'storyboardEventActivitiesChanged',
  set_column_activity: 'storyboardEventActivitiesChanged',
  add_story: 'storyboardEventStoryAdded',
  move_story: 'storyboardEventStoryMoved',
  delete_story: 'storyboardEventStoryDeleted',
  delete_stories: 'storyboardEventStoryDeleted',
  archive_stories: 'storyboardEventStoryArchived',
  restore_stories: 'storyboardEventStoryRestored',
  create_share_link: 'storyboardEventShareLinkCreated',
  replace_share_link: 'storyboardEventShareLinkReplaced',
  delete_share_link: 'storyboardEventShareLinkRemoved',
  snapshot_created: 'storyboardEventSnapshotCreated',
  snapshot_restored: 'storyboardEventSnapshotRestored',
  stories_imported: 'storyboardEventStoriesImported',
  stories_copied_in: 'storyboardEventStoriesCopiedIn',
  stories_moved_in: 'storyboardEventStoriesMovedIn',
  stories_moved_out: 'storyboardEventStoriesMovedOut',
  add_release: 'storyboardEventReleasesChanged',
  revise_release: 'storyboardEventReleasesChanged',
  delete_release: 'storyboardEventReleasesChanged',
  move_release: 'storyboardEventReleasesChanged',
  assign_story_release: 'storyboardEventStoryChanged',
  revise_color_legend: 'storyboardEventSetupChanged',
  set_journey_enabled: 'storyboardEventSetupChanged',
  update_journey_cell: 'storyboardEventSetupChanged',
  edit_storyboard: 'storyboardEventSetupChanged',
  add_label: 'storyboardEventSetupChanged',
  revise_label: 'storyboardEventSetupChanged',
  delete_label: 'storyboardEventSetupChanged',
  add_persona: 'storyboardEventSetupChanged',
  update_persona: 'storyboardEventSetupChanged',
  delete_persona: 'storyboardEventSetupChanged',
  load_persona_template: 'storyboardEventSetupChanged',
};

/** the events that can reach several stories at once, the detail of which is how many */
const bulk = new Set(['delete_stories', 'bulk_update_stories', 'archive_stories', 'restore_stories', 'delete_columns']);

export type EventPhrase = { key: string; count: number };

export function eventPhrase(type: string, detail: string): EventPhrase {
  const count = bulk.has(type) && /^\d+$/.test(detail) ? Number(detail) : 1;

  // the edits of a story are all changes of it
  return { key: groups[type] ?? 'storyboardEventStoryChanged', count };
}

/** a short value that is part of what the edit did, shown beside it */
export function eventDetail(type: string, detail: string): string {
  return bulk.has(type) ? '' : detail;
}
