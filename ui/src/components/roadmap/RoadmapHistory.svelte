<script lang="ts">
  import { untrack } from 'svelte';
  import LL, { locale } from '../../i18n/i18n-svelte';

  import type { ApiClient } from '../../types/apiclient';
  import type { NotificationService } from '../../types/notifications';
  import type { RoadmapEvent, RoadmapHealth } from '../../types/roadmap';

  interface Props {
    xfetch: ApiClient;
    notifications: NotificationService;
    roadmapPrefix: string;
    /** changes when the roadmap was changed by someone else, to read the history again */
    version?: number;
  }

  let { xfetch, notifications, roadmapPrefix, version = 0 }: Props = $props();

  let events = $state<RoadmapEvent[]>([]);
  let open = $state(false);
  let loaded = $state(false);

  const healths = $derived<Record<RoadmapHealth, string>>({
    on_track: $LL.roadmapHealthOnTrack(),
    at_risk: $LL.roadmapHealthAtRisk(),
    off_track: $LL.roadmapHealthOffTrack(),
    completed: $LL.roadmapHealthCompleted(),
    on_hold: $LL.roadmapHealthOnHold(),
    cancelled: $LL.roadmapHealthCancelled(),
  });

  function describe(event: RoadmapEvent) {
    const actor = event.actorName || $LL.roadmapEventSomeone();
    const subject = event.subject;
    switch (event.kind) {
      case 'created':
        return $LL.roadmapEventCreated({ actor });
      case 'updated':
        return $LL.roadmapEventUpdated({ actor, subject });
      case 'item_added':
        return $LL.roadmapEventItemAdded({ actor, subject });
      case 'item_removed':
        return $LL.roadmapEventItemRemoved({ actor, subject });
      case 'reordered':
        return $LL.roadmapEventReordered({ actor });
      case 'health_updated':
        return $LL.roadmapEventHealthUpdated({ actor, health: healths[subject as RoadmapHealth] ?? subject });
      case 'shared':
        return $LL.roadmapEventShared({ actor });
      case 'unshared':
        return $LL.roadmapEventUnshared({ actor });
      default:
        return actor;
    }
  }

  function load() {
    xfetch(`${roadmapPrefix}/events`)
      .then(res => res.json())
      .then(result => {
        events = result.data;
        loaded = true;
      })
      .catch(() => {
        notifications.danger($LL.roadmapError());
      });
  }

  // read when opened, and again when the roadmap changed while it is open
  let seen = untrack(() => version);
  $effect(() => {
    if (version !== seen) {
      seen = version;
      if (untrack(() => open)) {
        load();
      }
    }
  });

  const toggle = (event: Event) => {
    open = (event.currentTarget as HTMLDetailsElement).open;
    if (open) {
      load();
    }
  };
</script>

<details class="mb-6 print:hidden" ontoggle={toggle} data-testid="roadmap-history">
  <summary class="cursor-pointer font-semibold dark:text-gray-200">{$LL.roadmapHistory()}</summary>
  {#if loaded && events.length === 0}
    <p class="mt-2 text-gray-600 dark:text-gray-400">{$LL.roadmapHistoryEmpty()}</p>
  {:else}
    <ul class="mt-2 space-y-1 text-sm text-gray-700 dark:text-gray-300">
      {#each events as event (event.id)}
        <li class="flex flex-wrap justify-between gap-2" data-testid="roadmap-event">
          <span class="break-words">{describe(event)}</span>
          <span class="text-gray-600 dark:text-gray-400">
            {new Date(event.createdAt).toLocaleString($locale)}
          </span>
        </li>
      {/each}
    </ul>
  {/if}
</details>
