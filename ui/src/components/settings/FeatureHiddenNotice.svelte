<script lang="ts">
  import { EyeOff } from '@lucide/svelte';

  import LL from '../../i18n/i18n-svelte';
</script>

<div
  class="max-w-2xl rounded-lg border border-gray-200 bg-white p-6 dark:border-gray-700 dark:bg-gray-800 dark:text-gray-200"
  data-testid="feature-hidden"
>
  <h2 class="mb-2 flex items-center gap-2 text-2xl font-semibold font-rajdhani uppercase dark:text-white">
    <EyeOff class="h-6 w-6" aria-hidden="true" />
    {$LL.scopeFeatureHiddenTitle()}
  </h2>
  <p>{$LL.scopeFeatureHiddenDescription()}</p>
</div>
