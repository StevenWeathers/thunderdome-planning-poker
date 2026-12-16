<script lang="ts">
  import { onMount } from 'svelte';
  import { ArrowLeft, Check, ChevronUp, Lock } from '@lucide/svelte';
  import CommentEditor from '../workitem/CommentEditor.svelte';
  import RichText from '../workitem/RichText.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import Modal from '../global/Modal.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import WikiQuestionForm from './WikiQuestionForm.svelte';
  import { pageOptionLabel, pageOptions } from './pageOptions';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WikiAnswer, WikiLabel, WikiPageSummary, WikiQuestion, WikiQuestionInput } from '../../types/wiki';

  // One question with its answers, which can be voted for, chosen as the answer, and made a wiki page.
  interface Props {
    /** the API of the wiki, such as /api/teams/{id}/wiki */
    wikiPath: string;
    /** the address of the wiki, a page's is under it */
    basePath: string;
    questionId: string;
    canWrite: boolean;
    isAdmin: boolean;
    pages: WikiPageSummary[] | null;
    labels: WikiLabel[];
    people?: { id: string; name: string }[];
    uploadImage?: (file: File) => Promise<string>;
    xfetch: ApiClient;
    notifications: NotificationService;
    onBack: () => void;
    /** the question was deleted or changed, so a list of them is out of date */
    onChanged?: () => void;
  }

  let {
    wikiPath,
    basePath,
    questionId,
    canWrite,
    isAdmin,
    pages,
    labels,
    people = [],
    uploadImage,
    xfetch,
    notifications,
    onBack,
    onChanged = () => {},
  }: Props = $props();

  const questionPath = $derived(`${wikiPath}/questions/${questionId}`);
  const watchPath = $derived(`/api/users/${$user.id}/wiki-question-watches/${questionId}`);

  let question = $state.raw<WikiQuestion | null>(null);
  let missing = $state(false);
  let editing = $state(false);
  let deleting = $state(false);
  let deletingAnswer = $state<string | null>(null);
  let editingAnswer = $state<string | null>(null);
  let promoting = $state<WikiAnswer | null>(null);

  const mine = $derived(!!question && question.askerId === $user.id);
  const labelNames = $derived(
    question ? labels.filter(label => question!.labelIds.includes(label.id)).map(label => label.name) : [],
  );

  function load() {
    return xfetch(questionPath)
      .then(res => res.json())
      .then(result => {
        question = result.data;
        missing = false;
      })
      .catch((error: any) => {
        if (error?.[1]?.status === 404) {
          missing = true;
          return;
        }
        notifications.danger($LL.wikiQuestionLoadError());
      });
  }

  onMount(() => {
    load();
  });

  // what changed is read back, along with what others have done meanwhile
  function change(url: string, options?: Parameters<ApiClient>[1], failure = $LL.wikiQuestionError()) {
    return xfetch(url, options)
      .then(() => load())
      .then(onChanged)
      .catch(() => {
        notifications.danger(failure);
        return Promise.reject();
      });
  }

  function save(input: WikiQuestionInput) {
    return change(questionPath, { method: 'PUT', body: input }).then(() => (editing = false));
  }

  const setWatch = (watching: boolean) =>
    change(watchPath, { method: watching ? 'PUT' : 'DELETE' }).catch(() => {});
  const setClosed = (closed: boolean) =>
    change(`${questionPath}/closed`, { method: 'PUT', body: { closed } }).catch(() => {});
  const accept = (answer: WikiAnswer) =>
    change(`${questionPath}/accepted`, { method: 'PUT', body: { answerId: answer.accepted ? '' : answer.id } }).catch(
      () => {},
    );
  const vote = (answer: WikiAnswer) =>
    change(`${questionPath}/answers/${answer.id}/vote`, { method: 'PUT', body: { voted: !answer.voted } }, $LL.wikiAnswerError()).catch(
      () => {},
    );
  const postAnswer = (bodyHtml: string) =>
    change(`${questionPath}/answers`, { method: 'POST', body: { bodyHtml } }, $LL.wikiAnswerError());
  const saveAnswer = (answer: WikiAnswer, bodyHtml: string) =>
    change(`${questionPath}/answers/${answer.id}`, { method: 'PUT', body: { bodyHtml } }, $LL.wikiAnswerError()).then(
      () => (editingAnswer = null),
    );

  function remove() {
    deleting = false;
    xfetch(questionPath, { method: 'DELETE' })
      .then(() => {
        onChanged();
        onBack();
      })
      .catch(() => notifications.danger($LL.wikiQuestionError()));
  }

  function removeAnswer() {
    const id = deletingAnswer;
    deletingAnswer = null;
    change(`${questionPath}/answers/${id}`, { method: 'DELETE' }, $LL.wikiAnswerError()).catch(() => {});
  }

  // where an accepted answer goes in the wiki
  let promoteMode = $state<'new' | 'existing'>('new');
  let promoteParent = $state('');
  let promotePage = $state('');
  let promoteTitle = $state('');
  let promoteSaving = $state(false);
  const options = $derived(pageOptions(pages));

  function startPromote(answer: WikiAnswer) {
    promoteMode = 'new';
    promoteParent = '';
    promotePage = '';
    promoteTitle = question?.title ?? '';
    promoting = answer;
  }

  function promote(event: Event) {
    event.preventDefault();
    const answer = promoting!;
    promoteSaving = true;
    const body =
      promoteMode === 'existing'
        ? { pageId: promotePage }
        : { parentId: promoteParent || undefined, title: promoteTitle.trim() || undefined };
    xfetch(`${questionPath}/answers/${answer.id}/promote`, { method: 'POST', body })
      .then(() => {
        notifications.success($LL.wikiAnswerPromoteDone());
        promoting = null;
        return load();
      })
      .catch(() => notifications.danger($LL.wikiAnswerError()))
      .finally(() => (promoteSaving = false));
  }

  const day = (date: string) => new Date(date).toLocaleDateString();
  const labelClass = 'mb-1 block font-semibold text-gray-700 dark:text-gray-400';
  const linkClass = 'text-blue-600 hover:underline dark:text-sky-400';
  const smallButton =
    'inline-flex items-center gap-1 rounded px-2 py-1 text-sm hover:bg-gray-200 disabled:cursor-not-allowed disabled:opacity-50 dark:hover:bg-gray-700';
</script>

<section class="space-y-4" aria-label={question?.title ?? $LL.wikiQuestions()} data-testid="wiki-question-view">
  <button type="button" class="{smallButton} -ms-2" onclick={onBack} data-testid="wiki-question-back">
    <ArrowLeft class="h-4 w-4 rtl:rotate-180" aria-hidden="true" />
    {$LL.wikiQuestionBack()}
  </button>

  {#if missing}
    <p data-testid="wiki-question-missing">{$LL.wikiQuestionNoneFound()}</p>
  {:else if !question}
    <p class="text-gray-500 dark:text-gray-400">…</p>
  {:else if editing}
    <WikiQuestionForm
      initial={{ title: question.title, bodyHtml: question.bodyHtml, pageId: question.pageId, labelIds: question.labelIds }}
      {pages}
      {labels}
      {people}
      {uploadImage}
      submitLabel={$LL.save()}
      onSubmit={save}
      onCancel={() => (editing = false)}
    />
  {:else}
    <header class="space-y-2">
      <h2 class="break-words text-2xl font-semibold dark:text-white" data-testid="wiki-question-heading">
        {question.title}
      </h2>
      <p class="flex flex-wrap items-center gap-x-3 gap-y-1 text-sm text-gray-600 dark:text-gray-400">
        <span>{$LL.wikiQuestionAskedBy({ name: question.askerName || '—', date: day(question.createdDate) })}</span>
        {#if question.closed}
          <span class="inline-flex items-center gap-1 font-semibold" data-testid="wiki-question-closed">
            <Lock class="h-4 w-4" aria-hidden="true" />
            {$LL.wikiQuestionClosed()}
          </span>
        {/if}
        {#if question.accepted}
          <span class="inline-flex items-center gap-1 font-semibold text-green-700 dark:text-green-400">
            <Check class="h-4 w-4" aria-hidden="true" />
            {$LL.wikiQuestionAccepted()}
          </span>
        {/if}
        {#if question.pageId}
          <a class={linkClass} href="{basePath}/{question.pageId}" data-testid="wiki-question-page-link">
            {question.pageTitle}
          </a>
        {/if}
        {#each labelNames as name (name)}
          <span class="rounded bg-gray-200 px-2 py-0.5 dark:bg-gray-700">{name}</span>
        {/each}
      </p>
      <div class="flex flex-wrap gap-1">
        <button type="button" class={smallButton} onclick={() => setWatch(!question!.watching)} data-testid="wiki-question-watch">
          {question.watching ? $LL.wikiQuestionUnfollow() : $LL.wikiQuestionFollow()}
        </button>
        {#if canWrite}
          <button type="button" class={smallButton} onclick={() => (editing = true)} data-testid="wiki-question-edit">
            {$LL.edit()}
          </button>
          <button type="button" class={smallButton} onclick={() => setClosed(!question!.closed)} data-testid="wiki-question-close">
            {question.closed ? $LL.wikiQuestionReopen() : $LL.wikiQuestionClose()}
          </button>
        {/if}
        {#if canWrite && (mine || isAdmin)}
          <button type="button" class={smallButton} onclick={() => (deleting = true)} data-testid="wiki-question-delete">
            {$LL.delete()}
          </button>
        {/if}
      </div>
    </header>

    {#if question.bodyHtml}
      <div class="rounded-lg bg-white p-4 shadow dark:bg-gray-800">
        <RichText html={question.bodyHtml} testid="wiki-question-body" />
      </div>
    {/if}

    <h3 class="text-xl font-semibold dark:text-white">{$LL.wikiQuestionAnswerCount({ count: question.answers.length })}</h3>

    <ul class="space-y-3">
      {#each question.answers as answer (answer.id)}
        <li
          class="flex gap-3 rounded-lg bg-white p-4 shadow dark:bg-gray-800 {answer.accepted
            ? 'ring-2 ring-green-500 dark:ring-green-400'
            : ''}"
          data-testid="wiki-answer"
          data-accepted={answer.accepted}
        >
          <div class="flex w-12 shrink-0 flex-col items-center gap-1">
            <button
              type="button"
              class="rounded p-1 hover:bg-gray-200 disabled:cursor-not-allowed disabled:opacity-40 dark:hover:bg-gray-700 {answer.voted
                ? 'text-indigo-600 dark:text-yellow-400'
                : ''}"
              aria-label={$LL.wikiAnswerVote()}
              aria-pressed={answer.voted}
              disabled={!canWrite || answer.userId === $user.id}
              onclick={() => vote(answer)}
              data-testid="wiki-answer-vote"
            >
              <ChevronUp class="h-6 w-6" aria-hidden="true" />
            </button>
            <span class="font-semibold" aria-label={$LL.wikiAnswerVotes({ count: answer.votes })} data-testid="wiki-answer-votes">
              {answer.votes}
            </span>
            {#if answer.accepted}
              <Check class="h-6 w-6 text-green-600 dark:text-green-400" aria-label={$LL.wikiQuestionAccepted()} />
            {/if}
          </div>
          <div class="min-w-0 flex-1 space-y-2">
            {#if editingAnswer === answer.id}
              <CommentEditor
                content={answer.bodyHtml}
                label={$LL.wikiAnswerYours()}
                submitLabel={$LL.save()}
                {uploadImage}
                {people}
                onSubmit={html => saveAnswer(answer, html)}
                onCancel={() => (editingAnswer = null)}
              />
            {:else}
              <RichText html={answer.bodyHtml} />
              <p class="flex flex-wrap items-center gap-x-3 text-sm text-gray-600 dark:text-gray-400">
                <span>{answer.userName || '—'} · {day(answer.createdDate)}</span>
                {#if answer.promotedPageId}
                  <a class={linkClass} href="{basePath}/{answer.promotedPageId}" data-testid="wiki-answer-promoted">
                    {$LL.wikiAnswerPromotedTo({ page: answer.promotedPageTitle })}
                  </a>
                {/if}
              </p>
              <div class="flex flex-wrap gap-1">
                {#if canWrite}
                  <button type="button" class={smallButton} onclick={() => accept(answer)} data-testid="wiki-answer-accept">
                    {answer.accepted ? $LL.wikiAnswerUnaccept() : $LL.wikiAnswerAccept()}
                  </button>
                {/if}
                {#if canWrite && answer.accepted}
                  <button type="button" class={smallButton} onclick={() => startPromote(answer)} data-testid="wiki-answer-promote">
                    {$LL.wikiAnswerPromote()}
                  </button>
                {/if}
                {#if canWrite && (answer.userId === $user.id || isAdmin)}
                  <button type="button" class={smallButton} onclick={() => (editingAnswer = answer.id)} data-testid="wiki-answer-edit">
                    {$LL.edit()}
                  </button>
                  <button type="button" class={smallButton} onclick={() => (deletingAnswer = answer.id)} data-testid="wiki-answer-delete">
                    {$LL.delete()}
                  </button>
                {/if}
              </div>
            {/if}
          </div>
        </li>
      {/each}
    </ul>

    {#if question.closed}
      <p class="text-gray-600 dark:text-gray-400">{$LL.wikiQuestionClosedNotice()}</p>
    {:else if canWrite}
      <div class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="wiki-answer-form">
        <h3 class="mb-2 text-lg font-semibold dark:text-white">{$LL.wikiAnswerYours()}</h3>
        {#key question.answers.length}
          <CommentEditor
            label={$LL.wikiAnswerYours()}
            submitLabel={$LL.wikiAnswerPost()}
            {uploadImage}
            {people}
            onSubmit={postAnswer}
            onCancel={() => {}}
          />
        {/key}
      </div>
    {/if}
  {/if}
</section>

{#if deleting}
  <DeleteConfirmation
    toggleDelete={() => (deleting = false)}
    handleDelete={remove}
    confirmText={$LL.wikiQuestionDeleteConfirm()}
    confirmBtnText={$LL.delete()}
    permanent={true}
  />
{/if}

{#if deletingAnswer}
  <DeleteConfirmation
    toggleDelete={() => (deletingAnswer = null)}
    handleDelete={removeAnswer}
    confirmText={$LL.wikiAnswerDeleteConfirm()}
    confirmBtnText={$LL.delete()}
    permanent={true}
  />
{/if}

{#if promoting}
  <Modal closeModal={() => (promoting = null)} ariaLabel={$LL.wikiAnswerPromote()} widthClasses="md:w-1/2">
    <form class="space-y-4 text-gray-800 dark:text-gray-200" onsubmit={promote} data-testid="wiki-answer-promote-form">
      <h2 class="text-xl font-semibold">{$LL.wikiAnswerPromote()}</h2>
      <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.wikiAnswerPromoteHint()}</p>
      <div class="space-y-1">
        <label class="flex items-center gap-2">
          <input type="radio" name="wikiPromoteMode" value="new" bind:group={promoteMode} data-testid="wiki-promote-new" />
          {$LL.wikiAnswerPromoteNew()}
        </label>
        <label class="flex items-center gap-2">
          <input type="radio" name="wikiPromoteMode" value="existing" bind:group={promoteMode} data-testid="wiki-promote-existing" />
          {$LL.wikiAnswerPromoteExisting()}
        </label>
      </div>
      {#if promoteMode === 'new'}
        <div>
          <label class={labelClass} for="wikiPromoteTitle">{$LL.wikiAnswerPromoteTitle()}</label>
          <TextInput id="wikiPromoteTitle" bind:value={promoteTitle} maxlength="200" autocomplete="off" data-testid="wiki-promote-title" />
        </div>
        <div>
          <label class={labelClass} for="wikiPromoteParent">{$LL.wikiAnswerPromoteUnder()}</label>
          <SelectInput id="wikiPromoteParent" bind:value={promoteParent} data-testid="wiki-promote-parent">
            <option value="">{$LL.wikiAnswerPromoteTop()}</option>
            {#each options as option (option.id)}
              <option value={option.id}>{pageOptionLabel(option)}</option>
            {/each}
          </SelectInput>
        </div>
      {:else}
        <div>
          <label class={labelClass} for="wikiPromotePage">{$LL.wikiQuestionPage()}</label>
          <SelectInput id="wikiPromotePage" bind:value={promotePage} data-testid="wiki-promote-page">
            <option value="" disabled>—</option>
            {#each options as option (option.id)}
              <option value={option.id}>{pageOptionLabel(option)}</option>
            {/each}
          </SelectInput>
        </div>
      {/if}
      <div class="flex justify-end gap-2">
        <HollowButton onClick={() => (promoting = null)}>{$LL.cancel()}</HollowButton>
        <SolidButton
          type="submit"
          disabled={promoteSaving || (promoteMode === 'existing' && !promotePage) || (promoteMode === 'new' && !promoteTitle.trim())}
          testid="wiki-promote-submit"
        >
          {$LL.wikiAnswerPromote()}
        </SolidButton>
      </div>
    </form>
  </Modal>
{/if}
