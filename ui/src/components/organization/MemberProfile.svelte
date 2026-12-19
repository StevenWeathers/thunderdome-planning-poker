<script lang="ts">
  import DisabledBadge from '../global/DisabledBadge.svelte';
  import { onMount } from 'svelte';
  import { Clock, Download } from '@lucide/svelte';

  import UserAvatar from '../user/UserAvatar.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import MemberContactsForm from './MemberContactsForm.svelte';
  import MemberSkills from './MemberSkills.svelte';
  import MemberCredentials from './MemberCredentials.svelte';
  import { contactLinks } from './contactLinks';
  import { linkify } from './linkify';
  import { loadOrgProfiles } from './orgProfiles.svelte';
  import LL, { locale } from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { ContactSection, MemberProfile } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    organizationId: string;
    userId: string;
  }

  let { xfetch, notifications, organizationId, userId }: Props = $props();

  const orgPrefix = $derived(`/api/organizations/${organizationId}`);
  const url = $derived(`${orgPrefix}/users/${userId}/profile`);
  const personRoute = (id: string) => `${appRoutes.organization}/${organizationId}/people/${id}`;

  let profile = $state<MemberProfile>();
  let missing = $state(false);
  let editing = $state(false);
  let editingContacts = $state<ContactSection>();
  let removing = $state('');
  let busy = $state(false);
  let bio = $state('');
  let askMeAbout = $state('');
  let showBio = $state(true);
  let showAskMeAbout = $state(true);
  let startDate = $state('');

  const reporting = $derived(profile?.leads.filter(l => l.roleKind === 'reporting') ?? []);
  const contactValues = $derived(profile?.contacts?.filter(c => c.section !== 'about') ?? []);
  const aboutValues = $derived(profile?.contacts?.filter(c => c.section === 'about') ?? []);
  const supporting = $derived(profile?.leads.filter(l => l.roleKind === 'support') ?? []);

  function load() {
    return xfetch(url)
      .then(res => res.json())
      .then(result => {
        const loaded: MemberProfile = result.data;
        profile = loaded;
        startDate = loaded.startDate;
        missing = false;
      })
      .catch(() => {
        missing = true;
        notifications.danger($LL.memberProfileGetError());
      });
  }

  function change(path: string, method: string, body: unknown, done: string) {
    busy = true;
    return xfetch(`${url}${path}`, { method, body })
      .then(() => {
        notifications.success(done);
        editing = false;
        removing = '';
        // the prompt to fill it in goes once it has been
        void loadOrgProfiles(orgPrefix, xfetch);
        return load();
      })
      .catch(() => {
        notifications.danger($LL.memberProfileSaveError());
      })
      .finally(() => {
        busy = false;
      });
  }

  function edit() {
    if (!profile) return;
    ({ bio, askMeAbout, showBio, showAskMeAbout } = profile);
    editing = true;
  }

  function save(event: Event) {
    event.preventDefault();
    void change('', 'PUT', { bio, askMeAbout, showBio, showAskMeAbout }, $LL.memberProfileSaved());
  }

  // shown or hidden is part of the profile, the rest of which is sent as it is
  function showSkills(show: boolean) {
    if (!profile) return;
    const { bio, askMeAbout, showBio, showAskMeAbout } = profile;
    void change('', 'PUT', { bio, askMeAbout, showBio, showAskMeAbout, showSkills: show }, $LL.memberProfileSaved());
  }

  function showCredentials(show: boolean) {
    if (!profile) return;
    const { bio, askMeAbout, showBio, showAskMeAbout } = profile;
    void change(
      '',
      'PUT',
      { bio, askMeAbout, showBio, showAskMeAbout, showCredentials: show },
      $LL.memberProfileSaved(),
    );
  }

  // whether the account has something this profile lacks
  const canCopy = $derived(
    !!profile?.isSelf &&
      ((!!profile.accountAskMeAbout && !profile.askMeAbout) ||
        (profile.accountSkills.length > 0 && profile.skillEntries.length === 0)),
  );

  function copyFromAccount() {
    void change('/copy-account', 'POST', {}, $LL.memberProfileSaved());
  }

  function saveStartDate(event: Event) {
    event.preventDefault();
    void change('/start-date', 'PUT', { startDate }, $LL.memberProfileSaved());
  }

  // a copy of what the organization holds about the person, for them to keep
  async function download() {
    try {
      const contacts = (await (await xfetch(`${orgPrefix}/users/${userId}/contacts`)).json()).data;
      const { name, title, roles, teams, startDate, bio, askMeAbout, showBio, showAskMeAbout, updatedAt } = profile!;
      const { showSkills, skillEntries, showCredentials, credentials } = profile!;
      const data = {
        name,
        title,
        roles,
        teams: teams.map(t => t.name),
        startDate,
        bio,
        askMeAbout,
        showBio,
        showAskMeAbout,
        showSkills,
        skills: skillEntries.map(({ name, category, learning, level, mentor }) => ({
          name,
          category,
          learning,
          level,
          mentor,
        })),
        showCredentials,
        credentials: credentials.map(({ id, adminVisible, addedByAdmin, expired, skills, ...record }) => ({
          ...record,
          skills: skills.map(s => s.name),
        })),
        updatedAt,
        contacts: contacts.fields.map((f: { name: string; section: string; value: string; hidden: boolean }) => ({
          name: f.name,
          section: f.section,
          value: f.value,
          hidden: f.hidden,
        })),
      };
      const link = document.createElement('a');
      link.href = URL.createObjectURL(new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' }));
      link.download = 'profile.json';
      link.click();
      URL.revokeObjectURL(link.href);
    } catch {
      notifications.danger($LL.memberProfileGetError());
    }
  }

  // a date on its own has no time zone, so it is shown as the day it names
  const day = (value: string) =>
    new Intl.DateTimeFormat($locale, { dateStyle: 'long', timeZone: 'UTC' }).format(new Date(`${value}T00:00:00Z`));
  const moment = (value: string) => new Intl.DateTimeFormat($locale, { dateStyle: 'long' }).format(new Date(value));

  function localTime(timezone: string) {
    try {
      return new Intl.DateTimeFormat($locale, { timeStyle: 'short', timeZone: timezone }).format(new Date());
    } catch {
      return '';
    }
  }

  onMount(load);
</script>

{#snippet card(title: string, testid: string, content: import('svelte').Snippet)}
  <section class="rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800" data-testid={testid}>
    <h2 class="mb-2 text-xl font-semibold uppercase font-rajdhani dark:text-white">{title}</h2>
    {@render content()}
  </section>
{/snippet}

{#snippet hiddenBadge()}
  <span class="mb-2 inline-block rounded-full bg-gray-100 px-2 text-xs text-gray-700 dark:bg-gray-700 dark:text-gray-300">
    {$LL.memberProfileHidden()}
  </span>
{/snippet}

{#snippet removeButton(section: string)}
  {#if profile?.isAdmin && !profile.isSelf}
    <button
      type="button"
      class="mt-2 block text-sm text-red-600 hover:underline dark:text-red-400"
      data-testid="member-profile-remove-{section}"
      onclick={() => (removing = section)}
    >
      {$LL.memberProfileRemove()}
    </button>
  {/if}
{/snippet}

{#snippet bioContent()}
  {#if profile?.isSelf && !profile.showBio}{@render hiddenBadge()}{/if}
  {#if profile?.bio}
    <p class="whitespace-pre-wrap break-words text-gray-700 dark:text-gray-300" dir="auto">
      {#each linkify(profile.bio) as part}{#if part.href}<a
            class="text-blue-600 hover:underline dark:text-sky-400"
            href={part.href}
            target="_blank"
            rel="noopener noreferrer nofollow">{part.text}</a
          >{:else}{part.text}{/if}{/each}
    </p>
    {@render removeButton('bio')}
  {:else}
    <p class="text-gray-500 dark:text-gray-400">{$LL.memberProfileNothing()}</p>
  {/if}
{/snippet}

{#snippet askContent()}
  {#if profile?.isSelf && !profile.showAskMeAbout}{@render hiddenBadge()}{/if}
  {#if profile?.askMeAbout}
    <p class="break-words text-gray-700 dark:text-gray-300" dir="auto">{profile.askMeAbout}</p>
    {@render removeButton('ask-me-about')}
  {:else}
    <p class="text-gray-500 dark:text-gray-400">{$LL.memberProfileNothing()}</p>
  {/if}
{/snippet}

{#snippet people(label: string, list: { id: string; name: string; roleName: string }[])}
  {#if list.length > 0}
    <div>
      <dt class="font-semibold text-gray-700 dark:text-gray-300">{label}</dt>
      {#each list as person (person.id + person.roleName)}
        <dd>
          <a class="text-blue-600 hover:underline dark:text-sky-400" href={personRoute(person.id)}>{person.name}</a>
          {#if person.disabled}
            <DisabledBadge />
          {/if}
          <span class="text-gray-500 dark:text-gray-400">({person.roleName})</span>
        </dd>
      {/each}
    </div>
  {/if}
{/snippet}

{#snippet workContent()}
  <dl class="space-y-2 text-sm text-gray-600 dark:text-gray-400">
    {#if profile && profile.roles.length > 0}
      <div>
        <dt class="font-semibold text-gray-700 dark:text-gray-300">{$LL.orgRoles()}</dt>
        <dd>{profile.roles.join(', ')}</dd>
      </div>
    {/if}
    {@render people($LL.orgReportingReportsTo(), reporting)}
    {@render people($LL.orgReportingSupportedBy(), supporting)}
    {@render people($LL.memberProfileReports(), profile?.reports ?? [])}
    {#if profile && profile.teams.length > 0}
      <div>
        <dt class="font-semibold text-gray-700 dark:text-gray-300">{$LL.teams()}</dt>
        <dd>{profile.teams.map(t => t.name).join(', ')}</dd>
      </div>
    {/if}
    <!-- admins see it in the field that changes it -->
    {#if profile?.startDate && !profile.isAdmin}
      <div data-testid="member-profile-start-date">
        <dt class="font-semibold text-gray-700 dark:text-gray-300">{$LL.memberProfileStartDate()}</dt>
        <dd>{day(profile.startDate)}</dd>
      </div>
    {/if}
  </dl>
  {#if profile?.isAdmin}
    <form class="mt-4 flex flex-wrap items-end gap-2" onsubmit={saveStartDate}>
      <div>
        <label for="member-profile-start" class="mb-1 block text-sm font-bold text-gray-700 dark:text-gray-400">
          {$LL.memberProfileStartDate()}
        </label>
        <TextInput type="date" id="member-profile-start" bind:value={startDate} min="1900-01-01" />
      </div>
      <HollowButton type="submit" disabled={busy || startDate === profile.startDate} testid="member-profile-start-save">
        {$LL.save()}
      </HollowButton>
    </form>
  {/if}
{/snippet}

{#snippet values(list: NonNullable<MemberProfile['contacts']>)}
  {#if list.length > 0}
    <dl class="text-sm">
      {#each list as contact (contact.fieldId)}
        <div class="flex gap-1">
          <dt class="shrink-0 font-semibold text-gray-700 dark:text-gray-300">{contact.name}:</dt>
          <dd class="min-w-0 break-words text-gray-600 dark:text-gray-400">
            {#if contactLinks[contact.type]}
              <a
                class="text-blue-600 hover:underline dark:text-sky-400"
                href={contactLinks[contact.type](contact.value)}
                rel="noopener noreferrer"
                target={contact.type === 'link' ? '_blank' : undefined}><bdi>{contact.value}</bdi></a
              >
            {:else}
              <bdi>{contact.value}</bdi>
            {/if}
          </dd>
        </div>
      {/each}
    </dl>
  {:else}
    <p class="text-gray-500 dark:text-gray-400">{$LL.memberProfileNothing()}</p>
  {/if}
{/snippet}

{#snippet contactContent()}
  {@render values(contactValues)}
  {#if profile?.canEditContacts}
    <button
      type="button"
      class="mt-2 text-sm text-blue-600 hover:underline dark:text-sky-400"
      data-testid="member-profile-edit-contacts"
      onclick={() => (editingContacts = 'contact')}
    >
      {$LL.contactDetailsEdit()}
    </button>
  {/if}
{/snippet}

{#snippet aboutContent()}
  {@render values(aboutValues)}
  {#if profile?.canEditAbout}
    <button
      type="button"
      class="mt-2 text-sm text-blue-600 hover:underline dark:text-sky-400"
      data-testid="member-profile-edit-about"
      onclick={() => (editingContacts = 'about')}
    >
      {$LL.contactAboutEdit()}
    </button>
  {/if}
{/snippet}

{#if profile}
  <div data-testid="member-profile">
    <div class="mb-6 flex flex-wrap items-center gap-4">
      <UserAvatar
        warriorId={profile.id}
        avatar={profile.avatar}
        gravatarHash={profile.gravatarHash}
        pictureUrl={profile.pictureUrl}
        userName={profile.name}
        width={96}
        class="h-24 w-24 shrink-0 rounded-full"
      />
      <div class="min-w-0 grow">
        <h1 class="text-3xl font-semibold font-rajdhani dark:text-white">{profile.name}</h1>
        {#if profile.title || profile.orgRole}
          <div class="text-gray-600 dark:text-gray-400">{profile.title || profile.orgRole}</div>
        {/if}
        {#if profile.timezone}
          <div class="flex items-center text-sm text-gray-600 dark:text-gray-400">
            <Clock class="me-1 h-4 w-4" />
            {profile.timezone.replace(/_/g, ' ')}
            {#if localTime(profile.timezone)}<span class="ms-1">({localTime(profile.timezone)})</span>{/if}
          </div>
        {/if}
        {#if profile.updatedAt}
          <div class="text-sm text-gray-500 dark:text-gray-400" data-testid="member-profile-updated">
            {$LL.memberProfileUpdated({ date: moment(profile.updatedAt) })}
          </div>
        {/if}
      </div>
      {#if profile.isSelf}
        <div class="flex flex-wrap gap-2">
          <HollowButton onClick={download} testid="member-profile-download">
            <Download class="me-1 inline h-4 w-4" />
            {$LL.memberProfileDownload()}
          </HollowButton>
          {#if !editing}
            <SolidButton onClick={edit} testid="member-profile-edit">{$LL.memberProfileEdit()}</SolidButton>
          {/if}
        </div>
      {/if}
    </div>

    {#if canCopy && !editing}
      <div class="mb-4 flex flex-wrap items-center gap-3 rounded-lg bg-indigo-50 p-4 dark:bg-gray-700">
        <p class="grow text-gray-700 dark:text-gray-200">{$LL.memberProfileCopyHelp()}</p>
        <HollowButton onClick={copyFromAccount} disabled={busy} testid="member-profile-copy">
          {$LL.memberProfileCopy()}
        </HollowButton>
      </div>
    {/if}

    <div class="grid gap-4 lg:grid-cols-3">
      <div class="space-y-4 lg:col-span-2">
        {#if editing}
          <form
            class="space-y-4 rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800"
            onsubmit={save}
            aria-label={$LL.memberProfileEdit()}
          >
            <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.memberProfileVisibility()}</p>
            <div>
              <label for="member-profile-bio" class="mb-2 block font-bold text-gray-700 dark:text-gray-400">
                {$LL.memberProfileBio()}
              </label>
              <textarea
                id="member-profile-bio"
                bind:value={bio}
                maxlength={1000}
                rows="6"
                dir="auto"
                class="w-full rounded border border-gray-300 bg-white px-4 py-2 text-gray-700 focus:border-indigo-500 focus:outline-none dark:border-gray-700 dark:bg-gray-900 dark:text-gray-300 dark:focus:border-yellow-400"
              ></textarea>
              <Checkbox id="member-profile-show-bio" name="showBio" bind:checked={showBio} label={$LL.memberProfileShowBio()} />
            </div>
            <div>
              <label for="member-profile-ask" class="mb-2 block font-bold text-gray-700 dark:text-gray-400">
                {$LL.directoryAskMeAbout()}
              </label>
              <TextInput
                id="member-profile-ask"
                bind:value={askMeAbout}
                maxlength={200}
                placeholder={$LL.directoryProfileAskMeAboutPlaceholder()}
              />
              <div class="mt-2">
                <Checkbox
                  id="member-profile-show-ask"
                  name="showAskMeAbout"
                  bind:checked={showAskMeAbout}
                  label={$LL.directoryProfileShowAskMeAbout()}
                />
              </div>
            </div>
            <div class="flex justify-end gap-2">
              <HollowButton onClick={() => (editing = false)} testid="member-profile-cancel">
                {$LL.cancel()}
              </HollowButton>
              <SolidButton type="submit" disabled={busy} testid="member-profile-save">{$LL.save()}</SolidButton>
            </div>
          </form>
        {:else}
          {@render card($LL.memberProfileBio(), 'member-profile-bio', bioContent)}
          {@render card($LL.directoryAskMeAbout(), 'member-profile-ask', askContent)}
        {/if}
        <!-- only organizations with fields about people have something to show -->
        {#if aboutValues.length > 0 || profile.canEditAbout}
          {@render card($LL.contactSectionAbout(), 'member-profile-about', aboutContent)}
        {/if}
        <MemberSkills {xfetch} {notifications} {orgPrefix} {profile} handleChanged={load} handleShow={showSkills} />
        <MemberCredentials
          {xfetch}
          {notifications}
          {orgPrefix}
          {profile}
          handleChanged={load}
          handleShow={showCredentials}
        />
      </div>
      <div class="space-y-4">
        {@render card($LL.memberProfileWork(), 'member-profile-work', workContent)}
        {@render card($LL.memberProfileContact(), 'member-profile-contacts', contactContent)}
      </div>
    </div>
  </div>
{:else if missing}
  <p class="text-gray-600 dark:text-gray-400">{$LL.memberProfileGetError()}</p>
{/if}

{#if editingContacts && profile}
  <MemberContactsForm
    {xfetch}
    {notifications}
    apiPrefix={orgPrefix}
    userId={profile.id}
    name={profile.name}
    isSelf={profile.isSelf}
    section={editingContacts}
    toggleClose={() => (editingContacts = undefined)}
    handleSaved={load}
  />
{/if}

{#if removing}
  <DeleteConfirmation
    confirmText={$LL.memberProfileRemoveConfirm()}
    confirmBtnText={$LL.memberProfileRemove()}
    toggleDelete={() => (removing = '')}
    handleDelete={() => change(`/${removing}`, 'DELETE', undefined, $LL.memberProfileRemoved())}
  />
{/if}
