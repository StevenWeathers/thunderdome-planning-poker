<script lang="ts">
  import { labelColorClasses } from '../workitem/labelColors';
  import type { DiagramLabel } from '../../types/diagram';

  let { label }: { label: DiagramLabel } = $props();
</script>

<span
  class="inline-block max-w-full truncate rounded-full px-2 py-0.5 text-sm font-medium {labelColorClasses[
    label.color
  ] ?? labelColorClasses.gray}"
  data-testid="diagram-label"
  dir="auto">{label.name}</span
>
