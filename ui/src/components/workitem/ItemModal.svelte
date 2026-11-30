<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import ItemDetail from './ItemDetail.svelte';
  import { itemsChanged } from './itemModal';
  import LL from '../../i18n/i18n-svelte';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    projectId: string;
    itemId: string;
    onClose: () => void;
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { projectId, itemId, onClose, xfetch, notifications }: Props = $props();

  let dirty = $state(false);
  // what to do once the unsaved text is given up
  let leaving = $state<(() => void) | null>(null);

  /** does something that leaves this item, asking first when that would lose what was typed */
  export function leave(proceed: () => void) {
    if (dirty) {
      leaving = proceed;
    } else {
      proceed();
    }
  }

  function discard() {
    const proceed = leaving;
    leaving = null;
    dirty = false;
    proceed?.();
  }
</script>

<Modal
  closeModal={() => leave(onClose)}
  ariaLabel={$LL.workItemDetails()}
  widthClasses="md:w-11/12 xl:w-5/6 2xl:max-w-7xl"
>
  <div class="max-h-[80vh] overflow-y-auto lg:h-[80vh] lg:overflow-hidden" data-testid="item-modal">
    <ItemDetail
      {projectId}
      {itemId}
      inModal={true}
      onDirty={value => (dirty = value)}
      onChanged={itemsChanged}
      onDeleted={() => {
        itemsChanged();
        onClose();
      }}
      {xfetch}
      {notifications}
    />
  </div>
</Modal>

{#if leaving}
  <DeleteConfirmation
    toggleDelete={() => (leaving = null)}
    handleDelete={discard}
    confirmText={$LL.workItemDiscardConfirm()}
    confirmBtnText={$LL.workItemDiscard()}
    ariaLabel={$LL.workItemDiscard()}
    permanent={false}
  />
{/if}
