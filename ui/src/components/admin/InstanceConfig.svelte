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

  // the setting whose reason is showing
  let open = $state('');

  const titles = $derived<Record<string, string>>({
    features: $LL.systemConfigFeatures(),
    sign_in: $LL.systemConfigSignIn(),
    organizations_and_api: $LL.systemConfigOrganizations(),
    data_and_defaults: $LL.systemConfigData(),
  });

  const reasons = $derived<Record<string, string>>({
    poker_disabled: $LL.systemConfigNeedsPoker(),
    storyboard_disabled: $LL.systemConfigNeedsStoryboard(),
    project_disabled: $LL.systemConfigNeedsProject(),
    wiki_disabled: $LL.systemConfigNeedsWiki(),
    project_and_wiki_disabled: $LL.systemConfigNeedsProjectOrWiki(),
    project_wiki_and_organizations_disabled: $LL.systemConfigNeedsProjectWikiOrOrgs(),
    organizations_disabled: $LL.systemConfigNeedsOrgs(),
    external_api_disabled: $LL.systemConfigNeedsExternalApi(),
    mcp_disabled: $LL.systemConfigNeedsMcp(),
    external_storage_not_configured: $LL.systemConfigNeedsExternalStorage(),
    smtp_disabled: $LL.systemConfigNeedsSmtp(),
    auth_method_not_normal: $LL.systemConfigNeedsNormalAuth(),
    no_identity_provider: $LL.systemConfigNeedsIdentityProvider(),
    magic_link_disabled: $LL.systemConfigNeedsMagicLink(),
    magic_link_required: $LL.systemConfigNeedsRequiredMagicLink(),
    passkey_domain_invalid: $LL.systemConfigNeedsPasskeyDomain(),
    default_encryption_key: $LL.systemConfigNeedsEncryptionKey(),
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
                  {#if setting.inactiveReason}
                    {@const whyId = `why-${setting.name}`}
                    <!-- svelte-ignore a11y_no_static_element_interactions -->
                    <span
                      class="relative ms-2 inline-block"
                      onmouseenter={() => (open = setting.name)}
                      onmouseleave={() => (open = '')}
                    >
                      <button
                        type="button"
                        class="cursor-help rounded bg-amber-100 px-2 text-xs font-semibold text-amber-900 dark:bg-amber-900/40 dark:text-amber-200"
                        aria-describedby={whyId}
                        onfocus={() => (open = setting.name)}
                        onblur={() => (open = '')}
                        onclick={() => (open = setting.name)}
                        onkeydown={e => e.key === 'Escape' && (open = '')}
                      >
                        {$LL.systemConfigInactive()}
                      </button>
                      <!-- beside the badge, as the table would cut off one above or below it, and touching it so the pointer can move onto
                        it. Narrow screens have no room beside, so there it takes up space under the badge. No display class, which
                        would override hidden. -->
                      <span class="lg:absolute lg:start-full lg:top-1/2 lg:z-10 lg:-translate-y-1/2 lg:ps-2" hidden={open !== setting.name}>
                        <span
                          id={whyId}
                          role="tooltip"
                          dir="auto"
                          class="mt-1 block w-40 rounded lg:mt-0 lg:w-64 bg-gray-900 px-3 py-2 text-xs font-normal text-white shadow-lg dark:bg-gray-700"
                        >
                          {reasons[setting.inactiveReason] ?? setting.inactiveReason}
                        </span>
                      </span>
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
