<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import DiscardConfirmation from './DiscardConfirmation.svelte';
  import ItemDetail from './ItemDetail.svelte';
  import { itemsChanged, modalItem, openItem } from './itemModal';
  import { guardLeaving } from '../../leaveGuard';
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

  // for what the dialog doesn't see coming, such as the browser's back button
  onMount(() =>
    guardLeaving({
      holds: to => dirty && (!to || modalItem(to.search)?.itemId !== itemId),
      ask: proceed => (leaving = proceed),
    }),
  );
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
      onCloned={clone => leave(() => openItem({ projectId, itemId: clone.id }))}
      onMoved={where => leave(() => openItem(where))}
      onStep={ref => leave(() => openItem(ref))}
      onDeleted={() => {
        // there is nothing left to save it to
        dirty = false;
        itemsChanged();
        onClose();
      }}
      {xfetch}
      {notifications}
    />
  </div>
</Modal>

{#if leaving}
  <DiscardConfirmation onKeep={() => (leaving = null)} onDiscard={discard} />
{/if}
