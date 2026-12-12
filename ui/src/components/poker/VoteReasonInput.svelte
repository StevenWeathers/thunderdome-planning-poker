<script lang="ts">
  import { MessageSquareText } from '@lucide/svelte';
  import LL from '../../i18n/i18n-svelte';
  import TextInput from '../forms/TextInput.svelte';

  interface Props {
    value?: string;
    id: string;
    disabled?: boolean;
    /** the reason is settled, on leaving the box */
    onCommit?: (value: string) => void;
  }

  let { value = $bindable(''), id, disabled = false, onCommit = () => {} }: Props = $props();

  const MAX_LENGTH = 280;
</script>

<div
  class="-mt-2 mb-8 rounded-lg bg-white dark:bg-gray-800 shadow-lg border-s-4 border-indigo-500 dark:border-sky-400 p-4"
  data-testid="vote-reason-field"
>
  <label class="mb-2 block font-semibold text-gray-800 dark:text-gray-200" for={id}>
    {$LL.pokerVoteReason()}
  </label>
  <TextInput
    {id}
    bind:value
    icon={MessageSquareText}
    iconPosition="start"
    class="!py-2 !text-base"
    maxlength={MAX_LENGTH}
    {disabled}
    onblur={() => onCommit(value.trim())}
    onkeydown={(e: KeyboardEvent) => {
      if (e.key === 'Enter') {
        e.preventDefault();
        onCommit(value.trim());
      }
    }}
    data-testid="vote-reason-input"
  />
</div>
