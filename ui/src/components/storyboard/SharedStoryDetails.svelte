<script lang="ts">
  import { Square, SquareCheckBig } from '@lucide/svelte';
  import Modal from '../global/Modal.svelte';
  import { itemLookupName } from '../workitem/itemLookups';
  import { formatDueDate, labelColorClass, useStoryData } from './storyData';
  import LL from '../../i18n/i18n-svelte';
  import type { StoryboardStory } from '../../types/storyboard';
  import type { ItemLookup } from '../../types/workitem';

  interface Props {
    story: StoryboardStory;
    closeModal: () => void;
  }

  let { story, closeModal }: Props = $props();

  const data = useStoryData();

  const status = $derived(
    story.status_name
      ? itemLookupName(
          { name: story.status_name, key: story.status_key, isGlobal: !!story.status_key } as ItemLookup,
          'statuses',
          $LL,
        )
      : story.status === 'done'
        ? $LL.workItemStatusDone()
        : story.status === 'in_progress'
          ? $LL.workItemStatusInProgress()
          : $LL.workItemStatusToDo(),
  );
  const release = $derived(data.releases().find(entry => entry.id === story.release_id));
  const labels = $derived(
    (story.label_ids ?? []).map(id => data.labels().find(label => label.id === id)).filter(label => label !== undefined),
  );
  const nameOf = (id: string) => data.storyMap().get(id)?.name || $LL.storyboardDependencyUnnamed();
  const waitsOn = $derived((story.depends_on ?? []).map(nameOf));
  const blocks = $derived(
    [...data.storyMap().values()]
      .filter(other => (other.depends_on ?? []).includes(story.id))
      .map(other => nameOf(other.id)),
  );

  const heading = 'mb-1 text-sm font-semibold text-gray-600 dark:text-gray-400';
</script>

<Modal {closeModal} ariaLabel={$LL.modalStoryboardStory()} widthClasses="md:w-2/3 max-w-3xl">
  <div class="space-y-4 pt-4 text-gray-800 dark:text-gray-200" data-testid="shared-story">
    <h2 class="break-words text-2xl font-semibold">{story.name}</h2>

    <dl class="flex flex-wrap gap-x-8 gap-y-3">
      <div>
        <dt class={heading}>{$LL.storyboardStoryStatus()}</dt>
        <dd data-testid="shared-story-status">{status}</dd>
      </div>
      {#if release}
        <div>
          <dt class={heading}>{$LL.storyboardStoryRelease()}</dt>
          <dd>{release.name}</dd>
        </div>
      {/if}
      {#if story.points}
        <div>
          <dt class={heading}>{$LL.storyboardStoryPoints()}</dt>
          <dd>{story.points}</dd>
        </div>
      {/if}
      {#if story.due_date}
        <div>
          <dt class={heading}>{$LL.storyboardDueDate()}</dt>
          <dd>{formatDueDate(story.due_date)}</dd>
        </div>
      {/if}
      {#if labels.length > 0}
        <div>
          <dt class={heading}>{$LL.storyboardLabels()}</dt>
          <dd class="flex flex-wrap gap-1">
            {#each labels as label (label.id)}
              <span class="rounded px-2 text-sm {labelColorClass(label.color)}">{label.name}</span>
            {/each}
          </dd>
        </div>
      {/if}
    </dl>

    {#if story.content}
      <div>
        <h3 class={heading}>{$LL.storyboardStoryDescription()}</h3>
        <!-- sanitized by the server before it is stored -->
        <div class="unreset break-words" data-testid="shared-story-description">{@html story.content}</div>
      </div>
    {/if}

    {#if (story.criteria ?? []).length > 0}
      <div>
        <h3 class={heading}>{$LL.storyboardCriteria()}</h3>
        <ul class="space-y-1" data-testid="shared-story-criteria">
          {#each story.criteria ?? [] as criterion (criterion.id)}
            <li class="flex items-start gap-2">
              {#if criterion.done}
                <SquareCheckBig class="mt-1 h-4 w-4 shrink-0 text-green-600 dark:text-green-400" aria-hidden="true" />
                <span class="sr-only">{$LL.workItemStatusDone()}:</span>
              {:else}
                <Square class="mt-1 h-4 w-4 shrink-0 text-gray-400" aria-hidden="true" />
                <span class="sr-only">{$LL.workItemStatusToDo()}:</span>
              {/if}
              <span class="break-words">{criterion.text}</span>
            </li>
          {/each}
        </ul>
      </div>
    {/if}

    {#each [{ title: $LL.storyboardSharedWaitsOn(), names: waitsOn }, { title: $LL.storyboardSharedBlocks(), names: blocks }] as group (group.title)}
      {#if group.names.length > 0}
        <div data-testid="shared-story-dependencies">
          <h3 class={heading}>{group.title}</h3>
          <ul class="list-disc ps-5">
            {#each group.names as name}
              <li class="break-words">{name}</li>
            {/each}
          </ul>
        </div>
      {/if}
    {/each}
  </div>
</Modal>
