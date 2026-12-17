<script lang="ts">
  import { ExternalLink } from '@lucide/svelte';
  import { control, linkClass, optionClass, plain, rowClass, termClass } from './itemFieldStyles';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    /** the ID of the choice box, which its label points at */
    id: string;
    label: string;
    choices: { id: string; name: string }[];
    /** what the item has now, empty for none */
    currentId: string | null | undefined;
    currentName: string | null | undefined;
    readOnly?: boolean;
    /** the choice can't be changed, and why */
    lockedReason?: string;
    /** where the one chosen is, shown as a link when the item has one */
    href: string | null;
    onChange: (id: string) => void;
  }

  let { id, label, choices, currentId, currentName, readOnly = false, lockedReason, href, onChange }: Props = $props();
</script>

<div class={rowClass}>
  <dt class={termClass}><label for={id}>{label}</label></dt>
  <dd class="flex items-center gap-1">
    {#if readOnly}
      <div class="{plain} flex-1">{currentName || $LL.workItemNone()}</div>
    {:else}
      <select
        {id}
        class={control}
        value={currentId ?? ''}
        disabled={Boolean(lockedReason)}
        title={lockedReason}
        onchange={event => onChange(event.currentTarget.value)}
      >
        <option class={optionClass} value="">{$LL.workItemNone()}</option>
        {#each choices as choice (choice.id)}
          <option class={optionClass} value={choice.id}>{choice.name}</option>
        {/each}
      </select>
    {/if}
    {#if currentId && href}
      <a class="shrink-0 p-1 {linkClass}" {href} aria-label={currentName ?? ''} title={currentName ?? ''}>
        <ExternalLink class="h-4 w-4" aria-hidden="true" />
      </a>
    {/if}
  </dd>
</div>
