<script lang="ts">
  import { statusClasses } from './feedback';
  import LL from '../../i18n/i18n-svelte';

  import type { FeedbackStatus } from '../../types/feedback';

  interface Props {
    status: FeedbackStatus;
  }

  let { status }: Props = $props();

  const names = $derived<Record<FeedbackStatus, string>>({
    under_review: $LL.feedbackStatusUnderReview(),
    planned: $LL.feedbackStatusPlanned(),
    in_progress: $LL.feedbackStatusInProgress(),
    shipped: $LL.feedbackStatusShipped(),
    declined: $LL.feedbackStatusDeclined(),
  });
</script>

<span
  class="inline-block whitespace-nowrap rounded-full px-2 py-0.5 text-xs font-semibold {statusClasses(status)}"
  data-testid="feedback-status"
>
  {names[status] ?? status}
</span>
