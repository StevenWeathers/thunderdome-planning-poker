<script lang="ts">
  import { untrack } from 'svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { STATUS_COLORS, dateToken, parseInline, statusClasses, statusToken, type StatusColor } from './wikiBlocks';
  import LL from '../../i18n/i18n-svelte';

  // Makes, or changes, a date or a status that stands among the words of a page, from choices rather than from the
  // text it is kept as.
  interface Props {
    kind: 'date' | 'status';
    /** the text of the one being changed, none for a new one */
    existing: string | null;
    onApply: (text: string) => void;
    onClose: () => void;
  }

  let { kind, existing, onApply, onClose }: Props = $props();

  const today = () => {
    const now = new Date();

    return dateToken(now).slice('{{date:'.length, -2);
  };
  const start = untrack(() => parseInline(existing ?? ''));
  let date = $state(start?.kind === 'date' ? start.date : today());
  let color = $state<StatusColor>(start?.kind === 'status' ? start.color : 'gray');
  let label = $state(start?.kind === 'status' ? start.label : '');

  const colorNames = $derived<Record<StatusColor, string>>({
    gray: $LL.wikiBlockColorGray(),
    blue: $LL.colorBlue(),
    green: $LL.colorGreen(),
    yellow: $LL.colorYellow(),
    red: $LL.colorRed(),
    purple: $LL.colorPurple(),
  });

  // a brace would end the text it is kept as
  const cleanLabel = $derived(label.replace(/[{}]/g, '').trim());
  const canApply = $derived(kind === 'date' ? /^\d{4}-\d{2}-\d{2}$/.test(date) : !!cleanLabel);
  const field =
    'w-full rounded border-2 border-gray-300 bg-white p-2 dark:border-gray-600 dark:bg-gray-800 dark:text-gray-100';

  function apply(event: SubmitEvent) {
    event.preventDefault();
    if (canApply) {
      onApply(kind === 'date' ? `{{date:${date}}}` : statusToken(color, cleanLabel));
    }
  }
</script>

<Modal
  closeModal={onClose}
  ariaLabel={kind === 'date' ? $LL.wikiBlockDate() : $LL.workItemStatus()}
  widthClasses="md:w-1/3"
>
  <form class="space-y-4 text-gray-800 dark:text-gray-200" onsubmit={apply} data-testid="wiki-block-dialog">
    <h2 class="text-xl font-semibold">{kind === 'date' ? $LL.wikiBlockDate() : $LL.workItemStatus()}</h2>

    {#if kind === 'date'}
      <label class="block">
        <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.wikiBlockDate()}</span>
        <input type="date" class={field} bind:value={date} required data-testid="wiki-block-date" />
      </label>
    {:else}
      <label class="block">
        <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.wikiBlockStatusLabel()}</span>
        <input
          class={field}
          bind:value={label}
          maxlength="50"
          required
          data-testid="wiki-block-label"
        />
      </label>
      <label class="block">
        <span class="mb-1 block font-bold text-gray-700 dark:text-gray-400">{$LL.wikiBlockStatusColor()}</span>
        <select class={field} bind:value={color} data-testid="wiki-block-color">
          {#each STATUS_COLORS as option (option)}
            <option value={option}>{colorNames[option]}</option>
          {/each}
        </select>
      </label>
      {#if cleanLabel}
        <p aria-label={$LL.wikiItemsPreview()}>
          <span class="rounded px-2 py-0.5 text-sm font-medium {statusClasses[color]}">{cleanLabel}</span>
        </p>
      {/if}
    {/if}

    <div class="flex justify-end gap-2">
      <HollowButton onClick={onClose}>{$LL.cancel()}</HollowButton>
      <SolidButton type="submit" disabled={!canApply} testid="wiki-block-apply">
        {existing ? $LL.update() : $LL.wikiItemsInsert()}
      </SolidButton>
    </div>
  </form>
</Modal>
