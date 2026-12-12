<script lang="ts">
  import LL from '../../i18n/i18n-svelte';

  import type { RoadmapHealth } from '../../types/roadmap';

  interface Props {
    health: RoadmapHealth;
    class?: string;
  }

  let { health, class: className = '' }: Props = $props();

  const names = $derived<Record<RoadmapHealth, string>>({
    on_track: $LL.roadmapHealthOnTrack(),
    at_risk: $LL.roadmapHealthAtRisk(),
    off_track: $LL.roadmapHealthOffTrack(),
    completed: $LL.roadmapHealthCompleted(),
    on_hold: $LL.roadmapHealthOnHold(),
    cancelled: $LL.roadmapHealthCancelled(),
  });
  const colors: Record<RoadmapHealth, string> = {
    on_track: 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200',
    at_risk: 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900 dark:text-yellow-200',
    off_track: 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200',
    completed: 'bg-blue-100 text-blue-800 dark:bg-blue-900 dark:text-blue-200',
    on_hold: 'bg-gray-200 text-gray-800 dark:bg-gray-700 dark:text-gray-200',
    cancelled: 'bg-slate-300 text-slate-800 dark:bg-slate-600 dark:text-slate-100',
  };
</script>

<span class="rounded px-2 py-0.5 text-xs font-semibold {colors[health]} {className}" data-testid="roadmap-health">
  {names[health]}
</span>
