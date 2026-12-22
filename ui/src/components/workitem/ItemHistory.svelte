<script lang="ts">
  import { untrack } from 'svelte';
  import { ArrowRight } from '@lucide/svelte';
  import UserAvatar from '../user/UserAvatar.svelte';
  import { itemLookupName } from './itemLookups';
  import { itemRelationName } from './itemRelations';
  import { formatAge } from '../../dateUtils';
  import { formatHours } from './worklogTime';
  import { debtRatingName } from './techDebt';
  import { pitchAppetiteName, pitchStateName } from '../pitch/pitch';
  import LL, { locale } from '../../i18n/i18n-svelte';
  import { PL } from '../project/projectWords';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type {
    ItemHistoryEntry,
    ItemHistoryBuiltInField,
    ItemHistoryField,
    ItemHistoryValue,
    ItemLookupKind,
    ItemRelationType,
    CustomField,
  } from '../../types/workitem';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    projectPrefix: string;
    itemId: string;
    /** changes when the item does, which reads the history again */
    version?: string;
  }

  let { xfetch, notifications, projectPrefix, itemId, version = '' }: Props = $props();

  const PAGE_SIZE = 50;

  let entries = $state<ItemHistoryEntry[]>([]);
  let total = $state(0);
  let loaded = $state(false);
  let customFields = $state<CustomField[]>([]);
  // only the answer to the latest request is used
  let latest = 0;

  function getHistory(offset: number) {
    const request = ++latest;

    xfetch(`${projectPrefix}/items/${itemId}/history?limit=${PAGE_SIZE}&offset=${offset}`)
      .then(res => res.json())
      .then(result => {
        if (request !== latest) {
          return;
        }
        const page: ItemHistoryEntry[] = result.data;
        // changes made since the first page was read would repeat entries on the next
        entries = offset ? [...entries, ...page.filter(entry => !entries.some(have => have.id === entry.id))] : page;
        total = result.meta.count;
        loaded = true;
      })
      .catch(() => {
        notifications.danger($LL.workItemHistoryError());
      });
  }

  // names the custom fields the history mentions, which it can do without
  $effect(() => {
    untrack(() => {
      xfetch(`${projectPrefix}/custom-fields`)
        .then(res => res.json())
        .then(result => {
          customFields = Array.isArray(result.data) ? result.data : [];
        })
        .catch(() => {});
    });
  });

  $effect(() => {
    version;
    untrack(() => getHistory(0));
  });

  // fields saved together are shown as one change
  const changes = $derived(
    entries.reduce<ItemHistoryEntry[][]>((groups, entry) => {
      const previous = groups.at(-1)?.[0];
      if (previous && previous.createdAt === entry.createdAt && previous.user?.id === entry.user?.id) {
        groups.at(-1)!.push(entry);
      } else {
        groups.push([entry]);
      }

      return groups;
    }, []),
  );

  const fieldNames = $derived<Record<ItemHistoryBuiltInField, string>>({
    created: '',
    imported: '',
    links: '',
    attachments: '',
    webLinks: '',
    checklist: '',
    checklistChecked: '',
    acceptance: '',
    acceptanceMet: '',
    codeLinks: '',
    statusSkipped: '',
    flag: '',
    flagCleared: '',
    techDebt: $LL.techDebt(),
    debtImpact: $LL.techDebtImpact(),
    debtEffort: $LL.techDebtEffort(),
    archived: '',
    restored: '',
    project: $LL.project(),
    title: $LL.workItemTitle(),
    description: $LL.description(),
    type: $LL.workItemType(),
    status: $LL.workItemStatus(),
    priority: $LL.workItemPriority(),
    parent: $LL.workItemParent(),
    release: $LL.workItemRelease(),
    sprint: $PL.workItemSprint(),
    cooldown: $LL.projectFeatureCooldown(),
    storyPoints: $LL.workItemStoryPoints(),
    originalEstimate: $LL.workItemOriginalEstimate(),
    startDate: $LL.workItemStartDate(),
    endDate: $LL.workItemEndDate(),
    assignees: $LL.workItemAssignees(),
    reporter: $LL.workItemReporter(),
    labels: $LL.workItemLabels(),
    skills: $LL.workItemSkills(),
    externalReferenceId: $LL.workItemReferenceId(),
    externalReferenceLink: $LL.workItemReferenceLink(),
    solution: $LL.pitchSolution(),
    rabbitHoles: $LL.pitchRabbitHoles(),
    noGos: $LL.pitchNoGos(),
    appetite: $LL.pitchAppetite(),
    betState: $LL.pitchState(),
    niceToHave: $LL.niceToHave(),
  });

  const isCustom = (field: ItemHistoryField): field is `cf.${string}` => field.startsWith('cf.');

  // a field since deleted has no name to show
  const customFieldOf = (field: ItemHistoryField) => customFields.find(have => 'cf.' + have.id === field.toLowerCase());

  const fieldName = (field: ItemHistoryField) =>
    isCustom(field) ? (customFieldOf(field)?.name ?? $LL.customFieldDeleted()) : fieldNames[field];

  const lookupKinds: Partial<Record<ItemHistoryField, ItemLookupKind>> = {
    type: 'types',
    status: 'statuses',
    priority: 'priorities',
  };

  function valueName(field: ItemHistoryField, value: ItemHistoryValue): string {
    if (isCustom(field)) {
      const type = customFieldOf(field)?.type;
      const text = value.name ?? '';
      if (type === 'checkbox') {
        return text === 'true' ? $LL.yes() : $LL.no();
      }

      return type === 'date' ? new Date(text).toLocaleDateString(undefined, { timeZone: 'UTC' }) : text;
    }
    const kind = field === 'created' ? 'statuses' : lookupKinds[field];
    if (kind) {
      return itemLookupName(
        { name: value.name ?? '', key: value.key ?? '', isGlobal: value.isGlobal ?? false } as any,
        kind,
        $LL,
      );
    }
    if (field === 'assignees' || field === 'reporter') {
      return value.name || $LL.commentDeletedUser();
    }
    if (field === 'project') {
      return value.key ? `${value.name ?? ''} (${value.key})` : (value.name ?? '');
    }
    if (field === 'techDebt' || field === 'niceToHave') {
      return $LL.yes();
    }
    if (field === 'debtImpact' || field === 'debtEffort') {
      return debtRatingName($LL, value.name);
    }
    if (field === 'appetite') {
      return pitchAppetiteName($LL, value.name ?? '');
    }
    if (field === 'betState') {
      return pitchStateName($LL, value.name ?? '');
    }
    if (field === 'originalEstimate') {
      return formatHours(Number(value.name));
    }
    if (field === 'startDate' || field === 'endDate') {
      return new Date(value.name ?? '').toLocaleDateString(undefined, { timeZone: 'UTC' });
    }

    return value.name ?? '';
  }

  const describe = (field: ItemHistoryField, values: ItemHistoryValue[]) =>
    values.length ? values.map(value => valueName(field, value)).join(', ') : $LL.workItemNone();

  // lists say what went in and out rather than repeating themselves
  const without = (values: ItemHistoryValue[], others: ItemHistoryValue[]) =>
    values.filter(value => !others.some(other => (value.id ? other.id === value.id : other.name === value.name)));
</script>

<section aria-label={$LL.workItemHistory()} data-testid="item-history">

  {#if loaded}
    <ol class="mt-3 divide-y divide-gray-200 rounded-lg bg-white px-4 shadow dark:divide-gray-700 dark:bg-gray-800">
      {#each changes as change (change[0].id)}
        {@const first = change[0]}
        {@const name =
          first.user?.name ??
          (first.field === 'codeLinks' || first.source === 'codeHost'
            ? $LL.workItemHistoryCodeHost()
            : first.source === 'automation'
              ? $LL.workItemHistoryAutomation()
              : $LL.commentDeletedUser())}
        <li class="py-3" data-testid="history-change">
          <div class="flex flex-wrap items-center gap-2 text-sm">
            {#if first.user}
              <UserAvatar
                warriorId={first.user.id}
                avatar={first.user.avatar}
                gravatarHash={first.user.gravatarHash}
                pictureUrl={first.user.pictureUrl}
                userName={first.user.name}
                width={24}
                class="h-6 w-6 rounded-full"
              />
            {/if}
            <span class="font-semibold">{name}</span>
            <time
              class="text-gray-500 dark:text-gray-400"
              datetime={first.createdAt}
              title={new Date(first.createdAt).toLocaleString()}
            >
              {formatAge(first.createdAt, $locale)}
            </time>
          </div>
          <ul class="mt-1 space-y-1 break-words">
            {#each change.toReversed() as entry (entry.id)}
              <li>
                {#if entry.field === 'created'}
                  {$LL.workItemHistoryCreated()}
                  {#if entry.to.length}
                    <span class="text-gray-500 dark:text-gray-400">({describe('created', entry.to)})</span>
                  {/if}
                {:else if entry.field === 'imported'}
                  {$LL.workItemHistoryImported()}
                  <bdi class="font-mono text-sm" dir="ltr">{entry.to[0]?.name ?? ''}</bdi>
                {:else if entry.field === 'archived' || entry.field === 'restored'}
                  {entry.field === 'archived' ? $LL.workItemHistoryArchived() : $LL.workItemHistoryRestored()}
                  {#if entry.to.length}
                    <span class="text-gray-500 dark:text-gray-400">
                      ({$LL.workItemHistoryWith({ key: entry.to[0].name ?? '' })})
                    </span>
                  {/if}
                {:else if entry.field === 'links'}
                  {@const link = entry.to[0] ?? entry.from[0]}
                  {entry.to.length ? $LL.workItemHistoryLinked() : $LL.workItemHistoryUnlinked()}:
                  {itemRelationName(link.key as ItemRelationType, $LL)}
                  <bdi class="font-mono text-sm" dir="ltr">{link.name}</bdi>
                {:else if entry.field === 'attachments'}
                  {entry.to.length ? $LL.workItemHistoryAttached() : $LL.workItemHistoryDetached()}:
                  <bdi dir="auto">{(entry.to[0] ?? entry.from[0])?.name ?? ''}</bdi>
                {:else if entry.field === 'webLinks'}
                  {entry.to.length ? $LL.workItemHistoryWebLinkAdded() : $LL.workItemHistoryWebLinkRemoved()}:
                  <bdi dir="auto">{(entry.to[0] ?? entry.from[0])?.name ?? ''}</bdi>
                {:else if entry.field === 'checklist'}
                  {entry.to.length ? $LL.workItemHistoryChecklistAdded() : $LL.workItemHistoryChecklistRemoved()}:
                  <bdi dir="auto">{(entry.to[0] ?? entry.from[0])?.name ?? ''}</bdi>
                {:else if entry.field === 'checklistChecked'}
                  {entry.to.length ? $LL.workItemHistoryChecklistChecked() : $LL.workItemHistoryChecklistUnchecked()}:
                  <bdi dir="auto">{(entry.to[0] ?? entry.from[0])?.name ?? ''}</bdi>
                {:else if entry.field === 'acceptance'}
                  {entry.to.length ? $LL.workItemHistoryAcceptanceAdded() : $LL.workItemHistoryAcceptanceRemoved()}:
                  <bdi dir="auto">{(entry.to[0] ?? entry.from[0])?.name ?? ''}</bdi>
                {:else if entry.field === 'acceptanceMet'}
                  {entry.to.length ? $LL.workItemHistoryAcceptanceMet() : $LL.workItemHistoryAcceptanceNotMet()}:
                  <bdi dir="auto">{(entry.to[0] ?? entry.from[0])?.name ?? ''}</bdi>
                {:else if entry.field === 'codeLinks'}
                  {$LL.workItemHistoryCodeLinked()}:
                  <bdi dir="auto">{entry.to[0]?.name ?? ''}</bdi>
                {:else if entry.field === 'statusSkipped'}
                  {entry.source === 'automation'
                    ? $LL.workItemHistoryStatusSkippedAutomation({ status: describe('status', entry.to) })
                    : $LL.workItemHistoryStatusSkipped({ status: describe('status', entry.to) })}
                  {#if entry.from[0]?.name}<bdi dir="auto">({entry.from[0].name})</bdi>{/if}
                {:else if entry.field === 'flag'}
                  {@const reason = (entry.to[0] ?? entry.from[0])?.name ?? ''}
                  {entry.to.length
                    ? entry.from.length
                      ? $LL.workItemHistoryFlagChanged()
                      : $LL.workItemHistoryFlagged()
                    : $LL.workItemHistoryFlagCleared()}{reason ? ':' : ''}
                  {#if reason}<bdi dir="auto">{reason}</bdi>{/if}
                {:else if entry.field === 'flagCleared'}
                  {@const why = entry.to[0]?.name ?? ''}
                  {$LL.workItemHistoryFlagCleared()}{why ? ':' : ''}
                  {#if why}<bdi dir="auto">{why}</bdi>{/if}
                {:else if entry.field === 'description'}
                  {$LL.workItemHistoryDescription()}
                {:else if entry.field === 'solution' || entry.field === 'rabbitHoles' || entry.field === 'noGos'}
                  {$LL.pitchHistoryEdited({ name: fieldName(entry.field) })}
                {:else}
                  <span class="font-semibold text-gray-600 dark:text-gray-400">{fieldName(entry.field)}:</span>
                  {#if entry.field === 'assignees' || entry.field === 'labels' || entry.field === 'skills'}
                    {@const added = without(entry.to, entry.from)}
                    {@const removed = without(entry.from, entry.to)}
                    {#if added.length}
                      <span>{$LL.workItemHistoryAdded({ values: describe(entry.field, added) })}</span>
                    {/if}
                    {#if removed.length}
                      <span class={added.length ? 'ms-2' : ''}>
                        {$LL.workItemHistoryRemoved({ values: describe(entry.field, removed) })}
                      </span>
                    {/if}
                  {:else}
                    <bdi class="text-gray-500 dark:text-gray-400">{describe(entry.field, entry.from)}</bdi>
                    <ArrowRight class="mx-1 inline h-4 w-4 rtl:rotate-180" aria-hidden="true" />
                    <span class="sr-only">{$LL.workItemHistoryTo()}</span>
                    <bdi>{describe(entry.field, entry.to)}</bdi>
                  {/if}
                {/if}
              </li>
            {/each}
          </ul>
        </li>
      {/each}
    </ol>

    {#if entries.length < total}
      <button
        type="button"
        class="mt-3 text-sm font-semibold text-blue-600 hover:text-blue-800 dark:text-sky-400 dark:hover:text-sky-600"
        onclick={() => getHistory(entries.length)}
      >
        {$LL.workItemHistoryMore()}
      </button>
    {/if}
  {/if}
</section>
