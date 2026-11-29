<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import { generateCode } from '../../codeUtils';

  interface Props {
    onGenerate: (code: string) => void;
    // id of the field's label, to tell apart multiple buttons for screen readers
    describedBy: string;
  }

  let { onGenerate, describedBy }: Props = $props();
</script>

<button
  type="button"
  class="mt-1 text-sm text-blue-600 dark:text-sky-400 hover:underline"
  aria-describedby={describedBy}
  onclick={() => onGenerate(generateCode())}
>
  {$LL.generateCode()}
</button>
