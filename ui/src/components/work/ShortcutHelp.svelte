<script lang="ts">
  import Modal from '../global/Modal.svelte';
  import { keyLabels, pageActions, singleKeysEnabled, type PageAction } from './shortcuts';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    toggleClose: () => void;
    /** whether there is a command palette, and search, which come with Projects */
    palette?: boolean;
  }

  let { toggleClose, palette = true }: Props = $props();

  /** what a row's keys do, with each way of pressing for it */
  type Row = { label: string; keys: string[][] };

  // keys that type no character work with single keys turned off
  const works = (keys: string[], key?: string) => $singleKeysEnabled || (key ?? keys[0]).replace(/Shift\+|Ctrl\+/, '').split(' ')[0].length > 1;

  function rowsOf(actions: PageAction[]) {
    const rows: Row[] = [];
    for (const { key, label } of actions) {
      if (!key || !works([key], key)) {
        continue;
      }
      const row = rows.find(entry => entry.label === label);
      if (row) {
        row.keys.push(keyLabels(key));
      } else {
        rows.push({ label, keys: [keyLabels(key)] });
      }
    }

    return rows;
  }

  // only what the page offers is listed, so no one is told of what they can't do
  const groups = $derived.by(() => {
    const anywhere: Row[] = palette ? [{ label: $LL.shortcutPalette(), keys: [['Ctrl', 'K']] }] : [];
    if ($singleKeysEnabled) {
      if (palette) {
        anywhere.push({ label: $LL.shortcutSearch(), keys: [['/']] });
      }
      anywhere.push({ label: $LL.shortcutHelp(), keys: [['?']] });
    }
    const list = rowsOf($pageActions.filter(action => action.group === 'list'));
    if ($pageActions.some(action => action.group === 'list')) {
      list.push({ label: $LL.shortcutOpenItem(), keys: [['Enter']] });
    }

    return [
      { title: $LL.shortcutsGroupGeneral(), rows: anywhere },
      { title: $LL.shortcutsGroupGoTo(), rows: rowsOf($pageActions.filter(action => action.group === 'goto')) },
      { title: $LL.shortcutsGroupList(), rows: list },
      { title: $LL.shortcutsGroupItem(), rows: rowsOf($pageActions.filter(action => action.group === 'item')) },
      {
        title: $LL.shortcutsGroupPage(),
        rows: rowsOf($pageActions.filter(action => !action.group && action.key !== '?')),
      },
    ].filter(group => group.rows.length);
  });
</script>

<Modal closeModal={toggleClose} ariaLabel={$LL.shortcutsTitle()} widthClasses="md:w-2/3 lg:w-1/2">
  <div class="space-y-3 text-gray-800 dark:text-gray-200">
    <h2 class="pe-8 text-xl font-semibold dark:text-white">{$LL.shortcutsTitle()}</h2>
    <p class="text-sm text-gray-500 dark:text-gray-400">
      {$singleKeysEnabled ? $LL.shortcutsNote() : $LL.shortcutsOff()}
    </p>
    <div class="max-h-[60vh] space-y-4 overflow-y-auto" data-testid="shortcut-list">
      {#each groups as group (group.title)}
        <section>
          <h3 class="font-semibold dark:text-white">{group.title}</h3>
          <dl class="divide-y divide-gray-200 dark:divide-gray-700">
            {#each group.rows as row (row.label)}
              <div class="flex items-center justify-between gap-4 py-2">
                <dt>{row.label}</dt>
                <dd class="flex items-center gap-2" dir="ltr">
                  {#each row.keys as keys, way (way)}
                    {#if way > 0}
                      <span aria-hidden="true">/</span>
                    {/if}
                    <span class="flex gap-1">
                      {#each keys as key, at (at)}
                        <kbd
                          class="rounded border border-gray-300 bg-gray-100 px-2 py-0.5 font-mono text-sm dark:border-gray-600 dark:bg-gray-700"
                          >{key}</kbd
                        >
                      {/each}
                    </span>
                  {/each}
                </dd>
              </div>
            {/each}
          </dl>
        </section>
      {/each}
    </div>
  </div>
</Modal>
