<script lang="ts">
  import LL from '../../i18n/i18n-svelte';

  import type { RoadmapHealth } from '../../types/roadmap';

  interface Props {
    health: RoadmapHealth;
  }

  let { health }: Props = $props();

  const names = $derived<Record<RoadmapHealth, string>>({
    on_track: $LL.roadmapHealthOnTrack(),
    at_risk: $LL.roadmapHealthAtRisk(),
    off_track: $LL.roadmapHealthOffTrack(),
  });
  const colors: Record<RoadmapHealth, string> = {
    on_track: 'bg-green-100 text-green-800 dark:bg-green-900 dark:text-green-200',
    at_risk: 'bg-yellow-100 text-yellow-800 dark:bg-yellow-900 dark:text-yellow-200',
    off_track: 'bg-red-100 text-red-800 dark:bg-red-900 dark:text-red-200',
  };
</script>

<span class="rounded px-2 py-0.5 text-xs font-semibold {colors[health]}" data-testid="roadmap-health">
  {names[health]}
</span>
