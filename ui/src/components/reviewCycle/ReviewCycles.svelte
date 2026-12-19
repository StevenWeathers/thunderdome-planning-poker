<script lang="ts">
  import { onMount } from 'svelte';

  import LL, { locale } from '../../i18n/i18n-svelte';
  import { user } from '../../stores';
  import { AppConfig } from '../../config';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import ReviewCycleDetailView from './ReviewCycleDetail.svelte';
  import ReviewCycleForm from './ReviewCycleForm.svelte';
  import { formatDay, periodName } from './reviewCycles';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { ReviewCycle, ReviewCycleDetail, ReviewPairing, ReviewPerson, ReviewStarter } from '../../types/reviewCycle';
  import type { ReviewTemplate } from '../../types/reviewTemplate';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the organization, department or team */
    apiPrefix: string;
    scope: ReviewCycle['scope'];
    /** whether it is subscribed, which starting from a saved template needs on the hosted service */
    subscribed: boolean;
    /** what a new project review is first called */
    initialName?: string;
  }

  let { xfetch, notifications, apiPrefix, scope, subscribed, initialName = '' }: Props = $props();

  let cycles = $state.raw<ReviewCycle[]>([]);
  let starters = $state.raw<ReviewStarter[]>([]);
  let templates = $state.raw<ReviewTemplate[]>([]);
  let members = $state.raw<ReviewPerson[] | null>(null);
  let open = $state.raw<ReviewCycleDetail | null>(null);
  let creating = $state(false);
  let participants = $state<number>();
  let deleting = $state.raw<ReviewCycle | null>(null);
  /** a change that would discard what someone has drafted, waiting to be confirmed */
  let discarding = $state.raw<{ button: string; run: () => void } | null>(null);
  let loaded = $state(false);
  let forbidden = $state(false);

  const project = $derived(scope === 'project');
  const path = $derived(`${apiPrefix}/${project ? 'reviews' : 'review-cycles'}`);
  const canUseSaved = $derived(!AppConfig.SubscriptionsEnabled || subscribed || $user.rank === 'ADMIN');

  const get = (url: string) =>
    xfetch(url)
      .then(res => res.json())
      .then(result => result.data);
  const failed = (message: string) => () => {
    notifications.danger(message);
  };

  function load() {
    return get(path)
      .then(data => {
        cycles = data;
        loaded = true;
      })
      .catch(error => {
        if (error?.[1]?.status === 403) {
          forbidden = true;
          return;
        }
        notifications.danger($LL.reviewCyclesLoadError());
      });
  }

  const show = (id: string) =>
    get(`${path}/${id}`)
      .then(data => {
        open = data;
      })
      .catch(failed($LL.reviewCyclesLoadError()));

  function startNew() {
    Promise.all([
      get(`/api/review-starters?locale=${$locale}`),
      canUseSaved ? get(`${apiPrefix}/review-templates`) : Promise.resolve([]),
      project ? get(`${apiPrefix}/review-participants`) : Promise.resolve(undefined),
    ])
      .then(([allStarters, saved, people]) => {
        participants = people?.count;
        // the blank one asks nothing
        starters = allStarters.filter((s: ReviewStarter) => s.key !== 'blank');
        templates = saved;
        creating = true;
      })
      .catch(failed($LL.reviewCyclesLoadError()));
  }

  const create = (body: Record<string, unknown>) =>
    xfetch(path, { method: 'POST', body: { ...body, locale: $locale } })
      .then(res => res.json())
      .then(result => {
        creating = false;
        notifications.success($LL.reviewCycleCreated());
        load();
        return show(result.data.id);
      })
      .catch(failed($LL.reviewCycleCreateError()));

  /** sends a change to the open cycle, then reads it back */
  function change(url: string, options: { method: string; body?: unknown }, message: string) {
    const id = open!.id;

    xfetch(url, options)
      .catch(failed(message))
      .then(() => show(id));
  }

  function discard(mayHaveDraft: boolean, button: string, run: () => void) {
    if (mayHaveDraft) {
      discarding = { button, run };
      return;
    }
    run();
  }

  // an upward review's progress isn't told, so it may have a draft
  const remove = (pairing: ReviewPairing) =>
    discard(pairing.status !== 'notStarted', $LL.remove(), () =>
      change(`${path}/${open!.id}/pairings/${pairing.id}`, { method: 'DELETE' }, $LL.reviewCycleSaveError()),
    );
  const add = (pairings: ReviewPairing[]) =>
    change(
      `${path}/${open!.id}/pairings`,
      {
        method: 'POST',
        body: { pairings: pairings.map(p => ({ type: p.type, reviewerId: p.reviewer.id, subjectId: p.subject.id })) },
      },
      $LL.reviewCyclePairingError(),
    );
  const setHR = (userIds: string[]) =>
    change(`${path}/${open!.id}/hr-reviewers`, { method: 'PUT', body: { userIds } }, $LL.reviewCycleSaveError());

  const reassign = (pairing: ReviewPairing, reviewerId: string) =>
    discard(pairing.status === 'draft', $LL.reviewCycleReassignButton(), () =>
      change(
        `${path}/${open!.id}/pairings/${pairing.id}/reviewer`,
        { method: 'PUT', body: { reviewerId } },
        $LL.reviewCycleSaveError(),
      ),
    );
  const setClosed = (closed: boolean) =>
    change(`${path}/${open!.id}/closed`, { method: closed ? 'PUT' : 'DELETE' }, $LL.reviewCycleSaveError());

  const release = () =>
    change(`${path}/${open!.id}/release`, { method: 'POST' }, $LL.reviewCycleSaveError());
  const reopen = (pairing: ReviewPairing) => {
    const id = open!.id;

    xfetch(`${path}/${id}/pairings/${pairing.id}/reopened`, { method: 'PUT' })
      .then(() => notifications.success($LL.reviewReopened()))
      .catch(failed($LL.reviewCycleSaveError()))
      .then(() => show(id));
  };

  function deleteCycle() {
    const cycle = deleting!;
    deleting = null;
    xfetch(`${path}/${cycle.id}`, { method: 'DELETE' })
      .then(() => {
        open = null;
        return load();
      })
      .catch(failed($LL.reviewCycleSaveError()));
  }

  onMount(() => {
    load();
    // only an organization's admins name HR reviewers
    if (scope === 'organization') {
      get(`${apiPrefix}/users?limit=1000&offset=0`)
        .then((users: (ReviewPerson & { role: string; disabled?: boolean })[]) => {
          members = users.filter(u => u.role !== 'VIEWER' && !u.disabled);
        })
        .catch(() => {});
    }
  });
</script>

{#if forbidden}
  <p class="text-gray-600 dark:text-gray-400">{$LL.reviewCyclesAdminsOnly()}</p>
{:else if creating}
  <ReviewCycleForm
    {starters}
    {templates}
    {canUseSaved}
    {project}
    {initialName}
    {participants}
    onCreate={create}
    onCancel={() => (creating = false)}
  />
{:else if open}
  <div class="mb-4 flex flex-wrap justify-between gap-2">
    <HollowButton
      onClick={() => {
        open = null;
        load();
      }}
    >
      {$LL.reviewCycleBack()}
    </HollowButton>
    {#if !open.submittedCount}
      <HollowButton color="red" onClick={() => (deleting = open)}>{$LL.reviewCycleDelete()}</HollowButton>
    {/if}
  </div>
  {#key open.id}
    <ReviewCycleDetailView
      cycle={open}
      {members}
      {project}
      onRemove={remove}
      onAdd={add}
      onSetHR={setHR}
      onReassign={reassign}
      onSetClosed={setClosed}
      onRelease={release}
      onReopen={reopen}
    />
  {/key}
{:else if loaded}
  <p class="mb-4 text-gray-600 dark:text-gray-400">{project ? $LL.projectReviewsAbout() : $LL.reviewCyclesAbout()}</p>
  <div class="mb-4">
    <SolidButton onClick={startNew}>{project ? $LL.projectReviewNew() : $LL.reviewCycleNew()}</SolidButton>
  </div>
  <ul class="space-y-3">
    {#each cycles as cycle (cycle.id)}
      <li
        class="flex flex-wrap items-center justify-between gap-3 rounded-lg bg-white p-4 shadow dark:bg-gray-800"
        data-testid="review-cycle"
      >
        <div class="min-w-0">
          <p class="font-semibold break-words text-gray-900 dark:text-white">{cycle.name}</p>
          <p class="text-sm text-gray-600 dark:text-gray-300">
            {#if project}
              {cycle.anonymous ? $LL.projectReviewAnonymous() : $LL.projectReviewNamed()}
            {:else}
              {periodName($LL, cycle.periodKind)} · {formatDay($locale, cycle.startDate)} – {formatDay(
                $locale,
                cycle.endDate,
              )}
            {/if}
          </p>
          <p class="text-xs text-gray-500 dark:text-gray-400">
            {$LL.reviewCycleProgress({ submitted: cycle.submittedCount, total: cycle.pairingCount })}
            {#if cycle.closedDate}· {$LL.reviewCycleClosed()}{/if}
            {#if cycle.scope !== scope}· {cycle.scopeName}{/if}
          </p>
        </div>
        <HollowButton options={{ 'aria-label': $LL.reviewCycleOpenNamed({ name: cycle.name }) }} onClick={() => show(cycle.id)}>
          {$LL.reviewCycleOpen()}
        </HollowButton>
      </li>
    {:else}
      <li class="text-gray-600 dark:text-gray-400">{project ? $LL.projectReviewsEmpty() : $LL.reviewCyclesEmpty()}</li>
    {/each}
  </ul>
{/if}

{#if discarding}
  <DeleteConfirmation
    toggleDelete={() => (discarding = null)}
    handleDelete={() => {
      discarding!.run();
      discarding = null;
    }}
    confirmText={$LL.reviewDiscardConfirm()}
    confirmBtnText={discarding.button}
  />
{/if}

{#if deleting}
  <DeleteConfirmation
    toggleDelete={() => (deleting = null)}
    handleDelete={deleteCycle}
    confirmText={$LL.reviewCycleDeleteConfirm({ name: deleting.name })}
    confirmBtnText={$LL.delete()}
  />
{/if}
