<script lang="ts">
  import { untrack } from 'svelte';
  import { Plus, Trash2 } from '@lucide/svelte';
  import Modal from '../global/Modal.svelte';
  import SolidButton from '../global/SolidButton.svelte';
  import {
    columnName,
    editColumns,
    editConstraints,
    parseTable,
    tableText,
    type EditColumn,
    type EditConstraints,
  } from './diagramTable';
  import LL from '../../i18n/i18n-svelte';

  import type { DiagramData, DiagramKeyAction } from '../../types/diagram';

  // A table shape's columns as a form, in place of its text
  interface Props {
    data: DiagramData;
    /** the table shape edited */
    id: string;
    onSave: (name: string, columns: EditColumn[], constraints: EditConstraints) => void;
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

  // those unique together and indexed are written as lists of names
  const split = (list: string) => list.split(',').map(columnName).filter(Boolean);
  const numbered = (mark: string) => mark !== 'UQ';
  const groups = new Map<string, string[]>();
  for (const column of untrack(() => columns)) {
    for (const mark of column.unique.filter(numbered)) {
      groups.set(mark, [...(groups.get(mark) ?? []), column.name]);
    }
  }
  let together = $state([...groups.values()].map((names, key) => ({ key, columns: names.join(', ') })));
  const constraints = untrack(() => editConstraints(opened, id));
  let indexes = $state(
    constraints.indexes.map((index, key) => ({ key, columns: index.columns.join(', '), unique: !!index.unique })),
  );
  let checks = $state(constraints.checks.join('\n'));
  let listed = together.length + indexes.length;

  /** the column a name in a list is of, which may have been renamed here */
  const listedColumn = (name: string) =>
    columns.find(c => columnName(c.name).toLowerCase() === name.toLowerCase()) ??
    columns.find(c => c.was?.toLowerCase() === name.toLowerCase());

  const unknown = $derived(
    [...together, ...indexes].flatMap(list => split(list.columns)).find(name => !listedColumn(name)),
  );
  const checkList = $derived(
    checks
      .split('\n')
      .map(check => check.trim())
      .filter(Boolean),
  );
  const checkTooLong = $derived(checkList.length > 32 || checkList.some(check => check.length > 500));

  // the columns of the other tables, which these can refer to
  const others = $derived(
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
  /** what a column can refer to: the other tables' columns, and the rest of its own */
  const targets = (column: EditColumn) => [
    ...others,
    ...columns
      .filter(c => c !== column && columnName(c.name))
      .map(c => ({
        value: `${id} ${c.was ?? columnName(c.name)}`,
        label: `${name.trim()}.${columnName(c.name)}`,
      })),
  ];
  const actions = $derived<[DiagramKeyAction, string][]>([
    ['cascade', $LL.diagramTableCascade()],
    ['restrict', $LL.diagramTableRestrict()],
    ['setNull', $LL.diagramTableSetNull()],
    ['setDefault', $LL.diagramTableSetDefault()],
  ]);
  const types = ['bigint', 'boolean', 'date', 'int', 'jsonb', 'numeric', 'text', 'timestamptz', 'uuid', 'varchar(255)'];

  const names = $derived(columns.map(c => columnName(c.name).toLowerCase()).filter(Boolean));
  const repeated = $derived(new Set(names).size !== names.length);
  // as much as a shape's text holds
  const tooLong = $derived(tableText(was, name, columns).length > 2000);
  const valid = $derived(!!name.trim() && !repeated && !tooLong && !unknown && !checkTooLong);

  function add() {
    columns.push({ key: added++, name: '', type: '', primary: false, foreign: false, unique: [], required: false });
  }

  function refer(column: EditColumn, value: string) {
    const at = value.indexOf(' ');
    column.references = value ? { table: value.slice(0, at), column: value.slice(at + 1) } : undefined;
    column.foreign = !!value;
    if (!value) column.onDelete = column.onUpdate = undefined;
  }

  function submit(event: SubmitEvent) {
    event.preventDefault();
    if (!valid) return;
    const saved = $state.snapshot(columns).map(({ key: _, ...column }) => ({
      ...column,
      required: column.required || column.primary,
      unique: column.unique.filter(mark => mark === 'UQ'),
    }));
    together
      .map(list => split(list.columns).map(n => columns.indexOf(listedColumn(n)!)))
      .filter(group => group.length > 1)
      .forEach((group, i) => group.forEach(at => saved[at].unique.push(`UQ${i + 1}`)));
    onSave(name, saved, {
      checks: checkList,
      indexes: indexes.flatMap(index => {
        const names = split(index.columns).map(n => columnName(listedColumn(n)!.name));
        return names.length ? [{ columns: names, ...(index.unique && { unique: true }) }] : [];
      }),
    });
  }

  const inputClass =
    'w-full rounded border border-gray-300 bg-white p-1.5 text-sm text-gray-900 dark:border-gray-600 dark:bg-gray-900 dark:text-white';
</script>

{#snippet removeButton(of: string, run: () => void)}
  <button
    type="button"
    class="rounded p-1 text-gray-500 hover:bg-gray-200 hover:text-red-600 dark:hover:bg-gray-700"
    title={$LL.diagramTableRemove({ column: of })}
    aria-label={$LL.diagramTableRemove({ column: of })}
    onclick={run}
  >
    <Trash2 class="h-4 w-4" aria-hidden="true" />
  </button>
{/snippet}

{#snippet addButton(label: string, run: () => void)}
  <button
    type="button"
    class="flex items-center gap-1 text-sm text-blue-600 hover:underline dark:text-sky-400"
    onclick={run}
  >
    <Plus class="h-4 w-4" aria-hidden="true" />
    {label}
  </button>
{/snippet}

<Modal closeModal={onClose} ariaLabel={$LL.diagramTableEdit()} widthClasses="md:w-11/12 lg:w-3/4 xl:w-3/5">
  <form class="space-y-4 pt-8 text-gray-800 dark:text-gray-200" onsubmit={submit} data-testid="diagram-table-editor">
    <h2 class="text-xl font-semibold">{$LL.diagramTableEdit()}</h2>
    <label class="block">
      <span class="mb-1 block font-semibold">{$LL.diagramTableName()}</span>
      <input class={inputClass} dir="ltr" maxlength="200" bind:value={name} data-testid="diagram-table-name" />
    </label>

    <div class="overflow-x-auto">
      <table class="w-full min-w-[46rem] text-sm">
        <thead>
          <tr class="text-start">
            <th class="p-1 text-start">{$LL.diagramTableColumn()}</th>
            <th class="p-1 text-start">{$LL.diagramTableType()}</th>
            <th class="p-1" title={$LL.diagramTablePrimaryKey()}>PK</th>
            <th class="p-1" title={$LL.diagramTableForeignKey()}>FK</th>
            <th class="p-1" title={$LL.diagramTableUnique()}>UQ</th>
            <th class="p-1" title={$LL.diagramTableRequired()}>NN</th>
            <th class="p-1 text-start">{$LL.diagramTableDefault()}</th>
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
              </td>
              <td class="p-1 text-center">
                <input
                  type="checkbox"
                  aria-label="{$LL.diagramTableRequired()}: {row}"
                  checked={column.required || column.primary}
                  disabled={column.primary}
                  onchange={event => (column.required = event.currentTarget.checked)}
                />
              </td>
              <td class="p-1">
                <input
                  class={inputClass}
                  dir="ltr"
                  maxlength="500"
                  aria-label="{$LL.diagramTableDefault()}: {row}"
                  bind:value={column.default}
                />
              </td>
              <td class="min-w-[15rem] p-1">
                <select
                  class={inputClass}
                  dir="ltr"
                  aria-label="{$LL.diagramTableReferences()}: {row}"
                  value={column.references ? `${column.references.table} ${column.references.column}` : ''}
                  onchange={event => refer(column, event.currentTarget.value)}
                >
                  <option value="">{$LL.diagramTableNoReference()}</option>
                  {#each targets(column) as target (target.value)}
                    <option value={target.value}>{target.label}</option>
                  {/each}
                </select>
                {#if column.references}
                  {#each [['onDelete', $LL.diagramTableOnDelete()], ['onUpdate', $LL.diagramTableOnUpdate()]] as const as [field, label] (field)}
                    <label class="mt-1 flex items-center gap-1 text-xs">
                      <span class="w-16 shrink-0">{label}</span>
                      <select
                        class={inputClass}
                        aria-label="{label}: {row}"
                        value={column[field] ?? ''}
                        onchange={event =>
                          (column[field] = (event.currentTarget.value || undefined) as DiagramKeyAction | undefined)}
                      >
                        <option value="">{$LL.diagramTableNoAction()}</option>
                        {#each actions as [value, action] (value)}
                          <option {value}>{action}</option>
                        {/each}
                      </select>
                    </label>
                  {/each}
                {/if}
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

    <fieldset class="space-y-2">
      <legend class="mb-1 font-semibold">{$LL.diagramTableTogether()}</legend>
      {#each together as list, i (list.key)}
        <div class="flex items-center gap-2">
          <input
            class={inputClass}
            dir="ltr"
            placeholder={$LL.diagramTableColumnList()}
            aria-label="{$LL.diagramTableTogether()} {i + 1}"
            bind:value={list.columns}
          />
          {@render removeButton(`${$LL.diagramTableTogether()} ${i + 1}`, () => together.splice(i, 1))}
        </div>
      {/each}
      {@render addButton($LL.diagramTableAddTogether(), () => together.push({ key: listed++, columns: '' }))}
    </fieldset>

    <fieldset class="space-y-2">
      <legend class="mb-1 font-semibold">{$LL.diagramTableIndexes()}</legend>
      {#each indexes as index, i (index.key)}
        <div class="flex items-center gap-2">
          <input
            class={inputClass}
            dir="ltr"
            placeholder={$LL.diagramTableColumnList()}
            aria-label="{$LL.diagramTableIndexes()} {i + 1}"
            bind:value={index.columns}
          />
          <label class="flex items-center gap-1 text-sm">
            <input type="checkbox" bind:checked={index.unique} />
            {$LL.diagramTableUnique()}
          </label>
          {@render removeButton(`${$LL.diagramTableIndexes()} ${i + 1}`, () => indexes.splice(i, 1))}
        </div>
      {/each}
      {@render addButton($LL.diagramTableAddIndex(), () =>
        indexes.push({ key: listed++, columns: '', unique: false }),
      )}
    </fieldset>

    <label class="block">
      <span class="mb-1 block font-semibold">{$LL.diagramTableChecks()}</span>
      <textarea
        class={inputClass}
        dir="ltr"
        rows="3"
        placeholder={$LL.diagramTableCheckHint()}
        bind:value={checks}
        data-testid="diagram-table-checks"></textarea>
    </label>

    {#if repeated || tooLong || unknown || checkTooLong}
      <p class="text-sm text-red-700 dark:text-red-400" role="alert">
        {repeated
          ? $LL.diagramTableRepeated()
          : unknown
            ? $LL.diagramTableNoColumn({ column: unknown })
            : checkTooLong
              ? $LL.diagramTableCheckTooLong()
              : $LL.diagramTableTooLong()}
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
