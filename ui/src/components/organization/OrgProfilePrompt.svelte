<script lang="ts">
  import { X } from '@lucide/svelte';

  import { loadOrgProfiles, orgProfilePrompt } from './orgProfiles.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { appRoutes } from '../../config';
  import { user } from '../../stores';

  interface Props {
    organizationId: string;
  }

  let { organizationId }: Props = $props();

  const orgPrefix = $derived(`/api/organizations/${organizationId}`);
  const storageKey = $derived(`orgProfilePromptDismissed:${organizationId}:${$user.id}`);
  let dismissed = $state(false);
  // not on the page it points to
  const onOwnProfile = window.location.pathname.endsWith(`/people/${$user.id}`);

  $effect(() => {
    dismissed = localStorage.getItem(storageKey) !== null;
    void loadOrgProfiles(orgPrefix);
  });

  function dismiss() {
    localStorage.setItem(storageKey, '1');
    dismissed = true;
  }
</script>

{#if orgProfilePrompt(orgPrefix) && !dismissed && !onOwnProfile}
  <div class="mb-4 flex items-center gap-3 rounded-lg bg-indigo-50 p-4 dark:bg-gray-700" data-testid="profile-prompt">
    <p class="grow text-gray-700 dark:text-gray-200">
      {$LL.memberProfilePrompt()}
      <a
        class="font-semibold text-blue-600 hover:underline dark:text-sky-400"
        href="{appRoutes.organization}/{organizationId}/people/{$user.id}"
      >
        {$LL.memberProfilePromptLink()}
      </a>
    </p>
    <button type="button" class="text-gray-500 dark:text-gray-300" aria-label={$LL.close()} onclick={dismiss}>
      <X class="h-5 w-5" />
    </button>
  </div>
{/if}
