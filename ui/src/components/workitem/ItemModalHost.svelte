<script lang="ts">
  import { onMount } from 'svelte';
  import { closeItem, itemOfClick, modalItem, openItem, rememberTrail, type ItemRef } from './itemModal';
  import { user } from '../../stores';
  import { validateUserIsRegistered } from '../../validationUtils';
  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
  }

  let { xfetch, notifications }: Props = $props();

  let current = $state<ItemRef | null>(modalItem(window.location.search));
  // the modal asks before unsaved text is left behind
  let modal = $state<{ leave: (proceed: () => void) => void } | null>(null);

  const allowed = $derived(Boolean($user.id) && validateUserIsRegistered($user));

  const leave = (proceed: () => void) => (modal ? modal.leave(proceed) : proceed());

  function readAddress() {
    const next = modalItem(window.location.search);
    if (next?.itemId !== current?.itemId || next?.projectId !== current?.projectId) {
      current = next;
    }
  }

  // runs before the router's own handling of links, which leaves what is already handled
  function handleClick(event: MouseEvent) {
    const ref = itemOfClick(event);
    if (ref) {
      event.preventDefault();
      rememberTrail(event.target);
      if (ref.itemId !== current?.itemId) {
        leave(() => openItem(ref));
      }
      return;
    }
    // any other link in the dialog leaves the item too
    const link = current ? linkLeaving(event) : null;
    if (link) {
      // stopped here until the router may have it
      event.preventDefault();
      leave(() => window.history.pushState(null, '', link.getAttribute('href')));
    }
  }

  function linkLeaving(event: MouseEvent) {
    const link = (event.target as Element | null)?.closest?.('a');
    const href = link?.getAttribute('href');
    if (!link || !href || href.startsWith('#') || !link.closest('[data-testid="item-modal"]')) {
      return null;
    }
    const newTab = event.ctrlKey || event.metaKey || event.shiftKey || event.altKey || event.button !== 0;
    const elsewhere = link.target !== '' && link.target !== '_self';

    return newTab || elsewhere || link.host !== window.location.host || link.closest('[contenteditable="true"]')
      ? null
      : link;
  }

  onMount(() => {
    // the router sends these for its own navigation too
    const events = ['popstate', 'pushstate', 'replacestate'];
    events.forEach(name => window.addEventListener(name, readAddress));
    document.addEventListener('click', handleClick);

    return () => {
      events.forEach(name => window.removeEventListener(name, readAddress));
      document.removeEventListener('click', handleClick);
    };
  });
</script>

{#if current && allowed}
  <!-- loaded when first needed, so that other pages don't download it -->
  {#await import('./ItemModal.svelte') then { default: ItemModal }}
    <!-- another item starts over -->
    {#key `${current.projectId}:${current.itemId}`}
      <ItemModal
        bind:this={modal}
        projectId={current.projectId}
        itemId={current.itemId}
        onClose={closeItem}
        {xfetch}
        {notifications}
      />
    {/key}
  {/await}
{/if}
