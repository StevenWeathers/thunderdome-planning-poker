<script lang="ts">
  import { onDestroy, onMount } from 'svelte';

  import LL, { locale } from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import RichTextEditor from '../forms/RichTextEditor.svelte';
  import RichText from '../workitem/RichText.svelte';
  import { reviewTypeName } from '../reviewTemplate/reviewTemplates';
  import { formatDay } from './reviewCycles';
  import ReviewGoals from '../goal/ReviewGoals.svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ReviewAnswer, ReviewForm } from '../../types/reviewCycle';
  import type { ReviewQuestion } from '../../types/reviewTemplate';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    pairingId: string;
  }

  let { xfetch, notifications, pairingId }: Props = $props();

  let form = $state.raw<ReviewForm | null>(null);
  let answers = $state<Record<string, ReviewAnswer>>({});
  let missing = $state(false);
  let confirming = $state(false);
  let saving = $state(false);
  let submitting = $state(false);
  /** the answers as last saved, and the revision they were saved as */
  let saved = '';
  let revision = 0;
  let notFound = $state(false);

  const path = $derived(`/api/my-reviews/${pairingId}`);
  const locked = $derived(!form || form.closed || form.status === 'submitted');

  function load() {
    return xfetch(path)
      .then(res => res.json())
      .then(result => {
        const loaded: ReviewForm = result.data;
        answers = Object.fromEntries(
          loaded.questions.map(q => [q.id, { rating: 0, text: '', choices: [], ...loaded.answers[q.id] }]),
        );
        saved = JSON.stringify(answers);
        revision = loaded.revision;
        form = loaded;
      })
      .catch(error => {
        if (error?.[1]?.status === 404) {
          notFound = true;
          return;
        }
        notifications.danger($LL.reviewCyclesLoadError());
      });
  }

  const empty = (html: string) => !new DOMParser().parseFromString(html, 'text/html').body.textContent?.trim();

  function unanswered(q: ReviewQuestion) {
    const a = answers[q.id];
    if (q.answerType === 'competency') return !a.rating;
    const rated = q.answerType === 'rating' || q.answerType === 'ratingText';
    const written = q.answerType === 'text' || q.answerType === 'ratingText';

    return (
      (rated && !a.rating) || (written && empty(a.text ?? '')) || (!rated && !written && !(a.choices ?? []).length)
    );
  }

  const dirty = () => !locked && JSON.stringify(answers) !== saved;

  function send(submit: boolean) {
    const sent = JSON.stringify(answers);

    return xfetch(path, { method: 'PUT', body: { answers: JSON.parse(sent), submit, revision } })
      .then(res => res.json())
      .then(result => {
        saved = sent;
        revision = result.data.revision;
        notifications.success(submit ? $LL.reviewSubmitted() : $LL.reviewDraftSaved());
      })
      .catch(error => {
        notifications.danger(error?.[1]?.status === 409 ? $LL.reviewChanged() : $LL.reviewSaveError());
        throw error;
      });
  }

  function save(submit: boolean) {
    saving = true;
    submitting = submit;
    send(submit)
      // a draft stays as it is on screen, which may be ahead of what was sent
      .then(() => (submit ? load() : undefined))
      .catch(() => {})
      .finally(() => {
        saving = false;
        submitting = false;
        confirming = false;
      });
  }

  function warn(e: BeforeUnloadEvent) {
    if (dirty()) e.preventDefault();
  }

  // leaving for another page keeps what was typed
  onDestroy(() => {
    if (!saving && dirty()) send(false).catch(() => {});
  });

  function askToSubmit() {
    missing = form!.questions.some(q => q.required && unanswered(q));
    confirming = !missing;
  }

  const choose = (id: string, choice: string, on: boolean) => {
    const others = (answers[id].choices ?? []).filter(c => c !== choice);
    answers[id].choices = on ? [...others, choice] : others;
  };

  onMount(load);

  const card = 'rounded-lg bg-white p-4 shadow dark:bg-gray-800';
  const muted = 'text-sm text-gray-600 dark:text-gray-400';
</script>

<svelte:window onbeforeunload={warn} />

<a class="text-blue-600 hover:underline dark:text-sky-400" href={appRoutes.myWork}>{$LL.reviewBackToMine()}</a>

{#if notFound}
  <p class="mt-4 text-gray-600 dark:text-gray-400">{$LL.reviewNotFound()}</p>
{:else if form}
  <header class="my-4">
    <h1 class="text-3xl font-semibold font-rajdhani break-words dark:text-white">
      {reviewTypeName($LL, form.type)}: {form.subject.name}
    </h1>
    <p class={muted}>
      {form.cycleName} · {form.organizationName} · {$LL.reviewCycleDueOn({ date: formatDay($locale, form.dueDate) })}
      {#if form.overdue}· <span class="text-red-600 dark:text-red-400">{$LL.reviewOverdueLabel()}</span>{/if}
    </p>
    {#if !form.project}
      <p class={muted}>
        {form.hrReviewers.length
          ? $LL.reviewCyclesMineHR({ names: form.hrReviewers.map(r => r.name).join(', ') })
          : $LL.reviewCycleHRNone()}
      </p>
    {:else if form.type === 'peer'}
      <p class={muted} data-testid="review-named">
        {form.anonymous
          ? $LL.reviewPeerAnonymous({ name: form.subject.name })
          : $LL.reviewPeerNamed({ name: form.subject.name })}
      </p>
    {/if}
    {#if form.instructions}
      <p class="mt-2 whitespace-pre-line text-gray-800 dark:text-gray-200">{form.instructions}</p>
    {/if}
    {#if form.status === 'submitted'}
      <p class="mt-2 font-semibold text-gray-900 dark:text-white">{$LL.reviewLocked()}</p>
    {:else if form.closed}
      <p class="mt-2 font-semibold text-gray-900 dark:text-white">{$LL.reviewCycleClosedAbout()}</p>
    {/if}
  </header>

  {#if !form.project}
    <ReviewGoals {xfetch} {pairingId} />
  {/if}

  <ol class="space-y-4" inert={submitting}>
    {#each form.questions as question (question.id)}
      <li class={card} data-testid="review-question">
        <fieldset disabled={locked}>
          <legend class="text-lg font-semibold text-gray-900 dark:text-white">
            {question.heading}
            {#if question.required}<span aria-hidden="true">*</span><span class="sr-only"
                >({$LL.reviewRequired()})</span
              >{/if}
          </legend>
          <p class="mb-2 text-gray-800 dark:text-gray-200">{question.statement}</p>
          {#if question.example && !locked}
            <p class="mb-2 {muted}">{question.example}</p>
          {/if}

          {#if question.answerType === 'rating' || question.answerType === 'ratingText'}
            <div class="mb-2 flex flex-wrap gap-4">
              {#each form.ratingScale as label, i (i)}
                <label class="flex items-center gap-2 text-gray-800 dark:text-gray-200">
                  <input type="radio" name="rating-{question.id}" value={i + 1} bind:group={answers[question.id].rating} />
                  {label}
                </label>
              {/each}
            </div>
          {/if}

          {#if question.answerType === 'competency'}
            <div class="mb-2 space-y-1">
              {#each question.choices as level, i (i)}
                <label class="flex items-start gap-2 text-gray-800 dark:text-gray-200">
                  <input type="radio" name="rating-{question.id}" value={i + 1} bind:group={answers[question.id].rating} />
                  <span>{$LL.competencyLevel()} {i + 1}: {level}</span>
                </label>
              {/each}
            </div>
          {/if}

          {#if question.answerType === 'singleChoice'}
            <div class="space-y-1">
              {#each question.choices as choice (choice)}
                <label class="flex items-center gap-2 text-gray-800 dark:text-gray-200">
                  <input
                    type="radio"
                    name="choice-{question.id}"
                    checked={answers[question.id].choices?.[0] === choice}
                    onchange={() => (answers[question.id].choices = [choice])}
                  />
                  {choice}
                </label>
              {/each}
            </div>
          {:else if question.answerType === 'multipleChoice'}
            <div class="space-y-1">
              {#each question.choices as choice (choice)}
                <Checkbox
                  label={choice}
                  disabled={locked}
                  bind:checked={
                    () => !!answers[question.id].choices?.includes(choice), on => choose(question.id, choice, !!on)
                  }
                />
              {/each}
            </div>
          {/if}

          {#if question.answerType === 'text' || question.answerType === 'ratingText' || question.answerType === 'competency'}
            {#if locked}
              <RichText html={answers[question.id].text ?? ''} />
            {:else}
              <RichTextEditor
                formattingOnly
                label={question.heading || $LL.reviewAnswer()}
                content={form.answers[question.id]?.text ?? ''}
                onChange={(html: string) => (answers[question.id].text = html)}
              />
            {/if}
          {/if}
        </fieldset>
      </li>
    {/each}
  </ol>

  {#if !locked}
    <p class="mt-2 text-sm text-red-600 dark:text-red-400" role="status">{missing ? $LL.reviewIncomplete() : ''}</p>
    <div class="mt-2 flex flex-wrap items-center justify-end gap-2">
      {#if confirming}
        <p class="grow text-gray-900 dark:text-white">{$LL.reviewSubmitConfirm()}</p>
        <HollowButton onClick={() => (confirming = false)}>{$LL.cancel()}</HollowButton>
        <SolidButton disabled={saving} onClick={() => save(true)}>{$LL.reviewSubmitNow()}</SolidButton>
      {:else}
        <HollowButton disabled={saving} onClick={() => save(false)}>{$LL.reviewSaveDraft()}</HollowButton>
        <SolidButton disabled={saving} onClick={askToSubmit}>{$LL.reviewSubmit()}</SolidButton>
      {/if}
    </div>
  {/if}
{/if}
