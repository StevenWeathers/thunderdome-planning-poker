<script lang="ts">
  import { onDestroy } from 'svelte';
  import LL from '../../i18n/i18n-svelte';

  interface Props {
    /** when the item was made the one presented */
    startedAt: string;
    minutes: number;
  }

  let { startedAt, minutes }: Props = $props();

  let now = $state(Date.now());
  const interval = setInterval(() => (now = Date.now()), 1000);
  onDestroy(() => clearInterval(interval));

  // below zero once over time; the review never moves on by itself
  const left = $derived(Math.round((new Date(startedAt).getTime() + minutes * 60000 - now) / 1000));
  const clock = $derived(
    `${Math.floor(Math.abs(left) / 60)}:${String(Math.abs(left) % 60).padStart(2, '0')}`,
  );
</script>

<span
  class="font-mono text-lg {left < 0 ? 'text-red-600 dark:text-red-400' : 'text-gray-800 dark:text-gray-200'}"
  data-testid="sprint-review-timer"
>
  {left < 0 ? $LL.sprintReviewTimeOver() : $LL.sprintReviewTimeLeft()}
  <span dir="ltr">{clock}</span>
</span>
