<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import Badge from './Badge.svelte';
</script>

<!-- marks someone who is disabled where they are listed, assigned or credited -->
<Badge label={$LL.memberDisabled()} testId="member-disabled" class="text-xs" />
