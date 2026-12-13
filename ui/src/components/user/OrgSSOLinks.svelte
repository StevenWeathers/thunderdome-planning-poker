<script lang="ts">
  import { onMount } from 'svelte';
  import { Building2, CircleCheck } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import HollowButton from '../global/HollowButton.svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { OrgSSOLinkOption } from '../../types/orgsso';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    userId: string;
    // where the browser goes to sign in at the identity provider, replaced in tests
    navigate?: (url: string) => void;
  }

  let {
    xfetch,
    notifications,
    userId,
    navigate = (url: string) => {
      window.location.href = url;
    },
  }: Props = $props();

  let options = $state<OrgSSOLinkOption[]>([]);
  let busy = $state('');

  // the server sends people back here with a fixed outcome code, never its own text
  const outcome = new URLSearchParams(window.location.search).get('ssoLink') ?? '';

  function load() {
    xfetch(`/api/users/${userId}/sso`)
      .then(res => res.json())
      .then(result => {
        options = result.data ?? [];
      })
      .catch(() => {
        options = [];
      });
  }

  function link(orgId: string) {
    busy = orgId;
    xfetch(`/api/users/${userId}/sso/${orgId}/link`, { method: 'POST' })
      .then(res => res.json())
      .then(result => navigate(result.data.authorizeUrl))
      .catch(() => {
        busy = '';
        notifications.danger($LL.orgSSOLinkFailed());
      });
  }

  onMount(load);
</script>

{#if options.length > 0 || outcome !== ''}
  <section class="space-y-4" aria-labelledby="org-sso-links-title" data-testid="org-sso-links">
    <div>
      <h2 id="org-sso-links-title" class="text-2xl font-semibold font-rajdhani uppercase dark:text-white">
        {$LL.orgSSOProfileTitle()}
      </h2>
      <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.orgSSOProfileHelp()}</p>
    </div>

    {#if outcome === 'linked'}
      <p class="text-sm text-green-700 dark:text-green-400" role="status">{$LL.orgSSOLinked()}</p>
    {:else if outcome === 'confirm'}
      <p class="text-sm text-gray-700 dark:text-gray-300" role="status">{$LL.orgSSOLinkConfirmSent()}</p>
    {:else if outcome !== ''}
      <p class="text-sm text-red-600 dark:text-red-400" role="alert">{$LL.orgSSOLinkFailed()}</p>
    {/if}

    <ul class="divide-y divide-gray-200 dark:divide-gray-700 rounded-lg border border-gray-200 dark:border-gray-700">
      {#each options as option (option.organizationId)}
        <li class="flex items-center justify-between gap-4 p-4">
          <span class="flex items-center gap-2 font-medium dark:text-white">
            <Building2 class="h-5 w-5 text-gray-500" aria-hidden="true" />
            {option.organizationName}
          </span>
          {#if option.linked}
            <span class="flex items-center gap-1 text-sm text-green-700 dark:text-green-400">
              <CircleCheck class="h-4 w-4" aria-hidden="true" />
              {$LL.orgSSOLinkedLabel()}
            </span>
          {:else}
            <HollowButton
              onClick={() => link(option.organizationId)}
              disabled={busy !== ''}
              testid="org-sso-link-{option.organizationId}"
            >
              {$LL.orgSSOLink()}
            </HollowButton>
          {/if}
        </li>
      {/each}
    </ul>
  </section>
{/if}
