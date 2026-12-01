<script lang="ts">
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    onKeep: () => void;
    onDiscard: () => void;
  }

  let { onKeep, onDiscard }: Props = $props();
</script>

<DeleteConfirmation
  toggleDelete={onKeep}
  handleDelete={onDiscard}
  confirmText={$LL.workItemDiscardConfirm()}
  confirmBtnText={$LL.workItemDiscard()}
  ariaLabel={$LL.workItemDiscard()}
  permanent={false}
/>
