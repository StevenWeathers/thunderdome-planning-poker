<script lang="ts">
  import { onDestroy, onMount } from 'svelte';
  import { Clock, Search, X } from '@lucide/svelte';

  import UserAvatar from '../user/UserAvatar.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import DirectoryTree from './DirectoryTree.svelte';
  import SkillMatrix from './SkillMatrix.svelte';
  import { contactLinks } from '../organization/contactLinks';
  import { loadOrgProfiles, orgProfilesEnabled } from '../organization/orgProfiles.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import MemberContactsForm from '../organization/MemberContactsForm.svelte';
  import { user } from '../../stores';
  import { loadOrgStructure, orgStructureEnabled } from '../organization/orgStructure.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { DirectoryEntry, DirectoryFilterOptions, DirectorySkill } from '../../types/team';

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
  let view = $state<'list' | 'matrix' | 'chart'>('list');
  let editing = $state<DirectoryEntry>();

  const hasProfiles = $derived(orgPrefix !== '' && orgProfilesEnabled(orgPrefix));
  const profileRoute = (userId: string) => `${appRoutes.organization}/${orgPrefix.split('/').pop()}/people/${userId}`;

  const views = $derived([
    { value: 'list' as const, label: $LL.orgChartList() },
    ...(hasProfiles ? [{ value: 'matrix' as const, label: $LL.skillMatrix() }] : []),
    ...(hasChart ? [{ value: 'chart' as const, label: $LL.orgChart() }] : []),
  ]);

  let search = $state('');
  let skill = $state('');
  let team = $state('');
  let department = $state('');
  let role = $state('');
  let level = $state('');
  let mentor = $state(false);
  let certification = $state('');
  let entries = $state<DirectoryEntry[]>([]);
  let total = $state(0);
  let skills = $state<DirectorySkill[]>([]);
  let skillTotal = $state(0);
  let options = $state<DirectoryFilterOptions>({ teams: [], departments: [], roles: [], certifications: [] });
  let loaded = $state(false);
  let loadingMore = $state(false);
  const pageSize = 30;
  const skillPageSize = 30;
  const levels = $derived([
    { value: 'beginner', label: $LL.skillLevelBeginner() },
    { value: 'intermediate', label: $LL.skillLevelIntermediate() },
    { value: 'advanced', label: $LL.skillLevelAdvanced() },
    { value: 'expert', label: $LL.skillLevelExpert() },
  ]);
  const chosen = $derived(skills.find(s => s.name.toLowerCase() === skill.toLowerCase()));
  let timer: ReturnType<typeof setTimeout> | undefined;
  let latest = 0;

  // the first page replaces what is listed, later ones add to it
  function getDirectory(offset = 0) {
    const params = new URLSearchParams();
    if (search.trim()) params.set('search', search.trim());
    if (skill) params.set('skill', skill);
    if (team) params.set('team', team);
    if (department) params.set('department', department);
    if (role) params.set('role', role);
    if (level) params.set('level', level);
    if (mentor) params.set('mentor', 'true');
    if (certification) params.set('certification', certification);
    params.set('limit', String(pageSize));
    if (offset) params.set('offset', String(offset));
    const request = ++latest;
    loadingMore = offset > 0;

    xfetch(`${apiPrefix}/directory?${params}`)
      .then(res => res.json())
      .then(result => {
        // a slower earlier search must not replace the answer to the latest one
        if (request !== latest) return;
        const found: DirectoryEntry[] = result.data;
        // someone added meanwhile can push another onto the next page
        const listed = new Set(offset ? entries.map(e => e.id) : []);
        entries = offset ? [...entries, ...found.filter(e => !listed.has(e.id))] : found;
        total = result.meta?.count ?? entries.length;
        loaded = true;
        loadingMore = false;
      })
      .catch(() => {
        loadingMore = false;
        notifications.danger($LL.directoryGetError());
      });
  }

  function getSkills(offset = 0) {
    xfetch(`${apiPrefix}/directory/skills?limit=${skillPageSize}${offset ? `&offset=${offset}` : ''}`)
      .then(res => res.json())
      .then(result => {
        skills = offset ? [...skills, ...result.data] : result.data;
        skillTotal = result.meta?.count ?? skills.length;
      })
      .catch(() => {
        notifications.danger($LL.directoryGetError());
      });
  }

  function getOptions() {
    xfetch(`${apiPrefix}/directory/filters`)
      .then(res => res.json())
      .then(result => {
        options = { teams: [], departments: [], roles: [], certifications: [], ...result.data };
      })
      .catch(() => {
        notifications.danger($LL.directoryGetError());
      });
  }

  const toChoice = (option: { id: string; name: string }) => ({ value: option.id, label: option.name });

  function onSearchInput() {
    clearTimeout(timer);
    timer = setTimeout(() => getDirectory(), 250);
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
    getOptions();
  });

  onDestroy(() => clearTimeout(timer));
</script>

{#snippet filter(
  value: string,
  choose: (value: string) => void,
  label: string,
  any: string,
  choices: { value: string; label: string }[],
  testid: string,
)}
  <div>
    <SelectInput
      {value}
      onchange={(event: Event) => {
        choose((event.target as HTMLSelectElement).value);
        getDirectory();
      }}
      aria-label={label}
      data-testid={testid}
    >
      <option value="">{any}</option>
      {#each choices as choice (choice.value)}
        <option value={choice.value}>{choice.label}</option>
      {/each}
    </SelectInput>
  </div>
{/snippet}

<div data-testid="directory">
  {#if views.length > 1}
    <div class="mb-4 inline-flex rounded-lg border border-gray-300 p-1 dark:border-gray-600" role="group">
      {#each views as option (option.value)}
        <button
          type="button"
          class="rounded-md px-3 py-1 text-sm {view === option.value
            ? 'bg-indigo-500 text-white dark:bg-yellow-400 dark:text-gray-900'
            : 'text-gray-700 dark:text-gray-300'}"
          aria-pressed={view === option.value}
          onclick={() => (view = option.value)}
        >
          {option.label}
        </button>
      {/each}
    </div>
  {/if}

  {#if view === 'chart' && hasChart}
    <DirectoryTree {xfetch} {notifications} {apiPrefix} />
  {:else if view === 'matrix' && hasProfiles}
    <SkillMatrix {xfetch} {notifications} {apiPrefix} />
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
    {#if showTeamFilter && options.teams.length > 0}
      {@render filter(team, v => (team = v), $LL.directoryTeamFilter(), $LL.directoryAllTeams(), options.teams.map(toChoice), 'directory-team-filter')}
    {/if}
    {#if options.departments.length > 0}
      {@render filter(department, v => (department = v), $LL.directoryDepartmentFilter(), $LL.directoryAllDepartments(), options.departments.map(toChoice), 'directory-department-filter')}
    {/if}
    {#if options.roles.length > 0}
      {@render filter(role, v => (role = v), $LL.directoryRoleFilter(), $LL.directoryAllRoles(), options.roles.map(toChoice), 'directory-role-filter')}
    {/if}
    {#if options.certifications.length > 0}
      {@render filter(certification, v => (certification = v), $LL.directoryCertificationFilter(), $LL.directoryAnyCertification(), options.certifications.map(name => ({ value: name, label: name })), 'directory-certification-filter')}
    {/if}
    <!-- levels and mentoring are only kept on organization profiles -->
    {#if hasProfiles}
      {@render filter(level, v => (level = v), $LL.memberSkillLevel(), $LL.directoryAnyLevel(), levels, 'directory-level-filter')}
      <label class="flex cursor-pointer items-center gap-2 self-center text-gray-700 dark:text-gray-300">
        <input
          type="checkbox"
          class="rounded border-indigo-400"
          bind:checked={mentor}
          onchange={() => getDirectory()}
          data-testid="directory-mentor-filter"
        />
        {$LL.memberSkillMentor()}
      </label>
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
      {#if skills.length < skillTotal}
        <button
          type="button"
          class="ms-2 text-sm text-blue-500 hover:underline dark:text-sky-400"
          data-testid="directory-more-skills"
          onclick={() => getSkills(skills.length)}
        >
          {$LL.directoryMoreSkills()}
        </button>
      {/if}
      {#if hasProfiles && chosen?.id}
        <a
          class="ms-3 text-sm text-blue-500 hover:underline dark:text-sky-400"
          href="{appRoutes.organization}/{orgPrefix.split('/').pop()}/skills/{chosen.id}"
          data-testid="directory-skill-page"
        >
          {$LL.directorySkillPage({ skill: chosen.name })}
        </a>
      {/if}
    </div>
  {/if}

  {#if loaded && entries.length === 0}
    <p class="text-gray-600 dark:text-gray-400" data-testid="directory-empty">{$LL.directoryNoPeople()}</p>
  {/if}

  <ul class="grid gap-4 sm:grid-cols-2 xl:grid-cols-3">
    {#each entries as person (person.id)}
      <!-- fields about the person are for their profile -->
      {@const contacts = person.contacts?.filter(c => c.section !== 'about') ?? []}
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
        {#if contacts.length}
          <dl class="mt-3 text-sm" data-testid="directory-contacts">
            {#each contacts as contact (contact.fieldId)}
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

  {#if loaded && entries.length > 0}
    <div class="mt-4 flex flex-col items-center gap-2">
      <p class="text-sm text-gray-500 dark:text-gray-400" role="status">
        {$LL.directoryShowing({ shown: entries.length, total })}
      </p>
      {#if entries.length < total}
        <HollowButton onClick={() => getDirectory(entries.length)} disabled={loadingMore} testid="directory-more">
          {$LL.directoryShowMore()}
        </HollowButton>
      {/if}
    </div>
  {/if}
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
      handleSaved={() => getDirectory()}
    />
  {/if}
</div>
