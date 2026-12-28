<script lang="ts">
  import { Check, ChevronDown, Crown, Eye } from '@lucide/svelte';
  import UserAvatar from '../user/UserAvatar.svelte';
  import Watchers from './Watchers.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { Snippet } from 'svelte';
  import type { Watcher } from '../../types/user';
  import type { Participant } from '../../types/participant';

  interface Props {
    /** everyone who has joined, only those here now are shown */
    users?: Participant[];
    watchers?: Watcher[];
    facilitators?: string[];
    /** offers to make and remove facilitators */
    canManage?: boolean;
    onAddFacilitator?: (userId: string) => void;
    onRemoveFacilitator?: (userId: string) => void;
    /** marks the pictures of those who have finished what the session is waiting on */
    isDone?: (userId: string) => boolean;
    /** what each person is up to, at the end of their row */
    status?: Snippet<[Participant]>;
    /** under the list */
    footer?: Snippet;
  }

  let {
    users = [],
    watchers = [],
    facilitators = [],
    canManage = false,
    onAddFacilitator = () => {},
    onRemoveFacilitator = () => {},
    isDone = () => false,
    status,
    footer,
  }: Props = $props();

  // more than this and the rest are counted, so the bar keeps to one line
  const maxAvatars = 5;

  let open = $state(false);
  let trigger = $state<HTMLButtonElement>();

  const present = $derived(users.filter(u => u.active));

  function dismissable(node: HTMLElement) {
    const onClick = (event: MouseEvent) => {
      if (open && !node.contains(event.target as Node)) {
        open = false;
      }
    };
    const onKey = (event: KeyboardEvent) => {
      if (open && event.key === 'Escape') {
        open = false;
        trigger?.focus();
      }
    };

    document.addEventListener('click', onClick, true);
    node.addEventListener('keydown', onKey);

    return {
      destroy() {
        document.removeEventListener('click', onClick, true);
        node.removeEventListener('keydown', onKey);
      },
    };
  }
</script>

<div class="relative shrink-0" use:dismissable>
  <button
    bind:this={trigger}
    type="button"
    class="flex items-center gap-2 rounded-full py-0.5 pe-2 ps-1 text-gray-700 hover:bg-gray-200 dark:text-gray-200 dark:hover:bg-gray-700"
    onclick={() => (open = !open)}
    aria-expanded={open}
    aria-label={$LL.participantsCount({ count: present.length })}
    title={$LL.participants()}
    data-testid="participants-toggle"
  >
    <span class="isolate flex items-center -space-x-1.5 rtl:space-x-reverse" aria-hidden="true">
      {#each present.slice(0, maxAvatars) as person (person.id)}
        <span class="relative inline-block">
          <UserAvatar
            warriorId={person.id}
            avatar={person.avatar}
            gravatarHash={person.gravatarHash}
            pictureUrl={person.pictureUrl}
            userName={person.name}
            width={32}
            class="h-8 w-8 overflow-hidden rounded-full bg-gray-300 ring-2 ring-gray-100 dark:bg-gray-600 dark:ring-gray-800"
          />
          {#if isDone(person.id)}
            <span
              class="absolute -bottom-0.5 -end-0.5 z-10 flex h-3.5 w-3.5 items-center justify-center rounded-full bg-green-700 text-white dark:bg-lime-400 dark:text-gray-900"
              data-testid="participant-done"
            >
              <Check class="h-2.5 w-2.5" />
            </span>
          {/if}
        </span>
      {/each}
    </span>
    {#if present.length > maxAvatars}
      <span class="text-sm font-semibold" aria-hidden="true">+{present.length - maxAvatars}</span>
    {/if}
    {#if watchers.length}
      <span class="flex items-center gap-1 text-sm text-gray-500 dark:text-gray-400" aria-hidden="true">
        <Eye class="h-4 w-4" />{watchers.length}
      </span>
    {/if}
    <ChevronDown class="h-4 w-4 {open ? 'rotate-180' : ''}" aria-hidden="true" />
  </button>

  {#if open}
    <div
      class="absolute end-0 z-20 mt-2 flex max-h-[70vh] w-80 max-w-[calc(100vw-3rem)] flex-col rounded-lg border border-gray-200 bg-white p-3 text-start shadow-xl dark:border-gray-600 dark:bg-gray-700"
      data-testid="participants"
    >
      <h2 class="mb-2 text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">
        {$LL.participants()} ({present.length})
      </h2>
      <div class="min-h-0 overflow-y-auto">
      <ul class="divide-y divide-gray-200 dark:divide-gray-600">
        {#each present as person (person.id)}
          {@const facilitates = facilitators.includes(person.id)}
          <li class="flex items-center gap-3 py-2" data-testid="participant" data-username={person.name}>
            <UserAvatar
              warriorId={person.id}
              avatar={person.avatar}
              gravatarHash={person.gravatarHash}
              pictureUrl={person.pictureUrl}
              userName={person.name}
              width={32}
              class="h-8 w-8 shrink-0 overflow-hidden rounded-full bg-gray-200 dark:bg-gray-600"
            />
            <div class="min-w-0 grow">
              <div class="truncate font-bold leading-tight text-gray-800 dark:text-white" title={person.name}>
                {person.name}
              </div>
              <div class="flex flex-wrap items-center gap-x-3 text-sm">
                {#if facilitates}
                  <span class="inline-flex items-center gap-1 text-indigo-600 dark:text-violet-300">
                    <Crown class="h-3.5 w-3.5" aria-hidden="true" />{$LL.facilitator()}
                  </span>
                {/if}
                {#if canManage}
                  {#if facilitates}
                    <button
                      type="button"
                      class="text-red-600 hover:underline dark:text-red-400"
                      onclick={() => onRemoveFacilitator(person.id)}>{$LL.remove()}</button
                    >
                  {:else}
                    <button
                      type="button"
                      class="text-blue-600 hover:underline dark:text-sky-400"
                      onclick={() => onAddFacilitator(person.id)}>{$LL.makeFacilitator()}</button
                    >
                  {/if}
                {/if}
              </div>
            </div>
            {@render status?.(person)}
          </li>
        {/each}
      </ul>
      <Watchers {watchers} class="mt-3 border-t border-gray-200 pt-3 dark:border-gray-600" />
      </div>
      {#if footer}
        <div class="mt-3 border-t border-gray-200 pt-3 dark:border-gray-600">
          {@render footer()}
        </div>
      {/if}
    </div>
  {/if}
</div>
