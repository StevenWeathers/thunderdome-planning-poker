<script lang="ts">
  // In the tree and search results the icon is a hint with a tooltip and is hidden from screen readers, which would
  // otherwise read it as part of each link's name. The page itself says it in words.
  import { BadgeCheck, CircleAlert, CircleHelp, Clock } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { WikiVerificationStatus } from '../../types/wiki';

  interface Props {
    status: WikiVerificationStatus | undefined;
    /** an icon only, for the tree and search results */
    compact?: boolean;
  }

  let { status, compact = false }: Props = $props();

  const label = $derived(
    status === 'verified'
      ? $LL.wikiVerifyVerified()
      : status === 'expiring'
        ? $LL.wikiVerifyExpiring()
        : status === 'expired'
          ? $LL.wikiVerifyExpired()
          : $LL.wikiVerifyUnverified(),
  );
  const colors = $derived(
    status === 'verified'
      ? 'text-green-700 dark:text-green-400'
      : status === 'expiring'
        ? 'text-amber-700 dark:text-amber-400'
        : status === 'expired'
          ? 'text-red-700 dark:text-red-400'
          : 'text-gray-500 dark:text-gray-400',
  );
</script>

{#if status}
  <span
    class="inline-flex items-center gap-1 align-middle {compact ? 'ms-1' : 'text-sm font-medium'} {colors}"
    data-testid="wiki-verify-badge"
    data-status={status}
    title={label}
    aria-hidden={compact ? 'true' : undefined}
  >
    {#if status === 'verified'}
      <BadgeCheck class="h-4 w-4" aria-hidden="true" />
    {:else if status === 'expiring'}
      <Clock class="h-4 w-4" aria-hidden="true" />
    {:else if status === 'expired'}
      <CircleAlert class="h-4 w-4" aria-hidden="true" />
    {:else}
      <CircleHelp class="h-4 w-4" aria-hidden="true" />
    {/if}
    {#if !compact}
      <span>{label}</span>
    {/if}
  </span>
{/if}
