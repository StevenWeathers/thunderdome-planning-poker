import { onDestroy } from 'svelte';
import { writable } from 'svelte/store';
import { appRoutes } from '../../config';

/** which work item, and in which project */
export type ItemRef = { projectId: string; itemId: string };

// the modal's item is part of the address, so it can be shared, reloaded and left with the back button
const param = 'item';

/** bumped when work items were changed over a page, for the page to read them again */
export const itemsVersion = writable(0);

export const itemsChanged = () => itemsVersion.update(version => version + 1);

/** the project whose live connection is open, empty when none is, as on pages outside the project's own */
export const liveProjectId = writable('');

/** bumped when other people changed the project's work items, as told by the live connection */
export const remoteItemsVersion = writable(0);

export const remoteItemsChanged = () => remoteItemsVersion.update(version => version + 1);

function onVersion(version: { subscribe: typeof itemsVersion.subscribe }, refresh: () => void) {
  let first = true;
  const unsubscribe = version.subscribe(() => {
    // subscribing answers at once with how things are now
    if (!first) {
      refresh();
    }
    first = false;
  });
  onDestroy(unsubscribe);
}

/**
 * runs for each change made to work items while the component is shown, including those other people make unless
 * remote is false, for what would lose the typing of whoever is looking
 */
export function onItemsChanged(refresh: () => void, { remote = true }: { remote?: boolean } = {}) {
  onVersion(itemsVersion, refresh);
  if (remote) {
    onVersion(remoteItemsVersion, refresh);
  }
}

/** runs for each change other people make to work items while the component is shown */
export function onRemoteItemsChanged(refresh: () => void) {
  onVersion(remoteItemsVersion, refresh);
}

/** the items of the list the open one was picked from, to step through */
export const itemTrail = writable<ItemRef[]>([]);

/**
 * Keeps the order of the list a clicked link is in. A link elsewhere on the page starts over, and one in a dialog, such
 * as to a sub item of the open item, leaves the list as it was.
 */
export function rememberTrail(target: EventTarget | null) {
  const element = target as Element | null;
  if (element?.closest?.('[role="dialog"]')) {
    return;
  }
  if (!element?.closest?.('[data-nav-item]')) {
    itemTrail.set([]);
    return;
  }
  const links = document.querySelectorAll<HTMLAnchorElement>('[data-nav-item] a[data-nav-link]');
  itemTrail.set(
    Array.from(links)
      .filter(link => !link.closest('[role="dialog"]'))
      .flatMap(link => parseItemPath(link.pathname) ?? []),
  );
}

/** the item so many places along the list from the given one, if the list has both */
export function itemAlong(trail: ItemRef[], itemId: string, by: number): ItemRef | undefined {
  const index = trail.findIndex(ref => ref.itemId === itemId);

  return index < 0 ? undefined : trail[index + by];
}

export const itemPath = ({ projectId, itemId }: ItemRef) => `${appRoutes.projects}/${projectId}/items/${itemId}`;

/** the item whose own page a path is, if it is one */
export function parseItemPath(pathname: string): ItemRef | null {
  if (!pathname.startsWith(`${appRoutes.projects}/`)) {
    return null;
  }
  const [projectId, section, itemId, more] = pathname.slice(appRoutes.projects.length + 1).split('/');

  return section === 'items' && projectId && itemId && !more ? { projectId, itemId } : null;
}

/** the item an address's query shows in the modal */
export function modalItem(search: string): ItemRef | null {
  const [projectId, itemId] = new URLSearchParams(search).get(param)?.split(':') ?? [];

  return projectId && itemId ? { projectId, itemId } : null;
}

function addressWith(ref: ItemRef | null) {
  const url = new URL(window.location.href);
  if (ref) {
    url.searchParams.set(param, `${ref.projectId}:${ref.itemId}`);
  } else {
    url.searchParams.delete(param);
  }

  return url.pathname + url.search + url.hash;
}

/** shows an item over the current page, in place of the one already shown if there is one */
export function openItem(ref: ItemRef) {
  if (modalItem(window.location.search)) {
    window.history.replaceState(window.history.state, '', addressWith(ref));
  } else {
    window.history.pushState({ itemModal: true }, '', addressWith(ref));
  }
}

export function closeItem() {
  // going back undoes opening it; an address that arrived with the item has nothing to go back to
  if (window.history.state?.itemModal) {
    window.history.back();
  } else {
    window.history.replaceState(null, '', addressWith(null));
  }
}

/**
 * The item a click should open in the modal: that of a plain click on a link to one. Clicks asking for a new tab, links
 * marked to go to the full page, and links followed from an item's own page are left alone.
 */
export function itemOfClick(event: MouseEvent): ItemRef | null {
  if (event.defaultPrevented || event.button !== 0) {
    return null;
  }
  if (event.ctrlKey || event.metaKey || event.shiftKey || event.altKey) {
    return null;
  }
  const anchor = (event.target as Element | null)?.closest?.('a');
  if (!anchor || (anchor.target && anchor.target !== '_self') || anchor.hasAttribute('data-full-page')) {
    return null;
  }
  // a link being written about is edited, not followed
  if (anchor.host !== window.location.host || anchor.closest('[contenteditable="true"]')) {
    return null;
  }
  const ref = parseItemPath(anchor.pathname);
  if (!ref || (parseItemPath(window.location.pathname) && !modalItem(window.location.search))) {
    return null;
  }

  return ref;
}
