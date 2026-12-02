<script lang="ts">
  import Modal from './Modal.svelte';

  let confirming = $state(false);
</script>

<Modal ariaLabel="Outer">
  <button type="button" onclick={() => (confirming = true)}>Open confirmation</button>
  {#if confirming}
    <Modal ariaLabel="Inner">
      <button type="button">Inner button</button>
    </Modal>
  {/if}
</Modal>
