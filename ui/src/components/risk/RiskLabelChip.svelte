<script lang="ts">
  import { labelColorClasses } from '../workitem/labelColors';

  import type { RiskLabel } from '../../types/risk';

  interface Props {
    label: RiskLabel;
  }

  let { label }: Props = $props();
</script>

<span
  class="inline-block break-all rounded px-2 py-0.5 text-xs font-medium {labelColorClasses[label.color] ??
    labelColorClasses.gray}"
>
  {label.name}
</span>
