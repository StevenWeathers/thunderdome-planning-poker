<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import LL from '../../i18n/i18n-svelte';
  import { StoryboardImportMaxRows } from './csvImport';
  import { csvExample, jsonExample, parseStoryboardFile, xmlExample } from './fileImport';
  import type { StoryboardImportIssue, StoryboardImportResult, StoryboardImportRow } from '../../types/storyboard';

  interface Props {
    storyboardId: string;
    xfetch: any;
    notifications: any;
    closeModal: () => void;
  }

  let { storyboardId, xfetch, notifications, closeModal }: Props = $props();

  let rows: StoryboardImportRow[] = $state([]);
  let preview: StoryboardImportResult | null = $state(null);
  let problem = $state('');
  let working = $state(false);

  const api = $derived(`/api/storyboards/${storyboardId}/import`);

  // what a code the server gave for a row says, in the reader's language
  function issueText(code: string): string {
    const messages: Record<string, () => string> = {
      name_required: () => $LL.storyboardImportNameRequired(),
      name_too_long: () => $LL.storyboardImportNameTooLong(),
      points_dropped: () => $LL.storyboardImportPointsDropped(),
      color_unknown: () => $LL.storyboardImportColorUnknown(),
      link_invalid: () => $LL.storyboardImportLinkInvalid(),
      due_invalid: () => $LL.storyboardImportDueInvalid(),
      release_unknown: () => $LL.storyboardImportReleaseUnknown(),
      assignee_unknown: () => $LL.storyboardImportAssigneeUnknown(),
      assignee_ambiguous: () => $LL.storyboardImportAssigneeAmbiguous(),
      labels_dropped: () => $LL.storyboardImportLabelsDropped(),
      label_limit: () => $LL.storyboardImportLabelLimit(),
      criteria_dropped: () => $LL.storyboardImportCriteriaDropped(),
      activity_dropped: () => $LL.storyboardImportActivityDropped(),
    };

    return (messages[code] ?? (() => code))();
  }

  // rows are counted from the first line below the header, which is line 2 of the file
  const issueLine = (issue: StoryboardImportIssue) =>
    $LL.storyboardImportRow({ row: issue.row + 1, message: issueText(issue.code) });

  async function send(dryRun: boolean): Promise<StoryboardImportResult> {
    const res = await xfetch(api, { method: 'POST', body: { rows, dryRun } });
    const result = await res.json();

    return result.data;
  }

  async function chooseFile(event: Event) {
    const file = (event.target as HTMLInputElement).files?.[0];
    preview = null;
    problem = '';
    rows = [];
    if (!file) {
      return;
    }

    const parsed = parseStoryboardFile(file.name, await file.text());
    if ('error' in parsed) {
      problem = {
        columns: $LL.storyboardImportColumns(),
        empty: $LL.storyboardImportEmpty(),
        invalid: $LL.storyboardImportInvalid(),
      }[parsed.error];
      return;
    }
    if (parsed.rows.length > StoryboardImportMaxRows) {
      problem = $LL.storyboardImportTooMany({ max: StoryboardImportMaxRows });
      return;
    }

    rows = parsed.rows;
    working = true;
    try {
      preview = await send(true);
    } catch {
      problem = $LL.storyboardImportFailed();
    } finally {
      working = false;
    }
  }

  async function runImport() {
    working = true;
    try {
      const result = await send(false);
      if (result.applied) {
        notifications.success($LL.storyboardImportDone());
        closeModal();
      } else {
        preview = result;
      }
    } catch {
      notifications.danger($LL.storyboardImportFailed());
    } finally {
      working = false;
    }
  }

  const canImport = $derived(preview !== null && preview.errors.length === 0 && !working);
</script>

<Modal {closeModal} ariaLabel={$LL.storyboardImportTitle()} widthClasses="md:w-4/5 lg:w-1/2">
  <div class="space-y-4" data-testid="import-modal">
    <h2 class="text-2xl font-rajdhani text-gray-900 dark:text-white">{$LL.storyboardImportTitle()}</h2>
    <p class="text-gray-600 dark:text-gray-300">{$LL.storyboardImportDescription()}</p>

    <div>
      <label for="import-file" class="block font-semibold mb-1 text-gray-700 dark:text-gray-300">
        {$LL.storyboardImportFile()}
      </label>
      <input
        id="import-file"
        type="file"
        accept=".csv,.json,.xml,text/csv,application/json,application/xml,text/xml"
        onchange={chooseFile}
        data-testid="import-file"
        class="block w-full text-gray-700 dark:text-gray-300"
      />
    </div>

    <details class="text-gray-700 dark:text-gray-300" data-testid="import-format">
      <summary class="cursor-pointer font-semibold">{$LL.storyboardImportFormat()}</summary>
      <div class="mt-2 space-y-3">
        <p>{$LL.storyboardImportFormatIntro()}</p>
        {#each [{ name: 'CSV', example: csvExample, note: $LL.storyboardImportFormatCsv() }, { name: 'JSON', example: jsonExample, note: $LL.storyboardImportFormatJson() }, { name: 'XML', example: xmlExample, note: $LL.storyboardImportFormatXml() }] as format}
          <div>
            <p class="font-semibold">{format.name}</p>
            <p class="text-sm">{format.note}</p>
            <pre
              class="mt-1 p-2 text-xs overflow-auto max-h-48 bg-gray-100 dark:bg-gray-900 rounded"
              dir="ltr"
              data-testid="import-example-{format.name.toLowerCase()}">{format.example}</pre>
          </div>
        {/each}
      </div>
    </details>

    {#if problem}
      <p class="text-red-600 dark:text-red-400" role="alert" data-testid="import-problem">{problem}</p>
    {/if}

    {#if preview}
      <div class="space-y-3" data-testid="import-preview">
        <p class="font-semibold text-gray-800 dark:text-gray-100" data-testid="import-summary">
          {$LL.storyboardImportSummary({
            stories: preview.stories,
            goals: preview.goals,
            columns: preview.columns,
            labels: preview.labels,
          })}
        </p>

        {#if preview.errors.length > 0}
          <div role="alert" data-testid="import-errors">
            <p class="font-semibold text-red-600 dark:text-red-400">{$LL.storyboardImportErrors()}</p>
            <ul class="list-disc ps-6 max-h-40 overflow-y-auto text-red-700 dark:text-red-300">
              {#each preview.errors as issue}
                <li>{issueLine(issue)}</li>
              {/each}
            </ul>
          </div>
        {/if}

        {#if preview.warnings.length > 0}
          <div data-testid="import-warnings">
            <p class="font-semibold text-yellow-700 dark:text-yellow-400">{$LL.storyboardImportWarnings()}</p>
            <ul class="list-disc ps-6 max-h-40 overflow-y-auto text-gray-700 dark:text-gray-300">
              {#each preview.warnings as issue}
                <li>{issueLine(issue)}</li>
              {/each}
            </ul>
          </div>
        {/if}
      </div>
    {/if}

    <div class="flex justify-end">
      <SolidButton onClick={runImport} disabled={!canImport} testid="import-run">
        {$LL.storyboardImportAction()}
      </SolidButton>
    </div>
  </div>
</Modal>
