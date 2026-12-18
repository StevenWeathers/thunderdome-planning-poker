<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import ReviewTemplatePreview from './ReviewTemplatePreview.svelte';
  import { answerTypeName, answerTypes, isChoice, newQuestion, reviewTypeName, reviewTypes } from './reviewTemplates';

  import type { Competency } from '../../types/competency';
  import type { ReviewTemplateContent, ReviewType } from '../../types/reviewTemplate';

  interface Props {
    initial: ReviewTemplateContent;
    canSave: boolean;
    onSave: (content: ReviewTemplateContent) => Promise<void>;
    onCancel: () => void;
    /** the organization's competencies, which can be asked about */
    competencies?: Competency[];
  }

  let { initial, canSave, onSave, onCancel, competencies = [] }: Props = $props();

  const id = $props.id();
  // a copy that is edited, later changes to what was passed are not read
  // svelte-ignore state_referenced_locally
  let content = $state<ReviewTemplateContent>(JSON.parse(JSON.stringify(initial)));
  // tells the questions apart as they are moved about
  let nextKey = 0;
  // svelte-ignore state_referenced_locally
  let keys = $state(content.questions.map(() => nextKey++));
  let preview = $state(false);
  let problem = $state('');
  let saving = $state(false);

  const inputClass =
    'mt-1 block w-full rounded border border-gray-300 bg-white px-3 py-2 font-normal text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300 dark:focus:border-yellow-400';
  const labelClass = 'block text-sm font-semibold text-gray-700 dark:text-gray-300';
  const tickClass = 'flex items-center gap-2 text-sm text-gray-700 dark:text-gray-300';
  const cardClass = 'space-y-3 rounded-lg bg-white p-4 shadow dark:bg-gray-800';

  const toggled = (types: ReviewType[], type: ReviewType) =>
    reviewTypes.filter(listed => (listed === type ? !types.includes(listed) : types.includes(listed)));

  // a question asked in every kind of review of the template is asked in one added to it
  function toggleTemplateType(type: ReviewType) {
    const before = content.reviewTypes;
    content.reviewTypes = toggled(before, type);
    for (const question of content.questions) {
      if (before.includes(type)) {
        question.reviewTypes = question.reviewTypes.filter(asked => asked !== type);
      } else if (question.reviewTypes.length === before.length) {
        question.reviewTypes = [...content.reviewTypes];
      }
    }
  }

  function setPoints(points: number) {
    content.ratingScale = Array.from({ length: points }, (_, point) => content.ratingScale[point] ?? '');
  }

  function move(from: number, to: number) {
    content.questions.splice(to, 0, ...content.questions.splice(from, 1));
    keys.splice(to, 0, ...keys.splice(from, 1));
  }

  function add() {
    keys.push(nextKey++);
    content.questions.push(newQuestion(content.reviewTypes));
  }

  function addCompetency(select: HTMLSelectElement) {
    const competency = competencies.find(c => c.id === select.value);
    select.value = '';
    if (!competency || content.questions.length >= 50) return;
    keys.push(nextKey++);
    content.questions.push(
      newQuestion(content.reviewTypes, {
        heading: competency.name,
        statement: competency.description,
        answerType: 'competency',
        choices: [...competency.levels],
        competencyId: competency.id,
      }),
    );
  }

  function remove(index: number) {
    keys.splice(index, 1);
    content.questions.splice(index, 1);
  }

  /** what would be sent, choices being typed one to a line */
  const tidied = () => ({
    ...content,
    questions: content.questions.map(question => ({
      ...question,
      choices:
        question.answerType === 'competency'
          ? question.choices
          : isChoice(question.answerType)
            ? question.choices.map(choice => choice.trim()).filter(Boolean)
            : [],
    })),
  });

  function check(sent: ReviewTemplateContent): string {
    if (!sent.name.trim()) return $LL.reviewNeedsName();
    if (!sent.reviewTypes.length) return $LL.reviewNeedsType();
    if (sent.ratingScale.some(label => !label.trim())) return $LL.reviewNeedsScale();
    if (!sent.questions.length) return $LL.reviewNeedsQuestion();
    for (const [index, question] of sent.questions.entries()) {
      const number = index + 1;
      if (!question.heading.trim()) return $LL.reviewNeedsHeading({ number });
      if (!question.reviewTypes.length) return $LL.reviewNeedsAsked({ number });
      const choices = new Set(question.choices);
      const wrongChoices =
        choices.size < 2 ||
        choices.size > 20 ||
        choices.size !== question.choices.length ||
        question.choices.some(choice => choice.length > 200);
      if (isChoice(question.answerType) && wrongChoices) {
        return $LL.reviewNeedsChoices({ number });
      }
    }
    return '';
  }

  function save(event: SubmitEvent) {
    event.preventDefault();
    const sent = tidied();
    problem = check(sent);
    if (problem) return;
    saving = true;
    onSave(sent).finally(() => (saving = false));
  }
</script>

<div class="mb-4 flex flex-wrap items-center justify-between gap-2">
  <HollowButton onClick={onCancel}>{$LL.reviewBackToTemplates()}</HollowButton>
  <HollowButton onClick={() => (preview = !preview)} testid="review-template-preview-toggle">
    {preview ? $LL.reviewKeepEditing() : $LL.reviewPreview()}
  </HollowButton>
</div>

{#if preview}
  <ReviewTemplatePreview content={tidied()} />
{:else}
  <form class="space-y-4" onsubmit={save} data-testid="review-template-builder" novalidate>
    <div class={cardClass}>
      <label class={labelClass}>
        {$LL.reviewTemplateName()}
        <input class={inputClass} bind:value={content.name} maxlength="100" />
      </label>
      <label class={labelClass}>
        {$LL.reviewTemplateDescription()}
        <textarea class={inputClass} rows="2" maxlength="2000" bind:value={content.description}></textarea>
      </label>
      <label class={labelClass}>
        {$LL.reviewTemplateInstructions()}
        <textarea class={inputClass} rows="2" maxlength="2000" bind:value={content.instructions}></textarea>
      </label>
      <fieldset class="flex flex-wrap gap-4">
        <legend class={labelClass}>{$LL.reviewUsedFor()}</legend>
        {#each reviewTypes as type (type)}
          <label class={tickClass}>
            <input type="checkbox" checked={content.reviewTypes.includes(type)} onchange={() => toggleTemplateType(type)} />
            {reviewTypeName($LL, type)}
          </label>
        {/each}
      </fieldset>
      <label class={labelClass}>
        {$LL.reviewRatingPoints()}
        <select
          class={inputClass}
          value={content.ratingScale.length}
          onchange={event => setPoints(Number(event.currentTarget.value))}
        >
          {#each [3, 4, 5] as points (points)}
            <option value={points}>{points}</option>
          {/each}
        </select>
      </label>
      <div class="grid gap-2 sm:grid-cols-3">
        {#each content.ratingScale as _, point (point)}
          <label class={labelClass}>
            {$LL.reviewRatingLabel({ point: point + 1 })}
            <input class={inputClass} bind:value={content.ratingScale[point]} maxlength="100" />
          </label>
        {/each}
      </div>
    </div>

    {#each content.questions as question, index (keys[index])}
      <fieldset class={cardClass} data-testid="review-question">
        <legend class="sr-only">{$LL.reviewQuestionNumber({ number: index + 1 })}</legend>
        <div class="flex flex-wrap items-center justify-between gap-2">
          <h3 class="font-semibold text-gray-900 dark:text-white">{$LL.reviewQuestionNumber({ number: index + 1 })}</h3>
          <div class="flex flex-wrap gap-2">
            <HollowButton onClick={() => move(index, index - 1)} disabled={index === 0}>{$LL.reviewMoveUp()}</HollowButton>
            <HollowButton onClick={() => move(index, index + 1)} disabled={index === content.questions.length - 1}>
              {$LL.reviewMoveDown()}
            </HollowButton>
            <HollowButton color="red" onClick={() => remove(index)}>{$LL.reviewRemoveQuestion()}</HollowButton>
          </div>
        </div>
        <label class={labelClass}>
          {$LL.reviewHeading()}
          <input class={inputClass} bind:value={question.heading} maxlength="200" />
        </label>
        {#if question.answerType === 'competency'}
          <div>
            <p class={labelClass}>{$LL.reviewAnswerCompetency()}</p>
            <ol class="list-decimal ps-6 text-sm text-gray-600 dark:text-gray-400">
              {#each question.choices as level, option (option)}
                <li class="whitespace-pre-line break-words">{level}</li>
              {/each}
            </ol>
          </div>
        {:else}
          <label class={labelClass}>
            {$LL.reviewAnswerTypeLabel()}
            <select class={inputClass} bind:value={question.answerType}>
              {#each answerTypes as type (type)}
                <option value={type}>{answerTypeName($LL, type)}</option>
              {/each}
            </select>
          </label>
        {/if}
        {#if isChoice(question.answerType)}
          <label class={labelClass}>
            {$LL.reviewChoices()}
            <textarea
              class={inputClass}
              rows="3"
              value={question.choices.join('\n')}
              oninput={event => (question.choices = event.currentTarget.value.split('\n'))}
            ></textarea>
          </label>
        {/if}
        <label class={labelClass}>
          {$LL.reviewStatement()}
          <textarea class={inputClass} rows="2" maxlength="2000" bind:value={question.statement}></textarea>
        </label>
        <label class={labelClass}>
          {$LL.reviewExample()}
          <textarea class={inputClass} rows="2" maxlength="2000" bind:value={question.example}></textarea>
        </label>
        <div class="flex flex-wrap gap-4">
          <label class={tickClass}>
            <input type="checkbox" bind:checked={question.required} />
            {$LL.reviewRequired()}
          </label>
          <label class={tickClass}>
            <input type="checkbox" bind:checked={question.hiddenFromSubject} />
            {$LL.reviewHideFromSubject()}
          </label>
        </div>
        <fieldset class="flex flex-wrap gap-4">
          <legend class={labelClass}>{$LL.reviewAskedIn()}</legend>
          {#each content.reviewTypes as type (type)}
            <label class={tickClass}>
              <input
                type="checkbox"
                checked={question.reviewTypes.includes(type)}
                onchange={() => (question.reviewTypes = toggled(question.reviewTypes, type))}
              />
              {reviewTypeName($LL, type)}
            </label>
          {/each}
        </fieldset>
      </fieldset>
    {/each}

    <div class="flex flex-wrap items-center justify-between gap-2">
      <HollowButton onClick={add} disabled={content.questions.length >= 50} testid="review-question-add">
        {$LL.reviewAddQuestion()}
      </HollowButton>
      {#if competencies.length > 0}
        <select
          class="{inputClass} !w-auto"
          aria-label={$LL.reviewAddCompetency()}
          onchange={event => addCompetency(event.currentTarget)}
          disabled={content.questions.length >= 50}
        >
          <option value="">{$LL.reviewAddCompetency()}</option>
          {#each competencies as competency (competency.id)}
            <option value={competency.id}>{competency.name}</option>
          {/each}
        </select>
      {/if}
      <p id="{id}-problem" class="text-sm font-semibold text-red-600 dark:text-red-400" role="status">{problem}</p>
      <SolidButton type="submit" disabled={!canSave || saving} testid="review-template-save">
        {$LL.reviewSaveTemplate()}
      </SolidButton>
    </div>
  </form>
{/if}
