<script lang="ts">
  import { untrack } from 'svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { countryList } from '../../country';
  import { AppConfig } from '../../config';
  import { validateName, validateUserIsAdmin } from '../../validationUtils';
  import LL, { locale, setLocale } from '../../i18n/i18n-svelte';
  import UserAvatar from './UserAvatar.svelte';
  import AvatarUpload from './AvatarUpload.svelte';
  import EmailVerificationActions from './EmailVerificationActions.svelte';
  import { user } from '../../stores';
  import LocaleSwitcher from '../forms/LocaleInput.svelte';
  import type { Locales } from '../../i18n/i18n-types';
  import { loadLocaleAsync } from '../../i18n/i18n-util.async';
  import TextInput from '../forms/TextInput.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import { BadgeCheck, Building, Mail } from '@lucide/svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  const setupI18n = async (locale: Locales) => {
    await loadLocaleAsync(locale);
    setLocale(locale);
  };

  interface Props {
    profile?: any;
    handleUpdate?: any;
    /** shows a cancel button when given */
    handleCancel?: () => void;
    notifications: NotificationService;
    xfetch: ApiClient;
  }

  let {
    profile = $bindable({
      id: '',
      rank: '',
      name: '',
      email: '',
      company: '',
      country: '',
      jobTitle: '',
      notificationsEnabled: true,
      avatar: '',
      gravatarHash: '',
      verified: false,
      theme: 'auto',
      singleKeyShortcutsDisabled: false,
    }),
    handleUpdate = () => {},
    handleCancel,
    notifications,
    xfetch,
  }: Props = $props();

  const { AvatarService, LdapEnabled, HeaderAuthEnabled, OIDCAuthEnabled } = AppConfig;

  // the profile keeps whether they are off, the box asks whether they are on
  let singleKeys = $state(untrack(() => !profile.singleKeyShortcutsDisabled));

  const themes = $derived([
    { value: 'auto', label: $LL.themeAuto() },
    { value: 'light', label: $LL.themeLight() },
    { value: 'dark', label: $LL.themeDark() },
  ]);
  const configurableAvatarServices = ['gravatar', 'robohash', 'govatar'];
  const isAvatarConfigurable = configurableAvatarServices.includes(AvatarService);
  const avatarOptions = {
    gravatar: ['mp', 'identicon', 'monsterid', 'wavatar', 'retro', 'robohash', 'none'],
    robohash: ['set1', 'set2', 'set3', 'set4', 'none'],
    govatar: ['male', 'female', 'none'],
  };

  let avatars = isAvatarConfigurable ? avatarOptions[AvatarService as keyof typeof avatarOptions] : [];

  function handleSubmit(e: Event) {
    e.preventDefault();
    const validName = validateName(profile.name);
    let p = {
      name: profile.name,
      country: profile.country,
      company: profile.company,
      jobTitle: profile.jobTitle,
      notificationsEnabled: profile.notificationsEnabled,
      avatar: profile.avatar,
      locale: $locale,
      email: profile.email,
      theme: profile.theme,
      singleKeyShortcutsDisabled: !singleKeys,
    };

    if (!validName.valid) {
      notifications.danger(validName.error, 1500);
    } else {
      handleUpdate(p);
    }
  }

  // a picture that was uploaded stands in place of choosing an avatar, until it is removed
  let isUploadedAvatar = $derived((profile.avatar ?? '').startsWith('upload-'));
  let updateDisabled = $derived(profile.name === '');
  let userIsAdmin = $derived(validateUserIsAdmin($user));
</script>

<form onsubmit={handleSubmit} name="updateProfile">
  <div class="mb-4">
    <label class="block text-gray-700 dark:text-gray-400 font-bold mb-2" for="yourName">
      {$LL.name()}
    </label>
    <TextInput
      bind:value={profile.name}
      placeholder={$LL.yourNamePlaceholder()}
      id="yourName"
      name="yourName"
      disabled={LdapEnabled || HeaderAuthEnabled || OIDCAuthEnabled}
      required
    />
  </div>

  <div class="mb-4">
    <label
      class="flex items-center justify-between gap-2 text-gray-700 dark:text-gray-400 font-bold mb-2"
      for="yourEmail"
    >
      <span class="inline-flex items-center">
        {$LL.email()}
        {#if profile.rank && profile.rank !== 'GUEST'}
          {#if profile.verified}
            <span
              class="inline-block font-bold text-green-600
                                        border-green-500 border py-1 px-2 rounded
                                        ms-1"
              data-testid="user-verified"
            >
              {$LL.verified()}
              <BadgeCheck class="inline h-4 w-4" />
            </span>
          {/if}
        {/if}
      </span>

      {#if profile.rank && profile.rank !== 'GUEST'}
        <EmailVerificationActions userId={profile.id} verified={profile.verified} {xfetch} {notifications} />
      {/if}
    </label>
    <TextInput
      bind:value={profile.email}
      id="yourEmail"
      name="yourEmail"
      type="email"
      disabled={!userIsAdmin}
      icon={Mail}
    />
  </div>

  <div class="mb-4">
    <label class="block text-gray-700 dark:text-gray-400 font-bold mb-2" for="yourCountry">
      {$LL.country()}
    </label>

    <SelectInput bind:value={profile.country} id="yourCountry" name="yourCountry">
      <option value="">
        {$LL.chooseCountryPlaceholder()}
      </option>
      {#each countryList as item}
        <option value={item.abbrev}>
          {item.name} [{item.abbrev}]
        </option>
      {/each}
    </SelectInput>
  </div>

  <div class="mb-4">
    <div class="text-gray-700 dark:text-gray-400 font-bold mb-2">
      {$LL.locale()}
    </div>
    <LocaleSwitcher selectedLocale={$locale} on:locale-changed={e => setupI18n(e.detail)} />
  </div>

  <div class="mb-4">
    <label class="block text-gray-700 dark:text-gray-400 font-bold mb-2" for="yourCompany">
      {$LL.company()}
    </label>
    <TextInput
      bind:value={profile.company}
      placeholder={$LL.companyPlaceholder()}
      id="yourCompany"
      name="yourCompany"
      icon={Building}
    />
  </div>

  <div class="mb-4">
    <label class="block text-gray-700 dark:text-gray-400 font-bold mb-2" for="yourJobTitle">
      {$LL.jobTitle()}
    </label>
    <TextInput
      bind:value={profile.jobTitle}
      placeholder={$LL.jobTitlePlaceholder()}
      id="yourJobTitle"
      name="yourJobTitle"
    />
  </div>

  <div class="mb-4">
    <label class="block text-gray-700 dark:text-gray-400 font-bold mb-2" for="theme">
      {$LL.theme()}
    </label>
    <SelectInput bind:value={profile.theme} id="theme" name="theme">
      {#each themes as theme}
        <option value={theme.value}>
          {theme.label}
        </option>
      {/each}
    </SelectInput>
  </div>

  <div class="mb-4">
    <Checkbox bind:checked={profile.notificationsEnabled} label={$LL.enableBattleNotifications()} />
  </div>

  <div class="mb-4">
    <Checkbox bind:checked={singleKeys} label={$LL.profileSingleKeyShortcuts()} />
    <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">{$LL.profileSingleKeyShortcutsHint()}</p>
  </div>

  {#if isAvatarConfigurable || AppConfig.FeatureUserAvatarUploads || isUploadedAvatar}
    <div class="mb-4">
      {#if isAvatarConfigurable && !isUploadedAvatar}
        <label
          class="block text-gray-700 dark:text-gray-400 font-bold
                                mb-2"
          for="yourAvatar"
        >
          {$LL.avatar()}
        </label>
      {:else}
        <div class="block text-gray-700 dark:text-gray-400 font-bold mb-2">
          {isUploadedAvatar ? $LL.avatarUploadedPicture() : $LL.avatar()}
        </div>
      {/if}
      <div class="flex items-center content-center">
        <div class="grow">
          {#if isAvatarConfigurable && !isUploadedAvatar}
            {#if AvatarService === 'gravatar'}
              <span class="dark:text-gray-300">Optional Gravatar Fallback</span>
            {/if}
            <SelectInput bind:value={profile.avatar} id="yourAvatar" name="yourAvatar">
              {#each avatars as item}
                <option value={item}>
                  {item}
                </option>
              {/each}
            </SelectInput>
          {/if}
          <div class={isAvatarConfigurable && !isUploadedAvatar ? 'mt-2' : ''}>
            <AvatarUpload userId={profile.id} bind:avatar={profile.avatar} {notifications} {xfetch} />
          </div>
        </div>
        <div class="shrink ms-4">
          <UserAvatar
            warriorId={profile.id}
            avatar={profile.avatar}
            gravatarHash={profile.gravatarHash}
            userName={profile.name}
            width={48}
            class="rounded-full"
          />
        </div>
      </div>
    </div>
  {/if}

  <div class="flex justify-end gap-2">
    {#if handleCancel}
      <HollowButton onClick={handleCancel} testid="profile-edit-cancel">
        {$LL.cancel()}
      </HollowButton>
    {/if}
    <SolidButton type="submit" disabled={updateDisabled}>
      {$LL.updateProfile()}
    </SolidButton>
  </div>
</form>
