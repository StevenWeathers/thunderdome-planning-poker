<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WikiChildrenSort, WikiLabel, WikiPage } from '../../types/wiki';

  interface Props {
    /** the API of whose wiki it is, such as /api/projects/{id} */
    apiPrefix: string;
    page: WikiPage;
    /** every label of the wiki */
    labels: WikiLabel[];
    /** admins may rename and remove the labels of the wiki */
    isAdmin: boolean;
    /** the page's owner and admins may give it to someone else */
    canSetOwner: boolean;
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the page as saved, and the labels the wiki has now */
    onSaved: (page: WikiPage, labels: WikiLabel[]) => void;
    onClose: () => void;
  }

  let { apiPrefix, page, labels, isAdmin, canSetOwner, xfetch, notifications, onSaved, onClose }: Props = $props();

  const MAX_PAGE_LABELS = 10;
  const MAX_NAME = 30;

  let known = $state.raw<WikiLabel[]>(untrack(() => [...labels]));
  // opened for one page, so these only start from it
  let chosen = $state<string[]>(untrack(() => (page.labels ?? []).map(label => label.id)));
  let ownerId = $state(untrack(() => page.ownerId ?? ''));
  let reviewBy = $state(untrack(() => page.reviewBy ?? ''));
  let childrenSort = $state<WikiChildrenSort>(untrack(() => page.childrenSort ?? 'manual'));
  let showChildren = $state(untrack(() => page.showChildren ?? false));
  let people = $state.raw<{ id: string; name: string }[]>([]);
  let newName = $state('');
  let renaming = $state<{ id: string; name: string } | null>(null);
  let saving = $state(false);

  const path = untrack(() => `${apiPrefix}/wiki`);
  const json = (res: Response) => res.json().then((result: any) => result.data);

  onMount(() => {
    xfetch(`${path}/mentionable`)
      .then(json)
      .then(result => (people = result ?? []))
      .catch(() => {});
  });

  const failed = (error: any) => {
    const code = error?.[1]?.status;
    notifications.danger($LL.wikiDetailsError({ code: String(code ?? '') }));
  };

  async function addLabel(event: SubmitEvent) {
    event.preventDefault();
    const name = newName.trim();
    if (!name) {
      return;
    }
    try {
      const created: WikiLabel = await xfetch(`${path}/labels`, { method: 'POST', body: { name } }).then(json);
      known = [...known, created].sort((a, b) => a.name.localeCompare(b.name));
      if (chosen.length < MAX_PAGE_LABELS) {
        chosen = [...chosen, created.id];
      }
      newName = '';
    } catch (error) {
      failed(error);
    }
  }

  async function rename() {
    if (!renaming || !renaming.name.trim()) {
      return;
    }
    const { id, name } = renaming;
    try {
      const updated: WikiLabel = await xfetch(`${path}/labels/${id}`, {
        method: 'PUT',
        body: { name: name.trim() },
      }).then(json);
      known = known.map(label => (label.id === id ? { ...label, name: updated?.name ?? name.trim() } : label));
      renaming = null;
    } catch (error) {
      failed(error);
    }
  }

  async function remove(id: string) {
    try {
      await xfetch(`${path}/labels/${id}`, { method: 'DELETE' });
      known = known.filter(label => label.id !== id);
      chosen = chosen.filter(other => other !== id);
    } catch (error) {
      failed(error);
    }
  }

  async function save(event: SubmitEvent) {
    event.preventDefault();
    if (saving) {
      return;
    }
    saving = true;
    const base = `${apiPrefix}/wiki/pages/${page.id}`;
    try {
      const before = (page.labels ?? []).map(label => label.id).sort().join();
      if (before !== [...chosen].sort().join()) {
        await xfetch(`${base}/labels`, { method: 'PUT', body: { labelIds: chosen } });
      }
      if (canSetOwner && ownerId && ownerId !== (page.ownerId ?? '')) {
        await xfetch(`${base}/owner`, { method: 'PUT', body: { ownerId } });
      }
      if (reviewBy !== (page.reviewBy ?? '')) {
        await xfetch(`${base}/review`, { method: 'PUT', body: { reviewBy } });
      }
      if (childrenSort !== (page.childrenSort ?? 'manual') || showChildren !== (page.showChildren ?? false)) {
        await xfetch(`${base}/display`, { method: 'PUT', body: { childrenSort, showChildren } });
      }
      const owner = people.find(person => person.id === ownerId);
      const today = new Date().toISOString().slice(0, 10);
      onSaved(
        {
          ...page,
          labels: known.filter(label => chosen.includes(label.id)),
          ownerId: ownerId || page.ownerId,
          ownerName: owner?.name ?? page.ownerName,
          reviewBy,
          reviewOverdue: !!reviewBy && reviewBy < today,
          childrenSort,
          showChildren,
        },
        known,
      );
      notifications.success($LL.wikiDetailsSaved());
      onClose();
    } catch (error) {
      failed(error);
    } finally {
      saving = false;
    }
  }
</script>

<Modal closeModal={onClose} ariaLabel={$LL.wikiDetails()} widthClasses="md:w-1/2">
  <div class="space-y-4 text-gray-800 dark:text-gray-200" data-testid="wiki-details">
    <h2 class="text-xl font-semibold">{$LL.wikiDetails()}</h2>

    <fieldset>
      <legend class="mb-2 block font-bold text-gray-700 dark:text-gray-400">{$LL.wikiLabels()}</legend>
      {#if known.length}
        <ul class="space-y-1">
          {#each known as label (label.id)}
            <li class="flex items-center gap-2">
              {#if renaming?.id === label.id}
                <TextInput bind:value={renaming.name} maxlength={String(MAX_NAME)} aria-label={$LL.wikiLabelName()} />
                <HollowButton onClick={rename}>{$LL.save()}</HollowButton>
                <HollowButton onClick={() => (renaming = null)}>{$LL.cancel()}</HollowButton>
              {:else}
                <label class="flex cursor-pointer items-center gap-2">
                  <input
                    type="checkbox"
                    checked={chosen.includes(label.id)}
                    disabled={!chosen.includes(label.id) && chosen.length >= MAX_PAGE_LABELS}
                    onchange={e => {
                      const on = e.currentTarget.checked;
                      chosen = on ? [...chosen, label.id] : chosen.filter(other => other !== label.id);
                    }}
                  />
                  {label.name}
                </label>
                {#if isAdmin}
                  <button
                    type="button"
                    class="text-sm text-blue-600 hover:underline dark:text-sky-400"
                    onclick={() => (renaming = { id: label.id, name: label.name })}
                  >
                    {$LL.wikiLabelRename()}
                  </button>
                  <button
                    type="button"
                    class="text-sm text-red-600 hover:underline dark:text-red-400"
                    onclick={() => remove(label.id)}
                  >
                    {$LL.wikiLabelDelete()}
                  </button>
                {/if}
              {/if}
            </li>
          {/each}
        </ul>
      {:else}
        <p class="text-sm text-gray-500 dark:text-gray-400">{$LL.wikiLabelsNone()}</p>
      {/if}
      <form class="mt-2 flex items-center gap-2" onsubmit={addLabel}>
        <TextInput
          bind:value={newName}
          maxlength={String(MAX_NAME)}
          placeholder={$LL.wikiLabelNew()}
          aria-label={$LL.wikiLabelNew()}
          data-testid="wiki-label-new"
        />
        <HollowButton type="submit" disabled={!newName.trim()} testid="wiki-label-add">{$LL.wikiLabelAdd()}</HollowButton>
      </form>
    </fieldset>

    <form class="space-y-4" onsubmit={save}>
      <div>
        <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="wikiOwner">{$LL.wikiOwner()}</label>
        <select
          id="wikiOwner"
          bind:value={ownerId}
          disabled={!canSetOwner}
          aria-describedby={canSetOwner ? undefined : 'wikiOwnerLocked'}
          class="w-full rounded border-2 border-gray-300 bg-white p-2 disabled:opacity-60 dark:border-gray-600 dark:bg-gray-800"
          data-testid="wiki-owner"
        >
          {#if page.ownerId && !people.some(person => person.id === page.ownerId)}
            <option value={page.ownerId}>{page.ownerName}</option>
          {/if}
          {#each people as person (person.id)}
            <option value={person.id}>{person.name}</option>
          {/each}
        </select>
        {#if !canSetOwner}
          <p id="wikiOwnerLocked" class="mt-1 text-sm text-gray-600 dark:text-gray-400" data-testid="wiki-owner-locked">
            {$LL.wikiOwnerLocked()}
          </p>
        {/if}
      </div>
      <div>
        <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="wikiReviewBy">
          {$LL.wikiReviewBy()}
        </label>
        <div class="flex items-center gap-2">
          <input
            id="wikiReviewBy"
            type="date"
            bind:value={reviewBy}
            class="rounded border-2 border-gray-300 bg-white p-2 dark:border-gray-600 dark:bg-gray-800"
            data-testid="wiki-review-by"
          />
          {#if reviewBy}
            <HollowButton onClick={() => (reviewBy = '')}>{$LL.wikiReviewClear()}</HollowButton>
          {/if}
        </div>
        <p class="mt-1 text-sm text-gray-500 dark:text-gray-400">{$LL.wikiReviewHint()}</p>
      </div>
      <div>
        <label class="mb-2 block font-bold text-gray-700 dark:text-gray-400" for="wikiChildrenSort">
          {$LL.wikiSortSubpages()}
        </label>
        <select
          id="wikiChildrenSort"
          bind:value={childrenSort}
          class="w-full rounded border-2 border-gray-300 bg-white p-2 dark:border-gray-600 dark:bg-gray-800"
          data-testid="wiki-children-sort"
        >
          <option value="manual">{$LL.wikiSortManual()}</option>
          <option value="title">{$LL.wikiSortTitle()}</option>
          <option value="changed">{$LL.wikiSortChanged()}</option>
        </select>
        <label class="mt-2 flex cursor-pointer items-center gap-2">
          <input type="checkbox" bind:checked={showChildren} data-testid="wiki-show-children" />
          {$LL.wikiShowSubpages()}
        </label>
      </div>
      <div class="flex justify-end gap-2">
        <HollowButton onClick={onClose}>{$LL.cancel()}</HollowButton>
        <SolidButton type="submit" disabled={saving} testid="wiki-details-save">{$LL.save()}</SolidButton>
      </div>
    </form>
  </div>
</Modal>
