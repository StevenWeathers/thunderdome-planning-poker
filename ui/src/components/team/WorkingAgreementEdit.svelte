<script lang="ts">
  import { tick } from 'svelte';
  import { ArrowDown, ArrowUp, Plus, Trash2 } from '@lucide/svelte';

  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import SelectInput from '../forms/SelectInput.svelte';
  import TextInput from '../forms/TextInput.svelte';
  import { agreementCategories, categoryLabel, maxAgreements, maxNote, maxText, maxTitle } from './agreement';
  import LL from '../../i18n/i18n-svelte';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';
  import type { AgreementItem, TeamAgreement } from '../../types/agreement';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of the agreement */
    api: string;
    /** what is there to change. New agreements have no ID yet. */
    items: (Omit<AgreementItem, 'id'> & { id?: string })[];
    /** the version the items are of */
    version: number;
    onSaved: (agreement: TeamAgreement) => void;
    onCancel: () => void;
  }

  let { xfetch, notifications, api, items, version, onSaved, onCancel }: Props = $props();

  // each row has a key of its own, as new ones have no ID
  let nextKey = 0;
  // svelte-ignore state_referenced_locally
  let rows = $state(items.map(item => ({ ...item, key: nextKey++ })));
  let note = $state('');
  let saving = $state(false);
  let conflict = $state(false);

  const valid = $derived(rows.every(row => row.title.trim() !== ''));

  async function add() {
    const key = nextKey++;
    rows.push({ key, title: '', text: '', category: rows.at(-1)?.category ?? 'meetings' });
    await tick();
    document.getElementById(`agreement-title-${key}`)?.focus();
  }

  function move(index: number, by: number) {
    const [row] = rows.splice(index, 1);
    rows.splice(index + by, 0, row);
  }

  function save(event: Event) {
    event.preventDefault();
    saving = true;
    xfetch(api, {
      method: 'PUT',
      body: {
        version,
        note,
        items: rows.map(({ id, title, text, category }) => ({ ...(id ? { id } : {}), title, text, category })),
      },
    })
      .then(res => res.json())
      .then(result => {
        notifications.success($LL.agreementSaved());
        onSaved(result.data);
      })
      .catch(error => {
        // what was written stays, to be copied, as saving it would undo what the other person did
        if (error?.[1]?.status === 409) {
          conflict = true;
          return;
        }
        notifications.danger($LL.agreementSaveError());
      })
      .finally(() => (saving = false));
  }

  const label = 'mb-1 block text-sm font-semibold text-gray-700 dark:text-gray-300';
  const iconButton =
    'rounded p-1.5 text-gray-600 hover:bg-gray-200 disabled:opacity-30 dark:text-gray-300 dark:hover:bg-gray-700';
  const textarea =
    'block w-full rounded-lg bg-gray-100 px-4 py-2 text-gray-900 outline-none focus:ring-2 focus:ring-purple-500 dark:bg-gray-700 dark:text-white dark:focus:ring-purple-400';
</script>

<form class="space-y-4" onsubmit={save} data-testid="agreement-form">
  {#each rows as row, index (row.key)}
    <fieldset class="rounded-lg bg-white p-4 shadow dark:bg-gray-800" data-testid="agreement-row">
      <legend class="sr-only">{$LL.agreementNumber({ number: index + 1 })}</legend>
      <div class="flex flex-wrap items-start gap-3">
        <div class="min-w-64 grow">
          <label class={label} for="agreement-title-{row.key}">{$LL.agreementTitleLabel()}</label>
          <TextInput
            id="agreement-title-{row.key}"
            bind:value={row.title}
            maxlength={maxTitle}
            required
            data-testid="agreement-title"
          />
        </div>
        <div class="w-56">
          <label class={label} for="agreement-category-{row.key}">{$LL.agreementCategoryLabel()}</label>
          <SelectInput
            id="agreement-category-{row.key}"
            bind:value={row.category}
            data-testid="agreement-category"
          >
            {#each agreementCategories as category (category)}
              <option value={category}>{categoryLabel($LL, category)}</option>
            {/each}
          </SelectInput>
        </div>
        <div class="flex gap-1 sm:mt-7">
          <button
            type="button"
            class={iconButton}
            disabled={index === 0}
            aria-label={$LL.agreementMoveUp({ number: index + 1 })}
            onclick={() => move(index, -1)}
            data-testid="agreement-up"
          >
            <ArrowUp class="h-5 w-5" aria-hidden="true" />
          </button>
          <button
            type="button"
            class={iconButton}
            disabled={index === rows.length - 1}
            aria-label={$LL.agreementMoveDown({ number: index + 1 })}
            onclick={() => move(index, 1)}
            data-testid="agreement-down"
          >
            <ArrowDown class="h-5 w-5" aria-hidden="true" />
          </button>
          <button
            type="button"
            class="rounded p-1.5 text-red-500 hover:bg-gray-200 hover:text-red-700 dark:text-red-400 dark:hover:bg-gray-700"
            aria-label={$LL.agreementRemove({ number: index + 1 })}
            onclick={() => rows.splice(index, 1)}
            data-testid="agreement-remove"
          >
            <Trash2 class="h-5 w-5" aria-hidden="true" />
          </button>
        </div>
      </div>
      <label class="{label} mt-3" for="agreement-text-{row.key}">{$LL.agreementTextLabel()}</label>
      <textarea
        id="agreement-text-{row.key}"
        class={textarea}
        rows="2"
        maxlength={maxText}
        bind:value={row.text}
        data-testid="agreement-text"
      ></textarea>
    </fieldset>
  {/each}

  <HollowButton onClick={add} disabled={rows.length >= maxAgreements} testid="agreement-add">
    <Plus class="me-2 inline-block h-4 w-4" aria-hidden="true" />{$LL.agreementAdd()}
  </HollowButton>

  <div class="rounded-lg bg-white p-4 shadow dark:bg-gray-800">
    {#if version > 0}
      <label class={label} for="agreement-note">{$LL.agreementNote()}</label>
      <TextInput id="agreement-note" bind:value={note} maxlength={maxNote} data-testid="agreement-note" />
    {/if}
    {#if conflict}
      <p class="mt-3 font-semibold text-red-600 dark:text-red-400" role="alert" data-testid="agreement-conflict">
        {$LL.agreementConflict()}
      </p>
    {/if}
    <div class="mt-3 flex flex-wrap items-center justify-between gap-3">
      <p class="text-sm text-gray-600 dark:text-gray-400">{$LL.agreementSaveHelp()}</p>
      <div class="flex gap-3">
        <HollowButton color="blue" onClick={onCancel} testid="agreement-cancel">{$LL.cancel()}</HollowButton>
        <SolidButton type="submit" disabled={saving || conflict || !valid} testid="agreement-save">
          {$LL.save()}
        </SolidButton>
      </div>
    </div>
  </div>
</form>
