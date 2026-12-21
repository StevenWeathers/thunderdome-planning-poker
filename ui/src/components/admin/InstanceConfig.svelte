<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import HeadCol from '../table/HeadCol.svelte';
  import RowCol from '../table/RowCol.svelte';
  import Table from '../table/Table.svelte';
  import TableContainer from '../table/TableContainer.svelte';
  import TableNav from '../table/TableNav.svelte';
  import TableRow from '../table/TableRow.svelte';

  import type { ConfigSection, ConfigSetting } from '../../types/system';

  interface Props {
    sections: ConfigSection[];
  }

  let { sections }: Props = $props();

  const titles = $derived<Record<string, string>>({
    features: $LL.systemConfigFeatures(),
    sign_in: $LL.systemConfigSignIn(),
    organizations_and_api: $LL.systemConfigOrganizations(),
    data_and_defaults: $LL.systemConfigData(),
  });

  function display({ value }: ConfigSetting) {
    if (typeof value === 'boolean') return value ? $LL.systemOn() : $LL.systemOff();

    const text = Array.isArray(value) ? value.join(', ') : String(value);
    return text || $LL.systemConfigNotSet();
  }
</script>

<TableContainer>
  <TableNav title={$LL.systemConfig()} createBtnEnabled={false} />
  <p class="px-4 pb-4 text-sm text-gray-500 dark:text-gray-400">{$LL.systemConfigHelp()}</p>

  {#each sections as section (section.key)}
    <h3 class="px-4 pb-2 pt-4 font-semibold dark:text-white">{titles[section.key] ?? section.key}</h3>
    <Table>
      {#snippet header()}
        <tr>
          <HeadCol>{$LL.systemConfigSetting()}</HeadCol>
          <HeadCol>{$LL.systemConfigValue()}</HeadCol>
        </tr>
      {/snippet}
      {#snippet body({ class: className })}
        <tbody class={className}>
          {#each section.settings as setting, i (setting.name)}
            <TableRow itemIndex={i}>
              <RowCol><code dir="ltr">{setting.name}</code></RowCol>
              <RowCol>
                <div class="min-w-[10rem] whitespace-normal break-words">
                  <span dir="auto">{display(setting)}</span>
                  {#if setting.inactive}
                    <span
                      class="ms-2 inline-block rounded bg-amber-100 px-2 text-xs font-semibold text-amber-900 dark:bg-amber-900/40 dark:text-amber-200"
                    >
                      {$LL.systemConfigInactive()}
                    </span>
                  {/if}
                </div>
              </RowCol>
            </TableRow>
          {/each}
        </tbody>
      {/snippet}
    </Table>
  {/each}
</TableContainer>
