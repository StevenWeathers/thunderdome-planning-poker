<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import type { ReportUnit } from '../../types/report';

  interface Props {
    unit: ReportUnit;
  }

  let { unit = $bindable() }: Props = $props();

  const group = $props.id();
</script>

<fieldset class="flex items-center gap-3 text-sm text-gray-800 dark:text-gray-200">
  <legend class="sr-only">{$LL.reportUnit()}</legend>
  <label class="flex items-center gap-1">
    <input type="radio" name={group} value="points" bind:group={unit} />
    {$LL.reportPoints()}
  </label>
  <label class="flex items-center gap-1">
    <input type="radio" name={group} value="items" bind:group={unit} />
    {$LL.reportItems()}
  </label>
</fieldset>
