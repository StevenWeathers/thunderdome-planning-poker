<script lang="ts">
  import { onMount } from 'svelte';
  import { X } from '@lucide/svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { DirectoryProfile } from '../../types/team';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    userId: string;
  }

  let { xfetch, notifications, userId }: Props = $props();

  const maxSkills = 20;
  const maxSkillLength = 40;

  let loaded = $state(false);
  let saving = $state(false);
  let skills = $state<string[]>([]);
  let skillInput = $state('');
  let timezone = $state('');
  let askMeAbout = $state('');
  let showTitle = $state(false);
  let showSkills = $state(false);
  let showTimezone = $state(false);
  let showAskMeAbout = $state(false);
  // skills and "ask me about" are kept per organization, the ones here are for teams outside any
  let hasOutsideOrgTeam = $state(false);
  let organizations = $state<{ id: string; name: string }[]>([]);

  const timezones = $derived.by(() => {
    let zones: string[] = [];
    try {
      zones = (Intl as unknown as { supportedValuesOf: (key: string) => string[] }).supportedValuesOf('timeZone');
    } catch {
      zones = [];
    }
    // a saved zone this browser doesn't list must stay selectable or saving would drop it
    return timezone && !zones.includes(timezone) ? [...zones, timezone] : zones;
  });

  function addSkill() {
    const skill = skillInput.replace(/\s+/g, ' ').trim().slice(0, maxSkillLength);
    skillInput = '';
    if (!skill || skills.length >= maxSkills || skills.some(s => s.toLowerCase() === skill.toLowerCase())) return;
    skills = [...skills, skill];
  }

  function onSkillKeydown(event: KeyboardEvent) {
    if (event.key === 'Enter' || event.key === ',') {
      event.preventDefault();
      addSkill();
    }
  }

  function removeSkill(skill: string) {
    skills = skills.filter(s => s !== skill);
  }

  function onSubmit(event: Event) {
    event.preventDefault();
    addSkill();
    saving = true;

    const body: DirectoryProfile = { skills, timezone, askMeAbout, showTitle, showSkills, showTimezone, showAskMeAbout };
    xfetch(`/api/users/${userId}/directory-profile`, { method: 'PUT', body })
      .then(() => {
        notifications.success($LL.directoryProfileSaved());
      })
      .catch(() => {
        notifications.danger($LL.directoryProfileSaveError());
      })
      .finally(() => {
        saving = false;
      });
  }

  onMount(() => {
    xfetch(`/api/users/${userId}/directory-profile`)
      .then(res => res.json())
      .then(result => {
        const profile: DirectoryProfile = result.data;
        hasOutsideOrgTeam = result.data.hasOutsideOrgTeam === true;
        organizations = result.data.organizations ?? [];
        skills = profile.skills ?? [];
        timezone = profile.timezone ?? '';
        askMeAbout = profile.askMeAbout ?? '';
        showTitle = profile.showTitle;
        showSkills = profile.showSkills;
        showTimezone = profile.showTimezone;
        showAskMeAbout = profile.showAskMeAbout;
        loaded = true;
      })
      .catch(() => {
        notifications.danger($LL.directoryProfileGetError());
      });
  });
</script>

<section class="max-w-3xl rounded-lg bg-white p-4 shadow-lg dark:bg-gray-800 md:p-6" data-testid="directory-profile">
  <h2 class="mb-2 text-xl font-semibold uppercase font-rajdhani dark:text-white md:text-2xl">
    {$LL.profileTabDirectory()}
  </h2>
  <p class="mb-6 text-gray-600 dark:text-gray-400">{$LL.directoryProfileIntro()}</p>

  {#if loaded}
    <form onsubmit={onSubmit} aria-label={$LL.profileTabDirectory()} class="space-y-6">
      {#if hasOutsideOrgTeam}
      <div>
        <label for="directory-skill-input" class="mb-2 block font-bold text-gray-700 dark:text-gray-400">
          {$LL.directoryProfileSkills()}
        </label>
        <div class="flex gap-2">
          <div class="grow">
            <TextInput
              id="directory-skill-input"
              bind:value={skillInput}
              onkeydown={onSkillKeydown}
              placeholder={$LL.directoryProfileSkillPlaceholder()}
              maxlength={maxSkillLength}
              disabled={skills.length >= maxSkills}
              data-testid="directory-skill-input"
            />
          </div>
          <SolidButton onClick={addSkill} testid="directory-skill-add" disabled={skills.length >= maxSkills}>
            {$LL.directoryProfileSkillAdd()}
          </SolidButton>
        </div>
        <ul class="mt-2 flex flex-wrap gap-2">
          {#each skills as skill (skill)}
            <li
              class="inline-flex items-center rounded-full bg-gray-100 py-0.5 ps-3 pe-1 text-sm text-gray-700 dark:bg-gray-700 dark:text-gray-200"
              data-testid="directory-profile-skill"
            >
              {skill}
              <button
                type="button"
                class="ms-1 rounded-full p-0.5 hover:bg-gray-300 dark:hover:bg-gray-600"
                aria-label={$LL.directoryProfileSkillRemove({ skill })}
                onclick={() => removeSkill(skill)}
              >
                <X class="h-4 w-4" />
              </button>
            </li>
          {/each}
        </ul>
      </div>
      {/if}

      <div>
        <label for="directory-timezone" class="mb-2 block font-bold text-gray-700 dark:text-gray-400">
          {$LL.directoryProfileTimezone()}
        </label>
        <SelectInput id="directory-timezone" bind:value={timezone} name="timezone" data-testid="directory-timezone-select">
          <option value="">{$LL.directoryProfileTimezoneNone()}</option>
          {#each timezones as zone (zone)}
            <option value={zone}>{zone.replace(/_/g, ' ')}</option>
          {/each}
        </SelectInput>
      </div>

      {#if hasOutsideOrgTeam}
      <div>
        <label for="directory-ask-me-about" class="mb-2 block font-bold text-gray-700 dark:text-gray-400">
          {$LL.directoryProfileAskMeAbout()}
        </label>
        <TextInput
          id="directory-ask-me-about"
          bind:value={askMeAbout}
          name="askMeAbout"
          placeholder={$LL.directoryProfileAskMeAboutPlaceholder()}
          maxlength={200}
        />
      </div>
      {/if}

      <div class="space-y-3">
        <Checkbox id="directory-show-title" name="showTitle" bind:checked={showTitle} label={$LL.directoryProfileShowTitle()} />
        {#if hasOutsideOrgTeam}
          <Checkbox id="directory-show-skills" name="showSkills" bind:checked={showSkills} label={$LL.directoryProfileShowSkills()} />
        {/if}
        <Checkbox
          id="directory-show-timezone"
          name="showTimezone"
          bind:checked={showTimezone}
          label={$LL.directoryProfileShowTimezone()}
        />
        {#if hasOutsideOrgTeam}
          <Checkbox
            id="directory-show-ask-me-about"
            name="showAskMeAbout"
            bind:checked={showAskMeAbout}
            label={$LL.directoryProfileShowAskMeAbout()}
          />
        {/if}
      </div>

      <div class="text-end">
        <SolidButton type="submit" disabled={saving} testid="directory-profile-save">{$LL.save()}</SolidButton>
      </div>
    </form>

    {#if organizations.length > 0}
      <div class="mt-6 border-t border-gray-200 pt-4 dark:border-gray-700" data-testid="directory-organization-profiles">
        <p class="mb-2 text-gray-600 dark:text-gray-400">{$LL.directoryProfileOrganizations()}</p>
        <ul class="flex flex-wrap gap-x-4">
          {#each organizations as organization (organization.id)}
            <li>
              <a
                class="text-blue-600 hover:underline dark:text-sky-400"
                href="{appRoutes.organization}/{organization.id}/people/{userId}"
              >
                {organization.name}
              </a>
            </li>
          {/each}
        </ul>
      </div>
    {/if}
  {/if}
</section>
