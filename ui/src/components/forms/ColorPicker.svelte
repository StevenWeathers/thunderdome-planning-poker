<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { labelColors } from '../workitem/labelColors';
  import { itemColorName } from '../workitem/itemLookups';
  import { entityColorClasses } from '../global/entityColor';

  interface Props {
    value?: string;
    /** the radio group name, which must differ between the pickers on a page */
    name?: string;
    label?: string;
  }

  let { value = $bindable('gray'), name = 'color', label = '' }: Props = $props();

  const colors = ['gray', ...labelColors.filter(color => color !== 'gray')];
  const colorName = (color: string) => (color === 'gray' ? $LL.projectLabelColorGray() : itemColorName(color, $LL));
</script>

<fieldset data-testid="color-picker">
  <legend class="block text-gray-700 font-bold mb-2 dark:text-gray-400">{label || $LL.color()}</legend>
  <div class="flex flex-wrap gap-2">
    {#each colors as color (color)}
      <label class="cursor-pointer">
        <input type="radio" {name} value={color} bind:group={value} class="sr-only peer" aria-label={colorName(color)} />
        <span
          title={colorName(color)}
          class="block w-7 h-7 rounded-md border-2 border-transparent peer-checked:border-gray-900 dark:peer-checked:border-white peer-focus-visible:outline peer-focus-visible:outline-2 peer-focus-visible:outline-offset-2 peer-focus-visible:outline-indigo-500 {entityColorClasses(
            color,
          )}"
        ></span>
      </label>
    {/each}
  </div>
</fieldset>
