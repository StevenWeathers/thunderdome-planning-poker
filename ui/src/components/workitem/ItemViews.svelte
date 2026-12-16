<script lang="ts">
  import { onMount } from 'svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import { filtersOfView, sameFilters, setFilters, type ItemFilterName, type ItemFilterValues } from './itemFilters';
  import { apiErrorCode } from './itemLookups';
  import { layoutFromView, layoutValues, sameLayout, type ItemLayout } from './itemTable';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { ItemView } from '../../types/workitem';

  interface Props {
    filters: ItemFilterValues;
    projectPrefix: string;
    xfetch: ApiClient;
    notifications: NotificationService;
    onApply: (filters: ItemFilterValues) => void;
    /** which filters the page has, all of them when left out */
    fields?: ItemFilterName[];
    /** how the items are shown, which is saved with the filters when given */
    layout?: ItemLayout;
    /** a chosen view brings its layout, before the filters are applied */
    onApplyLayout?: (layout: ItemLayout) => void;
    /** project admins share views with the project, and change the shared ones */
    canShare?: boolean;
  }

  let { filters, projectPrefix, xfetch, notifications, onApply, fields, layout, onApplyLayout, canShare = false }: Props = $props();

  const maxName = 60;

  let views = $state<ItemView[]>([]);
  // the view last chosen or saved, which can be updated with what is set now
  let currentId = $state('');
  let naming = $state(false);
  let name = $state('');
  let saving = $state(false);
  let shareNew = $state(false);
  let removing = $state(false);

  const url = $derived(`${projectPrefix}/item-views`);
  const current = $derived(views.find(view => view.id === currentId));
  // what a view keeps: the filters that are set, and the layout when it isn't the list
  const saveable = $derived({ ...setFilters(filters, fields), ...(layout ? layoutValues(layout) : {}) });
  const filtered = $derived(Object.keys(saveable).length > 0);
  const matches = (view: ItemView) =>
    sameFilters(view.filters, filters, fields) && (!layout || sameLayout(layoutFromView(view.filters), layout));
  // the select shows the view whose filters are set, whichever way they got set
  const shown = $derived(views.find(matches));
  const changed = $derived(current !== undefined && !matches(current));
  // a shared view is changed by the project's admins, a personal one by the person who saved it
  const editable = $derived(current !== undefined && (!current.shared || canShare));
  const personalViews = $derived(views.filter(view => !view.shared));
  const sharedViews = $derived(views.filter(view => view.shared));

  function getViews() {
    xfetch(url)
      .then(res => res.json())
      .then(result => {
        views = result.data;
      })
      .catch(() => notifications.danger($LL.workItemViewsError()));
  }

  onMount(getViews);

  function choose(event: Event) {
    const id = (event.currentTarget as HTMLSelectElement).value;
    const view = views.find(other => other.id === id);
    currentId = id;
    if (view) {
      onApplyLayout?.(layoutFromView(view.filters));
      onApply(filtersOfView(view.filters, fields));
    }
  }

  function startNaming() {
    name = '';
    shareNew = false;
    naming = true;
  }

  async function failed(error: unknown, fallback: string, shared = false) {
    const code = await apiErrorCode(error);
    notifications.danger(
      code === 'ITEM_VIEW_EXISTS'
        ? shared
          ? $LL.workItemViewSharedExists()
          : $LL.workItemViewExists()
        : code === 'ITEM_VIEW_LIMIT_REACHED'
          ? $LL.workItemViewLimit()
          : code === 'ITEM_VIEW_SHARED_LIMIT_REACHED'
            ? $LL.workItemViewSharedLimit()
            : fallback,
    );
  }

  function save(event: SubmitEvent) {
    event.preventDefault();
    const trimmed = name.trim();
    if (saving || !trimmed || !filtered) {
      return;
    }
    saving = true;

    xfetch(url, { method: 'POST', body: { name: trimmed, shared: canShare && shareNew, filters: saveable } })
      .then(res => res.json())
      .then(result => {
        naming = false;
        currentId = result.data.id;
        notifications.success($LL.workItemViewSaved());
        getViews();
      })
      .catch(error => failed(error, $LL.workItemViewSaveError(), canShare && shareNew))
      .finally(() => (saving = false));
  }

  function update() {
    if (saving || !current || !editable) {
      return;
    }
    saving = true;

    xfetch(`${url}/${current.id}`, { method: 'PUT', body: { name: current.name, shared: current.shared, filters: saveable } })
      .then(() => {
        notifications.success($LL.workItemViewUpdated());
        getViews();
      })
      .catch(error => failed(error, $LL.workItemViewSaveError(), current?.shared))
      .finally(() => (saving = false));
  }

  // sharing keeps the view as it was saved, whatever the page shows now
  function toggleShared() {
    const view = current;
    if (saving || !view || !canShare) {
      return;
    }
    saving = true;

    xfetch(`${url}/${view.id}`, { method: 'PUT', body: { name: view.name, shared: !view.shared, filters: view.filters } })
      .then(() => {
        notifications.success(view.shared ? $LL.workItemViewUnshareDone() : $LL.workItemViewShareDone());
        getViews();
      })
      .catch(error => failed(error, $LL.workItemViewSaveError(), !view.shared))
      .finally(() => (saving = false));
  }

  function remove() {
    const view = current;
    removing = false;
    if (!view || !editable) {
      return;
    }

    xfetch(`${url}/${view.id}`, { method: 'DELETE' })
      .then(() => {
        currentId = '';
        notifications.success($LL.workItemViewDeleted());
        getViews();
      })
      .catch(() => notifications.danger($LL.workItemViewDeleteError()));
  }
</script>

<div class="flex flex-wrap items-center gap-3 px-4 pb-4" data-testid="item-views">
  {#if views.length}
    <div class="min-w-48">
      <SelectInput
        value={shown?.id ?? currentId}
        aria-label={$LL.workItemViews()}
        onchange={choose}
        data-testid="item-views-select"
      >
        <option value="">{$LL.workItemViews()}</option>
        {#if sharedViews.length}
          <optgroup label={$LL.workItemViewsShared()}>
            {#each sharedViews as view (view.id)}
              <option value={view.id}>{view.name}</option>
            {/each}
          </optgroup>
          <optgroup label={$LL.workItemViewsPersonal()}>
            {#each personalViews as view (view.id)}
              <option value={view.id}>{view.name}</option>
            {/each}
          </optgroup>
        {:else}
          {#each views as view (view.id)}
            <option value={view.id}>{view.name}</option>
          {/each}
        {/if}
      </SelectInput>
    </div>
  {/if}

  {#if naming}
    <form onsubmit={save} class="flex flex-wrap items-center gap-2">
      <TextInput
        bind:value={name}
        aria-label={$LL.workItemViewName()}
        placeholder={$LL.workItemViewName()}
        maxlength={maxName}
        required
        data-testid="item-view-name"
      />
      {#if canShare}
        <span title={$LL.workItemViewShareHint()}>
          <Checkbox bind:checked={shareNew} label={$LL.workItemViewShare()} id="item-view-share" />
        </span>
      {/if}
      <SolidButton type="submit" disabled={saving || name.trim() === ''} testid="item-view-save">
        {$LL.save()}
      </SolidButton>
      <HollowButton onClick={() => (naming = false)} testid="item-view-cancel">{$LL.cancel()}</HollowButton>
    </form>
  {:else}
    {#if filtered && !shown}
      <HollowButton color="blue" onClick={startNaming} testid="item-view-new">{$LL.workItemViewSave()}</HollowButton>
    {/if}
    {#if changed && editable}
      <HollowButton color="blue" onClick={update} disabled={saving} testid="item-view-update">
        {$LL.workItemViewUpdate()}
      </HollowButton>
    {/if}
    {#if current && canShare}
      <HollowButton color="blue" onClick={toggleShared} disabled={saving} testid="item-view-share-toggle">
        {current.shared ? $LL.workItemViewUnshare() : $LL.workItemViewShare()}
      </HollowButton>
    {/if}
    {#if current && editable}
      <HollowButton color="red" onClick={() => (removing = true)} testid="item-view-delete">
        {$LL.workItemViewDelete()}
      </HollowButton>
    {/if}
  {/if}
</div>

{#if removing && current && editable}
  <DeleteConfirmation
    toggleDelete={() => (removing = false)}
    handleDelete={remove}
    confirmText={$LL.workItemViewDeleteConfirm({ name: current.name })}
    confirmBtnText={$LL.delete()}
  />
{/if}
