<script lang="ts">
  import { onMount } from 'svelte';
  import { X } from '@lucide/svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { diagramProjectId } from './diagramScope';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { DiagramApproval, DiagramApprover } from '../../types/diagram';

  // The sign-off of one published version: who was asked, what each decided and the asking and deciding.
  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of what owns the diagrams */
    apiPrefix: string;
    /** the version's API */
    path: string;
    userId: string;
    /** those who can change the diagram ask others */
    canAsk: boolean;
    /** only they can remove one who has decided */
    isAdmin: boolean;
    /** after who was asked or what they decided changed */
    onChange: () => void;
  }

  let { xfetch, notifications, apiPrefix, path, userId, canAsk, isAdmin, onChange }: Props = $props();

  let approval = $state.raw<DiagramApproval | null>(null);
  let people = $state.raw<{ id: string; name: string }[]>([]);
  let chosen = $state('');
  let deciding = $state<'approved' | 'changes_requested' | null>(null);
  let note = $state('');
  let busy = $state(false);

  const approvers = $derived(approval?.approvers ?? null);
  // no more than those there are to give it
  const needed = $derived(Math.min(approval?.min ?? 0, approvers?.length ?? 0));
  const me = $derived(approvers?.find(approver => approver.userId === userId));
  // one can't ask themselves, nor one already asked who has decided
  const askable = $derived(
    people.filter(person => person.id !== userId && !approvers?.some(a => a.userId === person.id && !a.decision)),
  );
  const decisionLabel = (decision: DiagramApprover['decision']) =>
    decision === 'approved'
      ? $LL.wikiApprovalDecisionApproved()
      : decision === 'changes_requested'
        ? $LL.wikiApprovalDecisionChanges()
        : $LL.wikiApprovalNoDecision();

  const failed = (error: any) =>
    notifications.danger($LL.wikiApprovalError({ code: String(error?.[1]?.status ?? '') }));

  const load = () =>
    xfetch(`${path}/approvals`)
      .then(res => res.json())
      .then(result => (approval = result.data))
      .catch(failed);

  function change(url: string, config: Parameters<ApiClient>[1], done: () => void = () => {}) {
    busy = true;
    xfetch(url, config)
      .then(() => {
        done();
        return load();
      })
      .then(onChange)
      .catch(failed)
      .finally(() => (busy = false));
  }

  const setRule = (min: number) => change(`${path}/approval-rule`, { method: 'PUT', body: { min } });

  function ask(event: SubmitEvent) {
    event.preventDefault();
    if (!chosen) return;
    change(`${path}/approvals`, { body: { userIds: [chosen] } }, () => (chosen = ''));
  }

  function decide(event: SubmitEvent) {
    event.preventDefault();
    change(`${path}/decision`, { method: 'PUT', body: { decision: deciding, note: note.trim() } }, () => {
      deciding = null;
      note = '';
      notifications.success($LL.wikiApprovalDecided());
    });
  }

  onMount(() => {
    void load();
    if (canAsk) {
      xfetch(
        diagramProjectId(apiPrefix) ? `${apiPrefix}/assignable-users` : `${path.split('/versions/')[0]}/mentionable`,
      )
        .then(res => res.json())
        .then(result => (people = (result.data ?? []).map((p: any) => ({ id: p.id, name: p.name }))))
        .catch(failed);
    }
  });
</script>

<section class="rounded border border-gray-300 p-3 text-sm dark:border-gray-600" data-testid="diagram-signoff">
  {#if approvers}
    {#if !approvers.length}
      <p>{$LL.diagramSignOffNone()}</p>
    {/if}
    {#if approvers.length}
      <div class="mb-3 flex flex-wrap items-center gap-2" data-testid="diagram-approval-rule">
        <span class="font-semibold">{$LL.wikiApprovalRule()}</span>
        {#if canAsk}
          <select
            class="rounded border border-gray-300 bg-white p-1 pe-8 text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white"
            aria-label={$LL.wikiApprovalRule()}
            value={needed ? 'min' : 'all'}
            disabled={busy}
            onchange={event => setRule(event.currentTarget.value === 'min' ? 1 : 0)}
          >
            <option value="all">{$LL.wikiApprovalRuleAll()}</option>
            <option value="min">{$LL.wikiApprovalRuleMin()}</option>
          </select>
          {#if needed}
            <input
              type="number"
              class="w-20 rounded border border-gray-300 bg-white p-1 text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white"
              aria-label={$LL.wikiApprovalMin()}
              min="1"
              max={approvers.length}
              value={needed}
              disabled={busy}
              onchange={event => {
                const min = Math.trunc(Number(event.currentTarget.value));
                if (min >= 1 && min <= approvers.length) setRule(min);
                else event.currentTarget.value = String(needed);
              }}
            />
          {/if}
        {:else}
          <span>{needed ? `${$LL.wikiApprovalMin()}: ${needed}` : $LL.wikiApprovalRuleAll()}</span>
        {/if}
      </div>
    {/if}
    <ul class="space-y-2" aria-label={$LL.wikiApprovalReviewers()}>
      {#each approvers as approver (approver.userId)}
        <li data-testid="diagram-approver">
          <div class="flex flex-wrap items-center gap-2">
            <span class="font-medium">{approver.name}</span>
            <span class="text-gray-600 dark:text-gray-400">{decisionLabel(approver.decision)}</span>
            {#if canAsk && (isAdmin || !approver.decision)}
              <button
                type="button"
                class="ms-auto text-gray-500 hover:text-red-600 dark:text-gray-400 dark:hover:text-red-400"
                aria-label={$LL.diagramSignOffRemove({ name: approver.name })}
                disabled={busy}
                onclick={() => change(`${path}/approvals/${approver.userId}`, { method: 'DELETE' })}
              >
                <X class="h-4 w-4" aria-hidden="true" />
              </button>
            {/if}
          </div>
          {#if approver.note}
            <p class="whitespace-pre-wrap break-words text-gray-600 dark:text-gray-400" dir="auto">{approver.note}</p>
          {/if}
        </li>
      {/each}
    </ul>

    {#if me && !deciding}
      <div class="mt-3 flex flex-wrap gap-2">
        <SolidButton onClick={() => (deciding = 'approved')} testid="diagram-approve">
          {$LL.wikiApprovalApprove()}
        </SolidButton>
        <HollowButton onClick={() => (deciding = 'changes_requested')} testid="diagram-request-changes">
          {$LL.wikiApprovalRequestChanges()}
        </HollowButton>
      </div>
    {/if}
    {#if deciding}
      <form class="mt-3 space-y-2" onsubmit={decide}>
        <label class="block">
          <span class="mb-1 block font-semibold">
            {deciding === 'approved' ? $LL.wikiApprovalApprove() : $LL.wikiApprovalRequestChanges()}:
            {$LL.wikiApprovalComment()}
          </span>
          <textarea
            class="w-full rounded border border-gray-300 bg-white p-2 text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white"
            rows="3"
            maxlength="2000"
            bind:value={note}
            required={deciding === 'changes_requested'}
            data-testid="diagram-decision-note"
          ></textarea>
        </label>
        {#if deciding === 'changes_requested'}
          <p class="text-gray-600 dark:text-gray-400">{$LL.wikiApprovalCommentRequired()}</p>
        {/if}
        <div class="flex gap-2">
          <HollowButton onClick={() => ((deciding = null), (note = ''))}>{$LL.cancel()}</HollowButton>
          <SolidButton type="submit" disabled={busy} testid="diagram-decision-submit">
            {$LL.wikiApprovalSubmit()}
          </SolidButton>
        </div>
      </form>
    {/if}

    {#if canAsk}
      <form class="mt-3 flex flex-wrap gap-2" onsubmit={ask}>
        <select
          class="min-w-0 flex-1 rounded border border-gray-300 bg-white p-2 text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white"
          aria-label={$LL.diagramSignOffPerson()}
          bind:value={chosen}
          data-testid="diagram-approver-choose"
        >
          <option value="">{$LL.diagramSignOffPerson()}</option>
          {#each askable as person (person.id)}
            <option value={person.id}>{person.name}</option>
          {/each}
        </select>
        <HollowButton type="submit" disabled={busy || !chosen} testid="diagram-approver-ask">
          {$LL.diagramSignOffAsk()}
        </HollowButton>
      </form>
    {/if}
  {/if}
</section>
