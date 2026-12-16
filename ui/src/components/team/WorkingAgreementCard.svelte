<script lang="ts">
  import { onMount } from 'svelte';
  import { Handshake } from '@lucide/svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { user } from '../../stores';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { TeamAgreement } from '../../types/agreement';

  interface Props {
    xfetch: ApiClient;
    /** the API path of the agreement */
    api: string;
    /** where the agreement is in the app */
    path: string;
    /** viewers aren't offered to make one */
    canWrite?: boolean;
  }

  let { xfetch, api, path, canWrite = false }: Props = $props();

  // the card shows the first few, and how many more there are
  const shown = 5;

  let agreement = $state<TeamAgreement | null>(null);

  const me = $derived(agreement?.members?.find(member => member.id === $user.id));
  const asked = $derived(canWrite && !!me && !me.acknowledged);

  onMount(() => {
    xfetch(api)
      .then(res => res.json())
      .then(result => {
        agreement = Array.isArray(result.data?.items) ? result.data : null;
      })
      // the card is a pointer to the agreement's page, which says what is wrong
      .catch(() => {});
  });
</script>

{#if agreement && (agreement.items.length > 0 || canWrite)}
  <section
    class="mb-6 w-full rounded-lg bg-white p-4 shadow dark:bg-gray-800 lg:mb-8"
    aria-labelledby="team-agreement-heading"
    data-testid="team-agreement"
  >
    <div class="flex flex-wrap items-center justify-between gap-3">
      <h2
        id="team-agreement-heading"
        class="flex items-center gap-2 font-rajdhani text-2xl font-semibold uppercase dark:text-white"
      >
        <Handshake class="h-6 w-6" aria-hidden="true" />
        {$LL.workingAgreement()}
      </h2>
      {#if agreement.items.length === 0}
        <HollowButton href={path} testid="team-agreement-create">{$LL.agreementCreate()}</HollowButton>
      {:else if asked}
        <SolidButton href={path} testid="team-agreement-asked">{$LL.agreementReadAcknowledge()}</SolidButton>
      {:else}
        <HollowButton href={path} testid="team-agreement-open">{$LL.agreementOpen()}</HollowButton>
      {/if}
    </div>
    {#if agreement.items.length === 0}
      <p class="mt-2 text-gray-600 dark:text-gray-400">{$LL.agreementEmpty()}</p>
    {:else}
      {#if agreement.reviewDue}
        <p class="mt-2 font-semibold text-yellow-700 dark:text-yellow-400" data-testid="team-agreement-due">
          {$LL.agreementReviewDue()}
        </p>
      {/if}
      <ul class="mt-2 list-inside list-disc text-gray-700 dark:text-gray-300">
        {#each agreement.items.slice(0, shown) as item (item.id)}
          <li class="break-words">{item.title}</li>
        {/each}
      </ul>
      {#if agreement.items.length > shown}
        <p class="mt-1 text-sm text-gray-600 dark:text-gray-400">
          {$LL.agreementMore({ count: agreement.items.length - shown })}
        </p>
      {/if}
    {/if}
  </section>
{/if}
