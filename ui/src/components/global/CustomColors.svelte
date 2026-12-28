<script lang="ts">
  // a color of one's own, beside the named ones: any picked, typed as hex, or one already used
  import { isHex, parseHex } from '../diagram/palette';
  import LL from '../../i18n/i18n-svelte';
  import type { HexColor } from '../../types/diagram';

  interface Props {
    /** what is being colored, which names each control */
    label: string;
    /** the color it has, left out when those selected differ */
    value?: string;
    /** the custom colors already on the canvas */
    used: HexColor[];
    onpick: (color: HexColor) => void;
  }

  let { label, value, used, onpick }: Props = $props();

  const chosen = $derived(isHex(value) ? value.toLowerCase() : '');
  let typed = $derived(chosen);
  // said once what was typed is left, not while it is being typed
  let committed = $state('');
  const wrong = $derived(!!typed.trim() && typed === committed && !parseHex(typed));

  function take(text: string) {
    const color = parseHex(text);
    committed = text;
    if (color && color !== chosen) onpick(color);
  }
</script>

<div class="mt-1 flex flex-wrap items-center gap-1">
  {#each used as color (color)}
    <button
      type="button"
      class="h-6 w-6 rounded-md border {chosen === color
        ? 'outline outline-2 outline-offset-1 outline-blue-500'
        : 'border-gray-300 dark:border-gray-600'}"
      style:background-color={color}
      title={color}
      aria-label="{label}: {color}"
      aria-pressed={chosen === color}
      onclick={() => onpick(color)}
    ></button>
  {/each}
  <input
    type="color"
    class="h-6 w-8 cursor-pointer rounded border border-gray-300 bg-transparent p-0 dark:border-gray-600"
    title={$LL.customColor()}
    aria-label="{label}: {$LL.customColor()}"
    value={chosen || '#000000'}
    onchange={event => take(event.currentTarget.value)}
  />
  <input
    type="text"
    dir="ltr"
    class="w-20 rounded border border-gray-300 bg-white px-1 py-0.5 font-mono text-xs text-gray-900 aria-[invalid=true]:border-red-500 dark:border-gray-600 dark:bg-gray-700 dark:text-gray-100"
    aria-label="{label}: {$LL.customColorHex()}"
    aria-invalid={wrong}
    placeholder="#rrggbb"
    maxlength="7"
    bind:value={typed}
    onchange={() => take(typed)}
  />
</div>
