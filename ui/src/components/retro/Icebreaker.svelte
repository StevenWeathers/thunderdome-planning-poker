<script lang="ts">
  import { Shuffle } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import { useViewOnly } from '../global/viewOnly';
  import { ICEBREAKER_COUNT, icebreakerQuestion, shuffleIcebreaker } from './icebreaker';

  interface Props {
    // the question being shown, -1 when none is
    index?: number;
    isFacilitator?: boolean;
    sendSocketEvent?: (event: string, value: string) => void | boolean;
  }

  let { index = -1, isFacilitator = false, sendSocketEvent = () => {} }: Props = $props();

  const viewOnly = useViewOnly();

  const show = (next: number) => () => sendSocketEvent('icebreaker_show', JSON.stringify({ index: next }));
  const shown = $derived(index >= 0 && index < ICEBREAKER_COUNT);
  const canChoose = $derived(isFacilitator && !viewOnly());
</script>

{#if shown || canChoose}
  <section class="my-6 text-center dark:text-white" aria-labelledby="retro-icebreaker-title" data-testid="retro-icebreaker">
    {#if shown}
      <h2 id="retro-icebreaker-title" class="text-sm uppercase tracking-wide text-gray-600 dark:text-gray-400">
        {$LL.retroIcebreakerTitle()}
      </h2>
      <p class="text-2xl md:text-3xl font-rajdhani my-2" role="status" data-testid="retro-icebreaker-question">
        {icebreakerQuestion($LL, index)}
      </p>
    {:else}
      <h2 id="retro-icebreaker-title" class="sr-only">{$LL.retroIcebreakerTitle()}</h2>
    {/if}
    {#if canChoose}
      <div class="flex justify-center gap-2">
        <button
          type="button"
          onclick={show(shuffleIcebreaker(index))}
          data-testid="retro-icebreaker-shuffle"
          class="inline-flex items-center gap-1 rounded-lg border-2 border-blue-300 dark:border-blue-700 px-3 py-2 text-blue-700 dark:text-blue-300 hover:bg-blue-50 dark:hover:bg-blue-900/40"
        >
          <Shuffle class="w-4 h-4" aria-hidden="true" />
          {shown ? $LL.retroIcebreakerShuffle() : $LL.retroIcebreakerShow()}
        </button>
        {#if shown}
          <button
            type="button"
            onclick={show(-1)}
            data-testid="retro-icebreaker-hide"
            class="rounded-lg border-2 border-gray-300 dark:border-gray-600 px-3 py-2 text-gray-700 dark:text-gray-300 hover:bg-gray-100 dark:hover:bg-gray-700"
          >
            {$LL.retroIcebreakerHide()}
          </button>
        {/if}
      </div>
    {/if}
  </section>
{/if}
