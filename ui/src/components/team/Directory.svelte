<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { Clock, Search, X } from '@lucide/svelte';

  import UserAvatar from '../user/UserAvatar.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import DirectoryTree from './DirectoryTree.svelte';
  import { contactLinks } from '../organization/contactLinks';
  import { loadOrgProfiles, orgProfilesEnabled } from '../organization/orgProfiles.svelte';
  import MemberContactsForm from '../organization/MemberContactsForm.svelte';
  import { user } from '../../stores';
  import { loadOrgStructure, orgStructureEnabled } from '../organization/orgStructure.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { DirectoryEntry, DirectorySkill } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the team, department or organization API path the directory belongs to */
    apiPrefix: string;
    /** where team links are rooted, when the people can belong to more than one team */
    teamRoutePrefix?: string;
    showTeamFilter?: boolean;
  }

  let { xfetch, notifications, apiPrefix, teamRoutePrefix = '', showTeamFilter = false }: Props = $props();

  // reporting lines belong to an organization, teams outside one have no chart
  const orgPrefix = $derived(apiPrefix.match(/^\/api\/organizations\/[^/]+/)?.[0] ?? '');
  const hasChart = $derived(orgPrefix !== '' && orgStructureEnabled(orgPrefix));
  let view = $state<'list' | 'chart'>('list');
  let editing = $state<DirectoryEntry>();

  const hasProfiles = $derived(orgPrefix !== '' && orgProfilesEnabled(orgPrefix));
  const profileRoute = (userId: string) => `${appRoutes.organization}/${orgPrefix.split('/').pop()}/people/${userId}`;

  let search = $state('');
  let skill = $state('');
  let team = $state('');
  let entries = $state<DirectoryEntry[]>([]);
  let skills = $state<DirectorySkill[]>([]);
  let teamOptions = $state<{ id: string; name: string }[]>([]);
  let loaded = $state(false);
  let timer: ReturnType<typeof setTimeout> | undefined;
  let latest = 0;

  function getDirectory() {
    const params = new URLSearchParams();
    if (search.trim()) params.set('search', search.trim());
    if (skill) params.set('skill', skill);
    if (team) params.set('team', team);
    const query = params.toString();
    const request = ++latest;

    xfetch(`${apiPrefix}/directory${query ? `?${query}` : ''}`)
      .then(res => res.json())
      .then(result => {
        // a slower earlier search must not replace the answer to the latest one
        if (request !== latest) return;
        entries = result.data;
        loaded = true;
        if (!team) {
          const seen = new Map<string, string>();
          entries.forEach(entry => entry.teams.forEach(t => seen.set(t.id, t.name)));
          teamOptions = [...seen].map(([id, name]) => ({ id, name })).sort((a, b) => a.name.localeCompare(b.name));
        }
      })
      .catch(() => {
        notifications.danger($LL.directoryGetError());
      });
  }

  function getSkills() {
    xfetch(`${apiPrefix}/directory/skills`)
      .then(res => res.json())
      .then(result => {
        skills = result.data;
      })
      .catch(() => {
        notifications.danger($LL.directoryGetError());
      });
  }

  function onSearchInput() {
    clearTimeout(timer);
    timer = setTimeout(getDirectory, 250);
  }

  function chooseSkill(name: string) {
    skill = skill.toLowerCase() === name.toLowerCase() ? '' : name;
    getDirectory();
  }

  function localTime(timezone: string) {
    try {
      return new Intl.DateTimeFormat(undefined, { timeStyle: 'short', timeZone: timezone }).format(new Date());
    } catch {
      return '';
    }
  }

  onMount(() => {
    if (orgPrefix) {
      loadOrgStructure(orgPrefix, xfetch);
      void loadOrgProfiles(orgPrefix, xfetch);
    }
    getDirectory();
    getSkills();
  });

  onDestroy(() => clearTimeout(timer));
</script>

<div data-testid="directory">
  {#if hasChart}
    <div class="mb-4 inline-flex rounded-lg border border-gray-300 p-1 dark:border-gray-600" role="group">
      {#each [{ value: 'list', label: $LL.orgChartList() }, { value: 'chart', label: $LL.orgChart() }] as option (option.value)}
        <button
          type="button"
          class="rounded-md px-3 py-1 text-sm {view === option.value
            ? 'bg-indigo-500 text-white dark:bg-yellow-400 dark:text-gray-900'
            : 'text-gray-700 dark:text-gray-300'}"
          aria-pressed={view === option.value}
          onclick={() => (view = option.value as 'list' | 'chart')}
        >
          {option.label}
        </button>
      {/each}
    </div>
  {/if}

  {#if view === 'chart' && hasChart}
    <DirectoryTree {xfetch} {notifications} {apiPrefix} />
  {:else}
  <div class="flex flex-wrap gap-4 mb-4">
    <div class="grow md:max-w-md">
      <TextInput
        type="search"
        bind:value={search}
        oninput={onSearchInput}
        placeholder={$LL.directorySearchPlaceholder()}
        aria-label={$LL.directorySearchPlaceholder()}
        data-testid="directory-search"
        icon={Search}
        maxlength={100}
      />
    </div>
    {#if showTeamFilter && teamOptions.length > 0}
      <div>
        <SelectInput
          bind:value={team}
          onchange={getDirectory}
          aria-label={$LL.directoryTeamFilter()}
          data-testid="directory-team-filter"
        >
          <option value="">{$LL.directoryAllTeams()}</option>
          {#each teamOptions as option (option.id)}
            <option value={option.id}>{option.name}</option>
          {/each}
        </SelectInput>
      </div>
    {/if}
  </div>

  {#if skills.length > 0}
    <div class="mb-6" role="group" aria-label={$LL.directoryWhoKnows()}>
      <span class="me-2 text-sm font-semibold uppercase text-gray-600 dark:text-gray-400">{$LL.directoryWhoKnows()}</span>
      {#each skills as entry (entry.name)}
        {@const active = skill.toLowerCase() === entry.name.toLowerCase()}
        <button
          type="button"
          class="me-2 mb-2 inline-flex items-center rounded-full border px-3 py-1 text-sm {active
            ? 'border-indigo-500 bg-indigo-500 text-white dark:border-yellow-400 dark:bg-yellow-400 dark:text-gray-900'
            : 'border-gray-300 text-gray-700 hover:border-indigo-500 dark:border-gray-600 dark:text-gray-300 dark:hover:border-yellow-400'}"
          aria-pressed={active}
          data-testid="directory-skill"
          onclick={() => chooseSkill(entry.name)}
        >
          {entry.name}
          <span class="ms-2 opacity-70">{entry.count}</span>
        </button>
      {/each}
      {#if skill}
        <button
          type="button"
          class="inline-flex items-center text-sm text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
          data-testid="directory-skill-clear"
          onclick={() => chooseSkill(skill)}
        >
          <X class="h-4 w-4" />
          {$LL.directoryClearSkill()}
        </button>
      {/if}
    </div>
  {/if}

  {#if loaded && entries.length === 0}
    <p class="text-gray-600 dark:text-gray-400" data-testid="directory-empty">{$LL.directoryNoPeople()}</p>
  {/if}

  <ul class="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
    {#each entries as person (person.id)}
      <li class="rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800" data-testid="directory-card">
        <div class="flex items-center">
          <UserAvatar
            warriorId={person.id}
            avatar={person.avatar}
            gravatarHash={person.gravatarHash}
            pictureUrl={person.pictureUrl}
            userName={person.name}
            width={48}
            class="h-12 w-12 shrink-0 rounded-full"
          />
          <div class="ms-3 min-w-0">
            <div class="truncate font-semibold text-gray-900 dark:text-gray-100" data-testid="directory-name">
              {#if hasProfiles}
                <a class="hover:underline" href={profileRoute(person.id)}>{person.name}</a>
              {:else}
                {person.name}
              {/if}
            </div>
            {#if person.title}
              <div class="truncate text-sm text-gray-600 dark:text-gray-400" data-testid="directory-title">
                {person.title}
              </div>
            {:else if person.orgRole}
              <div class="truncate text-sm text-gray-600 dark:text-gray-400" data-testid="directory-org-role">
                {person.orgRole}
              </div>
            {/if}
          </div>
        </div>

        {#if person.askMeAbout}
          <p class="mt-3 text-sm text-gray-700 dark:text-gray-300" data-testid="directory-ask-me-about">
            <span class="font-semibold">{$LL.directoryAskMeAbout()}:</span>
            {person.askMeAbout}
          </p>
        {/if}

        {#if person.skills.length > 0}
          <ul class="mt-3 flex flex-wrap gap-2" aria-label={$LL.directoryProfileSkills()}>
            {#each person.skills as personSkill (personSkill)}
              <li>
                <button
                  type="button"
                  class="rounded-full bg-gray-100 px-2 py-0.5 text-xs text-gray-700 hover:bg-indigo-100 dark:bg-gray-700 dark:text-gray-200 dark:hover:bg-gray-600"
                  data-testid="directory-person-skill"
                  onclick={() => chooseSkill(personSkill)}
                >
                  {personSkill}
                </button>
              </li>
            {/each}
          </ul>
        {/if}

        {#if person.timezone}
          <p class="mt-3 flex items-center text-sm text-gray-600 dark:text-gray-400" data-testid="directory-timezone">
            <Clock class="me-1 h-4 w-4" />
            {person.timezone.replace(/_/g, ' ')}
            {#if localTime(person.timezone)}
              <span class="ms-1">({localTime(person.timezone)})</span>
            {/if}
          </p>
        {/if}

        {#if person.contacts?.length}
          <dl class="mt-3 text-sm" data-testid="directory-contacts">
            {#each person.contacts as contact (contact.fieldId)}
              <div class="flex gap-1">
                <dt class="shrink-0 font-semibold text-gray-700 dark:text-gray-300">{contact.name}:</dt>
                <dd class="min-w-0 break-words text-gray-600 dark:text-gray-400">
                  {#if contactLinks[contact.type]}
                    <a
                      class="text-blue-600 hover:underline dark:text-sky-400"
                      href={contactLinks[contact.type](contact.value)}
                      rel="noopener noreferrer"
                      target={contact.type === 'link' ? '_blank' : undefined}
                    >
                      <bdi>{contact.value}</bdi>
                    </a>
                  {:else}
                    <bdi>{contact.value}</bdi>
                  {/if}
                </dd>
              </div>
            {/each}
          </dl>
        {/if}

        {#if orgPrefix && person.canEditContacts}
          <button
            type="button"
            class="mt-2 text-sm text-blue-600 hover:underline dark:text-sky-400"
            data-testid="directory-edit-contacts"
            aria-label={$LL.contactDetailsEditFor({ name: person.name })}
            onclick={() => (editing = person)}
          >
            {$LL.contactDetailsEdit()}
          </button>
        {/if}

        {#if person.teams.length > 0}
          <div class="mt-3 flex flex-wrap gap-x-3 text-sm" data-testid="directory-teams">
            {#each person.teams as personTeam (personTeam.id)}
              {#if teamRoutePrefix}
                <a
                  class="text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                  href="{teamRoutePrefix}/team/{personTeam.id}"
                >
                  {personTeam.name}
                </a>
              {:else}
                <span class="text-gray-600 dark:text-gray-400">{personTeam.name}</span>
              {/if}
            {/each}
          </div>
        {/if}
      </li>
    {/each}
  </ul>
  {/if}

  {#if editing}
    <MemberContactsForm
      {xfetch}
      {notifications}
      apiPrefix={orgPrefix}
      userId={editing.id}
      name={editing.name}
      isSelf={editing.id === $user.id}
      toggleClose={() => (editing = undefined)}
      handleSaved={getDirectory}
    />
  {/if}
</div>
