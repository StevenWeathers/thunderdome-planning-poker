<script lang="ts">
  import { untrack } from 'svelte';
  import { Lock, X } from '@lucide/svelte';
  import LinkSearch from './LinkSearch.svelte';
  import ItemBadge from './ItemBadge.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { useProjectFeatures } from '../project/projectFeatures';
  import { apiErrorCode } from './itemLookups';
  import { itemRelations, itemRelationName, offeredRelations } from './itemRelations';
  import { appRoutes } from '../../config';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemRelation, ItemRelationType, LinkedItem } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    projectId: string;
    itemId: string;
    /** changes when the item does, which reads the links again */
    version?: string;
    /** requirements are linked to the work that builds them, which other items are not */
    isRequirement?: boolean;
    /** an archived item's links stay as they are */
    readOnly?: boolean;
    /** after a link is added or removed */
    onChange?: () => void;
  }

  let {
    xfetch,
    notifications,
    projectPrefix,
    projectId,
    itemId,
    version = '',
    isRequirement = false,
    readOnly = false,
    onChange = () => {},
  }: Props = $props();

  const featureOn = useProjectFeatures();
  let links = $state<ItemRelation[]>([]);
  let loaded = $state(false);
  let adding = $state(false);
  let relation = $state<ItemRelationType>('relatesTo');
  const offered = $derived(offeredRelations(isRequirement));
  let saving = false;
  // only the answer to the latest request is used
  let latest = 0;

  function getLinks() {
    const request = ++latest;

    xfetch(`${projectPrefix}/items/${itemId}/links`)
      .then(res => res.json())
      .then(result => {
        if (request === latest) {
          links = result.data;
          loaded = true;
        }
      })
      .catch(() => {
        notifications.danger($LL.workItemLinkError());
      });
  }

  $effect(() => {
    version;
    untrack(getLinks);
  });

  const groups = $derived(
    itemRelations
      .map(type => ({ type, links: links.filter(link => link.relation === type) }))
      .filter(group => group.links.length),
  );

  function changed(message: string) {
    notifications.success(message);
    getLinks();
    onChange();
  }

  function add(item: LinkedItem) {
    if (saving) {
      return;
    }
    saving = true;

    xfetch(`${projectPrefix}/items/${itemId}/links`, { method: 'POST', body: { relation, itemId: item.id } })
      .then(() => {
        adding = false;
        changed($LL.workItemLinkAdded());
      })
      .catch(async error => {
        notifications.danger(
          {
            ITEM_RELATION_EXISTS: $LL.workItemLinkExists(),
            ITEM_RELATION_INVALID: $LL.workItemLinkInvalid(),
          }[await apiErrorCode(error)] ?? $LL.workItemLinkAddError(),
        );
      })
      .finally(() => (saving = false));
  }

  function remove(link: ItemRelation) {
    xfetch(`${projectPrefix}/items/${itemId}/links/${link.id}`, { method: 'DELETE' })
      .then(() => changed($LL.workItemLinkRemoved()))
      .catch(() => {
        notifications.danger($LL.workItemLinkRemoveError());
        getLinks();
      });
  }
</script>

{#if loaded && (!readOnly || links.length)}
  <section class="mt-8" aria-labelledby="item-links" data-testid="item-links">
    <div class="mb-2 flex flex-wrap items-center justify-between gap-3">
      <h2 id="item-links" class="text-2xl font-semibold font-rajdhani uppercase dark:text-white">
        {$LL.workItemLinks()}
      </h2>
      {#if featureOn('dependencies') && links.some(link => link.relation === 'blocks' || link.relation === 'blockedBy')}
        <a
          class="text-sm text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-300"
          href="{appRoutes.projects}/{projectId}/dependencies?scope=item&itemId={itemId}"
          data-testid="item-dependency-graph"
        >
          {$LL.dependencyViewGraph()}
        </a>
      {/if}
      {#if !readOnly}
        <HollowButton onClick={() => (adding = !adding)} testid="item-add-link">
          {adding ? $LL.cancel() : $LL.workItemLinkAdd()}
        </HollowButton>
      {/if}
    </div>

    {#if adding && !readOnly}
      <div class="mb-3 grid gap-2 sm:grid-cols-[12rem_1fr] sm:items-start">
        <SelectInput bind:value={relation} aria-label={$LL.workItemLinkType()}>
          {#each offered as type (type)}
            <option value={type}>{itemRelationName(type, $LL)}</option>
          {/each}
        </SelectInput>
        <LinkSearch id="item-link-search" {projectPrefix} {itemId} {projectId} onSelect={add} {xfetch} {notifications} />
      </div>
    {/if}

    {#if groups.length}
      <div class="rounded-lg bg-white px-4 shadow dark:bg-gray-800">
        {#each groups as group (group.type)}
          <div class="py-2" data-testid="item-links-{group.type}">
            <h3 class="text-sm font-semibold uppercase text-gray-500 dark:text-gray-400">
              {itemRelationName(group.type, $LL)}
            </h3>
            <ul>
              {#each group.links as link (link.id)}
                <li class="flex items-center gap-3 py-1" data-testid="item-link">
                  {#if link.item.restricted}
                    <!-- only the key is known, there is nothing to open or remove -->
                    <div class="flex items-center gap-2">
                      <span class="font-mono text-sm" dir="ltr">{link.item.itemKey}</span>
                      <span title={$LL.workItemLinkRestricted()}>
                        <Lock class="h-4 w-4 text-gray-500 dark:text-gray-400" aria-hidden="true" />
                        <span class="sr-only">{$LL.workItemLinkRestricted()}</span>
                      </span>
                    </div>
                  {:else}
                    <div class="min-w-0 flex-1 break-words">
                      <a
                        class="font-medium text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
                        href="{appRoutes.projects}/{link.item.projectId}/items/{link.item.id}"
                      >
                        <span class="me-1 font-mono text-sm" dir="ltr">{link.item.itemKey}</span>
                        {link.item.title}
                      </a>
                      {#if link.item.projectId !== projectId}
                        <span class="ms-2 text-sm text-gray-500 dark:text-gray-400">{link.item.projectName}</span>
                      {/if}
                      {#if link.item.archived}
                        <span class="ms-2 text-sm text-amber-700 dark:text-amber-300">{$LL.workItemLinkArchived()}</span>
                      {/if}
                    </div>
                    <span class="text-sm text-gray-600 dark:text-gray-400">
                      <ItemBadge entry={link.item.status as any} kind="statuses" />
                    </span>
                    {#if !readOnly}
                      {@const label = $LL.workItemLinkRemove({ key: link.item.itemKey })}
                      <button
                        type="button"
                        class="rounded p-1 text-gray-500 hover:bg-gray-200 hover:text-red-700 focus-visible:outline focus-visible:outline-2 focus-visible:outline-indigo-500 dark:hover:bg-gray-700 dark:hover:text-red-300"
                        aria-label={label}
                        title={label}
                        onclick={() => remove(link)}
                      >
                        <X class="h-4 w-4" aria-hidden="true" />
                      </button>
                    {/if}
                  {/if}
                </li>
              {/each}
            </ul>
          </div>
        {/each}
      </div>
    {/if}
  </section>
{/if}
