<script lang="ts">
  import { onMount } from 'svelte';
  import LL, { locale } from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { user } from '../../stores';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import { formatDay } from '../reviewCycle/reviewCycles';
  import { frequencies, frequencyKeys, pointKeys, today } from './oneOnOnes';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { OneOnOneDetail, OneOnOneItem, OneOnOneTalkingPoint } from '../../types/oneOnOne';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    oneOnOneId: string;
  }

  let { xfetch, notifications, oneOnOneId }: Props = $props();

  let detail = $state.raw<OneOnOneDetail | null>(null);
  let points = $state.raw<OneOnOneTalkingPoint[]>([]);
  let notFound = $state(false);
  let topic = $state('');
  let point = $state('');
  let action = $state('');
  let assigneeId = $state('');
  let date = $state(today());
  let notes = $state<Record<string, string>>({});
  let removing = $state.raw<{ meetingId: string; itemId: string } | null>(null);
  let pointsAsked = false;

  const path = $derived(`/api/one-on-ones/${oneOnOneId}`);
  const open = $derived(detail?.meetings.find(m => !m.closed));
  const held = $derived(detail?.meetings.filter(m => m.closed) ?? []);
  const otherName = $derived(detail?.otherName || $LL.oneOnOneDeletedPerson());

  function show(found: OneOnOneDetail) {
    // what is being typed stays
    for (const meeting of found.meetings) {
      const before = detail?.meetings.find(m => m.id === meeting.id);
      if (!before || notes[meeting.id] === before.note) notes[meeting.id] = meeting.note;
    }
    detail = found;
    // there is something to bring once it takes changes, which accepting does
    if (found.canWrite && !pointsAsked) {
      pointsAsked = true;
      xfetch(`${path}/talking-points`)
        .then(res => res.json())
        .then(result => (points = result.data))
        .catch(() => {});
    }
  }

  function send(url: string, method: string, body?: object) {
    return xfetch(url, { method, body })
      .then(res => res.json())
      .then(result => {
        show(result.data);
        return true;
      })
      .catch(() => {
        notifications.danger($LL.oneOnOneSaveError());
        return false;
      });
  }

  const meetingPath = (id: string) => `${path}/meetings/${id}`;

  function addTopic(event: Event) {
    event.preventDefault();
    const [refType, refId] = point ? point.split(':') : ['', ''];
    send(`${meetingPath(open!.id)}/items`, 'POST', { kind: 'topic', content: topic, refType, refId }).then(saved => {
      if (saved) topic = point = '';
    });
  }

  function addAction(event: Event) {
    event.preventDefault();
    send(`${meetingPath(open!.id)}/items`, 'POST', { kind: 'action', content: action, assigneeId }).then(saved => {
      if (saved) action = assigneeId = '';
    });
  }

  function saveNote(id: string) {
    send(`${meetingPath(id)}/note`, 'PUT', { content: notes[id] }).then(saved => {
      if (saved) notifications.success($LL.oneOnOneNoteSaved());
    });
  }

  const assigneeName = (id: string) => (id === $user.id ? $user.name : id === detail?.otherId ? otherName : '');

  const fieldClass =
    'w-full rounded border border-gray-300 bg-white px-4 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300';
  const labelClass = 'mb-1 block text-sm font-bold text-gray-700 dark:text-gray-400';
  const muted = 'text-sm text-gray-600 dark:text-gray-400';
  const card = 'rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800';

  onMount(() => {
    xfetch(path)
      .then(res => res.json())
      .then(result => show(result.data))
      .catch(error => {
        if (error?.[1]?.status === 404) notFound = true;
        else notifications.danger($LL.oneOnOneLoadError());
      });
  });
</script>

{#snippet items(list: OneOnOneItem[], meetingId: string, editable: boolean)}
  <ul class="space-y-1">
    {#each list as item (item.id)}
      <li class="flex items-start gap-2 text-gray-800 dark:text-gray-200" data-testid="one-on-one-item">
        <input
          type="checkbox"
          class="mt-1"
          checked={item.done}
          disabled={!editable}
          aria-label="{$LL.oneOnOneDone()}: {item.content || item.refTitle}"
          onchange={e => {
            const box = e.currentTarget;
            send(`${meetingPath(meetingId)}/items/${item.id}`, 'PUT', { done: box.checked }).then(saved => {
              if (!saved) box.checked = item.done;
            });
          }}
        />
        <span class="grow break-words" class:line-through={item.done} dir="auto">
          {#if item.refType}
            <span class={muted}>{$LL[pointKeys[item.refType]]()}:</span>
            <bdi>{item.refTitle || $LL.oneOnOneRefHidden()}</bdi>
            {#if item.content}·{/if}
          {/if}
          {item.content}
          {#if item.assigneeId}<span class={muted}>({assigneeName(item.assigneeId)})</span>{/if}
        </span>
        {#if editable && item.authorId === $user.id}
          <button
            type="button"
            class="text-sm text-red-600 hover:underline dark:text-red-400"
            aria-label="{$LL.delete()} {item.content || item.refTitle}"
            onclick={() => (removing = { meetingId, itemId: item.id })}>{$LL.delete()}</button
          >
        {/if}
      </li>
    {/each}
  </ul>
{/snippet}

{#snippet note(meetingId: string, editable: boolean)}
  <div class="mt-3">
    <label class={labelClass} for="note-{meetingId}">{$LL.oneOnOneNote()}</label>
    <textarea
      class={fieldClass}
      id="note-{meetingId}"
      rows="3"
      maxlength="10000"
      readonly={!editable}
      bind:value={notes[meetingId]}
      dir="auto"></textarea>
    {#if editable}
      <div class="mt-1 text-right">
        <HollowButton onClick={() => saveNote(meetingId)} testid="one-on-one-note-save">
          {$LL.oneOnOneNoteSave()}
        </HollowButton>
      </div>
    {/if}
  </div>
{/snippet}

<a class="text-blue-600 hover:underline dark:text-sky-400" href={appRoutes.oneOnOnes}>{$LL.oneOnOneBack()}</a>

{#if notFound}
  <p class="mt-4 text-gray-600 dark:text-gray-400">{$LL.oneOnOneNotFound()}</p>
{:else if detail}
  <header class="my-4 flex flex-wrap items-end gap-3">
    <div class="grow">
      <h1 class="text-3xl font-semibold font-rajdhani break-words dark:text-white">{otherName}</h1>
      <p class={muted}>{detail.organizationName}</p>
      {#if detail.requested}
        <p class="text-gray-800 dark:text-gray-200">
          {detail.requestedByMe ? $LL.oneOnOneWaiting() : $LL.oneOnOneAsked()}
        </p>
      {:else if !detail.canWrite}
        <p class="font-semibold text-gray-900 dark:text-white">{$LL.oneOnOneEndedAbout()}</p>
      {/if}
    </div>
    {#if detail.requested && !detail.requestedByMe}
      <SolidButton onClick={() => send(`${path}/accept`, 'POST')}>{$LL.oneOnOneAccept()}</SolidButton>
    {/if}
    {#if detail.canWrite}
      <div>
        <label class={labelClass} for="oneOnOneRepeat">{$LL.oneOnOneRepeats()}</label>
        <SelectInput
          value={detail.frequency}
          onchange={(e: Event) => {
            const select = e.target as HTMLSelectElement;
            send(path, 'PUT', { frequency: select.value }).then(saved => {
              if (!saved) select.value = detail!.frequency;
            });
          }}
          id="oneOnOneRepeat"
        >
          {#each frequencies as option (option)}
            <option value={option}>{$LL[frequencyKeys[option]]()}</option>
          {/each}
        </SelectInput>
      </div>
    {/if}
  </header>

  {#if open}
    <section class={card} data-testid="one-on-one-meeting">
      <div class="flex flex-wrap items-center gap-3">
        <h2 class="grow text-xl font-semibold uppercase font-rajdhani dark:text-white">
          {formatDay($locale, open.date)}
        </h2>
        {#if detail.canWrite}
          <input
            class="rounded border border-gray-300 bg-white px-2 py-1 text-gray-700 dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300"
            type="date"
            value={open.date}
            aria-label={$LL.oneOnOneDate()}
            onchange={e =>
              e.currentTarget.value && send(meetingPath(open.id), 'PUT', { date: e.currentTarget.value })}
          />
          <SolidButton onClick={() => send(`${meetingPath(open.id)}/close`, 'POST')} testid="one-on-one-close">
            {$LL.oneOnOneClose()}
          </SolidButton>
        {/if}
      </div>

      <h3 class="mt-3 font-semibold text-gray-900 dark:text-white">{$LL.oneOnOneAgenda()}</h3>
      {@render items(
        open.items.filter(i => i.kind === 'topic'),
        open.id,
        detail.canWrite,
      )}
      {#if detail.canWrite}
        <form class="mt-2 flex flex-wrap gap-2" onsubmit={addTopic}>
          <input
            class="{fieldClass} !w-auto grow"
            bind:value={topic}
            maxlength="2000"
            aria-label={$LL.oneOnOneTopic()}
            placeholder={$LL.oneOnOneTopic()}
          />
          {#if points.length > 0}
            <div class="w-60">
              <SelectInput bind:value={point} aria-label={$LL.oneOnOneTalkingPoint()}>
                <option value="">{$LL.oneOnOneTalkingPoint()}</option>
                {#each points as option (option.type + option.id)}
                  <option value="{option.type}:{option.id}">{$LL[pointKeys[option.type]]()}: {option.title}</option>
                {/each}
              </SelectInput>
            </div>
          {/if}
          <HollowButton type="submit" disabled={!topic.trim() && !point} testid="one-on-one-topic-add">
            {$LL.oneOnOneAddTopic()}
          </HollowButton>
        </form>
      {/if}

      <h3 class="mt-4 font-semibold text-gray-900 dark:text-white">{$LL.oneOnOneActions()}</h3>
      {@render items(
        open.items.filter(i => i.kind === 'action'),
        open.id,
        detail.canWrite,
      )}
      {#if detail.canWrite}
        <form class="mt-2 flex flex-wrap gap-2" onsubmit={addAction}>
          <input
            class="{fieldClass} !w-auto grow"
            bind:value={action}
            maxlength="2000"
            aria-label={$LL.oneOnOneAction()}
            placeholder={$LL.oneOnOneAction()}
          />
          <div class="w-48">
            <SelectInput bind:value={assigneeId} aria-label={$LL.oneOnOneAssignee()}>
              <option value="">{$LL.oneOnOneAssignee()}</option>
              <option value={$user.id}>{$user.name}</option>
              <option value={detail.otherId}>{otherName}</option>
            </SelectInput>
          </div>
          <HollowButton type="submit" disabled={!action.trim()} testid="one-on-one-action-add">
            {$LL.oneOnOneAddAction()}
          </HollowButton>
        </form>
      {/if}

      {@render note(open.id, detail.canWrite)}
    </section>
  {:else if detail.canWrite}
    <form
      class="{card} flex flex-wrap items-end gap-2"
      onsubmit={e => {
        e.preventDefault();
        send(`${path}/meetings`, 'POST', { date });
      }}
    >
      <div>
        <label class={labelClass} for="nextDate">{$LL.oneOnOneDate()}</label>
        <input class={fieldClass} type="date" id="nextDate" bind:value={date} required />
      </div>
      <SolidButton type="submit" testid="one-on-one-plan">{$LL.oneOnOnePlan()}</SolidButton>
    </form>
  {/if}

  {#if held.length > 0}
    <h2 class="mb-2 mt-6 text-xl font-semibold uppercase font-rajdhani dark:text-white">{$LL.oneOnOnePast()}</h2>
    <ul class="space-y-2">
      {#each held as meeting (meeting.id)}
        <li>
          <details class={card} data-testid="one-on-one-past">
            <summary class="cursor-pointer font-semibold text-gray-900 dark:text-white">
              {formatDay($locale, meeting.date)}
            </summary>
            <div class="mt-2">
              {@render items(meeting.items, meeting.id, false)}
              {@render note(meeting.id, detail.canWrite)}
            </div>
          </details>
        </li>
      {/each}
    </ul>
  {/if}
{/if}

{#if removing}
  <DeleteConfirmation
    confirmText={$LL.oneOnOneItemDeleteConfirm()}
    confirmBtnText={$LL.delete()}
    toggleDelete={() => (removing = null)}
    handleDelete={() => {
      const { meetingId, itemId } = removing!;
      removing = null;
      send(`${meetingPath(meetingId)}/items/${itemId}`, 'DELETE');
    }}
  />
{/if}
