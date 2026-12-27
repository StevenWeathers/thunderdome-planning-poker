<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { downloadSql } from './diagramExport';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { DiagramNode } from '../../types/diagram';

  // Writes a data model diagram's tables as SQL
  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    /** the API path of what owns the diagrams */
    apiPrefix: string;
    diagramId: string;
    name: string;
    /** the table shapes of the diagram */
    tables: DiagramNode[];
    /** those chosen to start with, all when none are */
    selected?: string[];
    /** waits for what is drawn to be saved, as the server works from that */
    save: () => Promise<boolean>;
    onClose: () => void;
  }

  let { xfetch, notifications, apiPrefix, diagramId, name, tables, selected = [], save, onClose }: Props = $props();

  type Exported = {
    sql: string;
    tables: number;
    problems: { subject: string; reason: string }[];
    converted: { column: string; from: string; to: string }[];
  };

  const title = (node: DiagramNode) => node.text.split('\n')[0].trim();
  const named = $derived(tables.filter(title));

  // what is selected on the drawing when the dialog opens
  // svelte-ignore state_referenced_locally
  const start = tables.filter(t => title(t) && selected.includes(t.id)).map(t => t.id);
  // svelte-ignore state_referenced_locally
  let chosen = $state<string[]>(start.length ? start : tables.filter(title).map(t => t.id));
  let exported = $state.raw<Exported | null>(null);
  let dialect = $state('postgresql');
  let busy = $state(false);

  function reason({ subject, reason }: Exported['problems'][number]) {
    switch (reason) {
      case 'no_type':
        return $LL.diagramDdlNoType({ subject });
      case 'unknown_type':
        return $LL.diagramDdlUnknownType({ subject });
      case 'repeated':
        return $LL.diagramDdlRepeated({ subject });
      case 'hidden_columns':
        return $LL.diagramDdlHidden({ subject });
      case 'many_to_many':
        return $LL.diagramDdlManyToMany({ subject });
      case 'not_included':
        return $LL.diagramDdlNotIncluded({ subject });
      case 'unconnected':
        return $LL.diagramDdlUnconnected({ subject });
      case 'unkeyable':
        return $LL.diagramDdlUnkeyable({ subject });
      case 'no_columns':
        return $LL.diagramDdlNoColumns({ subject });
      case 'bad_default':
        return $LL.diagramDdlBadDefault({ subject });
      case 'bad_check':
        return $LL.diagramDdlBadCheck({ subject });
      case 'bad_index':
        return $LL.diagramDdlBadIndex({ subject });
      case 'bad_action':
        return $LL.diagramDdlBadAction({ subject });
      case 'no_database':
        return $LL.diagramDdlNoDatabase({ subject });
      default:
        return $LL.diagramDdlNoKeyColumn({ subject });
    }
  }

  async function submit(event: SubmitEvent) {
    event.preventDefault();
    if (busy) return;
    if (exported) {
      downloadSql(exported.sql, name);
      return;
    }
    if (!chosen.length) return;
    busy = true;
    try {
      if (!(await save())) {
        notifications.danger($LL.diagramSaveError());
        return;
      }
      // left unsaid when it is all of them, which keeps the address short
      const params = [
        ...(dialect === 'postgresql' ? [] : [`dialect=${dialect}`]),
        ...(chosen.length === named.length ? [] : [`ids=${chosen.map(encodeURIComponent).join(',')}`]),
      ];
      const query = params.length ? `?${params.join('&')}` : '';
      const res = await xfetch(`${apiPrefix}/diagrams/${diagramId}/sql${query}`);
      exported = (await res.json()).data;
    } catch {
      notifications.danger($LL.diagramDdlError());
    } finally {
      busy = false;
    }
  }
</script>

<Modal closeModal={onClose} ariaLabel={$LL.diagramDdlTitle()} widthClasses="md:w-2/3 lg:w-1/2">
  <form class="space-y-4 pt-8 text-gray-800 dark:text-gray-200" onsubmit={submit} data-testid="diagram-ddl">
    <h2 class="text-2xl font-semibold">{$LL.diagramDdlTitle()}</h2>

    {#if !exported}
      <p>{$LL.diagramDdlHelp()}</p>
      <label class="block">
        <span class="mb-1 block font-semibold">{$LL.diagramDdlDatabase()}</span>
        <select
          class="rounded border border-gray-300 bg-white p-2 pe-8 text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white"
          bind:value={dialect}
          data-testid="diagram-ddl-dialect"
        >
          <option value="postgresql">PostgreSQL</option>
          <option value="mysql">MySQL</option>
        </select>
      </label>
      <fieldset>
        <legend class="mb-1 font-semibold">
          {$LL.diagramSqlTables({ count: chosen.length, total: named.length })}
        </legend>
        <label class="mb-1 flex items-center gap-2">
          <input
            type="checkbox"
            checked={chosen.length === named.length}
            indeterminate={chosen.length > 0 && chosen.length < named.length}
            onchange={event => (chosen = event.currentTarget.checked ? named.map(t => t.id) : [])}
            data-testid="diagram-ddl-all"
          />
          {$LL.diagramSqlAll()}
        </label>
        <ul class="max-h-56 overflow-y-auto rounded border border-gray-300 p-2 dark:border-gray-600">
          {#each named as table (table.id)}
            <li>
              <label class="flex items-center gap-2">
                <input type="checkbox" value={table.id} bind:group={chosen} />
                <span class="break-all font-mono" dir="ltr">{title(table)}</span>
              </label>
            </li>
          {/each}
        </ul>
      </fieldset>
    {:else}
      <textarea
        class="h-64 w-full rounded border border-gray-300 bg-white p-2 font-mono text-sm text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white"
        dir="ltr"
        readonly
        spellcheck="false"
        aria-label={$LL.diagramSqlScript()}
        value={exported.sql}
        data-testid="diagram-ddl-script"></textarea>
      {#if exported.converted.length}
        <div class="text-sm" data-testid="diagram-ddl-converted">
          <p class="font-semibold">{$LL.diagramDdlConverted({ count: exported.converted.length })}</p>
          <ul class="max-h-40 list-disc overflow-y-auto ps-5">
            {#each exported.converted as change (change.column)}
              <li class="break-words"><span dir="ltr">{change.column}: {change.from} → {change.to}</span></li>
            {/each}
          </ul>
        </div>
      {/if}
      {#if exported.problems.length}
        <div class="text-sm" role="status" data-testid="diagram-ddl-problems">
          <p class="font-semibold">{$LL.diagramSqlSkipped({ count: exported.problems.length })}</p>
          <ul class="max-h-40 list-disc overflow-y-auto ps-5">
            {#each exported.problems as problem}
              <li class="break-words">{reason(problem)}</li>
            {/each}
          </ul>
        </div>
      {/if}
    {/if}

    <div class="flex justify-end gap-2">
      {#if exported}
        <HollowButton onClick={() => (exported = null)}>{$LL.diagramSqlBack()}</HollowButton>
      {/if}
      <SolidButton
        type="submit"
        disabled={busy || (exported ? !exported.tables : !chosen.length)}
        testid="diagram-ddl-submit"
      >
        {exported ? $LL.diagramDdlDownload() : $LL.diagramSqlPreview()}
      </SolidButton>
    </div>
  </form>
</Modal>
