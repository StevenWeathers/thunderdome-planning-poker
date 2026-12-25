<script lang="ts">
  import { untrack } from 'svelte';
  import { Plus, Trash2 } from '@lucide/svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import { columnName, editColumns, parseTable, tableText, type EditColumn } from './diagramTable';
  import LL from '../../i18n/i18n-svelte';

  import type { DiagramData } from '../../types/diagram';

  // A table shape's columns as a form, in place of its text
  interface Props {
    data: DiagramData;
    /** the table shape edited */
    id: string;
    onSave: (name: string, columns: EditColumn[]) => void;
    onClose: () => void;
  }

  let { data, id, onSave, onClose }: Props = $props();

  // as it was when opened, so that what others change meanwhile doesn't take away what is being typed
  const opened = untrack(() => data);
  const was = untrack(() => opened.nodes.find(n => n.id === id)?.text ?? '');
  let name = $state(parseTable(was).name);
  let columns = $state<(EditColumn & { key: number })[]>(
    untrack(() => editColumns(opened, id)).map((column, key) => ({ ...column, key })),
  );
  let added = columns.length;

  // the columns of the other tables, which these can refer to
  const targets = $derived(
    data.nodes.flatMap(node => {
      if (node.type !== 'table' || node.id === id) return [];
      const table = parseTable(node.text);
      return table.name
        ? table.columns.map(column => ({
            value: `${node.id} ${column.name}`,
            label: `${table.name}.${column.name}`,
          }))
        : [];
    }),
  );
  const types = ['bigint', 'boolean', 'date', 'int', 'jsonb', 'numeric', 'text', 'timestamptz', 'uuid', 'varchar(255)'];

  const names = $derived(columns.map(c => columnName(c.name).toLowerCase()).filter(Boolean));
  const repeated = $derived(new Set(names).size !== names.length);
  // as much as a shape's text holds
  const tooLong = $derived(tableText(was, name, columns).length > 2000);
  const valid = $derived(!!name.trim() && !repeated && !tooLong);

  function add() {
    columns.push({ key: added++, name: '', type: '', primary: false, foreign: false, unique: [] });
  }

  function refer(column: EditColumn, value: string) {
    const at = value.indexOf(' ');
    column.references = value ? { table: value.slice(0, at), column: value.slice(at + 1) } : undefined;
    column.foreign = !!value;
  }

  function submit(event: SubmitEvent) {
    event.preventDefault();
    if (!valid) return;
    onSave(
      name,
      $state.snapshot(columns).map(({ key: _, ...column }) => column),
    );
  }

  const inputClass =
    'w-full rounded border border-gray-300 bg-white p-1.5 text-sm text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white';
</script>

<Modal closeModal={onClose} ariaLabel={$LL.diagramTableEdit()} widthClasses="md:w-11/12 lg:w-3/4 xl:w-3/5">
  <form class="space-y-4 pt-8 text-gray-800 dark:text-gray-200" onsubmit={submit} data-testid="diagram-table-editor">
    <h2 class="text-xl font-semibold">{$LL.diagramTableEdit()}</h2>
    <label class="block">
      <span class="mb-1 block font-semibold">{$LL.diagramTableName()}</span>
      <input class={inputClass} dir="ltr" maxlength="200" bind:value={name} data-testid="diagram-table-name" />
    </label>

    <div class="overflow-x-auto">
      <table class="w-full min-w-[36rem] text-sm">
        <thead>
          <tr class="text-start">
            <th class="p-1 text-start">{$LL.diagramTableColumn()}</th>
            <th class="p-1 text-start">{$LL.diagramTableType()}</th>
            <th class="p-1" title={$LL.diagramTablePrimaryKey()}>PK</th>
            <th class="p-1" title={$LL.diagramTableForeignKey()}>FK</th>
            <th class="p-1" title={$LL.diagramTableUnique()}>UQ</th>
            <th class="p-1 text-start">{$LL.diagramTableReferences()}</th>
            <th></th>
          </tr>
        </thead>
        <tbody>
          {#each columns as column, i (column.key)}
            {@const row = column.name || String(i + 1)}
            <tr data-testid="diagram-table-row">
              <td class="p-1">
                <input
                  class={inputClass}
                  dir="ltr"
                  maxlength="200"
                  aria-label="{$LL.diagramTableColumn()} {i + 1}"
                  bind:value={column.name}
                />
              </td>
              <td class="p-1">
                <input
                  class={inputClass}
                  dir="ltr"
                  maxlength="200"
                  list="diagram-column-types"
                  aria-label="{$LL.diagramTableType()}: {row}"
                  bind:value={column.type}
                />
              </td>
              <td class="p-1 text-center">
                <input
                  type="checkbox"
                  aria-label="{$LL.diagramTablePrimaryKey()}: {row}"
                  bind:checked={column.primary}
                />
              </td>
              <td class="p-1 text-center">
                <input
                  type="checkbox"
                  aria-label="{$LL.diagramTableForeignKey()}: {row}"
                  disabled={!!column.references}
                  bind:checked={column.foreign}
                />
              </td>
              <td class="whitespace-nowrap p-1 text-center">
                <input
                  type="checkbox"
                  aria-label="{$LL.diagramTableUnique()}: {row}"
                  checked={column.unique.includes('UQ')}
                  onchange={event => {
                    const others = column.unique.filter(mark => mark !== 'UQ');
                    column.unique = event.currentTarget.checked ? ['UQ', ...others] : others;
                  }}
                />
                <!-- those unique together are kept as they are -->
                <span class="text-xs text-gray-500">{column.unique.filter(mark => mark !== 'UQ').join(' ')}</span>
              </td>
              <td class="p-1">
                <select
                  class={inputClass}
                  dir="ltr"
                  aria-label="{$LL.diagramTableReferences()}: {row}"
                  value={column.references ? `${column.references.table} ${column.references.column}` : ''}
                  onchange={event => refer(column, event.currentTarget.value)}
                >
                  <option value="">{$LL.diagramTableNoReference()}</option>
                  {#each targets as target (target.value)}
                    <option value={target.value}>{target.label}</option>
                  {/each}
                </select>
              </td>
              <td class="p-1">
                <button
                  type="button"
                  class="rounded p-1 text-gray-500 hover:bg-gray-200 hover:text-red-600 dark:hover:bg-gray-700"
                  title={$LL.diagramTableRemove({ column: row })}
                  aria-label={$LL.diagramTableRemove({ column: row })}
                  onclick={() => columns.splice(i, 1)}
                >
                  <Trash2 class="h-4 w-4" aria-hidden="true" />
                </button>
              </td>
            </tr>
          {/each}
        </tbody>
      </table>
    </div>
    <datalist id="diagram-column-types">
      {#each types as type (type)}
        <option value={type}></option>
      {/each}
    </datalist>

    {#if repeated || tooLong}
      <p class="text-sm text-red-700 dark:text-red-400" role="alert">
        {repeated ? $LL.diagramTableRepeated() : $LL.diagramTableTooLong()}
      </p>
    {/if}
    <div class="flex items-center justify-between gap-2">
      <button
        type="button"
        class="flex items-center gap-1 text-blue-600 hover:underline dark:text-sky-400"
        onclick={add}
        data-testid="diagram-table-add"
      >
        <Plus class="h-4 w-4" aria-hidden="true" />
        {$LL.diagramTableAdd()}
      </button>
      <SolidButton type="submit" disabled={!valid} testid="diagram-table-save">{$LL.save()}</SolidButton>
    </div>
  </form>
</Modal>
