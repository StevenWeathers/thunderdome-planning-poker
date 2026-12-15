<script lang="ts">
  import { onMount } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import Checkbox from '../forms/Checkbox.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { flattenPages, widensAudience } from './transfer';

  import type { ApiClient } from '../../types/apiclient';
  import type { WikiPageSummary, WikiTarget } from '../../types/wiki';

  interface Props {
    /** where the page's own wiki is in the API, which the wikis it can go to are found from */
    apiPrefix: string;
    /** whether pages are below it, which a clone can take too */
    hasChildren: boolean;
    saving: boolean;
    xfetch: ApiClient;
    notifications: any;
    onTransfer: (to: { target: WikiTarget; parentId: string | null; move: boolean; includeChildren: boolean }) => void;
    onClose: () => void;
  }

  let { apiPrefix, hasChildren, saving, xfetch, notifications, onTransfer, onClose }: Props = $props();

  let targets = $state<WikiTarget[] | null>(null);
  let targetKey = $state('');
  let pages = $state<WikiPageSummary[] | null>(null);
  let parentId = $state<string | null>(null);
  let move = $state(false);
  let includeChildren = $state(false);

  const kindName = (kind: WikiTarget['kind']) =>
    ({ project: $LL.project, team: $LL.team, department: $LL.department, organization: $LL.organization })[kind]();
  const keyOf = (target: WikiTarget) => `${target.kind}:${target.id}`;
  const target = $derived(targets?.find(other => keyOf(other) === targetKey));
  const places = $derived(flattenPages(pages ?? []));
  const wider = $derived(!!target && widensAudience(apiPrefix, target));

  function choose(key: string) {
    targetKey = key;
    parentId = null;
    pages = null;
    const chosen = targets?.find(other => keyOf(other) === key);
    if (!chosen) {
      return;
    }
    xfetch(`${chosen.apiPrefix}/wiki/pages`)
      .then((res: Response) => res.json())
      .then((result: any) => {
        // the answer to a destination that has since been left for another isn't wanted
        if (targetKey === key) {
          pages = result.data ?? [];
        }
      })
      .catch(() => {
        pages = [];
        notifications.danger($LL.wikiTransferLoadError());
      });
  }

  const submit = (event: SubmitEvent) => {
    event.preventDefault();
    if (target && !saving) {
      onTransfer({ target, parentId, move, includeChildren: move || includeChildren });
    }
  };

  onMount(() => {
    xfetch(`${apiPrefix}/wiki/transfer-targets`)
      .then((res: Response) => res.json())
      .then((result: any) => {
        targets = result.data ?? [];
        if (targets && targets.length === 1) {
          choose(keyOf(targets[0]));
        }
      })
      .catch(() => {
        targets = [];
        notifications.danger($LL.wikiTransferLoadError());
      });
  });

  const optionClass =
    'flex w-full items-center gap-1 rounded px-2 py-1 text-start hover:bg-gray-200 dark:hover:bg-gray-700';
  const selectedClass = 'bg-gray-200 dark:bg-gray-700';
</script>

<Modal closeModal={onClose} ariaLabel={$LL.wikiTransfer()} widthClasses="md:w-1/2">
  <form class="space-y-4 text-gray-800 dark:text-gray-200" onsubmit={submit}>
    <h2 class="text-xl font-semibold">{$LL.wikiTransfer()}</h2>
    <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.wikiTransferHint()}</p>

    {#if targets === null}
      <p class="text-gray-500 dark:text-gray-400">{$LL.wikiTransferLoading()}</p>
    {:else if targets.length === 0}
      <p class="text-gray-500 dark:text-gray-400" data-testid="wiki-transfer-none">{$LL.wikiTransferNone()}</p>
    {:else}
      <fieldset>
        <legend class="mb-2 block font-bold text-gray-700 dark:text-gray-400">{$LL.wikiTransferWhere()}</legend>
        <ul class="max-h-48 overflow-y-auto" data-testid="wiki-transfer-targets">
          {#each targets as option (keyOf(option))}
            <li>
              <button
                type="button"
                class="{optionClass} {keyOf(option) === targetKey ? selectedClass : ''}"
                aria-pressed={keyOf(option) === targetKey}
                data-testid="wiki-transfer-target"
                onclick={() => choose(keyOf(option))}
              >
                <span class="break-words">{option.name}</span>
                <span class="text-sm text-gray-500">({kindName(option.kind)})</span>
              </button>
            </li>
          {/each}
        </ul>
      </fieldset>

      {#if target}
        <fieldset>
          <legend class="mb-2 block font-bold text-gray-700 dark:text-gray-400">{$LL.wikiTransferUnder()}</legend>
          {#if pages === null}
            <p class="text-gray-500 dark:text-gray-400">{$LL.wikiTransferLoading()}</p>
          {:else}
            <ul class="max-h-60 overflow-y-auto" data-testid="wiki-transfer-places">
              <li>
                <button
                  type="button"
                  class="{optionClass} {parentId === null ? selectedClass : ''}"
                  aria-pressed={parentId === null}
                  data-testid="wiki-transfer-top"
                  onclick={() => (parentId = null)}
                >
                  <span class="font-semibold">{$LL.wikiMoveToTop()}</span>
                </button>
              </li>
              {#each places as place (place.id)}
                <li>
                  <button
                    type="button"
                    class="{optionClass} {parentId === place.id ? selectedClass : ''}"
                    style="padding-inline-start: {place.depth * 1.25 + 0.5}rem"
                    aria-pressed={parentId === place.id}
                    onclick={() => (parentId = place.id)}
                  >
                    <span class="break-words">{place.title}</span>
                  </button>
                </li>
              {/each}
            </ul>
          {/if}
        </fieldset>

        <fieldset class="space-y-1">
          <legend class="sr-only">{$LL.wikiTransfer()}</legend>
          <label class="flex items-center gap-2">
            <input type="radio" name="wikiTransferMode" checked={!move} onchange={() => (move = false)} />
            {$LL.wikiTransferCopy()}
          </label>
          <label class="flex items-center gap-2">
            <input
              type="radio"
              name="wikiTransferMode"
              data-testid="wiki-transfer-move"
              checked={move}
              onchange={() => (move = true)}
            />
            {$LL.wikiTransferMove()}
          </label>
        </fieldset>

        {#if hasChildren}
          {#if move}
            <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.wikiTransferMoveChildren()}</p>
          {:else}
            <Checkbox id="wikiTransferChildren" bind:checked={includeChildren} label={$LL.wikiCloneChildren()} />
          {/if}
        {/if}

        {#if wider}
          <p class="text-sm text-yellow-700 dark:text-yellow-400" role="alert" data-testid="wiki-transfer-wider">
            {$LL.wikiTransferWider({ name: target.name })}
          </p>
        {/if}
      {/if}
    {/if}

    <div class="flex justify-end gap-2">
      <HollowButton onClick={onClose}>{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" disabled={saving || !target || pages === null} testid="wiki-transfer-submit">
        {move ? $LL.wikiTransferMoveAction() : $LL.wikiTransferCopyAction()}
      </SolidButton>
    </div>
  </form>
</Modal>
