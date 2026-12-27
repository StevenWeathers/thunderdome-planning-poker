<script lang="ts">
  import {
    CalendarDays,
    CircleHelp,
    Lightbulb,
    ListChecks,
    Lock,
    Paperclip,
    TriangleAlert,
    Waypoints,
  } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import UserAvatar from '../user/UserAvatar.svelte';
  import {
    criteriaProgress,
    dueState,
    formatDueDate,
    scheduleConflicts,
    labelColorClass,
    useStoryData,
    openDependencies,
  } from './storyData';
  import type { StoryboardStory, StoryboardStoryNoteKind } from '../../types/storyboard';

  interface Props {
    story: StoryboardStory;
  }

  let { story }: Props = $props();

  const data = useStoryData();

  const assignee = $derived(story.assignee_id ? data.assignees().find(user => user.id === story.assignee_id) : undefined);
  const labels = $derived(
    (story.label_ids ?? []).map(id => data.labels().find(label => label.id === id)).filter(label => label !== undefined),
  );
  const progress = $derived(criteriaProgress(story));
  const due = $derived(story.due_date ? dueState(story.due_date, story.closed) : null);
  const attachments = $derived(story.attachment_count ?? 0);

  // what the story waits on and what it is scheduled before, from the stories of the board
  const blockers = $derived(openDependencies(story, data.storyMap()));
  const conflicts = $derived(scheduleConflicts(story, data.storyMap(), data.releases()));

  const noteKinds: StoryboardStoryNoteKind[] = ['risk', 'question', 'dependency', 'assumption'];
  const noteCounts = $derived(
    noteKinds
      .map(kind => ({ kind, count: (story.notes ?? []).filter(note => note.kind === kind).length }))
      .filter(entry => entry.count > 0),
  );
  const noteLabel = (kind: StoryboardStoryNoteKind) =>
    ({
      risk: $LL.storyboardNoteRisk(),
      question: $LL.storyboardNoteQuestion(),
      dependency: $LL.storyboardNoteDependency(),
      assumption: $LL.storyboardNoteAssumption(),
    })[kind];

  const dueClasses = {
    overdue: 'bg-red-200 text-red-900 dark:bg-red-800 dark:text-red-100',
    soon: 'bg-yellow-200 text-yellow-900 dark:bg-yellow-700 dark:text-yellow-50',
    later: 'bg-gray-200 text-gray-800 dark:bg-gray-600 dark:text-gray-100',
    done: 'bg-gray-100 text-gray-500 dark:bg-gray-800 dark:text-gray-400 line-through',
  };

  const chip = 'inline-flex items-center gap-0.5 rounded px-1 text-xs leading-5 whitespace-nowrap';
</script>

<div class="mt-1 flex max-h-11 shrink-0 flex-wrap items-center gap-1 overflow-hidden" data-testid="story-badges">
  {#if assignee}
    <span
      title={$LL.storyboardAssignedTo({
        name: assignee.memberDisabled ? `${assignee.name} (${$LL.memberDisabled()})` : assignee.name,
      })}
      class={assignee.memberDisabled ? 'opacity-50 grayscale' : ''}
      data-testid="story-assignee"
    >
      <UserAvatar
        warriorId={assignee.id}
        userName={assignee.name}
        gravatarHash={assignee.gravatarHash ?? ''}
        avatar={assignee.avatar ?? ''}
        pictureUrl={assignee.pictureUrl ?? ''}
        width={20}
        class="rounded-full"
      />
    </span>
  {:else if story.assignee_id}
    <!-- someone who has left the storyboard and its project is still who the story is assigned to -->
    <span class={chip + ' bg-gray-200 text-gray-800 dark:bg-gray-600 dark:text-gray-100'} data-testid="story-assignee">
      {$LL.storyboardAssigneeUnknown()}
    </span>
  {/if}

  {#if story.due_date && due}
    <span
      class="{chip} {dueClasses[due]}"
      title={$LL.storyboardDue({ date: formatDueDate(story.due_date) })}
      data-testid="story-due"
      data-due={due}
    >
      <CalendarDays class="h-3 w-3" aria-hidden="true" />
      {formatDueDate(story.due_date)}
    </span>
  {/if}

  {#each labels.slice(0, 3) as label (label.id)}
    <span class="{chip} max-w-[5rem] truncate {labelColorClass(label.color)}" title={label.name} data-testid="story-label">
      {label.name}
    </span>
  {/each}
  {#if labels.length > 3}
    <span class="{chip} bg-gray-200 text-gray-800 dark:bg-gray-600 dark:text-gray-100" title={labels.slice(3).map(label => label.name).join(', ')}>
      +{labels.length - 3}
    </span>
  {/if}

  {#if progress.total > 0}
    <span
      class="{chip} {progress.done === progress.total
        ? 'bg-green-200 text-green-900 dark:bg-green-800 dark:text-green-100'
        : 'bg-gray-200 text-gray-800 dark:bg-gray-600 dark:text-gray-100'}"
      title={$LL.storyboardCriteriaProgress({ done: progress.done, total: progress.total })}
      data-testid="story-criteria"
    >
      <ListChecks class="h-3 w-3" aria-hidden="true" />
      {progress.done}/{progress.total}
    </span>
  {/if}

  {#each noteCounts as entry (entry.kind)}
    <span
      class="{chip} bg-gray-200 text-gray-800 dark:bg-gray-600 dark:text-gray-100"
      title={$LL.storyboardNoteKindCount({ kind: noteLabel(entry.kind), count: entry.count })}
      data-testid="story-note-{entry.kind}"
    >
      {#if entry.kind === 'risk'}
        <TriangleAlert class="h-3 w-3 text-red-600 dark:text-red-300" aria-hidden="true" />
      {:else if entry.kind === 'question'}
        <CircleHelp class="h-3 w-3 text-blue-600 dark:text-blue-300" aria-hidden="true" />
      {:else if entry.kind === 'dependency'}
        <Waypoints class="h-3 w-3 text-purple-600 dark:text-purple-300" aria-hidden="true" />
      {:else}
        <Lightbulb class="h-3 w-3 text-yellow-600 dark:text-yellow-300" aria-hidden="true" />
      {/if}
      {entry.count}
    </span>
  {/each}

  {#if blockers.length > 0}
    <span
      class="{chip} bg-orange-200 text-orange-900 dark:bg-orange-800 dark:text-orange-100"
      title={$LL.storyboardDependencyBlocked({ count: blockers.length, names: blockers.map(ref => ref.name || $LL.storyboardDependencyUnnamed()).join(', ') })}
      data-testid="story-blocked"
    >
      <Lock class="h-3 w-3" aria-hidden="true" />
      {blockers.length}
    </span>
  {/if}

  {#if conflicts.length > 0}
    <span
      class="{chip} bg-red-200 text-red-900 dark:bg-red-800 dark:text-red-100"
      title={$LL.storyboardDependencyConflict({ names: conflicts.map(entry => entry.name || $LL.storyboardDependencyUnnamed()).join(', ') })}
      data-testid="story-conflict"
    >
      <TriangleAlert class="h-3 w-3" aria-hidden="true" />
    </span>
  {/if}

  {#if attachments > 0}
    <span
      class="{chip} bg-gray-200 text-gray-800 dark:bg-gray-600 dark:text-gray-100"
      title={$LL.storyboardAttachmentCount({ count: attachments })}
      data-testid="story-attachments"
    >
      <Paperclip class="h-3 w-3" aria-hidden="true" />
      {attachments}
    </span>
  {/if}
</div>
