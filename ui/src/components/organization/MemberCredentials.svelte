<script lang="ts">
  import { onMount } from 'svelte';
  import { BadgeCheck, Pencil, X } from '@lucide/svelte';

  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type {
    CredentialKind,
    CredentialSkill,
    MemberCredential,
    MemberProfile,
    OrganizationCredential,
    OrganizationSkill,
  } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    orgPrefix: string;
    profile: MemberProfile;
    handleChanged: () => void;
    /** saves whether the section is shown, which is part of the profile */
    handleShow: (show: boolean) => void;
  }

  let { xfetch, notifications, orgPrefix, profile, handleChanged, handleShow }: Props = $props();

  const url = $derived(`${orgPrefix}/users/${profile.id}/profile/credentials`);
  const canAdd = $derived(profile.isSelf || profile.isAdmin);
  const kinds = $derived<Record<CredentialKind, string>>({
    certification: $LL.credentialKindCertification(),
    course: $LL.credentialKindCourse(),
    other: $LL.credentialKindOther(),
  });

  let known = $state<OrganizationCredential[]>([]);
  let catalog = $state<OrganizationSkill[]>([]);
  let open = $state(false);
  let editing = $state<MemberCredential | null>(null);
  let removing = $state<MemberCredential | null>(null);
  let busy = $state(false);

  let kind = $state<CredentialKind>('certification');
  let name = $state('');
  let issuer = $state('');
  let earnedDate = $state('');
  let expiryDate = $state('');
  let credentialNumber = $state('');
  let link = $state('');
  let skills = $state<CredentialSkill[]>([]);

  const skillChoices = $derived(catalog.filter(c => !skills.some(s => s.id === c.id)));

  function loadChoices() {
    xfetch(`${orgPrefix}/credentials`)
      .then(res => res.json())
      .then(result => {
        known = result.data.credentials;
      })
      .catch(() => {
        notifications.danger($LL.credentialGetError());
      });
    xfetch(`${orgPrefix}/skills`)
      .then(res => res.json())
      .then(result => {
        catalog = result.data.skills.filter((s: OrganizationSkill) => s.status === 'active');
      })
      .catch(() => {
        notifications.danger($LL.skillGetError());
      });
  }

  function openForm(record: MemberCredential | null) {
    editing = record;
    kind = record?.kind ?? 'certification';
    name = record?.name ?? '';
    issuer = record?.issuer ?? '';
    earnedDate = record?.earnedDate ?? '';
    expiryDate = record?.expiryDate ?? '';
    credentialNumber = record?.credentialNumber ?? '';
    link = record?.url ?? '';
    skills = [...(record?.skills ?? [])];
    open = true;
    loadChoices();
  }

  // picking a listed certification fills in what the list knows about it
  function chooseKnown() {
    const match = known.filter(k => k.name.toLowerCase() === name.trim().toLowerCase());
    if (match.length !== 1) return;
    kind = match[0].kind;
    issuer = match[0].issuer;
  }

  function addSkill(event: Event) {
    const select = event.target as HTMLSelectElement;
    const found = catalog.find(s => s.id === select.value);
    if (found) skills = [...skills, { id: found.id, name: found.name }];
    select.value = '';
  }

  async function errorMessage(error: any) {
    // apiclient rejects with [error, response]
    if (error?.[1]?.status !== 409) return $LL.credentialSaveError();

    return $LL.credentialLimit();
  }

  function send(path: string, method: string, body?: object, done = () => $LL.credentialSaved()) {
    busy = true;
    return xfetch(`${url}${path}`, { method, body })
      .then(() => {
        notifications.success(done());
        open = false;
        removing = null;
        handleChanged();
      })
      .catch(async error => {
        notifications.danger(await errorMessage(error));
      })
      .finally(() => {
        busy = false;
      });
  }

  function save(event: Event) {
    event.preventDefault();
    const record = {
      kind,
      name,
      issuer,
      earnedDate,
      expiryDate,
      credentialNumber,
      url: link,
      skillIds: skills.map(s => s.id),
    };
    void send(editing ? `/${editing.id}` : '', editing ? 'PUT' : 'POST', record);
  }

  // a date on its own has no time zone, so it is shown as the day it names
  const day = (value: string) =>
    new Intl.DateTimeFormat($locale, { dateStyle: 'medium', timeZone: 'UTC' }).format(new Date(`${value}T00:00:00Z`));

  onMount(() => {
    // the form's choices are only needed by those who can open it
    if (canAdd) loadChoices();
  });

  const labelClasses = 'mb-1 block text-sm font-bold text-gray-700 dark:text-gray-400';
  const badgeClasses = 'rounded-full bg-gray-100 px-2 text-xs text-gray-700 dark:bg-gray-700 dark:text-gray-300';
  const actionClasses = 'text-sm font-medium text-blue-600 hover:underline disabled:opacity-50 dark:text-sky-400';
</script>

<section class="rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800" data-testid="member-profile-credentials">
  <div class="mb-2 flex flex-wrap items-center justify-between gap-2">
    <h2 class="text-xl font-semibold uppercase font-rajdhani dark:text-white">{$LL.credentials()}</h2>
    {#if canAdd}
      <HollowButton onClick={() => openForm(null)} testid="credential-add">{$LL.credentialAdd()}</HollowButton>
    {/if}
  </div>

  {#if profile.isSelf}
    <label class="mb-3 flex cursor-pointer items-center gap-2 text-gray-700 dark:text-gray-300">
      <input
        type="checkbox"
        class="rounded border-indigo-400"
        checked={profile.showCredentials}
        onchange={event => handleShow(event.currentTarget.checked)}
      />
      {$LL.credentialShow()}
    </label>
  {/if}

  {#if profile.credentials.length === 0}
    <p class="text-gray-500 dark:text-gray-400">{$LL.memberProfileNothing()}</p>
  {:else}
    <ul class="divide-y divide-gray-100 dark:divide-gray-700">
      {#each profile.credentials as record (record.id)}
        <li class="py-2" data-testid="member-credential">
          <div class="flex items-start justify-between gap-2">
            <div class="flex min-w-0 flex-wrap items-center gap-2">
              <span class="break-words font-semibold text-gray-800 dark:text-gray-200" dir="auto">{record.name}</span>
              <span class={badgeClasses}>{kinds[record.kind]}</span>
              {#if record.verifiedAt}
                <span
                  class="inline-flex items-center rounded-full bg-green-100 px-2 text-xs text-green-800 dark:bg-green-900 dark:text-green-100"
                >
                  <BadgeCheck class="me-1 h-3 w-3" />{$LL.credentialVerified()}
                </span>
              {/if}
              {#if record.expired}
                <span class="rounded-full bg-red-100 px-2 text-xs text-red-800 dark:bg-red-900 dark:text-red-100">
                  {$LL.credentialExpired()}
                </span>
              {/if}
            </div>
            <div class="flex shrink-0 gap-2 text-gray-500 dark:text-gray-400">
              {#if profile.isSelf}
                <button
                  type="button"
                  class="hover:text-green-600"
                  aria-label="{$LL.credentialEdit()}: {record.name}"
                  onclick={() => openForm(record)}
                >
                  <Pencil class="h-4 w-4" />
                </button>
              {/if}
              {#if profile.isSelf || (profile.isAdmin && record.addedByAdmin)}
                <button
                  type="button"
                  class="hover:text-red-600"
                  aria-label={$LL.credentialDelete({ name: record.name })}
                  onclick={() => (removing = record)}
                >
                  <X class="h-4 w-4" />
                </button>
              {/if}
            </div>
          </div>
          <div class="text-sm text-gray-600 dark:text-gray-400">
            {#if record.issuer}<div dir="auto">{record.issuer}</div>{/if}
            <div class="flex flex-wrap gap-x-3">
              {#if record.earnedDate}<span>{$LL.credentialEarnedOn({ date: day(record.earnedDate) })}</span>{/if}
              {#if record.expiryDate}<span>{$LL.credentialExpiresOn({ date: day(record.expiryDate) })}</span>{/if}
            </div>
            {#if record.credentialNumber}
              <div class="break-all">{$LL.credentialNumber()}: <bdi>{record.credentialNumber}</bdi></div>
            {/if}
            {#if record.url}
              <a
                class="break-all text-blue-600 hover:underline dark:text-sky-400"
                href={record.url}
                target="_blank"
                rel="noopener noreferrer nofollow">{record.url}</a
              >
            {/if}
            {#if record.skills.length > 0}
              <ul class="mt-1 flex flex-wrap gap-1" aria-label={$LL.credentialSkills()}>
                {#each record.skills as skill (skill.id)}
                  <li class={badgeClasses}>{skill.name}</li>
                {/each}
              </ul>
            {/if}
            {#if profile.isSelf && record.adminVisible}
              <p class="mt-1 text-xs">{$LL.credentialAdminVisible()}</p>
            {/if}
          </div>
          {#if profile.isAdmin}
            <button
              type="button"
              class="mt-1 {actionClasses}"
              disabled={busy}
              aria-label="{record.verifiedAt ? $LL.credentialUnverify() : $LL.credentialVerify()}: {record.name}"
              onclick={() =>
                send(`/${record.id}/verification`, 'PUT', { verified: !record.verifiedAt }, () => $LL.credentialSaved())}
            >
              {record.verifiedAt ? $LL.credentialUnverify() : $LL.credentialVerify()}
            </button>
          {/if}
        </li>
      {/each}
    </ul>
  {/if}
</section>

{#if open}
  <Modal closeModal={() => (open = false)} ariaLabel={editing ? $LL.credentialEdit() : $LL.credentialAdd()}>
    <form class="space-y-3 pt-6" onsubmit={save}>
      <p class="text-sm text-gray-600 dark:text-gray-400">
        {profile.isSelf ? $LL.memberProfileVisibility() : $LL.credentialForMember({ name: profile.name })}
      </p>
      {#if editing?.verifiedAt}
        <p class="text-sm text-yellow-700 dark:text-yellow-300">{$LL.credentialEditUnverifies()}</p>
      {/if}
      <div>
        <label class={labelClasses} for="credential-name">{$LL.credentialName()}</label>
        <TextInput
          bind:value={name}
          oninput={chooseKnown}
          id="credential-name"
          list="credential-known"
          maxlength={128}
          autocomplete="off"
          required
        />
        <datalist id="credential-known">
          {#each known as option (option.id)}
            <option value={option.name}>{option.issuer}</option>
          {/each}
        </datalist>
      </div>
      <div class="grid gap-3 sm:grid-cols-2">
        <div>
          <label class={labelClasses} for="credential-kind">{$LL.credentialKind()}</label>
          <SelectInput bind:value={kind} id="credential-kind">
            {#each Object.entries(kinds) as [value, label] (value)}
              <option {value}>{label}</option>
            {/each}
          </SelectInput>
        </div>
        <div>
          <label class={labelClasses} for="credential-issuer">{$LL.credentialIssuer()}</label>
          <TextInput bind:value={issuer} id="credential-issuer" maxlength={128} />
        </div>
        <div>
          <label class={labelClasses} for="credential-earned">{$LL.credentialEarned()}</label>
          <TextInput type="date" bind:value={earnedDate} id="credential-earned" min="1900-01-01" max="2200-12-31" />
        </div>
        <div>
          <label class={labelClasses} for="credential-expires">{$LL.credentialExpires()}</label>
          <TextInput
            type="date"
            bind:value={expiryDate}
            id="credential-expires"
            min={earnedDate || '1900-01-01'}
            max="2200-12-31"
          />
        </div>
      </div>
      <div>
        <label class={labelClasses} for="credential-number">{$LL.credentialNumber()}</label>
        <TextInput bind:value={credentialNumber} id="credential-number" maxlength={128} autocomplete="off" />
      </div>
      <div>
        <label class={labelClasses} for="credential-link">{$LL.credentialLink()}</label>
        <TextInput type="url" bind:value={link} id="credential-link" maxlength={500} placeholder="https://" />
      </div>
      <div>
        <label class={labelClasses} for="credential-skill">{$LL.credentialSkills()}</label>
        {#if skills.length > 0}
          <ul class="mb-2 flex flex-wrap gap-2">
            {#each skills as skill (skill.id)}
              <li class="inline-flex items-center gap-1 {badgeClasses}">
                {skill.name}
                <button
                  type="button"
                  aria-label={$LL.directoryProfileSkillRemove({ skill: skill.name })}
                  onclick={() => (skills = skills.filter(s => s.id !== skill.id))}
                >
                  <X class="h-3 w-3" />
                </button>
              </li>
            {/each}
          </ul>
        {/if}
        <SelectInput value="" id="credential-skill" onchange={addSkill} disabled={skills.length >= 20}>
          <option value="">{$LL.credentialAddSkill()}</option>
          {#each skillChoices as option (option.id)}
            <option value={option.id}>{option.name}</option>
          {/each}
        </SelectInput>
      </div>
      <div class="flex justify-end gap-2">
        <HollowButton onClick={() => (open = false)} testid="credential-cancel">{$LL.cancel()}</HollowButton>
        <SolidButton type="submit" disabled={busy || name.trim() === ''} testid="credential-save">
          {$LL.save()}
        </SolidButton>
      </div>
    </form>
  </Modal>
{/if}

{#if removing}
  <DeleteConfirmation
    confirmText={$LL.credentialDeleteConfirm({ name: removing.name })}
    confirmBtnText={$LL.memberProfileRemove()}
    toggleDelete={() => (removing = null)}
    handleDelete={() => send(`/${removing?.id}`, 'DELETE', undefined, () => $LL.memberProfileRemoved())}
  />
{/if}
