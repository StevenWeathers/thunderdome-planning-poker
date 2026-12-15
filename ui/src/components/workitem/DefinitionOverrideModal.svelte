<script lang="ts">
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import { definitionOverrideRequest } from './definitionOverride';
  import LL from '../../i18n/i18n-svelte';

  function answer(goAhead: boolean) {
    const request = $definitionOverrideRequest;
    definitionOverrideRequest.set(null);
    request?.resolve(goAhead);
  }
</script>

{#if $definitionOverrideRequest}
  <DeleteConfirmation
    permanent={false}
    ariaLabel={$LL.definitionTitle()}
    confirmText={$definitionOverrideRequest.mode === 'warn'
      ? $LL.definitionConfirmWarn({ message: $definitionOverrideRequest.message })
      : $LL.definitionConfirmOverride({ message: $definitionOverrideRequest.message })}
    confirmBtnText={$LL.definitionContinue()}
    toggleDelete={() => answer(false)}
    handleDelete={() => answer(true)}
  />
{/if}
