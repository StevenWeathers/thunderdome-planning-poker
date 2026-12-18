<script lang="ts">
  import { onMount, tick } from 'svelte';
  import { X } from '@lucide/svelte';

  import LL from '../../i18n/i18n-svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import PrivateFeedbackEntry from './PrivateFeedbackEntry.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type {
    PrivateFeedback,
    PrivateFeedbackRequest,
    PrivateFeedbackRequests,
    PrivateFeedbackSubject,
    PrivateFeedbackUser,
  } from '../../types/privateFeedback';

  type Tab = 'received' | 'sent' | 'shared' | 'requests';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    initialTab?: Tab;
  }

  let { xfetch, notifications, initialTab = 'received' }: Props = $props();

  const id = $props.id();
  const pageSize = 20;
  const maxMessage = 2000;
  const maxPrompt = 500;
  const maxPeople = 10;

  // svelte-ignore state_referenced_locally
  let tab = $state<Tab>(initialTab);
  let people = $state<PrivateFeedbackUser[]>([]);
  let entries = $state<PrivateFeedback[]>([]);
  let count = $state(0);
  let loaded = $state(false);
  let requests = $state<PrivateFeedbackRequests>({ incoming: [], outgoing: [] });

  let mode = $state<'give' | 'ask'>('give');
  let recipient = $state('');
  let message = $state('');
  let asked = $state<PrivateFeedbackUser[]>([]);
  let prompt = $state('');
  let share = $state(false);
  let subjects = $state<PrivateFeedbackSubject[]>([]);
  /** who is asked about, empty being oneself */
  let about = $state('');
  /** the request about someone else that is being answered */
  let answeringAbout = $state<PrivateFeedbackRequest | null>(null);
  let saving = $state(false);

  let form: HTMLFormElement | undefined = $state();

  const subjectKey = (subject: PrivateFeedbackSubject) => `${subject.organizationId}:${subject.user.id}`;
  const subject = $derived(subjects.find(listed => subjectKey(listed) === about));
  const askable = $derived(
    people.filter(
      person =>
        (subject ? subject.askIds.includes(person.id) : person.canAsk) && !asked.some(chosen => chosen.id === person.id),
    ),
  );
  // what is sent to someone who has asked about themself answers them, however they were chosen
  const answering = $derived(
    answeringAbout?.requester.id === recipient
      ? answeringAbout
      : requests.incoming.find(request => request.canAnswer && !request.about && request.requester.id === recipient),
  );
  const leads = $derived(people.find(person => person.id === recipient)?.leads ?? []);
  const canShare = $derived(leads.length > 0 && !answering?.about);

  const loadError = () => notifications.danger($LL.privateFeedbackLoadError());
  const saveError = () => notifications.danger($LL.privateFeedbackSaveError());

  // only the answer to the latest request is shown, however they come back
  let listRequest = 0;

  function loadEntries(offset = 0) {
    if (tab === 'requests') return;
    const request = ++listRequest;

    xfetch(`/api/private-feedback?box=${tab}&limit=${pageSize}&offset=${offset}`)
      .then(res => res.json())
      .then(result => {
        if (request !== listRequest) return;
        const shown = new Set(offset ? entries.map(entry => entry.id) : []);
        const added = (result.data as PrivateFeedback[]).filter(entry => !shown.has(entry.id));
        entries = offset ? [...entries, ...added] : added;
        count = result.meta.count;
        loaded = true;
      })
      .catch(() => {
        if (request === listRequest) loadError();
      });
  }

  function loadRequests() {
    xfetch('/api/private-feedback/requests')
      .then(res => res.json())
      .then(result => {
        requests = result.data;
      })
      .catch(loadError);
  }

  function show(next: Tab) {
    tab = next;
    entries = [];
    count = 0;
    loaded = false;
    if (next === 'requests') loadRequests();
    else loadEntries();
  }

  async function answer(request: PrivateFeedbackRequest) {
    mode = 'give';
    answeringAbout = request.about ? request : null;
    recipient = request.requester.id;
    await tick();
    form?.querySelector('textarea')?.focus();
  }

  function addPerson(event: Event & { currentTarget: HTMLSelectElement }) {
    const person = people.find(candidate => candidate.id === event.currentTarget.value);
    if (person) asked = [...asked, person];
    event.currentTarget.value = '';
  }

  function give() {
    return xfetch('/api/private-feedback', {
      method: 'POST',
      body: { recipientId: recipient, message, requestId: answering?.id, shareWithLead: canShare && share },
    }).then(() => {
      recipient = '';
      share = false;
      answeringAbout = null;
      message = '';
      notifications.success($LL.privateFeedbackSent());
    });
  }

  function ask() {
    return xfetch('/api/private-feedback/requests', {
      method: 'POST',
      body: {
        userIds: asked.map(person => person.id),
        message: prompt,
        aboutId: subject?.user.id,
        organizationId: subject?.organizationId,
      },
    }).then(() => {
      asked = [];
      about = '';
      prompt = '';
      notifications.success($LL.privateFeedbackAsked());
    });
  }

  function submit(event: Event) {
    event.preventDefault();
    saving = true;

    (mode === 'give' ? give() : ask())
      .then(() => {
        loadRequests();
        loadEntries();
      })
      .catch(saveError)
      .finally(() => {
        saving = false;
      });
  }

  function open(entry: PrivateFeedback) {
    xfetch(`/api/private-feedback/${entry.id}/read`, { method: 'POST' })
      .then(res => res.json())
      .then(result => {
        entries = entries.map(shown => (shown.id === entry.id ? result.data : shown));
      })
      .catch(() => {
        // it may have been withdrawn since it was listed
        loadError();
        loadEntries();
      });
  }

  function withdraw(entry: PrivateFeedback) {
    xfetch(`/api/private-feedback/${entry.id}`, { method: 'DELETE' })
      .then(() => loadEntries())
      .catch(error => {
        if (error?.[1]?.status === 409) notifications.danger($LL.privateFeedbackAlreadyRead());
        else saveError();
        loadEntries();
      });
  }

  function removeRequest(requestId: string) {
    xfetch(`/api/private-feedback/requests/${requestId}`, { method: 'DELETE' })
      .then(() => {
        if (answeringAbout?.id === requestId) answeringAbout = null;
        loadRequests();
      })
      .catch(() => {
        saveError();
        loadRequests();
      });
  }

  onMount(() => {
    xfetch('/api/private-feedback/people')
      .then(res => res.json())
      .then(result => {
        people = result.data;
      })
      .catch(loadError);
    xfetch('/api/private-feedback/subjects')
      .then(res => res.json())
      .then(result => {
        subjects = result.data;
      })
      .catch(loadError);
    loadRequests();
    loadEntries();
  });

  const inputClass =
    'mt-1 block w-full rounded border border-gray-300 bg-white px-3 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300 dark:focus:border-yellow-400';
  const labelClass = 'block text-sm font-semibold text-gray-700 dark:text-gray-300';
  const toggleClass = (selected: boolean) =>
    `rounded-lg px-3 py-1.5 text-sm font-semibold focus:outline-none focus-visible:ring-2 focus-visible:ring-indigo-500 ${
      selected
        ? 'bg-indigo-100 text-indigo-800 dark:bg-indigo-900 dark:text-indigo-300'
        : 'text-gray-600 hover:bg-gray-100 dark:text-gray-300 dark:hover:bg-gray-700'
    }`;
</script>

{#snippet toggle(label: string, selected: boolean, onclick: () => void)}
  <button type="button" class={toggleClass(selected)} aria-pressed={selected} {onclick}>{label}</button>
{/snippet}

<div>
  <p class="mb-6 text-gray-600 dark:text-gray-300">{$LL.privateFeedbackDescription()}</p>

  {#if people.length}
    <form
      bind:this={form}
      class="mb-8 rounded-lg bg-white p-4 shadow dark:bg-gray-800"
      onsubmit={submit}
      data-testid="private-feedback-form"
    >
      <div class="mb-4 flex flex-wrap gap-2">
        {@render toggle($LL.privateFeedbackGive(), mode === 'give', () => (mode = 'give'))}
        {@render toggle($LL.privateFeedbackAsk(), mode === 'ask', () => (mode = 'ask'))}
      </div>

      {#if mode === 'give'}
        <div class={labelClass}>
          <label for="{id}-to">{$LL.privateFeedbackTo()}</label>
          <select
            id="{id}-to"
            class={inputClass}
            bind:value={recipient}
            onchange={() => (answeringAbout = null)}
            required
          >
            <option value="">{$LL.privateFeedbackChoosePerson()}</option>
            {#each people as person (person.id)}
              <option value={person.id}>{person.name}</option>
            {/each}
          </select>
        </div>
        {#if answering}
          <p class="mt-3 text-sm text-gray-600 dark:text-gray-300" data-testid="private-feedback-answering">
            {answering.about
              ? $LL.privateFeedbackAnsweringAbout({ name: answering.about.name })
              : $LL.privateFeedbackAnswering()}
            {#if answering.message}
              <span class="block whitespace-pre-wrap break-words italic">{answering.message}</span>
            {/if}
          </p>
        {/if}
        <div class="{labelClass} mt-4">
          <label for="{id}-message">{$LL.privateFeedbackMessage()}</label>
          <textarea id="{id}-message" class={inputClass} rows="5" maxlength={maxMessage} required bind:value={message}></textarea>
        </div>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{$LL.privateFeedbackSendHint()}</p>
        {#if canShare}
          <label class="mt-3 flex items-start gap-2 text-sm text-gray-700 dark:text-gray-300">
            <input type="checkbox" class="mt-1" bind:checked={share} data-testid="private-feedback-share" />
            {$LL.privateFeedbackShareWithLead({ names: leads.map(lead => lead.name).join(', ') })}
          </label>
        {/if}
      {:else}
        {#if subjects.length}
          <div class="{labelClass} mb-4">
            <label for="{id}-about">{$LL.privateFeedbackAbout()}</label>
            <select id="{id}-about" class={inputClass} bind:value={about} onchange={() => (asked = [])}>
              <option value="">{$LL.privateFeedbackAboutMe()}</option>
              {#each subjects as listed (subjectKey(listed))}
                <option value={subjectKey(listed)}>{listed.user.name} ({listed.organizationName})</option>
              {/each}
            </select>
            {#if subject}
              <p class="mt-1 text-sm font-normal text-gray-500 dark:text-gray-400">
                {$LL.privateFeedbackAboutHint({ name: subject.user.name })}
              </p>
            {/if}
          </div>
        {/if}
        <div class={labelClass}>
          <label for="{id}-from">{$LL.privateFeedbackFrom()}</label>
          <select id="{id}-from" class={inputClass} onchange={addPerson} disabled={asked.length >= maxPeople || !askable.length}>
            <option value="">{$LL.privateFeedbackChoosePerson()}</option>
            {#each askable as person (person.id)}
              <option value={person.id}>{person.name}</option>
            {/each}
          </select>
        </div>
        {#if asked.length}
          <ul class="mt-2 flex flex-wrap gap-2">
            {#each asked as person (person.id)}
              <li
                class="inline-flex items-center gap-1 rounded-full bg-indigo-100 py-1 pe-1 ps-3 text-sm text-indigo-800 dark:bg-indigo-900 dark:text-indigo-300"
              >
                {person.name}
                <button
                  type="button"
                  class="rounded-full p-0.5 hover:bg-indigo-200 dark:hover:bg-indigo-800"
                  aria-label={$LL.privateFeedbackRemovePerson({ name: person.name })}
                  onclick={() => (asked = asked.filter(chosen => chosen.id !== person.id))}
                >
                  <X class="h-4 w-4" aria-hidden="true" />
                </button>
              </li>
            {/each}
          </ul>
        {/if}
        <div class="{labelClass} mt-4">
          <label for="{id}-prompt">{subject ? $LL.privateFeedbackPromptAbout() : $LL.privateFeedbackPrompt()}</label>
          <textarea id="{id}-prompt" class={inputClass} rows="3" maxlength={maxPrompt} bind:value={prompt}></textarea>
        </div>
      {/if}

      <div class="mt-4 text-end">
        <SolidButton
          type="submit"
          disabled={saving || (mode === 'give' ? !recipient || !message.trim() : !asked.length)}
          testid="private-feedback-submit"
        >
          {mode === 'give' ? $LL.privateFeedbackSendButton() : $LL.privateFeedbackAskButton()}
        </SolidButton>
      </div>
    </form>
  {/if}

  <div class="mb-4 flex flex-wrap gap-2">
    {@render toggle($LL.privateFeedbackReceived(), tab === 'received', () => show('received'))}
    {@render toggle($LL.privateFeedbackSentTab(), tab === 'sent', () => show('sent'))}
    {@render toggle($LL.privateFeedbackSharedTab(), tab === 'shared', () => show('shared'))}
    {@render toggle(
      $LL.privateFeedbackRequests() + (requests.incoming.length ? ` (${requests.incoming.length})` : ''),
      tab === 'requests',
      () => show('requests'),
    )}
  </div>

  {#if tab === 'requests'}
    <div class="space-y-4">
      {#each requests.incoming as request (request.id)}
        <article class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="private-feedback-request">
          <p class="font-semibold text-gray-900 dark:text-white">
            {request.about
              ? $LL.privateFeedbackAsksYouAbout({ name: request.requester.name, about: request.about.name })
              : $LL.privateFeedbackAsksYou({ name: request.requester.name })}
          </p>
          {#if request.message}
            <p class="mt-2 whitespace-pre-wrap break-words text-gray-800 dark:text-gray-200">{request.message}</p>
          {/if}
          {#if !request.canAnswer}
            <p class="mt-2 text-sm italic text-gray-500 dark:text-gray-400">{$LL.privateFeedbackCantAnswer()}</p>
          {/if}
          <div class="mt-3 flex flex-wrap justify-end gap-2">
            <HollowButton onClick={() => removeRequest(request.id)}>{$LL.privateFeedbackDecline()}</HollowButton>
            {#if request.canAnswer}
              <SolidButton onClick={() => answer(request)}>{$LL.privateFeedbackWrite()}</SolidButton>
            {/if}
          </div>
        </article>
      {/each}
      {#each requests.outgoing as request (request.id)}
        <article class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="private-feedback-request">
          <p class="font-semibold text-gray-900 dark:text-white">
            {request.about
              ? $LL.privateFeedbackYouAskedAbout({ name: request.responder.name, about: request.about.name })
              : $LL.privateFeedbackYouAsked({ name: request.responder.name })}
          </p>
          {#if request.message}
            <p class="mt-2 whitespace-pre-wrap break-words text-gray-800 dark:text-gray-200">{request.message}</p>
          {/if}
          <div class="mt-3 text-end">
            <HollowButton onClick={() => removeRequest(request.id)}>{$LL.privateFeedbackCancelRequest()}</HollowButton>
          </div>
        </article>
      {/each}
      {#if !requests.incoming.length && !requests.outgoing.length}
        <p class="text-gray-600 dark:text-gray-300">{$LL.privateFeedbackNoRequests()}</p>
      {/if}
    </div>
  {:else}
    <div class="space-y-4">
      {#each entries as entry (entry.id)}
        <PrivateFeedbackEntry feedback={entry} box={tab} onOpen={() => open(entry)} onWithdraw={() => withdraw(entry)} />
      {:else}
        {#if loaded}
          <p class="text-gray-600 dark:text-gray-300">{$LL.privateFeedbackEmpty()}</p>
        {/if}
      {/each}
    </div>
    {#if entries.length < count}
      <div class="mt-4 text-center">
        <HollowButton onClick={() => loadEntries(entries.length)}>{$LL.privateFeedbackLoadMore()}</HollowButton>
      </div>
    {/if}
  {/if}
</div>
