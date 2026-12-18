<script lang="ts">
  import { onMount } from 'svelte';
  import { SvelteMap } from 'svelte/reactivity';
  import { X } from '@lucide/svelte';

  import LL from '../../i18n/i18n-svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import ShoutoutCard from './ShoutoutCard.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { Shoutout, ShoutoutAudience, ShoutoutAudienceType, ShoutoutUser, CompanyValue } from '../../types/shoutout';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** keeps the board to one team, department or organization */
    audience?: { type: ShoutoutAudienceType; id: string };
  }

  let { xfetch, notifications, audience = undefined }: Props = $props();

  const id = $props.id();
  const pageSize = 20;
  const maxMessage = 500;
  const maxRecipients = 20;
  const maxValues = 5;

  let audiences = $state<ShoutoutAudience[]>([]);
  let entries = $state<Shoutout[]>([]);
  let count = $state(0);
  let loaded = $state(false);
  let unavailable = $state(false);
  let filter = $state('');
  let valueFilter = $state('');
  /** every value seen on a shoutout, so the one filtered to keeps its name when none are left showing */
  const seenValues = new SvelteMap<string, CompanyValue>();
  /** the company values ticked for the shoutout being written */
  let chosenValues = $state<string[]>([]);

  let shareWith = $state('');
  let people = $state<ShoutoutUser[]>([]);
  let recipients = $state<ShoutoutUser[]>([]);
  let message = $state('');
  let saving = $state(false);

  const key = (of: { type: string; id: string }) => `${of.type}:${of.id}`;
  const fixed = $derived(audience && audiences.find(listed => key(listed) === key(audience)));
  // praise is given by those taking part, never by viewers or those only looking in
  const postable = $derived(audiences.filter(listed => listed.canPost));
  const canPost = $derived(audience ? !!fixed?.canPost : postable.length > 0);
  const choosable = $derived(people.filter(person => !recipients.some(chosen => chosen.id === person.id)));

  const offered = $derived(audiences.find(listed => key(listed) === shareWith)?.values ?? []);
  // every value of what is showing, with any picked from a shoutout that is no longer offered
  const filterable = $derived.by(() => {
    const shown = audience ? (fixed ? [fixed] : []) : audiences.filter(listed => !filter || key(listed) === filter);
    const found = new Map(shown.flatMap(listed => listed.values ?? []).map(value => [value.id, value]));
    // those on the shoutouts showing, which may be removed ones or of an audience only looked into
    for (const value of entries.flatMap(entry => entry.values ?? [])) found.set(value.id, value);
    const picked = seenValues.get(valueFilter);
    if (picked) found.set(picked.id, picked);
    return [...found.values()].sort((a, b) => a.name.localeCompare(b.name));
  });

  function showValue(id: string) {
    valueFilter = id;
    void loadFeed();
  }

  const typeLabel = (type: ShoutoutAudienceType) =>
    ({ organization: $LL.organization(), department: $LL.department(), team: $LL.team() })[type];

  // only the answer to the latest request is shown, however they come back
  let feedRequest = 0;
  let peopleRequest = 0;

  function loadFeed(offset = 0, limit = pageSize) {
    const request = ++feedRequest;
    const only = audience ? key(audience) : filter;
    let url = `/api/shoutouts?limit=${limit}&offset=${offset}`;
    if (only) {
      const [type, id] = only.split(':');
      url += `&audienceType=${type}&audienceId=${id}`;
    }
    if (valueFilter) url += `&valueId=${valueFilter}`;

    return xfetch(url)
      .then(res => res.json())
      .then(result => {
        if (request !== feedRequest) return;
        // praise given since the last page was read pushes some of it into this one
        const shown = new Set(offset ? entries.map(entry => entry.id) : []);
        const added = (result.data as Shoutout[]).filter(entry => !shown.has(entry.id));
        entries = offset ? [...entries, ...added] : added;
        for (const value of added.flatMap(entry => entry.values ?? [])) seenValues.set(value.id, value);
        count = result.meta.count;
        loaded = true;
        unavailable = false;
      })
      .catch(error => {
        if (request !== feedRequest) return;
        if (error?.[1]?.status === 404 && !audience && filter) {
          // what was filtered to is gone or turned off, everything else still shows
          filter = '';
          void loadFeed();
        } else if (error?.[1]?.status === 404) {
          unavailable = true;
        } else {
          notifications.danger($LL.shoutoutLoadError());
        }
      });
  }

  // loads again what is showing, after a change to it
  const reload = () => loadFeed(0, Math.min(Math.max(entries.length, pageSize), 100));

  function loadPeople(selected: string) {
    const request = ++peopleRequest;
    people = [];
    recipients = [];
    chosenValues = [];
    if (!selected) return;
    const [type, id] = selected.split(':');

    xfetch(`/api/shoutouts/audiences/${type}/${id}/people`)
      .then(res => res.json())
      .then(result => {
        if (request === peopleRequest) people = result.data;
      })
      .catch(() => {
        notifications.danger($LL.shoutoutLoadError());
      });
  }

  function addRecipient(event: Event & { currentTarget: HTMLSelectElement }) {
    const person = people.find(candidate => candidate.id === event.currentTarget.value);
    if (person) recipients = [...recipients, person];
    event.currentTarget.value = '';
  }

  function give(event: Event) {
    event.preventDefault();
    const [audienceType, audienceId] = shareWith.split(':');
    saving = true;

    xfetch('/api/shoutouts', {
      method: 'POST',
      body: {
        audienceType,
        audienceId,
        recipientIds: recipients.map(person => person.id),
        message,
        ...(chosenValues.length ? { valueIds: chosenValues } : {}),
      },
    })
      .then(() => {
        message = '';
        recipients = [];
        chosenValues = [];
        notifications.success($LL.shoutoutGiven());
        void loadFeed();
      })
      .catch(() => {
        notifications.danger($LL.shoutoutSaveError());
        // a value ticked may have been removed since
        void loadAudiences().then(() => {
          chosenValues = chosenValues.filter(chosen => offered.some(value => value.id === chosen));
        });
      })
      .finally(() => {
        saving = false;
      });
  }

  function change(path: string, config: { method: string; body?: object }) {
    xfetch(`/api/shoutouts/${path}`, config)
      .then(reload)
      .catch(() => {
        notifications.danger($LL.shoutoutSaveError());
        void reload();
      });
  }

  const loadAudiences = () =>
    xfetch('/api/shoutouts/audiences')
      .then(res => res.json())
      .then(result => {
        audiences = result.data;
      });

  onMount(() => {
    loadAudiences()
      .then(() => {
        const first = audience ? postable.find(listed => key(listed) === key(audience)) : postable.at(-1);
        shareWith = first ? key(first) : '';
        loadPeople(shareWith);
      })
      .catch(() => {
        notifications.danger($LL.shoutoutLoadError());
      });
    void loadFeed();
  });

  const inputClass =
    'mt-1 block w-full rounded border border-gray-300 bg-white px-3 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300 dark:focus:border-yellow-400';
  const labelClass = 'block text-sm font-semibold text-gray-700 dark:text-gray-300';
</script>

<div class="max-w-3xl">
  <p class="mb-6 text-gray-600 dark:text-gray-300">{$LL.shoutoutDescription()}</p>

  {#if unavailable}
    <p class="text-gray-600 dark:text-gray-300">{$LL.shoutoutUnavailable()}</p>
  {:else}
    {#if canPost}
      <form class="mb-8 rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800" onsubmit={give} data-testid="shoutout-form">
        <div class="grid gap-4 {audience ? '' : 'sm:grid-cols-2'}">
          {#if !audience}
            <div class={labelClass}>
              <label for="{id}-shoutoutShareWith">{$LL.shoutoutShareWith()}</label>
              <select id="{id}-shoutoutShareWith" class={inputClass} bind:value={shareWith} onchange={() => loadPeople(shareWith)}>
                {#each postable as option (key(option))}
                  <option value={key(option)}>{typeLabel(option.type)}: {option.name}</option>
                {/each}
              </select>
            </div>
          {/if}
          <div class={labelClass}>
            <label for="{id}-shoutoutTo">{$LL.shoutoutTo()}</label>
            <select
              id="{id}-shoutoutTo"
              class={inputClass}
              onchange={addRecipient}
              disabled={recipients.length >= maxRecipients || choosable.length === 0}
              data-testid="shoutout-recipient"
            >
              <option value="">{$LL.shoutoutAddPerson()}</option>
              {#each choosable as person (person.id)}
                <option value={person.id}>{person.name}</option>
              {/each}
            </select>
          </div>
        </div>

        {#if recipients.length}
          <ul class="mt-2 flex flex-wrap gap-2">
            {#each recipients as person (person.id)}
              <li
                class="inline-flex items-center gap-1 rounded-full bg-indigo-100 py-1 pe-1 ps-3 text-sm text-indigo-800 dark:bg-indigo-900 dark:text-indigo-300"
              >
                {person.name}
                <button
                  type="button"
                  class="rounded-full p-0.5 hover:bg-indigo-200 dark:hover:bg-indigo-800"
                  aria-label={$LL.shoutoutRemovePerson({ name: person.name })}
                  onclick={() => (recipients = recipients.filter(chosen => chosen.id !== person.id))}
                >
                  <X class="h-4 w-4" aria-hidden="true" />
                </button>
              </li>
            {/each}
          </ul>
        {/if}

        <div class="{labelClass} mt-4">
          <label for="{id}-shoutoutMessage">{$LL.shoutoutMessage()}</label>
          <textarea id="{id}-shoutoutMessage" class={inputClass} rows="3" maxlength={maxMessage} required bind:value={message}></textarea>
        </div>

        {#if offered.length}
          <fieldset class="mt-4" data-testid="shoutout-values">
            <legend class={labelClass}>{$LL.companyValues()}</legend>
            <div class="mt-1 flex flex-wrap gap-x-4 gap-y-2">
              {#each offered as value (value.id)}
                <label class="flex cursor-pointer items-center gap-2 text-gray-700 dark:text-gray-300">
                  <input
                    type="checkbox"
                    class="rounded border-indigo-400"
                    value={value.id}
                    bind:group={chosenValues}
                    disabled={chosenValues.length >= maxValues && !chosenValues.includes(value.id)}
                  />
                  {value.name}
                </label>
              {/each}
            </div>
          </fieldset>
        {/if}

        <div class="mt-4 text-end">
          <SolidButton type="submit" disabled={saving || !recipients.length || !message.trim()} testid="shoutout-give">
            {$LL.shoutoutGive()}
          </SolidButton>
        </div>
      </form>
    {/if}

    {#if !audience && audiences.length > 1}
      <div class="{labelClass} mb-4 sm:w-1/2">
        <label for="{id}-shoutoutShow">{$LL.shoutoutShow()}</label>
        <select id="{id}-shoutoutShow" class={inputClass} bind:value={filter}
          onchange={() => {
            valueFilter = '';
            void loadFeed();
          }}
        >
          <option value="">{$LL.shoutoutAll()}</option>
          {#each audiences as option (key(option))}
            <option value={key(option)}>{typeLabel(option.type)}: {option.name}</option>
          {/each}
        </select>
      </div>
    {/if}

    {#if filterable.length}
      <div class="{labelClass} mb-4 sm:w-1/2">
        <label for="{id}-shoutoutValue">{$LL.companyValue()}</label>
        <select id="{id}-shoutoutValue" class={inputClass} bind:value={valueFilter} onchange={() => loadFeed()}>
          <option value="">{$LL.companyValueAll()}</option>
          {#each filterable as value (value.id)}
            <option value={value.id}>{value.name}</option>
          {/each}
        </select>
      </div>
    {/if}

    <div class="space-y-4">
      {#each entries as entry (entry.id)}
        <ShoutoutCard
          shoutout={entry}
          onValue={showValue}
          onDelete={() => change(entry.id, { method: 'DELETE' })}
          onHide={hidden => change(`${entry.id}/hidden`, { method: 'PUT', body: { hidden } })}
          onReact={(reaction, reactionId) =>
            reactionId
              ? change(`${entry.id}/reactions/${reactionId}`, { method: 'DELETE' })
              : change(`${entry.id}/reactions`, { method: 'POST', body: { reaction } })}
        />
      {:else}
        {#if loaded}
          <p class="text-gray-600 dark:text-gray-300">{$LL.shoutoutEmpty()}</p>
        {/if}
      {/each}
    </div>

    {#if entries.length < count}
      <div class="mt-4 text-center">
        <HollowButton onClick={() => loadFeed(entries.length)}>{$LL.shoutoutLoadMore()}</HollowButton>
      </div>
    {/if}
  {/if}
</div>
