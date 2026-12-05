<script lang="ts">
  import { AppConfig } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    userId: string;
    verified: boolean;
    /** offer to change the email, which only the profile form does */
    allowChange?: boolean;
    notifications: NotificationService;
    xfetch: ApiClient;
  }

  let { userId, verified, allowChange = true, notifications, xfetch }: Props = $props();

  const { LdapEnabled, HeaderAuthEnabled, OIDCAuthEnabled } = AppConfig;
  // the identity provider owns the email address when one is used
  const canChangeEmail = $derived(allowChange && !LdapEnabled && !HeaderAuthEnabled && !OIDCAuthEnabled);

  function requestVerifyEmail(e: Event) {
    e.preventDefault();
    xfetch(`/api/users/${userId}/request-verify`, { method: 'POST' })
      .then(function () {
        notifications.success($LL.requestVerifyEmailSuccess());
      })
      .catch(function () {
        notifications.danger($LL.requestVerifyEmailFailure());
      });
  }

  function requestEmailChange(e: Event) {
    e.preventDefault();
    xfetch(`/api/users/${userId}/email-change`, { method: 'POST' })
      .then(function () {
        notifications.success($LL.requestEmailChangeSuccess(), 2500);
      })
      .catch(function () {
        notifications.danger($LL.requestEmailChangeError());
      });
  }
</script>

{#if !verified || canChangeEmail}
  <span class="inline-flex flex-wrap items-center gap-x-3 gap-y-1">
    {#if !verified}
      <button
        class="inline-block align-baseline font-bold text-sm text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-300"
        onclick={requestVerifyEmail}
        data-testid="request-verify"
        type="button"
        >{$LL.requestVerifyEmail()}
      </button>
    {/if}

    {#if canChangeEmail}
      <button
        class="inline-block align-baseline font-bold text-sm text-blue-500 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-300"
        onclick={requestEmailChange}
        data-testid="request-email-change"
        type="button"
        >{$LL.changeEmail()}
      </button>
    {/if}
  </span>
{/if}
