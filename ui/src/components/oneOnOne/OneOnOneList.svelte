<script lang="ts">
  import { onMount } from 'svelte';
  import LL, { locale } from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import { formatDay } from '../reviewCycle/reviewCycles';
  import { frequencies, frequencyKeys, today } from './oneOnOnes';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { OneOnOne, OneOnOneOrganization, OneOnOnePerson } from '../../types/oneOnOne';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** opens a 1:1's page */
    open: (id: string) => void;
  }

  let { xfetch, notifications, open }: Props = $props();

  let organizations = $state.raw<OneOnOneOrganization[] | null>(null);
  let meetings = $state.raw<OneOnOne[]>([]);
  let people = $state.raw<OneOnOnePerson[]>([]);
  let organizationId = $state('');
  let userId = $state('');
  let frequency = $state<string>('weekly');
  let date = $state(today());
  let saving = $state(false);

  const writable = $derived((organizations ?? []).filter(o => o.canWrite));
  const person = $derived(people.find(p => p.id === userId));

  const data = (url: string, options?: object) =>
    xfetch(url, options)
      .then(res => res.json())
      .then(result => result.data);

  const failed = () => notifications.danger($LL.oneOnOneLoadError());

  const load = () => data('/api/one-on-ones').then(found => (meetings = found), failed);

  function loadPeople() {
    userId = '';
    people = [];
    if (!organizationId) return;
    data(`/api/one-on-one-organizations/${organizationId}/people`).then(found => (people = found), failed);
  }

  function start(event: Event) {
    event.preventDefault();
    saving = true;
    data('/api/one-on-ones', { method: 'POST', body: { organizationId, userId, frequency, date } })
      .then(created => open(created.id))
      .catch(() => notifications.danger($LL.oneOnOneSaveError()))
      .finally(() => (saving = false));
  }

  function answer(id: string, accept: boolean) {
    xfetch(`/api/one-on-ones/${id}/${accept ? 'accept' : 'request'}`, { method: accept ? 'POST' : 'DELETE' })
      .then(() => {
        load();
        loadPeople();
      })
      .catch(() => notifications.danger($LL.oneOnOneSaveError()));
  }

  const fieldClass =
    'w-full rounded border border-gray-300 bg-white px-4 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300';
  const labelClass = 'mb-1 block text-sm font-bold text-gray-700 dark:text-gray-400';
  const muted = 'text-sm text-gray-600 dark:text-gray-400';
  const card = 'rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800';

  onMount(() => {
    load();
    data('/api/one-on-one-organizations').then(found => {
      organizations = found;
      organizationId = writable[0]?.id ?? '';
      loadPeople();
    }, failed);
  });
</script>

<p class={muted}>{$LL.oneOnOnesHelp()}</p>

{#if organizations && organizations.length === 0}
  <p class="mt-4 text-gray-700 dark:text-gray-300">{$LL.oneOnOnesUnavailable()}</p>
{:else}
  <ul class="mt-4 space-y-3">
    {#each meetings as meeting (meeting.id)}
      <li class="{card} flex flex-wrap items-center gap-3" data-testid="one-on-one">
        <div class="grow">
          <a
            class="text-lg font-semibold text-blue-600 hover:underline dark:text-sky-400"
            href="{appRoutes.oneOnOnes}/{meeting.id}">{meeting.otherName || $LL.oneOnOneDeletedPerson()}</a
          >
          <p class={muted}>
            {meeting.organizationName} · {$LL[frequencyKeys[meeting.frequency]]()}
            {#if meeting.requested}
              · {meeting.requestedByMe ? $LL.oneOnOneWaiting() : $LL.oneOnOneAsked()}
            {:else if !meeting.canWrite}
              · {$LL.oneOnOneEnded()}
            {:else if meeting.nextDate}
              · {$LL.oneOnOneNext()}: {formatDay($locale, meeting.nextDate)}
            {/if}
          </p>
        </div>
        {#if meeting.requested}
          {#if !meeting.requestedByMe}
            <SolidButton onClick={() => answer(meeting.id, true)}>{$LL.oneOnOneAccept()}</SolidButton>
          {/if}
          <HollowButton color="red" onClick={() => answer(meeting.id, false)}>
            {meeting.requestedByMe ? $LL.cancel() : $LL.oneOnOneDecline()}
          </HollowButton>
        {/if}
      </li>
    {/each}
  </ul>

  {#if writable.length > 0}
    <form class="{card} mt-4 space-y-3" onsubmit={start} aria-label={$LL.oneOnOneStart()}>
      <h2 class="text-xl font-semibold uppercase font-rajdhani dark:text-white">{$LL.oneOnOneStart()}</h2>
      {#if writable.length > 1}
        <div>
          <label class={labelClass} for="oneOnOneOrganization">{$LL.organization()}</label>
          <SelectInput bind:value={organizationId} onchange={loadPeople} id="oneOnOneOrganization">
            {#each writable as organization (organization.id)}
              <option value={organization.id}>{organization.name}</option>
            {/each}
          </SelectInput>
        </div>
      {/if}
      <div>
        <label class={labelClass} for="oneOnOnePerson">{$LL.oneOnOneWith()}</label>
        <SelectInput bind:value={userId} id="oneOnOnePerson" required>
          <option value="" disabled>{$LL.oneOnOneChoose()}</option>
          {#each people as other (other.id)}
            <option value={other.id}>{other.name}{other.linked ? ` (${$LL.oneOnOneLinked()})` : ''}</option>
          {/each}
        </SelectInput>
        {#if person && !person.linked}
          <p class={muted}>{$LL.oneOnOneNeedsAgreement()}</p>
        {/if}
      </div>
      <div class="grid gap-3 md:grid-cols-2">
        <div>
          <label class={labelClass} for="oneOnOneFrequency">{$LL.oneOnOneRepeats()}</label>
          <SelectInput bind:value={frequency} id="oneOnOneFrequency">
            {#each frequencies as option (option)}
              <option value={option}>{$LL[frequencyKeys[option]]()}</option>
            {/each}
          </SelectInput>
        </div>
        <div>
          <label class={labelClass} for="oneOnOneDate">{$LL.oneOnOneDate()}</label>
          <input class={fieldClass} type="date" id="oneOnOneDate" bind:value={date} required />
        </div>
      </div>
      <div class="text-right">
        <SolidButton type="submit" disabled={saving || !userId} testid="one-on-one-start">
          {$LL.oneOnOneStart()}
        </SolidButton>
      </div>
    </form>
  {/if}
{/if}
