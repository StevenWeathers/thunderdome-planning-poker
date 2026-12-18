<script lang="ts">
  import { onMount } from 'svelte';

  import LL, { locale } from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import RichTextEditor from '../forms/RichTextEditor.svelte';
  import RichText from '../workitem/RichText.svelte';
  import { reviewTypeName } from '../reviewTemplate/reviewTemplates';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ReviewAnswer, ReviewResults } from '../../types/reviewCycle';
  import type { ReviewQuestion } from '../../types/reviewTemplate';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    cycleId: string;
    subjectId: string;
  }

  let { xfetch, notifications, cycleId, subjectId }: Props = $props();

  let results = $state.raw<ReviewResults | null>(null);
  let notFound = $state(false);
  let confirming = $state(false);
  let sending = $state(false);
  let response = '';

  const path = $derived(`/api/my-review-results/${cycleId}`);

  function load() {
    return xfetch(`${path}/${subjectId}`)
      .then(res => res.json())
      .then(result => {
        results = result.data;
      })
      .catch(error => {
        if (error?.[1]?.status === 404) {
          results = null;
          notFound = true;
          return;
        }
        notifications.danger($LL.reviewResultsLoadError());
      });
  }

  function send(url: string, body: unknown, failed: string) {
    sending = true;
    xfetch(url, { method: 'POST', body })
      .catch(() => notifications.danger(failed))
      .then(load)
      .finally(() => {
        sending = false;
        confirming = false;
      });
  }

  const share = () => send(`${path}/${subjectId}/share`, undefined, $LL.reviewResultsShareError());
  const acknowledge = () => send(`${path}/acknowledge`, { response }, $LL.reviewResultsAcknowledgeError());

  const writtenFor = (question: ReviewQuestion) => results!.reviews.filter(r => r.answers[question.id]);
  const combinedFor = (question: ReviewQuestion) =>
    results!.combined.filter(c => question.reviewTypes.includes(c.type));
  const writer = (name: string) => name || $LL.commentDeletedUser();
  const formatDate = (value: string) => new Date(value).toLocaleDateString($locale, { dateStyle: 'medium' });

  onMount(load);

  const card = 'rounded-lg bg-white p-4 shadow dark:bg-gray-800';
  const muted = 'text-sm text-gray-600 dark:text-gray-400';
  const byline = 'font-semibold text-gray-900 dark:text-white';
</script>

{#snippet answered(answer: ReviewAnswer, question: ReviewQuestion)}
  <div class="text-gray-800 dark:text-gray-200">
    {#if answer.rating}
      <p>
        {question.answerType === 'competency'
          ? `${$LL.competencyLevel()} ${answer.rating}: ${question.choices[answer.rating - 1]}`
          : results!.ratingScale[answer.rating - 1]}
      </p>
    {/if}
    {#if answer.choices?.length}<p>{answer.choices.join(', ')}</p>{/if}
    {#if answer.text}<RichText html={answer.text} />{/if}
  </div>
{/snippet}

<a class="text-blue-600 hover:underline dark:text-sky-400" href={appRoutes.myWork}>{$LL.reviewBackToMine()}</a>

{#if notFound}
  <p class="mt-4 text-gray-600 dark:text-gray-400">{$LL.reviewResultsNotFound()}</p>
{:else if results}
  <header class="my-4">
    <h1 class="text-3xl font-semibold font-rajdhani break-words dark:text-white">
      {$LL.reviewResultsFor({ name: results.subject.name })}
    </h1>
    <p class={muted}>
      {results.cycleName} · {results.shared ? $LL.reviewResultsShared() : $LL.reviewResultsNotShared()}
      {#if results.acknowledgedDate}
        · {$LL.reviewResultsAcknowledgedOn({ date: formatDate(results.acknowledgedDate) })}
      {/if}
    </p>
    {#if results.canShare}
      <div class="mt-3 flex flex-wrap items-center gap-2">
        {#if confirming}
          <p class="grow text-gray-900 dark:text-white">{$LL.reviewResultsShareConfirm()}</p>
          <HollowButton onClick={() => (confirming = false)}>{$LL.cancel()}</HollowButton>
          <SolidButton disabled={sending} onClick={share}>{$LL.reviewResultsShareNow()}</SolidButton>
        {:else}
          <SolidButton onClick={() => (confirming = true)}>
            {$LL.reviewResultsShare({ name: results.subject.name })}
          </SolidButton>
        {/if}
      </div>
    {/if}
  </header>

  {#if !results.canRead}
    <p class="text-gray-600 dark:text-gray-400">{$LL.reviewResultsShareOnly()}</p>
  {:else}
    <ol class="space-y-4">
      {#each results.questions as question (question.id)}
        {@const written = writtenFor(question)}
        {@const combined = combinedFor(question)}
        <li class={card} data-testid="review-result">
          <h2 class="text-lg font-semibold text-gray-900 dark:text-white">{question.heading}</h2>
          <p class="mb-3 text-gray-800 dark:text-gray-200">{question.statement}</p>
          <div class="space-y-3">
            {#each written as review, i (i)}
              <div data-testid="review-answer">
                <h3 class={byline}>{reviewTypeName($LL, review.type)}: {writer(review.reviewer.name)}</h3>
                {@render answered(review.answers[question.id], question)}
              </div>
            {/each}
            {#each combined as group (group.type)}
              <div data-testid="review-combined">
                {#if group.withheld}
                  <p class={muted}>
                    {$LL.reviewResultsWithheld({ type: reviewTypeName($LL, group.type), minimum: results.minimum })}
                  </p>
                {:else}
                  <h3 class={byline}>
                    {$LL.reviewResultsCombined({ type: reviewTypeName($LL, group.type), count: group.count })}
                  </h3>
                  <ul class="list-disc space-y-1 ps-5">
                    {#each group.answers[question.id] ?? [] as answer, i (i)}
                      <li>{@render answered(answer, question)}</li>
                    {/each}
                  </ul>
                {/if}
              </div>
            {/each}
            {#if !written.length && !combined.length}
              <p class={muted}>{$LL.reviewResultsNoAnswers()}</p>
            {/if}
          </div>
        </li>
      {/each}
    </ol>

    {#if results.response}
      <section class="{card} mt-4">
        <h2 class={byline}>{$LL.reviewResultsResponse({ name: results.subject.name })}</h2>
        <div class="text-gray-800 dark:text-gray-200"><RichText html={results.response} /></div>
      </section>
    {/if}

    {#if results.canAcknowledge}
      <section class="{card} mt-4">
        <p class="mb-2 text-gray-800 dark:text-gray-200">{$LL.reviewResultsAcknowledgeAbout()}</p>
        <RichTextEditor
          formattingOnly
          label={$LL.reviewResultsYourResponse()}
          content=""
          onChange={(html: string) => (response = html)}
        />
        <div class="mt-2 flex justify-end">
          <SolidButton disabled={sending} onClick={acknowledge}>{$LL.reviewResultsAcknowledge()}</SolidButton>
        </div>
      </section>
    {/if}
  {/if}
{/if}
