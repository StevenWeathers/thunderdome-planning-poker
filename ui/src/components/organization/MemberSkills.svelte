<script lang="ts">
  import { onMount } from 'svelte';
  import { Pencil, X } from '@lucide/svelte';

  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { MemberProfile, MemberSkill, MemberSkillLevel, OrganizationSkill } from '../../types/team';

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

  const url = $derived(`${orgPrefix}/users/${profile.id}/profile/skills`);
  const has = $derived(profile.skillEntries.filter(s => !s.learning));
  const learning = $derived(profile.skillEntries.filter(s => s.learning));
  const levels = $derived<Record<string, string>>({
    beginner: $LL.skillLevelBeginner(),
    intermediate: $LL.skillLevelIntermediate(),
    advanced: $LL.skillLevelAdvanced(),
    expert: $LL.skillLevelExpert(),
  });

  let catalog = $state<OrganizationSkill[]>([]);
  let name = $state('');
  let type = $state<'have' | 'learn'>('have');
  let level = $state<MemberSkillLevel>('');
  let mentor = $state(false);
  let editing = $state('');
  let removing = $state<MemberSkill | null>(null);
  let busy = $state(false);

  function loadCatalog() {
    if (!profile.isSelf) return;
    xfetch(`${orgPrefix}/skills`)
      .then(res => res.json())
      .then(result => {
        catalog = result.data.skills.filter((s: OrganizationSkill) => s.status !== 'retired');
      })
      .catch(() => {
        notifications.danger($LL.skillGetError());
      });
  }

  function reset() {
    name = '';
    type = 'have';
    level = '';
    mentor = false;
    editing = '';
  }

  function edit(skill: MemberSkill) {
    name = skill.name;
    type = skill.learning ? 'learn' : 'have';
    level = skill.level;
    mentor = skill.mentor;
    editing = skill.skillId;
  }

  async function errorMessage(error: any) {
    // apiclient rejects with [error, response]
    if (error?.[1]?.status !== 409) return $LL.memberProfileSaveError();
    const code = await error[1]
      .json()
      .then((body: { error?: string }) => body.error)
      .catch(() => '');
    if (code === 'ORGANIZATION_SKILL_RETIRED') return $LL.skillIsRetired();
    if (code === 'MEMBER_SKILL_LIMIT') return $LL.memberSkillLimit();

    return $LL.skillLimit();
  }

  function send(path: string, method: string, body?: object) {
    busy = true;
    return xfetch(`${url}${path}`, { method, body })
      .then(() => {
        notifications.success($LL.memberProfileSaved());
        removing = null;
        reset();
        handleChanged();
        loadCatalog();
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
    const learns = type === 'learn';
    void send('', 'POST', { name, learning: learns, level: learns ? '' : level, mentor: !learns && mentor });
  }

  onMount(loadCatalog);

  const labelClasses = 'mb-1 block text-sm font-bold text-gray-700 dark:text-gray-400';
  const badgeClasses = 'rounded-full bg-gray-100 px-2 text-xs text-gray-700 dark:bg-gray-700 dark:text-gray-300';
</script>

{#snippet list(skills: MemberSkill[], testid: string)}
  <ul class="divide-y divide-gray-100 dark:divide-gray-700" data-testid={testid}>
    {#each skills as skill (skill.skillId)}
      <li class="flex items-center justify-between gap-2 py-1" data-testid="member-skill">
        <div class="flex min-w-0 flex-wrap items-center gap-2">
          {#if skill.pending}
            <span class="break-words text-gray-800 dark:text-gray-200" dir="auto">{skill.name}</span>
          {:else}
            <a
              class="break-words text-gray-800 hover:underline dark:text-gray-200"
              dir="auto"
              href="{appRoutes.organization}/{orgPrefix.split('/').pop()}/skills/{skill.skillId}"
            >
              {skill.name}
            </a>
          {/if}
          {#if skill.level}<span class={badgeClasses}>{levels[skill.level]}</span>{/if}
          {#if skill.mentor}<span class={badgeClasses}>{$LL.memberSkillMentor()}</span>{/if}
          {#if skill.pending}<span class={badgeClasses}>{$LL.skillPending()}</span>{/if}
          {#if skill.retired}<span class={badgeClasses}>{$LL.skillRetired()}</span>{/if}
        </div>
        <div class="flex shrink-0 gap-2 text-gray-500 dark:text-gray-400">
          {#if profile.isSelf}
            <button
              type="button"
              class="hover:text-green-600"
              aria-label="{$LL.skillEdit()}: {skill.name}"
              onclick={() => edit(skill)}
            >
              <Pencil class="h-4 w-4" />
            </button>
          {/if}
          {#if profile.isSelf || profile.isAdmin}
            <button
              type="button"
              class="hover:text-red-600"
              aria-label={$LL.directoryProfileSkillRemove({ skill: skill.name })}
              disabled={busy}
              onclick={() => (profile.isSelf ? send(`/${skill.skillId}`, 'DELETE') : (removing = skill))}
            >
              <X class="h-4 w-4" />
            </button>
          {/if}
        </div>
      </li>
    {/each}
  </ul>
{/snippet}

<section class="rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800" data-testid="member-profile-skills">
  <h2 class="mb-2 text-xl font-semibold uppercase font-rajdhani dark:text-white">{$LL.skills()}</h2>

  {#if profile.isSelf}
    <label class="mb-3 flex cursor-pointer items-center gap-2 text-gray-700 dark:text-gray-300">
      <input
        type="checkbox"
        class="rounded border-indigo-400"
        checked={profile.showSkills}
        onchange={event => handleShow(event.currentTarget.checked)}
      />
      {$LL.directoryProfileShowSkills()}
    </label>
  {/if}

  {#if profile.skillEntries.length === 0}
    <p class="text-gray-500 dark:text-gray-400">{$LL.memberProfileNothing()}</p>
  {/if}
  {#if has.length > 0}
    {@render list(has, 'member-skills-have')}
    <p class="mt-1 text-xs text-gray-500 dark:text-gray-400">{$LL.memberSkillSelfReported()}</p>
  {/if}
  {#if learning.length > 0}
    <h3 class="mt-3 font-semibold text-gray-700 dark:text-gray-300">{$LL.memberSkillWantsToLearn()}</h3>
    {@render list(learning, 'member-skills-learn')}
  {/if}

  {#if profile.isSelf}
    <form class="mt-4 flex flex-wrap items-end gap-3" onsubmit={save} aria-label={$LL.skillAdd()}>
      <div class="min-w-48 grow">
        <label class={labelClasses} for="member-skill-name">{$LL.skillName()}</label>
        <TextInput
          bind:value={name}
          id="member-skill-name"
          list="member-skill-options"
          maxlength={64}
          autocomplete="off"
          readonly={editing !== ''}
          required
        />
        <datalist id="member-skill-options">
          {#each catalog as option (option.id)}
            <option value={option.name}></option>
          {/each}
        </datalist>
      </div>
      <div>
        <label class={labelClasses} for="member-skill-type">{$LL.memberSkillType()}</label>
        <SelectInput bind:value={type} id="member-skill-type">
          <option value="have">{$LL.memberSkillHave()}</option>
          <option value="learn">{$LL.memberSkillWantsToLearn()}</option>
        </SelectInput>
      </div>
      {#if type === 'have'}
        <div>
          <label class={labelClasses} for="member-skill-level">{$LL.memberSkillLevel()}</label>
          <SelectInput bind:value={level} id="member-skill-level">
            <option value="">{$LL.memberSkillLevelNone()}</option>
            {#each Object.entries(levels) as [value, label] (value)}
              <option {value}>{label}</option>
            {/each}
          </SelectInput>
        </div>
        <label class="flex cursor-pointer items-center gap-2 pb-2 text-gray-700 dark:text-gray-300">
          <input type="checkbox" class="rounded border-indigo-400" bind:checked={mentor} />
          {$LL.memberSkillMentor()}
        </label>
      {/if}
      <div class="flex gap-2">
        {#if editing}
          <HollowButton onClick={reset} testid="member-skill-cancel">{$LL.cancel()}</HollowButton>
        {/if}
        <SolidButton type="submit" disabled={busy || name.trim() === ''} testid="member-skill-save">
          {editing ? $LL.save() : $LL.skillAdd()}
        </SolidButton>
      </div>
    </form>
    <p class="mt-2 text-xs text-gray-500 dark:text-gray-400">{$LL.memberProfileVisibility()}</p>
  {/if}
</section>

{#if removing}
  <DeleteConfirmation
    confirmText={$LL.memberSkillRemoveConfirm({ skill: removing.name })}
    confirmBtnText={$LL.memberProfileRemove()}
    toggleDelete={() => (removing = null)}
    handleDelete={() => send(`/${removing?.skillId}`, 'DELETE')}
  />
{/if}
