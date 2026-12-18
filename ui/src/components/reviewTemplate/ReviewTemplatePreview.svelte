<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import RichTextEditor from '../forms/RichTextEditor.svelte';
  import { hasText, isChoice, isRating, reviewTypeName } from './reviewTemplates';

  import type { ReviewTemplateContent, ReviewType } from '../../types/reviewTemplate';

  interface Props {
    content: ReviewTemplateContent;
  }

  let { content }: Props = $props();

  const id = $props.id();
  let chosen = $state<ReviewType | null>(null);
  const previewed = $derived(chosen && content.reviewTypes.includes(chosen) ? chosen : content.reviewTypes[0]);
  const questions = $derived(content.questions.filter(question => question.reviewTypes.includes(previewed)));
</script>

<div class="space-y-4" data-testid="review-template-preview">
  <label class="block text-sm font-semibold text-gray-700 dark:text-gray-300">
    {$LL.reviewPreviewAs()}
    <select
      class="ms-2 rounded border border-gray-300 bg-white py-1 pe-8 ps-2 dark:border-gray-700 dark:bg-gray-900"
      value={previewed}
      onchange={event => (chosen = event.currentTarget.value as ReviewType)}
    >
      {#each content.reviewTypes as type (type)}
        <option value={type}>{reviewTypeName($LL, type)}</option>
      {/each}
    </select>
  </label>

  {#if content.instructions}
    <p class="whitespace-pre-wrap break-words text-gray-600 dark:text-gray-300">{content.instructions}</p>
  {/if}

  {#each questions as question, index (question)}
    <section class="space-y-2 rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="review-preview-question">
      <h3 class="font-semibold text-gray-900 dark:text-white">
        {question.heading}{#if question.required}<span class="text-red-500" aria-hidden="true"> *</span><span class="sr-only"> ({$LL.reviewRequired()})</span>{/if}
      </h3>
      {#if question.statement}
        <p class="whitespace-pre-wrap break-words text-sm text-gray-600 dark:text-gray-300">{question.statement}</p>
      {/if}
      {#if question.hiddenFromSubject}
        <p class="text-xs font-semibold text-amber-700 dark:text-amber-400">{$LL.reviewHiddenNote()}</p>
      {/if}
      {#if isRating(question.answerType)}
        <fieldset class="flex flex-wrap gap-4 text-sm text-gray-700 dark:text-gray-300">
          <legend class="sr-only">{question.heading}</legend>
          {#each content.ratingScale as label, point (point)}
            <label class="flex items-center gap-1">
              <input type="radio" name="{id}-{index}" disabled />
              {point + 1}. {label}
            </label>
          {/each}
        </fieldset>
      {/if}
      {#if isChoice(question.answerType)}
        <fieldset class="space-y-1 text-sm text-gray-700 dark:text-gray-300">
          <legend class="sr-only">{question.heading}</legend>
          {#each question.choices.filter(choice => choice.trim()) as choice, option (option)}
            <label class="flex items-center gap-2">
              <input type={question.answerType === 'singleChoice' ? 'radio' : 'checkbox'} name="{id}-{index}" disabled />
              {choice}
            </label>
          {/each}
        </fieldset>
      {/if}
      {#if question.answerType === 'competency'}
        <fieldset class="space-y-1 text-sm text-gray-700 dark:text-gray-300">
          <legend class="sr-only">{question.heading}</legend>
          {#each question.choices as level, option (option)}
            <label class="flex items-start gap-2">
              <input type="radio" name="{id}-{index}" disabled />
              <span>{$LL.competencyLevel()} {option + 1}: {level}</span>
            </label>
          {/each}
        </fieldset>
      {/if}
      {#if hasText(question.answerType)}
        {#if question.example}
          <p class="whitespace-pre-wrap break-words text-sm italic text-gray-500 dark:text-gray-400">
            {$LL.reviewExampleShown({ example: question.example })}
          </p>
        {/if}
        <RichTextEditor formattingOnly label={$LL.reviewAnswer()} />
      {/if}
    </section>
  {:else}
    <p class="text-gray-600 dark:text-gray-400">{$LL.reviewPreviewNone()}</p>
  {/each}
</div>
