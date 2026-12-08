<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { useViewOnly } from '../global/viewOnly';
  import RotiSummary from './RotiSummary.svelte';
  import { ROTI_SCORES, type Roti } from './roti';

  interface Props {
    roti?: Roti;
    // sends the score, and keeps it as the user's own
    onScore?: (score: number) => void;
  }

  let { roti = { counts: [], mine: 0 }, onScore = () => {} }: Props = $props();

  const viewOnly = useViewOnly();

  const score = (value: number) => () => onScore(value);
</script>

<section
  class="mx-auto w-full max-w-xl m-4 p-4 rounded-lg bg-white dark:bg-gray-800 shadow-lg text-gray-800 dark:text-white print:hidden"
  aria-labelledby="retro-roti-title"
  data-testid="retro-roti"
>
  <h2 id="retro-roti-title" class="text-2xl font-rajdhani">{$LL.retroRotiTitle()}</h2>
  {#if !viewOnly()}
    <p class="text-sm text-gray-600 dark:text-gray-400 mb-3">{$LL.retroRotiHelp()}</p>
    <div class="flex gap-2 mb-4" role="group" aria-label={$LL.retroRotiTitle()} dir="ltr">
      {#each ROTI_SCORES as value (value)}
        <button
          type="button"
          onclick={score(value)}
          aria-pressed={roti.mine === value}
          aria-label={$LL.retroRotiScore({ score: value })}
          data-testid="retro-roti-score-{value}"
          class="flex-1 min-h-[44px] rounded-lg border-2 text-lg font-bold transition-colors duration-200 {roti.mine === value
            ? 'bg-blue-600 border-blue-600 text-white'
            : 'border-blue-300 dark:border-blue-700 text-blue-700 dark:text-blue-300 hover:bg-blue-50 dark:hover:bg-blue-900/40'}"
        >
          {value}
        </button>
      {/each}
    </div>
  {/if}
  <RotiSummary counts={roti.counts} />
</section>
