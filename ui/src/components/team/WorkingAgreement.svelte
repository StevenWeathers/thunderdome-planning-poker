<script lang="ts">
  import { onMount } from 'svelte';
  import { CalendarClock, CircleCheck, History, Pencil } from '@lucide/svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import Toggle from '../forms/Toggle.svelte';
  import UserAvatar from '../user/UserAvatar.svelte';
  import WorkingAgreementEdit from './WorkingAgreementEdit.svelte';
  import WorkingAgreementHistory from './WorkingAgreementHistory.svelte';
  import { categoryLabel, reviewMonths, reviewMonthsLabel, starterSet } from './agreement';
  import { user } from '../../stores';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { AgreementItem, TeamAgreement } from '../../types/agreement';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the agreement */
    api: string;
    /** members change, acknowledge and review the agreement, viewers only read it */
    canWrite?: boolean;
    /** team admins choose how often it is reviewed */
    canManage?: boolean;
  }

  let { xfetch, notifications, api, canWrite = false, canManage = false }: Props = $props();

  let agreement = $state<TeamAgreement | null>(null);
  // the agreements being edited, null when none are
  let draft = $state<Omit<AgreementItem, 'id'>[] | null>(null);
  let showHistory = $state(false);
  let busy = $state(false);
  let failures = $state(0);

  const me = $derived(agreement?.members.find(member => member.id === $user.id));
  const acknowledged = $derived(agreement?.members.filter(member => member.acknowledged).length ?? 0);

  const formatDate = (value: string) => new Date(value).toLocaleDateString($locale, { dateStyle: 'medium' });
  // a day, which is the same one wherever it is read
  const formatDay = (value: string) =>
    new Date(`${value}T00:00:00Z`).toLocaleDateString($locale, { dateStyle: 'medium', timeZone: 'UTC' });

  function load() {
    xfetch(api)
      .then(res => res.json())
      .then(result => {
        agreement = result.data;
      })
      .catch(() => notifications.danger($LL.agreementLoadError()));
  }

  /** sends a change, and shows the agreement as it is after it */
  function send(path: string, options: { method: string; body?: object }, done: string, failed: string) {
    busy = true;
    xfetch(`${api}${path}`, options)
      .then(res => res.json())
      .then(result => {
        agreement = result.data;
        notifications.success(done);
      })
      .catch(error => {
        // it changed since it was read, so the new version is shown to be read
        if (error?.[1]?.status === 409) {
          notifications.warning($LL.agreementChanged());
          load();
          return;
        }
        notifications.danger(failed);
        failures++;
      })
      .finally(() => (busy = false));
  }

  const acknowledge = () =>
    send(
      '/acknowledge',
      { method: 'POST', body: { version: agreement!.version } },
      $LL.agreementAcknowledged(),
      $LL.agreementAcknowledgeError(),
    );
  const review = () => send('/review', { method: 'POST' }, $LL.agreementReviewed(), $LL.agreementSaveError());
  const saveSettings = (settings: { reviewMonths?: number; retroPrompt?: boolean }) =>
    send(
      '/settings',
      {
        method: 'PUT',
        body: { reviewMonths: agreement!.reviewMonths, retroPrompt: agreement!.retroPrompt, ...settings },
      },
      $LL.agreementSettingsSaved(),
      $LL.agreementSaveError(),
    );

  function saved(result: TeamAgreement) {
    agreement = result;
    draft = null;
    showHistory = false;
  }

  function cancel() {
    draft = null;
    // someone else may have changed it meanwhile, which is why saving was refused
    load();
  }

  onMount(load);

  const panel = 'rounded-lg bg-white p-4 shadow dark:bg-gray-800';
  const heading = 'font-rajdhani text-xl font-semibold uppercase dark:text-white';
</script>

{#if agreement}
  <div class="w-full space-y-6" data-testid="working-agreement">
    <p class="text-gray-700 dark:text-gray-300">{$LL.agreementIntro()}</p>

    {#if draft}
      <WorkingAgreementEdit
        {xfetch}
        {notifications}
        {api}
        items={draft}
        version={agreement.version}
        onSaved={saved}
        onCancel={cancel}
      />
    {:else if agreement.items.length === 0}
      <section class="{panel} py-10 text-center" data-testid="agreement-empty">
        <p class="text-lg font-semibold dark:text-white">{$LL.agreementEmpty()}</p>
        {#if canWrite}
          <p class="mx-auto mb-4 mt-1 max-w-xl text-gray-600 dark:text-gray-400">{$LL.agreementEmptyHelp()}</p>
          <div class="flex flex-wrap justify-center gap-3">
            <SolidButton onClick={() => (draft = starterSet($LL))} testid="agreement-start-set">
              {$LL.agreementStartSet()}
            </SolidButton>
            <HollowButton
              onClick={() => (draft = [{ title: '', text: '', category: 'meetings' }])}
              testid="agreement-start-scratch"
            >
              {$LL.agreementStartScratch()}
            </HollowButton>
          </div>
        {/if}
      </section>
    {:else}
      {#if agreement.reviewDue}
        <div
          class="flex flex-wrap items-center justify-between gap-3 rounded-lg border border-yellow-400 bg-yellow-50 px-4 py-3 text-yellow-900 dark:border-yellow-600 dark:bg-yellow-950 dark:text-yellow-100"
          data-testid="agreement-review-due"
        >
          <span class="flex items-center gap-2">
            <CalendarClock class="h-5 w-5 shrink-0" aria-hidden="true" />
            {$LL.agreementReviewDue()}
          </span>
          {#if canWrite}
            <SolidButton color="blue" disabled={busy} onClick={review} testid="agreement-review-due-done">
              {$LL.agreementReviewDone()}
            </SolidButton>
          {/if}
        </div>
      {/if}

      <section class={panel} aria-labelledby="agreement-heading">
        <div class="mb-3 flex flex-wrap items-center justify-between gap-3">
          <div>
            <h2 id="agreement-heading" class={heading}>{$LL.agreementHeading()}</h2>
            <p class="text-sm text-gray-600 dark:text-gray-400" data-testid="agreement-version">
              {$LL.agreementVersionBy({
                version: agreement.version,
                name: agreement.updatedBy?.name ?? $LL.commentDeletedUser(),
                date: formatDate(agreement.updatedAt!),
              })}
            </p>
          </div>
          {#if canWrite}
            <HollowButton
              onClick={() => (draft = $state.snapshot(agreement!.items))}
              testid="agreement-edit"
            >
              <Pencil class="me-2 inline-block h-4 w-4" aria-hidden="true" />{$LL.agreementEdit()}
            </HollowButton>
          {/if}
        </div>
        <ol class="divide-y divide-gray-200 dark:divide-gray-700">
          {#each agreement.items as item (item.id)}
            <li class="py-3" data-testid="agreement-item">
              <div class="flex flex-wrap items-center gap-x-3 gap-y-1">
                <h3 class="break-words text-lg font-semibold dark:text-white">{item.title}</h3>
                <span
                  class="rounded-full bg-indigo-100 px-2 py-0.5 text-xs font-semibold text-indigo-800 dark:bg-indigo-900 dark:text-indigo-200"
                >
                  {categoryLabel($LL, item.category)}
                </span>
              </div>
              {#if item.text}
                <p class="mt-1 whitespace-pre-wrap break-words text-gray-700 dark:text-gray-300">{item.text}</p>
              {/if}
            </li>
          {/each}
        </ol>
      </section>

      <section class={panel} aria-labelledby="agreement-acknowledgements">
        <div class="mb-3 flex flex-wrap items-center justify-between gap-3">
          <h2 id="agreement-acknowledgements" class={heading}>{$LL.agreementAcknowledgements()}</h2>
          <span class="text-gray-600 dark:text-gray-400" data-testid="agreement-acknowledged-count">
            {$LL.agreementAcknowledgedCount({ count: acknowledged, total: agreement.members.length })}
          </span>
        </div>
        {#if canWrite && me && !me.acknowledged}
          <div
            class="mb-3 flex flex-wrap items-center justify-between gap-3 rounded-lg border border-blue-300 bg-blue-50 px-4 py-3 text-blue-900 dark:border-blue-700 dark:bg-blue-950 dark:text-blue-200"
            data-testid="agreement-asked"
          >
            <!-- someone who acknowledged an earlier version is told that it changed -->
            {me.acknowledgedAt ? $LL.agreementAskedAgain() : $LL.agreementAsked()}
            <SolidButton disabled={busy} onClick={acknowledge} testid="agreement-acknowledge">
              {$LL.agreementAcknowledge()}
            </SolidButton>
          </div>
        {/if}
        <ul class="grid gap-x-6 gap-y-2 sm:grid-cols-2">
          {#each agreement.members as member (member.id)}
            <li class="flex items-center gap-2 dark:text-white" data-testid="agreement-member">
              <UserAvatar
                warriorId={member.id}
                avatar={member.avatar}
                gravatarHash={member.gravatarHash}
                pictureUrl={member.pictureUrl}
                userName={member.name}
                width={24}
                class="h-6 w-6 rounded-full"
              />
              <span class="min-w-0 grow truncate">{member.name}</span>
              {#if member.acknowledged}
                <span class="flex shrink-0 items-center gap-1 text-sm text-green-700 dark:text-green-400">
                  <CircleCheck class="h-4 w-4" aria-hidden="true" />
                  {$LL.agreementAcknowledgedOn({ date: formatDate(member.acknowledgedAt!) })}
                </span>
              {:else}
                <span class="shrink-0 text-sm text-gray-600 dark:text-gray-400">{$LL.agreementWaiting()}</span>
              {/if}
            </li>
          {/each}
        </ul>
      </section>

      <section class={panel} aria-labelledby="agreement-review">
        <h2 id="agreement-review" class="mb-3 {heading}">{$LL.agreementReview()}</h2>
        <div class="flex flex-wrap items-end justify-between gap-4">
          <div class="space-y-3">
            {#if canManage}
              {#key failures}
              <div>
                <label class="mb-1 block font-semibold text-gray-700 dark:text-gray-300" for="agreement-cadence">
                  {$LL.agreementReviewCadence()}
                </label>
                <SelectInput
                  id="agreement-cadence"
                  value={agreement.reviewMonths}
                  disabled={busy}
                  onchange={(event: Event) =>
                    saveSettings({ reviewMonths: Number((event.target as HTMLSelectElement).value) })}
                  data-testid="agreement-cadence"
                >
                  {#each reviewMonths as months (months)}
                    <option value={months}>{reviewMonthsLabel($LL, months)}</option>
                  {/each}
                </SelectInput>
              </div>
              <Toggle
                id="agreement-retro-prompt"
                name="agreement-retro-prompt"
                label={$LL.agreementRetroPrompt()}
                checked={agreement.retroPrompt}
                changeHandler={event => saveSettings({ retroPrompt: event.currentTarget.checked })}
              />
              {/key}
              <p class="max-w-xl text-sm text-gray-600 dark:text-gray-400">{$LL.agreementRetroPromptHelp()}</p>
            {:else}
              <p class="text-gray-700 dark:text-gray-300">
                {$LL.agreementReviewCadence()}: {reviewMonthsLabel($LL, agreement.reviewMonths)}
              </p>
            {/if}
            {#if agreement.nextReviewOn}
              <p class="text-gray-700 dark:text-gray-300" data-testid="agreement-next-review">
                {$LL.agreementReviewNext({ date: formatDay(agreement.nextReviewOn) })}
              </p>
            {/if}
            {#if agreement.lastReviewedAt}
              <p class="text-gray-700 dark:text-gray-300" data-testid="agreement-last-review">
                {$LL.agreementReviewLast({
                  name: agreement.lastReviewedBy?.name ?? $LL.commentDeletedUser(),
                  date: formatDate(agreement.lastReviewedAt),
                })}
              </p>
            {/if}
          </div>
          {#if canWrite && !agreement.reviewDue}
            <HollowButton disabled={busy} onClick={review} testid="agreement-review-done">
              {$LL.agreementReviewDone()}
            </HollowButton>
          {/if}
        </div>
      </section>
    {/if}

    {#if agreement.version > 0 && !draft}
      <section class={panel} aria-labelledby="agreement-history">
        <div class="flex flex-wrap items-center justify-between gap-3">
          <h2 id="agreement-history" class={heading}>{$LL.agreementHistory()}</h2>
          <HollowButton
            onClick={() => (showHistory = !showHistory)}
            testid="agreement-history-toggle"
            options={{ 'aria-expanded': showHistory }}
          >
            <History class="me-2 inline-block h-4 w-4" aria-hidden="true" />{showHistory
              ? $LL.agreementHistoryHide()
              : $LL.agreementHistoryShow()}
          </HollowButton>
        </div>
        {#if showHistory}
          <WorkingAgreementHistory {xfetch} {notifications} {api} />
        {/if}
      </section>
    {/if}
  </div>
{/if}
