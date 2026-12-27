<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import WikiApprovalBadge from './WikiApprovalBadge.svelte';
  import WikiApprovalSettings from './WikiApprovalSettings.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WikiApproval, WikiApprovalDecisionKind } from '../../types/wiki';

  // The sign-off of one page: who is asked, where it stands, what each decided and the history of it.
  interface Props {
    /** the page's approval API */
    path: string;
    /** the API of those who can open the wiki, who may be asked */
    peoplePath: string;
    /** the version of the page being read, which a decision is made on, a requirement's own when left out */
    version?: number;
    /** what a change of tells the sign-off to be read again, the version when left out */
    refreshOn?: unknown;
    /** what is signed off, which the wording follows */
    kind?: 'page' | 'requirement';
    userId: string;
    /** those who can change the page choose reviewers and ask them */
    canManage: boolean;
    /** those who choose the reviewers and the rule, which for a page is its owner and admins. As canManage when left out. */
    canSetup?: boolean;
    /** false for one who may ask for changes but not approve, as the owner of a page who isn't an admin */
    canApprove?: boolean;
    xfetch: ApiClient;
    notifications: NotificationService;
    /** called when the status of the sign-off may have changed */
    onChange: () => void;
    /** called when the page was saved by someone since it was read */
    onStale: () => void;
  }

  let { path, peoplePath, version, refreshOn, kind = 'page', userId, canManage, canSetup, canApprove = true, xfetch, notifications, onChange, onStale }: Props = $props();

  let approval = $state<WikiApproval | null>(null);
  let managing = $state(false);
  let deciding = $state<WikiApprovalDecisionKind | null>(null);
  let comment = $state('');
  let busy = $state(false);

  const settable = $derived(canSetup ?? canManage);
  const readVersion = $derived(version ?? approval?.version ?? 1);
  const me = $derived(approval?.reviewers.find(reviewer => reviewer.userId === userId));
  // asked, and not decided on this version of the page yet
  const canDecide = $derived(!!me && !!approval?.requested && (!me.decision || me.stale));
  const decisionLabel = (decision: WikiApprovalDecisionKind) =>
    decision === 'approved' ? $LL.wikiApprovalDecisionApproved() : $LL.wikiApprovalDecisionChanges();

  function load() {
    return xfetch(path)
      .then(res => res.json())
      .then(result => {
        const before = approval;
        approval = result.data;
        if (before && (before.status !== approval?.status || before.changed !== approval?.changed)) {
          onChange();
        }
      })
      .catch(() => notifications.danger($LL.wikiApprovalError({ code: '' })));
  }

  const failed = (error: any) => {
    const status = error?.[1]?.status;
    if (status === 409) {
      notifications.danger(kind === 'page' ? $LL.wikiApprovalPageChanged() : $LL.requirementApprovalChanged());
      onStale();
      load();
    } else if (status === 403 && kind === 'requirement') {
      notifications.danger($LL.wikiApprovalSubscription());
    } else {
      notifications.danger($LL.wikiApprovalError({ code: String(status ?? '') }));
    }
  };

  function request() {
    busy = true;
    xfetch(`${path}/request`, { method: 'POST' })
      .then(() => {
        notifications.success($LL.wikiApprovalRequested());
        return load();
      })
      .then(onChange)
      .catch(failed)
      .finally(() => (busy = false));
  }

  function decide(event: SubmitEvent) {
    event.preventDefault();
    if (!deciding) {
      return;
    }
    busy = true;
    xfetch(`${path}/decision`, { method: 'POST', body: { version: readVersion, decision: deciding, comment: comment.trim() } })
      .then(() => {
        notifications.success($LL.wikiApprovalDecided());
        deciding = null;
        comment = '';
        return load();
      })
      .then(onChange)
      .catch(failed)
      .finally(() => (busy = false));
  }

  onMount(load);
  // a save of the page, by anyone, may take decisions back
  let seen = untrack(() => refreshOn ?? version);
  $effect(() => {
    const now = refreshOn ?? version;
    if (now !== seen) {
      seen = now;
      load();
    }
  });
</script>

{#if approval && approval.enabled !== false && (approval.status || settable)}
  <section class="mb-4 rounded border border-gray-300 p-3 text-sm dark:border-gray-600" data-testid="wiki-approval">
    <div class="flex flex-wrap items-center gap-2">
      <h3 class="font-semibold dark:text-white">{$LL.wikiApproval()}</h3>
      <WikiApprovalBadge status={approval.status} changed={approval.changed} />
      <div class="ms-auto flex flex-wrap gap-2">
        {#if canManage && approval.status}
          <HollowButton onClick={request} disabled={busy} testid="wiki-approval-request">
            {approval.requested ? $LL.wikiApprovalRequestAgain() : $LL.wikiApprovalRequest()}
          </HollowButton>
        {/if}
        {#if settable}
          <HollowButton onClick={() => (managing = true)} testid="wiki-approval-manage">
            {approval.status ? $LL.wikiApprovalManage() : $LL.wikiApprovalSetup()}
          </HollowButton>
        {/if}
      </div>
    </div>

    {#if approval.status}
      <ul class="mt-2 space-y-1" aria-label={$LL.wikiApprovalReviewers()}>
        {#each approval.reviewers as reviewer (reviewer.userId)}
          <li class="flex flex-wrap items-center gap-2" data-testid="wiki-approval-reviewer-row">
            <span>{reviewer.name}</span>
            <span class="text-gray-600 dark:text-gray-400">
              {#if reviewer.decision && !reviewer.stale}
                {decisionLabel(reviewer.decision)}
              {:else}
                {$LL.wikiApprovalNoDecision()}
              {/if}
            </span>
          </li>
        {/each}
      </ul>

      {#if canDecide && !deciding}
        <div class="mt-3 flex flex-wrap items-center gap-2">
          {#if canApprove}
            <SolidButton onClick={() => (deciding = 'approved')} testid="wiki-approval-approve">
              {$LL.wikiApprovalApprove()}
            </SolidButton>
          {/if}
          <HollowButton onClick={() => (deciding = 'changes_requested')} testid="wiki-approval-changes">
            {$LL.wikiApprovalRequestChanges()}
          </HollowButton>
          {#if !canApprove}
            <span class="text-gray-600 dark:text-gray-400" data-testid="wiki-approval-own-page">
              {$LL.wikiApprovalOwnPage()}
            </span>
          {/if}
        </div>
      {/if}
      {#if deciding}
        <form class="mt-3 space-y-2" onsubmit={decide} data-testid="wiki-approval-decision">
          <label class="block">
            <span class="mb-1 block font-semibold">{decisionLabel(deciding)}: {$LL.wikiApprovalComment()}</span>
            <textarea
              class="w-full rounded border border-gray-300 bg-white p-2 dark:border-gray-600 dark:bg-gray-800 dark:text-white"
              rows="3"
              maxlength="2000"
              bind:value={comment}
              required={deciding === 'changes_requested'}
              data-testid="wiki-approval-comment"
            ></textarea>
          </label>
          {#if deciding === 'changes_requested'}
            <p class="text-gray-600 dark:text-gray-400">{$LL.wikiApprovalCommentRequired()}</p>
          {/if}
          <div class="flex gap-2">
            <HollowButton onClick={() => ((deciding = null), (comment = ''))}>{$LL.cancel()}</HollowButton>
            <SolidButton type="submit" disabled={busy} testid="wiki-approval-submit">
              {$LL.wikiApprovalSubmit()}
            </SolidButton>
          </div>
        </form>
      {/if}

      {#if approval.history.length}
        <details class="mt-3" data-testid="wiki-approval-history">
          <summary class="cursor-pointer font-semibold">{$LL.wikiApprovalHistory()}</summary>
          <ul class="mt-2 space-y-2">
            {#each approval.history as entry (entry.id)}
              <li class="border-s-2 border-gray-300 ps-2 dark:border-gray-600" data-testid="wiki-approval-history-entry">
                <p class={entry.current ? '' : 'text-gray-500 line-through dark:text-gray-400'}>
                  <span class="font-medium">{entry.name || '?'}</span>
                  {decisionLabel(entry.decision)} · {$LL.wikiApprovalVersion({ version: entry.version })} ·
                  {new Date(entry.createdAt).toLocaleString()}
                </p>
                {#if !entry.current}
                  <p class="text-gray-500 dark:text-gray-400">
                    {kind === 'page' ? $LL.wikiApprovalStale() : $LL.requirementApprovalStale()}
                  </p>
                {/if}
                {#if entry.comment}
                  <p class="whitespace-pre-wrap">{entry.comment}</p>
                {/if}
              </li>
            {/each}
          </ul>
        </details>
      {/if}
    {/if}
  </section>
{/if}
{#if managing}
  <WikiApprovalSettings
    {path}
    {peoplePath}
    {approval}
    {kind}
    {xfetch}
    {notifications}
    onSaved={() => load().then(onChange)}
    toggleClose={() => (managing = false)}
  />
{/if}
