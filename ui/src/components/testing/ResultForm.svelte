<script lang="ts">
  import HollowButton from '../global/HollowButton.svelte';
  import RichTextEditor from '../forms/RichTextEditor.svelte';
  import { resultName, resultStatuses } from './testing';
  import LL from '../../i18n/i18n-svelte';
  import type { TestResultStatus } from '../../types/testing';

  interface Props {
    saving?: boolean;
    uploadImage?: (file: File) => Promise<string>;
    onRecord: (status: TestResultStatus, note: string) => void;
  }

  let { saving = false, uploadImage, onRecord }: Props = $props();

  let note = $state('');
  let uploads = $state(0);

  const busy = (running: boolean) => (uploads = Math.max(0, uploads + (running ? 1 : -1)));
</script>

<div class="space-y-2">
  <span class="block text-sm font-bold text-gray-700 dark:text-gray-300">{$LL.testResultNote()}</span>
  <RichTextEditor
    content=""
    label={$LL.testResultNote()}
    id="testResultNote"
    onChange={(value: string) => (note = value)}
    onBusy={busy}
    formattingOnly={true}
    {uploadImage}
  />
  <div class="flex flex-wrap gap-2">
    {#each resultStatuses as status (status)}
      <HollowButton
        disabled={saving || uploads > 0}
        color={status === 'failed' ? 'red' : status === 'passed' ? 'green' : 'blue'}
        onClick={() => onRecord(status, note)}
        testid="test-record-{status}"
      >
        {resultName($LL, status)}
      </HollowButton>
    {/each}
  </div>
</div>
