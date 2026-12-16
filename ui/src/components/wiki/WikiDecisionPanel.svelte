<script lang="ts">
  import { untrack } from 'svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import WikiDecisionBadge from './WikiDecisionBadge.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { WIKI_DECISION_STATUSES } from '../../types/wiki';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WikiDecision, WikiDecisionRow, WikiDecisionStatus } from '../../types/wiki';

  // A page that is a decision record: its number and status, the record it replaces, and a banner on one that has been
  // replaced. Those who can write the page change the record, or make a plain page one.
  interface Props {
    /** the API of the page's decision record, such as .../wiki/pages/{id}/decision */
    path: string;
    /** the API of the wiki's decision log, which the record it replaces is chosen from */
    logPath: string;
    /** the address of the wiki, a page's is under it */
    basePath: string;
    pageId: string;
    decision: WikiDecision | null | undefined;
    canManage: boolean;
    xfetch: ApiClient;
    notifications: NotificationService;
    /** called once the record changed, for the page to be read again */
    onChange: () => void;
  }

  let { path, logPath, basePath, pageId, decision, canManage, xfetch, notifications, onChange }: Props = $props();

  let editing = $state(false);
  let status = $state<WikiDecisionStatus>('proposed');
  let decidedOn = $state('');
  let supersedes = $state('');
  let others = $state.raw<WikiDecisionRow[]>([]);
  let busy = $state(false);

  const statusName = (value: WikiDecisionStatus) =>
    ({
      proposed: $LL.wikiDecisionStatusProposed(),
      accepted: $LL.wikiDecisionStatusAccepted(),
      rejected: $LL.wikiDecisionStatusRejected(),
      deprecated: $LL.wikiDecisionStatusDeprecated(),
      superseded: $LL.wikiDecisionStatusSuperseded(),
    })[value];
  const day = (date: string) => new Date(`${date}T00:00:00`).toLocaleDateString();
  const label = (link: { number: number; title: string }) => `ADR-${link.number} ${link.title}`;
  const latest = $derived(decision?.supersededBy?.[0]);

  function open() {
    status = decision?.status ?? 'proposed';
    decidedOn = decision?.decidedOn ?? '';
    supersedes = decision?.supersedes?.pageId ?? '';
    editing = true;
    xfetch(logPath)
      .then(res => res.json())
      .then(result => (others = (result.data ?? []).filter((row: WikiDecisionRow) => row.pageId !== untrack(() => pageId))))
      // the record is still changed, only without choosing what it replaces
      .catch(() => {});
  }

  async function save() {
    busy = true;
    try {
      await xfetch(path, { method: 'PUT', body: { status, decidedOn, supersedesId: supersedes } });
      notifications.success($LL.wikiDecisionSaved());
      editing = false;
      onChange();
    } catch (error: any) {
      notifications.danger(error?.[1]?.status === 409 ? $LL.wikiDecisionNeedsApproval() : $LL.wikiDecisionError());
    } finally {
      busy = false;
    }
  }

  async function remove() {
    busy = true;
    try {
      await xfetch(path, { method: 'DELETE' });
      notifications.success($LL.wikiDecisionRemoved());
      editing = false;
      onChange();
    } catch {
      notifications.danger($LL.wikiDecisionError());
    } finally {
      busy = false;
    }
  }

  const linkClass = 'text-blue-600 hover:underline dark:text-sky-400';
  const labelClass = 'mb-1 block text-sm font-semibold';
</script>

{#if decision}
  {#if latest}
    <div
      class="mb-2 rounded-lg border border-amber-400 bg-amber-50 px-3 py-2 text-amber-900 dark:border-amber-600 dark:bg-amber-950 dark:text-amber-100"
      role="status"
      data-testid="wiki-decision-superseded"
    >
      {$LL.wikiDecisionSupersededBy()}
      <a class={linkClass} href="{basePath}/{latest.pageId}" data-testid="wiki-decision-superseded-link">{label(latest)}</a>
    </div>
  {/if}
  <div class="mb-2 flex flex-wrap items-center gap-2 text-sm" data-testid="wiki-decision">
    <span class="font-semibold dark:text-white" data-testid="wiki-decision-number">ADR-{decision.number}</span>
    <WikiDecisionBadge status={decision.status} />
    {#if decision.decidedOn}
      <span class="text-gray-600 dark:text-gray-400" data-testid="wiki-decision-date">{day(decision.decidedOn)}</span>
    {/if}
    {#if decision.supersedes}
      <span class="text-gray-600 dark:text-gray-400">
        {$LL.wikiDecisionSupersedes()}
        <a class={linkClass} href="{basePath}/{decision.supersedes.pageId}">{label(decision.supersedes)}</a>
      </span>
    {/if}
    {#if canManage && !editing}
      <button type="button" class={linkClass} onclick={open} data-testid="wiki-decision-edit">
        {$LL.wikiDecisionPanel()}
      </button>
    {/if}
  </div>
{:else if canManage && !editing}
  <div class="mb-2">
    <button type="button" class="text-sm {linkClass}" onclick={open} data-testid="wiki-decision-make">
      {$LL.wikiDecisionMake()}
    </button>
  </div>
{/if}

{#if editing}
  <form
    class="mb-3 grid gap-3 rounded-lg border border-gray-300 p-3 dark:border-gray-700 md:grid-cols-3"
    onsubmit={event => {
      event.preventDefault();
      save();
    }}
    data-testid="wiki-decision-form"
  >
    <div>
      <label class={labelClass} for="wikiDecisionStatus">{$LL.wikiDecisionStatus()}</label>
      <SelectInput id="wikiDecisionStatus" bind:value={status} data-testid="wiki-decision-status">
        {#each WIKI_DECISION_STATUSES as option (option)}
          <option value={option}>{statusName(option)}</option>
        {/each}
      </SelectInput>
    </div>
    <div>
      <label class={labelClass} for="wikiDecisionDate">{$LL.wikiDecisionDate()}</label>
      <TextInput id="wikiDecisionDate" type="date" bind:value={decidedOn} data-testid="wiki-decision-date-input" />
    </div>
    <div>
      <label class={labelClass} for="wikiDecisionSupersedes">{$LL.wikiDecisionSupersedes()}</label>
      <SelectInput id="wikiDecisionSupersedes" bind:value={supersedes} data-testid="wiki-decision-supersedes">
        <option value="">{$LL.wikiDecisionNoSupersedes()}</option>
        {#each others as other (other.pageId)}
          <option value={other.pageId}>{label(other)}</option>
        {/each}
      </SelectInput>
    </div>
    <div class="flex flex-wrap justify-end gap-2 md:col-span-3">
      {#if decision}
        <HollowButton onClick={remove} disabled={busy} testid="wiki-decision-remove">
          {$LL.wikiDecisionRemove()}
        </HollowButton>
      {/if}
      <HollowButton onClick={() => (editing = false)} testid="wiki-decision-cancel">{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" disabled={busy} testid="wiki-decision-save">{$LL.save()}</SolidButton>
    </div>
  </form>
{/if}
