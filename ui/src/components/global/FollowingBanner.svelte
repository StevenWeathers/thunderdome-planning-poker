<script lang="ts">
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    /** whose view is being kept to */
    name: string;
    color: string;
    onStop?: () => void;
    testid?: string;
  }

  let { name, color, onStop, testid = 'presence-following' }: Props = $props();
</script>

<!-- over the top of a relatively positioned canvas -->
<div
  class="absolute start-1/2 top-2 flex -translate-x-1/2 items-center gap-2 whitespace-nowrap rounded-full px-3 py-1 text-sm font-semibold text-white shadow rtl:translate-x-1/2"
  style:background-color={color}
  role="status"
  dir="auto"
  data-testid={testid}
>
  {$LL.presenceFollowing({ name })}
  <button type="button" class="underline" onclick={onStop}>{$LL.presenceStop()}</button>
</div>
