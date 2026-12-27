<script lang="ts">
  import { onMount, untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { WikiApproval } from '../../types/wiki';

  interface Props {
    /** the page's approval API */
    path: string;
    /** the API of those who can open the wiki, who may be asked */
    peoplePath: string;
    approval: WikiApproval | null;
    /** a requirement's sign-off needs a subscription, a page's is free */
    kind: 'page' | 'requirement';
    xfetch: ApiClient;
    notifications: NotificationService;
    onSaved: () => void;
    toggleClose: () => void;
  }

  let { path, peoplePath, approval, kind, xfetch, notifications, onSaved, toggleClose }: Props = $props();

  const MAX_REVIEWERS = 20;

  let people = $state.raw<{ id: string; name: string }[]>([]);
  // opened for one page, so these only start from it
  let chosen = $state<string[]>(untrack(() => approval?.reviewers.map(reviewer => reviewer.userId) ?? []));
  let rule = $state<'all' | 'min'>(untrack(() => approval?.rule ?? 'all'));
  let min = $state(untrack(() => approval?.min ?? 1));
  let tolerance = $state(untrack(() => approval?.tolerance ?? 0));
  let saving = $state(false);

  // those asked already, who can't be picked now, are kept so that saving doesn't drop them
  const everyone = $derived.by(() => {
    const known = new Map(people.map(person => [person.id, person.name]));
    for (const reviewer of approval?.reviewers ?? []) {
      if (!known.has(reviewer.userId)) {
        known.set(reviewer.userId, reviewer.name);
      }
    }

    return [...known].map(([id, name]) => ({ id, name })).sort((a, b) => a.name.localeCompare(b.name));
  });

  function toggle(id: string, on: boolean) {
    chosen = on ? [...chosen, id] : chosen.filter(other => other !== id);
  }

  function save(event: SubmitEvent) {
    event.preventDefault();
    saving = true;
    xfetch(path, {
      method: 'PUT',
      body: {
        reviewerIds: chosen,
        rule,
        min: rule === 'min' ? Math.min(Math.max(1, min), Math.max(1, chosen.length)) : 1,
        tolerance: Math.max(0, tolerance),
      },
    })
      .then(() => {
        notifications.success($LL.wikiApprovalSaved());
        onSaved();
        toggleClose();
      })
      .catch(error => {
        const status = error?.[1]?.status;
        notifications.danger(
          status === 403 && kind === 'requirement' ? $LL.wikiApprovalSubscription() : $LL.wikiApprovalError({ code: String(status ?? '') }),
        );
      })
      .finally(() => (saving = false));
  }

  onMount(() => {
    xfetch(peoplePath)
      .then(res => res.json())
      .then(result => (people = result.data ?? []))
      .catch(() => notifications.danger($LL.wikiApprovalError({ code: '' })));
  });

  const field =
    'w-24 rounded border border-gray-300 bg-white p-1 dark:border-gray-600 dark:bg-gray-800 dark:text-white';
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.wikiApprovalManage()} widthClasses="md:w-1/2">
  <form class="space-y-4 text-gray-800 dark:text-gray-200" onsubmit={save} data-testid="wiki-approval-settings">
    <h2 class="text-xl font-semibold">{$LL.wikiApprovalManage()}</h2>
    <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.wikiApprovalReviewersHint()}</p>

    <fieldset class="space-y-2">
      <legend class="mb-1 font-bold text-gray-700 dark:text-gray-400">{$LL.wikiApprovalReviewers()}</legend>
      <ul class="max-h-60 space-y-1 overflow-y-auto">
        {#each everyone as person (person.id)}
          <li>
            <label class="flex items-center gap-2">
              <input
                type="checkbox"
                checked={chosen.includes(person.id)}
                disabled={!chosen.includes(person.id) && chosen.length >= MAX_REVIEWERS}
                onchange={event => toggle(person.id, event.currentTarget.checked)}
                data-testid="wiki-approval-reviewer"
              />
              {person.name}
            </label>
          </li>
        {/each}
      </ul>
      <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.wikiApprovalEnd()}</p>
    </fieldset>

    {#if chosen.length > 0}
      <fieldset class="space-y-2">
        <legend class="mb-1 font-bold text-gray-700 dark:text-gray-400">{$LL.wikiApprovalRule()}</legend>
        <label class="flex items-center gap-2">
          <input type="radio" name="wikiApprovalRule" checked={rule === 'all'} onchange={() => (rule = 'all')}
            data-testid="wiki-approval-rule-all" />
          {$LL.wikiApprovalRuleAll()}
        </label>
        <label class="flex items-center gap-2">
          <input type="radio" name="wikiApprovalRule" checked={rule === 'min'} onchange={() => (rule = 'min')}
            data-testid="wiki-approval-rule-min" />
          {$LL.wikiApprovalRuleMin()}
        </label>
        {#if rule === 'min'}
          <label class="flex items-center gap-2">
            <span>{$LL.wikiApprovalMin()}</span>
            <input type="number" class={field} min="1" max={Math.max(1, chosen.length)} bind:value={min}
              data-testid="wiki-approval-min" />
          </label>
        {/if}
      </fieldset>

      <label class="block">
        <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.wikiApprovalTolerance()}</span>
        <input type="number" class={field} min="0" max="10000" bind:value={tolerance} data-testid="wiki-approval-tolerance" />
        <span class="mt-1 block text-sm text-gray-600 dark:text-gray-400">{$LL.wikiApprovalToleranceHint()}</span>
      </label>
    {/if}

    <div class="flex justify-end gap-2">
      <HollowButton onClick={toggleClose}>{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" disabled={saving} testid="wiki-approval-save">{$LL.save()}</SolidButton>
    </div>
  </form>
</Modal>
