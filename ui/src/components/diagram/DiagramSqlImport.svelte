<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';
  import LL from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { DiagramOp } from '../../types/diagram';

  // Makes a diagram of the tables of a SQL script, or adds them to one
  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectId: string;
    onDone?: (diagramId: string) => void;
    /** the open diagram to add the tables to, in place of making one */
    into?: {
      diagramId: string;
      /** waits for what is drawn to be saved, as the server works from that */
      save: () => Promise<boolean>;
      apply: (ops: DiagramOp[]) => void;
    };
    onClose: () => void;
  }

  let { xfetch, notifications, projectId, onDone = () => {}, into, onClose }: Props = $props();

  type Changes = {
    ops: DiagramOp[];
    added: string[];
    updated: string[];
    connectors: number;
    missingTables: string[];
    missingConnectors: string[];
    skipped: Skipped[];
  };
  type Table = { name: string; columns: number; references: string[] };
  type Skipped = { statement: string; reason: string; count: number };

  // the server's limits
  const MAX_BYTES = 2 * 1024 * 1024;
  const MAX_SHAPES = 500;

  let sql = $state('');
  let tables = $state.raw<Table[] | null>(null);
  let skipped = $state.raw<Skipped[]>([]);
  let chosen = $state<string[]>([]);
  let keysOnly = $state(false);
  let name = $state($LL.diagramSqlDefaultName());
  let busy = $state(false);
  let updateColumns = $state(false);
  let changes = $state.raw<Changes | null>(null);

  const path = $derived(`/api/projects/${projectId}/diagram-sql`);
  const tooMany = $derived(chosen.length > MAX_SHAPES);
  const ready = $derived(!busy && chosen.length > 0 && !tooMany && (!!into || Boolean(name.trim())));
  const names = (list: string[]) => list.join(', ');

  function reason(entry: Skipped) {
    const { statement, count } = entry;
    switch (entry.reason) {
      case 'unreadable':
        return $LL.diagramSqlUnreadable({ statement, count });
      case 'unknown_table':
        return $LL.diagramSqlUnknownTable({ statement });
      case 'self_reference':
        return $LL.diagramSqlSelfReference({ statement });
      case 'truncated':
        return $LL.diagramSqlTruncated({ statement });
      default:
        return $LL.diagramSqlUnsupported({ statement, count });
    }
  }

  async function open(event: Event & { currentTarget: HTMLInputElement }) {
    const file = event.currentTarget.files?.[0];
    if (!file) return;
    // SQL Server's tools save UTF-16, two bytes a character
    if (file.size > MAX_BYTES * 2) {
      notifications.danger($LL.diagramSqlTooLarge());
      return;
    }
    const bytes = new Uint8Array(await file.arrayBuffer());
    const encoding =
      bytes[0] === 0xff && bytes[1] === 0xfe ? 'utf-16le' : bytes[0] === 0xfe && bytes[1] === 0xff ? 'utf-16be' : 'utf-8';
    sql = new TextDecoder(encoding).decode(bytes);
  }

  /** sends the script, saying why when it can't be done */
  async function send(url: string, body: Record<string, unknown>) {
    if (new Blob([JSON.stringify(body)]).size > MAX_BYTES) {
      notifications.danger($LL.diagramSqlTooLarge());
      return null;
    }
    busy = true;
    try {
      const res = await xfetch(url, { body });

      return (await res.json()).data;
    } catch (error: any) {
      const code = await apiErrorCode(error);
      notifications.danger(
        code === 'DIAGRAM_FULL'
          ? $LL.diagramSqlFull()
          : code === 'DIAGRAM_LIMIT_REACHED'
          ? $LL.diagramLimit()
          : code === 'REQUEST_TOO_LARGE'
            ? $LL.diagramSqlTooLarge()
            : $LL.diagramSqlError(),
      );

      return null;
    } finally {
      busy = false;
    }
  }

  async function find() {
    const found = await send(`${path}/tables`, { sql });
    if (!found) return;
    tables = found.tables;
    skipped = found.skipped;
    chosen = found.tables.map((table: Table) => table.name);
  }

  async function submit(event: SubmitEvent) {
    event.preventDefault();
    if (busy) return;
    if (!tables?.length) {
      if (sql.trim()) await find();
      return;
    }
    if (!ready) return;
    if (into) return add();
    const made = await send(path, { sql, name: name.trim(), tables: chosen, keysOnly });
    if (made) onDone(made.diagram.id);
  }

  /** shows what adding the chosen tables changes, then makes the changes */
  async function add() {
    if (changes) {
      into!.apply(changes.ops);
      onClose();
      return;
    }
    busy = true;
    if (!(await into!.save())) {
      busy = false;
      notifications.danger($LL.diagramSaveError());
      return;
    }
    changes = await send(`/api/projects/${projectId}/diagrams/${into!.diagramId}/sql`, {
      sql,
      tables: chosen,
      keysOnly,
      updateColumns,
    });
  }

  const field =
    'w-full rounded border border-gray-300 bg-white p-2 text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white';
</script>

<Modal closeModal={onClose} ariaLabel={into ? $LL.diagramSqlAdd() : $LL.diagramSqlTitle()} widthClasses="md:w-2/3 lg:w-1/2">
  <form class="space-y-4 pt-8 text-gray-800 dark:text-gray-200" onsubmit={submit} data-testid="diagram-sql">
    <h2 class="text-2xl font-semibold">{into ? $LL.diagramSqlAdd() : $LL.diagramSqlTitle()}</h2>

    {#if changes}
      <div class="space-y-2 break-words" role="status" data-testid="diagram-sql-changes">
        {#if !changes.ops.length}
          <p>{$LL.diagramSqlNoChanges()}</p>
        {/if}
        {#if changes.added.length}
          <p>{$LL.diagramSqlAdded({ tables: names(changes.added) })}</p>
        {/if}
        {#if changes.updated.length}
          <p>{$LL.diagramSqlUpdated({ tables: names(changes.updated) })}</p>
        {/if}
        {#if changes.connectors}
          <p>{$LL.diagramSqlConnectors({ count: changes.connectors })}</p>
        {/if}
        {#if changes.missingTables.length}
          <p>{$LL.diagramSqlMissingTables({ tables: names(changes.missingTables) })}</p>
        {/if}
        {#if changes.missingConnectors.length}
          <p>{$LL.diagramSqlMissingConnectors({ connectors: names(changes.missingConnectors) })}</p>
        {/if}
      </div>
    {:else if !tables?.length}
      <p>{$LL.diagramSqlHelp()}</p>
      <label class="block">
        <span class="mb-1 block font-semibold">{$LL.diagramSqlScript()}</span>
        <textarea
          class="{field} h-64 font-mono text-sm"
          dir="ltr"
          spellcheck="false"
          bind:value={sql}
          oninput={() => (tables = null)}
          data-testid="diagram-sql-script"></textarea>
      </label>
      <label class="block">
        <span class="mb-1 block font-semibold">{$LL.diagramSqlFile()}</span>
        <input type="file" accept=".sql,.ddl,.txt" onchange={open} data-testid="diagram-sql-file" />
      </label>
      {#if tables}
        <p role="status" class="text-red-600 dark:text-red-400">{$LL.diagramSqlNoTables()}</p>
      {/if}
    {:else}
      <fieldset>
        <legend class="mb-1 font-semibold">
          {$LL.diagramSqlTables({ count: chosen.length, total: tables.length })}
        </legend>
        <label class="mb-1 flex items-center gap-2">
          <input
            type="checkbox"
            checked={chosen.length === tables.length}
            indeterminate={chosen.length > 0 && chosen.length < tables.length}
            onchange={event => (chosen = event.currentTarget.checked ? tables!.map(table => table.name) : [])}
            data-testid="diagram-sql-all"
          />
          {$LL.diagramSqlAll()}
        </label>
        <ul class="max-h-56 overflow-y-auto rounded border border-gray-300 p-2 dark:border-gray-600">
          {#each tables as table (table.name)}
            <li>
              <label class="flex flex-wrap items-center gap-x-2">
                <input type="checkbox" value={table.name} bind:group={chosen} />
                <span class="break-all font-mono" dir="ltr">{table.name}</span>
                <span class="text-sm text-gray-600 dark:text-gray-400">
                  {$LL.diagramSqlColumns({ count: table.columns })}
                  {#if table.references.length}
                    · {$LL.diagramSqlReferences({ tables: table.references.join(', ') })}
                  {/if}
                </span>
              </label>
            </li>
          {/each}
        </ul>
      </fieldset>
      {#if tooMany}
        <p role="status" class="text-red-600 dark:text-red-400">{$LL.diagramSqlTooMany({ max: MAX_SHAPES })}</p>
      {/if}
      <label class="flex items-center gap-2">
        <input type="checkbox" bind:checked={keysOnly} data-testid="diagram-sql-keys" />
        {$LL.diagramSqlKeysOnly()}
      </label>
      {#if into}
        <label class="flex items-center gap-2">
          <input type="checkbox" bind:checked={updateColumns} data-testid="diagram-sql-update" />
          {$LL.diagramSqlUpdate()}
        </label>
      {:else}
        <label class="block">
          <span class="mb-1 block font-semibold">{$LL.name()}</span>
          <input type="text" class={field} maxlength="200" bind:value={name} data-testid="diagram-sql-name" />
        </label>
      {/if}
    {/if}

    {#if skipped.length && tables}
      <details class="text-sm" data-testid="diagram-sql-skipped">
        <summary class="cursor-pointer">{$LL.diagramSqlSkipped({ count: skipped.length })}</summary>
        <ul class="max-h-40 list-disc overflow-y-auto ps-5">
          {#each skipped as entry}
            <li class="break-words">{reason(entry)}</li>
          {/each}
        </ul>
      </details>
    {/if}

    <div class="flex justify-end gap-2">
      {#if tables?.length}
        <HollowButton onClick={() => (changes ? (changes = null) : (tables = null))} disabled={busy}>
          {$LL.diagramSqlBack()}
        </HollowButton>
        <SolidButton type="submit" disabled={!ready || changes?.ops.length === 0} testid="diagram-sql-create">
          {!into ? $LL.diagramCreate() : changes ? $LL.diagramSqlApply() : $LL.diagramSqlPreview()}
        </SolidButton>
      {:else}
        <SolidButton type="submit" disabled={busy || !sql.trim()} testid="diagram-sql-find">
          {$LL.diagramSqlFind()}
        </SolidButton>
      {/if}
    </div>
  </form>
</Modal>
