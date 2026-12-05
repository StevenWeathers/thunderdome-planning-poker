<script lang="ts">
  import { BadgeCheck, Pencil } from '@lucide/svelte';

  import HollowButton from '../global/HollowButton.svelte';
  import UserAvatar from './UserAvatar.svelte';
  import CountryFlag from './CountryFlag.svelte';
  import EmailVerificationActions from './EmailVerificationActions.svelte';
  import { countryMap } from '../../country';
  import { locales } from '../../config';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    profile: any;
    onEdit: () => void;
    notifications: NotificationService;
    xfetch: ApiClient;
  }

  let { profile, onEdit, notifications, xfetch }: Props = $props();

  const isGuest = $derived(profile.rank === 'GUEST');
  const countryName = $derived(profile.country ? (countryMap as Record<string, string>)[profile.country] : '');
  const themeLabel = $derived(
    { light: $LL.themeLight(), dark: $LL.themeDark() }[profile.theme as string] ?? $LL.themeAuto(),
  );
  const subtitle = $derived([profile.jobTitle, profile.company].filter(Boolean).join(' · '));
</script>

{#snippet notSet()}
  <span class="text-gray-400 dark:text-gray-500 italic">{$LL.profileNotSet()}</span>
{/snippet}

<section class="bg-white dark:bg-gray-800 shadow-lg rounded-lg" data-testid="profile-details">
  <div class="flex flex-wrap items-center gap-4 p-4 md:p-6 border-b border-gray-200 dark:border-gray-700">
    <UserAvatar
      warriorId={profile.id}
      avatar={profile.avatar}
      gravatarHash={profile.gravatarHash}
      userName={profile.name}
      width={72}
      class="rounded-full shrink-0"
    />
    <div class="min-w-0 flex-1">
      <h2 class="text-2xl font-semibold dark:text-white break-words" data-testid="profile-name">{profile.name}</h2>
      {#if subtitle}
        <p class="text-gray-600 dark:text-gray-400 break-words">{subtitle}</p>
      {/if}
    </div>
    <HollowButton onClick={onEdit} testid="profile-edit">
      <Pencil class="inline-block h-4 w-4 me-1" />
      {$LL.profileEdit()}
    </HollowButton>
  </div>

  <dl class="grid grid-cols-1 sm:grid-cols-2 gap-x-6 gap-y-5 p-4 md:p-6">
    <div class="sm:col-span-2">
      <dt class="text-sm font-semibold text-gray-500 dark:text-gray-400">{$LL.email()}</dt>
      <dd class="mt-1 flex flex-wrap items-center gap-x-3 gap-y-1 dark:text-white">
        <span class="break-all" data-testid="profile-email">
          {#if profile.email}{profile.email}{:else}{@render notSet()}{/if}
        </span>
        {#if profile.rank && !isGuest}
          {#if profile.verified}
            <span
              class="inline-flex items-center gap-1 text-sm font-bold text-green-600 dark:text-lime-400"
              data-testid="user-verified"
            >
              <BadgeCheck class="h-4 w-4" />
              {$LL.verified()}
            </span>
          {:else}
            <span class="text-sm font-bold text-orange-600 dark:text-orange-400" data-testid="user-unverified">
              {$LL.profileEmailNotVerified()}
            </span>
          {/if}
          <EmailVerificationActions
            userId={profile.id}
            verified={profile.verified}
            allowChange={false}
            {xfetch}
            {notifications}
          />
        {/if}
      </dd>
    </div>

    <div>
      <dt class="text-sm font-semibold text-gray-500 dark:text-gray-400">{$LL.company()}</dt>
      <dd class="mt-1 dark:text-white break-words" data-testid="profile-company">
        {#if profile.company}{profile.company}{:else}{@render notSet()}{/if}
      </dd>
    </div>

    <div>
      <dt class="text-sm font-semibold text-gray-500 dark:text-gray-400">{$LL.jobTitle()}</dt>
      <dd class="mt-1 dark:text-white break-words" data-testid="profile-jobtitle">
        {#if profile.jobTitle}{profile.jobTitle}{:else}{@render notSet()}{/if}
      </dd>
    </div>

    <div>
      <dt class="text-sm font-semibold text-gray-500 dark:text-gray-400">{$LL.country()}</dt>
      <dd class="mt-1 flex items-center gap-2 dark:text-white" data-testid="profile-country" data-country={profile.country}>
        {#if countryName}
          <CountryFlag country={profile.country} width="24" height="18" additionalClass="rounded-sm" />
          {countryName}
        {:else}
          {@render notSet()}
        {/if}
      </dd>
    </div>

    <div>
      <dt class="text-sm font-semibold text-gray-500 dark:text-gray-400">{$LL.locale()}</dt>
      <dd class="mt-1 dark:text-white">{locales[$locale as keyof typeof locales] ?? $locale}</dd>
    </div>

    <div>
      <dt class="text-sm font-semibold text-gray-500 dark:text-gray-400">{$LL.theme()}</dt>
      <dd class="mt-1 dark:text-white" data-testid="profile-theme">{themeLabel}</dd>
    </div>

    <div>
      <dt class="text-sm font-semibold text-gray-500 dark:text-gray-400">{$LL.profileGameNotifications()}</dt>
      <dd class="mt-1 dark:text-white" data-testid="profile-notifications">
        {profile.notificationsEnabled ? $LL.profileOn() : $LL.profileOff()}
      </dd>
    </div>
  </dl>
</section>
