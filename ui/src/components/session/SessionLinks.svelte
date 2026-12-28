<script lang="ts">
  import { untrack } from 'svelte';
  import { BookOpen, ChevronDown, Link2, PencilRuler, Workflow, X } from '@lucide/svelte';
  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { AppConfig } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { SessionLinkKind, SessionLinkTarget, SessionLink } from '../../types/link';

  interface Props {
    /** the API path of what the links are on */
    basePath: string;
    /** facilitators link and unlink, or on a storyboard story those who may edit it */
    canManage?: boolean;
    /** changes when the links have, so that they are read again */
    version?: number;
    /** a button with a dropdown, shown once there are links, in place of the row */
    menu?: boolean;
    xfetch: ApiClient;
    notifications: NotificationService;
    class?: string;
  }

  let {
    basePath,
    canManage = false,
    version = 0,
    menu = false,
    xfetch,
    notifications,
    class: classes = '',
  }: Props = $props();

  const icons = { wiki_page: BookOpen, diagram: Workflow, sketchboard: PencilRuler };
  const kindName = (kind: SessionLinkKind) =>
    ({
      wiki_page: $LL.sessionLinkWikiPage,
      diagram: $LL.sessionLinkDiagram,
      sketchboard: $LL.sessionLinkSketchboard,
    })[kind]();

  let links = $state<SessionLink[]>([]);
  let restricted = $state(0);
  let picking = $state(false);
  let open = $state(false);
  let total = $derived(links.length + restricted);
  let search = $state('');
  let targets = $state<SessionLinkTarget[] | null>(null);
  // only the answer to the latest request is used
  let latestList = 0;
  let latestSearch = 0;

  const show = (request: number) => (result: { data: { links: SessionLink[]; restricted: number } }) => {
    if (request === latestList) {
      links = result.data.links;
      restricted = result.data.restricted;
      // so that the next link doesn't bring the menu back already open
      if (total === 0) {
        open = false;
      }
    }
  };

  function load() {
    const request = ++latestList;

    xfetch(`${basePath}/links`)
      .then(res => res.json())
      .then(show(request))
      .catch(() => {
        notifications.danger($LL.sessionLinkLoadError());
      });
  }

  function find() {
    const request = ++latestSearch;

    xfetch(`${basePath}/links/targets?search=${encodeURIComponent(search.trim())}`)
      .then(res => res.json())
      .then(result => {
        if (request === latestSearch) {
          targets = result.data;
        }
      })
      .catch(() => {
        notifications.danger($LL.sessionLinkLoadError());
      });
  }

  /** opens the picker, for an action kept somewhere else */
  export function add() {
    open = false;
    search = '';
    targets = null;
    picking = true;
    find();
  }

  function addLink(target: SessionLinkTarget) {
    picking = false;
    const request = ++latestList;

    xfetch(`${basePath}/links`, { body: { kind: target.kind, id: target.id } })
      .then(res => res.json())
      .then(show(request))
      .catch(err => {
        notifications.danger(err?.[1]?.status === 409 ? $LL.sessionLinkLimit() : $LL.sessionLinkError());
        load();
      });
  }

  function unlink(link: SessionLink) {
    xfetch(`${basePath}/links/${link.id}`, { method: 'DELETE' })
      .then(load)
      .catch(() => {
        notifications.danger($LL.sessionLinkRemoveError());
        load();
      });
  }

  function closeMenu(node: HTMLElement) {
    function handleClick(event: MouseEvent) {
      if (!node.contains(event.target as Node)) {
        open = false;
      }
    }
    // on the element rather than the document, so that the key only closes the menu it was pressed in
    function handleKey(event: KeyboardEvent) {
      if (event.key !== 'Escape' || !open) return;
      event.stopPropagation();
      open = false;
      node.querySelector('button')?.focus();
    }

    document.addEventListener('click', handleClick, true);
    node.addEventListener('keydown', handleKey);

    return {
      destroy() {
        document.removeEventListener('click', handleClick, true);
        node.removeEventListener('keydown', handleKey);
      },
    };
  }

  // another session's, or story's, are never shown while its own are read
  $effect(() => {
    basePath;
    untrack(() => {
      links = [];
      restricted = 0;
      picking = false;
      open = false;
    });
  });

  $effect(() => {
    basePath;
    version;
    untrack(load);
  });
</script>

{#snippet linkItem(link: SessionLink)}
  {@const Icon = icons[link.kind]}
  <Icon class="h-4 w-4 shrink-0 text-gray-500 dark:text-gray-400" aria-hidden="true" />
  <a
    class="min-w-0 break-words text-blue-600 hover:underline dark:text-sky-400"
    href="{AppConfig.PathPrefix}{link.path}"
    title="{kindName(link.kind)} · {link.ownerName}"
    target="_blank"
    rel="noopener"
  >
    {link.title}
  </a>
  {#if canManage && link.id}
    <button
      type="button"
      class="shrink-0 text-gray-500 hover:text-red-700 dark:text-gray-400 dark:hover:text-red-400 {menu
        ? 'ms-auto'
        : ''}"
      aria-label={$LL.sessionLinkRemove({ name: link.title })}
      onclick={() => unlink(link)}
    >
      <X class="h-4 w-4" aria-hidden="true" />
    </button>
  {/if}
{/snippet}

{#snippet restrictedNote()}
  <span class="italic text-gray-600 dark:text-gray-400">
    {$LL.sessionLinksRestricted({ count: restricted })}
  </span>
{/snippet}

{#if menu}
  {#if total > 0}
    <div class="relative inline-block text-start max-sm:static {classes}" data-testid="session-links" use:closeMenu>
      <SolidButton
        color="gray"
        onClick={() => (open = !open)}
        testid="session-links-toggle"
        options={{ 'aria-expanded': open }}
      >
        <Link2 class="me-1 inline-block h-4 w-4" aria-hidden="true" />{$LL.sessionLinksCount({ count: total })}
        <ChevronDown class="ms-1 inline-block h-4 w-4" aria-hidden="true" />
      </SolidButton>
      {#if open}
        <div
          class="absolute end-0 z-20 mt-2 w-72 space-y-2 rounded-md border border-gray-200 bg-white p-3 text-sm shadow-lg dark:border-gray-600 dark:bg-gray-800 dark:text-gray-300 max-sm:end-4 max-sm:start-4 max-sm:w-auto"
        >
          {#if links.length > 0}
            <ul class="max-h-80 space-y-2 overflow-y-auto">
              {#each links as link (link.kind + link.targetId)}
                <li class="flex items-center gap-2">{@render linkItem(link)}</li>
              {/each}
            </ul>
          {/if}
          {#if restricted > 0}
            <p>{@render restrictedNote()}</p>
          {/if}
          {#if canManage}
            <HollowButton color="blue" onClick={add} testid="session-link">{$LL.sessionLinkAdd()}</HollowButton>
          {/if}
        </div>
      {/if}
    </div>
  {/if}
{:else if canManage || total > 0}
  <section
    class="flex flex-wrap items-center gap-2 text-sm dark:text-gray-300 {classes}"
    data-testid="session-links"
    aria-label={$LL.sessionLinks()}
  >
    <h2 class="flex items-center gap-1 font-semibold">
      <Link2 class="h-4 w-4" aria-hidden="true" />
      {$LL.sessionLinks()}
    </h2>
    <ul class="contents">
      {#each links as link (link.kind + link.targetId)}
        <li
          class="flex min-w-0 items-center gap-1 rounded border border-gray-300 bg-white px-2 py-1 dark:border-gray-600 dark:bg-gray-800"
        >
          {@render linkItem(link)}
        </li>
      {/each}
    </ul>
    {#if restricted > 0}
      {@render restrictedNote()}
    {/if}
    {#if canManage}
      <HollowButton color="blue" onClick={add} testid="session-link">{$LL.sessionLink()}</HollowButton>
    {/if}
  </section>
{/if}

{#if picking}
  <Modal closeModal={() => (picking = false)} ariaLabel={$LL.sessionLink()}>
    <div class="space-y-3 dark:text-gray-300">
      <h3 class="pe-8 text-xl font-semibold dark:text-white">{$LL.sessionLink()}</h3>
      <TextInput
        type="search"
        aria-label={$LL.sessionLinkSearch()}
        placeholder={$LL.sessionLinkSearch()}
        bind:value={search}
        oninput={find}
        maxlength={100}
      />
      {#if targets?.length}
        <ul class="max-h-80 space-y-1 overflow-y-auto">
          {#each targets as target (target.kind + target.id)}
            {@const Icon = icons[target.kind]}
            <li>
              <button
                type="button"
                class="flex w-full items-center gap-2 rounded p-2 text-start hover:bg-gray-100 dark:hover:bg-gray-700"
                onclick={() => addLink(target)}
              >
                <Icon class="h-4 w-4 shrink-0 text-gray-500 dark:text-gray-400" aria-hidden="true" />
                <span class="min-w-0 grow break-words">{target.title}</span>
                <span class="text-xs text-gray-500 dark:text-gray-400">
                  {kindName(target.kind)} · {target.ownerName}
                </span>
              </button>
            </li>
          {/each}
        </ul>
      {:else if targets}
        <p>{$LL.sessionLinkNone()}</p>
      {/if}
    </div>
  </Modal>
{/if}
