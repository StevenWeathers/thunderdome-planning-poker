<script lang="ts">
  import PageLayout from '../../components/PageLayout.svelte';
  import SolidButton from '../../components/global/SolidButton.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the secret of the link in the email */
    token: string;
  }

  let { xfetch, notifications, token }: Props = $props();

  let outcome = $state<'' | 'done' | 'invalid'>('');
  let working = $state(false);

  // a link in an email is opened by mail scanners too, so it takes a click to do anything
  function unsubscribe() {
    working = true;

    xfetch('/api/shared/feedback-unsubscribe', { method: 'POST', body: { token } })
      .then(() => {
        outcome = 'done';
      })
      .catch(error => {
        if (error?.[1]?.status === 404) {
          outcome = 'invalid';
        } else {
          notifications.danger($LL.feedbackUnsubscribeError());
        }
      })
      .finally(() => {
        working = false;
      });
  }
</script>

<svelte:head>
  <title>{$LL.feedbackUnsubscribeTitle()} | {$LL.appName()}</title>
  <meta name="robots" content="noindex" />
</svelte:head>

<PageLayout>
  <div class="mx-auto max-w-xl rounded-lg bg-white p-6 text-gray-800 shadow dark:bg-gray-800 dark:text-gray-200">
    <h1 class="mb-3 font-rajdhani text-3xl font-semibold dark:text-white">{$LL.feedbackUnsubscribeTitle()}</h1>

    {#if outcome === 'done'}
      <p role="status" data-testid="feedback-unsubscribed">{$LL.feedbackUnsubscribed()}</p>
    {:else if outcome === 'invalid'}
      <p role="status" data-testid="feedback-unsubscribe-invalid">{$LL.feedbackUnsubscribeInvalid()}</p>
    {:else}
      <p class="mb-4">{$LL.feedbackUnsubscribeText()}</p>
      <SolidButton disabled={working} testid="feedback-unsubscribe" onClick={unsubscribe}>
        {$LL.feedbackUnsubscribe()}
      </SolidButton>
    {/if}
  </div>
</PageLayout>
