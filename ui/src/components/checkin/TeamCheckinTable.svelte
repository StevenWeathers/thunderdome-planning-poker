<script lang="ts">
  import { ChevronDown, ChevronUp } from '@lucide/svelte';
  import type { Snippet } from 'svelte';

  import UserAvatar from '../user/UserAvatar.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { isBlocked, needsDiscussion } from './checkinStatus';
  import { plainText } from './parkingLotView';

  import type { TeamUser, TeamCheckin as BaseTeamCheckin } from '../../types/team';

  interface TeamCheckin extends Omit<BaseTeamCheckin, 'user'> {
    user: TeamUser;
  }

  interface Props {
    checkins: TeamCheckin[];
    /** the check-in a link points to, which starts expanded */
    linkedCheckinId?: string;
    /** the whole of a check-in, shown under its row */
    card: Snippet<[TeamCheckin]>;
  }

  let { checkins, linkedCheckinId = '', card }: Props = $props();

  let expanded = $state<Record<string, boolean>>({});
  let showQuiet = $state(false);

  // what is to be discussed comes first, then missed goals. The rest has nothing to raise.
  const raised = $derived([
    ...checkins.filter(needsDiscussion),
    ...checkins.filter(checkin => !needsDiscussion(checkin) && !checkin.goalsMet),
  ]);
  const quiet = $derived(checkins.filter(checkin => !needsDiscussion(checkin) && checkin.goalsMet));
  const rows = $derived(showQuiet ? [...raised, ...quiet] : raised);

  // before the rows are drawn, as the linked check-in is forgotten once it has been
  $effect.pre(() => {
    if (checkins.some(checkin => checkin.id === linkedCheckinId)) {
      expanded[linkedCheckinId] = true;
      if (quiet.some(checkin => checkin.id === linkedCheckinId)) {
        showQuiet = true;
      }
    }
  });

  const blockerKeys = (checkin: TeamCheckin) =>
    (checkin.workItems ?? []).filter(entry => entry.field === 'blockers').map(entry => entry.item.itemKey);

  const badge = 'whitespace-nowrap rounded-full bg-red-50 px-2 py-0.5 text-xs font-semibold text-red-700 dark:bg-red-900/20 dark:text-red-300';
  const cell = 'px-3 py-2 align-top max-md:block max-md:py-1';
  const label = 'me-1 text-xs font-semibold uppercase text-slate-500 dark:text-slate-400 md:hidden';
</script>

{#snippet row(checkin: TeamCheckin)}
  <tbody
    class="border-t border-slate-200 focus:outline focus:outline-2 focus:outline-indigo-500 dark:border-slate-700 dark:focus:outline-yellow-400 max-md:block"
    tabindex="-1"
    data-checkin-stop
    data-testid="checkin-row"
  >
    <tr class="max-md:block">
      <th scope="row" class="{cell} text-start font-semibold">
        <button
          type="button"
          class="flex items-center gap-2 text-start text-slate-900 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:text-white"
          aria-expanded={expanded[checkin.id] ?? false}
          data-checkin-toggle
          onclick={() => (expanded[checkin.id] = !expanded[checkin.id])}
        >
          {#if expanded[checkin.id]}
            <ChevronUp class="h-4 w-4 shrink-0" aria-hidden="true" />
          {:else}
            <ChevronDown class="h-4 w-4 shrink-0" aria-hidden="true" />
          {/if}
          <UserAvatar
            warriorId={checkin.user.id}
            avatar={checkin.user.avatar}
            gravatarHash={checkin.user.gravatarHash}
            pictureUrl={checkin.user.pictureUrl || ''}
            userName={checkin.user.name}
            width={24}
            class="h-6 w-6 shrink-0 rounded-full"
          />
          <span dir="auto">{checkin.user.name}</span>
        </button>
      </th>
      <td class={cell}>
        <span class="flex flex-wrap gap-1">
          {#if isBlocked(checkin)}<span class={badge}>{$LL.blocked()}</span>{/if}
          {#if !checkin.goalsMet}<span class={badge}>{$LL.goalsNotMet()}</span>{/if}
        </span>
      </td>
      <td class={cell}>
        {#if isBlocked(checkin)}
          <span class={label}>{$LL.blockers()}</span>
          <span class="line-clamp-2 max-md:inline" dir="auto">
            {#each blockerKeys(checkin) as key (key)}
              <span class="me-1 font-mono font-semibold" dir="ltr">{key}</span>
            {/each}
            {plainText(checkin.blockers)}
          </span>
        {/if}
      </td>
      <td class={cell}>
        {#if checkin.discuss !== ''}
          <span class={label}>{$LL.discuss()}</span>
          <span class="line-clamp-2 max-md:inline" dir="auto">{plainText(checkin.discuss)}</span>
        {/if}
      </td>
      <td class="{cell} md:text-end">
        <span class={label}>{$LL.comments()}</span>
        <span data-testid="checkin-row-comments">{checkin.comments.length}</span>
      </td>
    </tr>
    {#if expanded[checkin.id]}
      <tr class="max-md:block">
        <td colspan="5" class="p-2 max-md:block">
          {@render card(checkin)}
        </td>
      </tr>
    {/if}
  </tbody>
{/snippet}

<div
  class="w-full overflow-hidden rounded-2xl border border-slate-200 bg-white shadow-sm dark:border-slate-700 dark:bg-gray-800"
  data-checkin-lane
>
  <table class="w-full table-fixed text-sm text-slate-700 dark:text-slate-200 max-md:block">
    <thead class="max-md:sr-only">
      <tr class="text-xs uppercase tracking-wide text-slate-500 dark:text-slate-400">
        <th scope="col" class="w-1/5 px-3 py-2 text-start">{$LL.name()}</th>
        <th scope="col" class="w-1/6 px-3 py-2 text-start">{$LL.checkinStatusColumn()}</th>
        <th scope="col" class="px-3 py-2 text-start">{$LL.blockers()}</th>
        <th scope="col" class="px-3 py-2 text-start">{$LL.discuss()}</th>
        <th scope="col" class="w-28 px-3 py-2 text-end">{$LL.comments()}</th>
      </tr>
    </thead>
    {#each rows as checkin (checkin.id)}
      {@render row(checkin)}
    {/each}
    {#if quiet.length > 0}
      <tbody
        class="border-t border-slate-200 focus:outline focus:outline-2 focus:outline-indigo-500 dark:border-slate-700 dark:focus:outline-yellow-400 max-md:block"
        tabindex="-1"
        data-checkin-stop
      >
        <tr class="max-md:block">
          <td colspan="5" class="px-3 py-2 max-md:block">
            <button
              type="button"
              class="w-full truncate text-start text-slate-600 hover:underline focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:text-slate-300"
              aria-expanded={showQuiet}
              data-checkin-toggle
              data-testid="checkin-quiet"
              onclick={() => (showQuiet = !showQuiet)}
            >
              <span class="font-semibold">{$LL.checkinNothingToRaise({ count: quiet.length })}</span>
              <span dir="auto">{quiet.map(checkin => checkin.user.name).join(', ')}</span>
            </button>
          </td>
        </tr>
      </tbody>
    {/if}
  </table>
</div>
