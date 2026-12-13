<script lang="ts">
  import { Building2, Mail } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { loginOutcome } from './orgSSO';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    initialEmail?: string;
    // shown open with a notice when a sign in another way was refused because SSO is required
    required?: boolean;
    // where the browser goes to sign in at the identity provider, replaced in tests
    navigate?: (url: string) => void;
  }

  let {
    xfetch,
    notifications,
    initialEmail = '',
    required = false,
    navigate = (url: string) => {
      window.location.href = url;
    },
  }: Props = $props();

  // the server sends people back to the login page with a fixed outcome code, never its own text
  const outcome = loginOutcome(window.location.search);

  let open = $state(false);
  let email = $state('');
  let busy = $state(false);
  let notFound = $state(false);

  $effect(() => {
    if (required) {
      open = true;
      email = initialEmail;
    }
  });

  function discover(e: Event) {
    e.preventDefault();
    if (busy) {
      return;
    }
    busy = true;
    notFound = false;

    xfetch('/api/auth/sso/discover', { body: { email }, skip401Redirect: true })
      .then(res => res.json())
      .then(result => {
        if (result.data.sso && result.data.loginUrl) {
          navigate(result.data.loginUrl);
          return;
        }
        notFound = true;
        busy = false;
      })
      .catch(() => {
        busy = false;
        notifications.danger($LL.orgSSOLoginFailed());
      });
  }
</script>

<div class="mt-4">
  {#if outcome === 'confirm'}
    <p class="mb-4 text-sm text-gray-700 dark:text-gray-300" role="status" data-testid="org-sso-outcome">
      {$LL.orgSSOConfirmSent()}
    </p>
  {:else if outcome !== ''}
    <p class="mb-4 text-sm text-red-600 dark:text-red-400" role="alert" data-testid="org-sso-outcome">
      {outcome === 'account_exists'
        ? $LL.orgSSOAccountExists()
        : outcome === 'required'
          ? $LL.orgSSORequired()
          : $LL.orgSSOLoginFailed()}
    </p>
  {/if}

  {#if required}
    <p class="mb-4 text-sm text-red-600 dark:text-red-400" role="alert" data-testid="org-sso-required">
      {$LL.orgSSORequired()}
    </p>
  {/if}

  {#if open}
    <form onsubmit={discover} class="space-y-4" name="org-sso" data-testid="org-sso-form">
      <label for="org-sso-email" class="block text-sm font-medium text-gray-700 dark:text-gray-300">
        {$LL.orgSSOEmailPrompt()}
      </label>
      <TextInput
        id="org-sso-email"
        data-testid="org-sso-email"
        type="email"
        required
        bind:value={email}
        icon={Mail}
        autocomplete="email"
      />
      {#if notFound}
        <p class="text-sm text-red-600 dark:text-red-400" role="alert">{$LL.orgSSONotFound()}</p>
      {/if}
      <button
        type="submit"
        data-testid="org-sso-continue"
        disabled={busy}
        class="w-full flex justify-center items-center gap-2 py-3 px-4 rounded-lg border border-purple-500 font-medium text-purple-600 dark:text-purple-300 hover:bg-purple-50 dark:hover:bg-gray-700 focus:outline-none focus:ring-2 focus:ring-purple-500 disabled:opacity-50 disabled:cursor-not-allowed"
      >
        <Building2 class="h-5 w-5" aria-hidden="true" />
        {$LL.orgSSOContinue()}
      </button>
    </form>
  {:else}
    <button
      type="button"
      data-testid="use-org-sso"
      class="w-full flex justify-center items-center gap-2 py-3 px-4 rounded-lg border border-purple-500 font-medium text-purple-600 dark:text-purple-300 hover:bg-purple-50 dark:hover:bg-gray-700 focus:outline-none focus:ring-2 focus:ring-purple-500"
      onclick={() => {
        open = true;
        email = initialEmail;
      }}
    >
      <Building2 class="h-5 w-5" aria-hidden="true" />
      {$LL.orgSSOLogin()}
    </button>
  {/if}
</div>
