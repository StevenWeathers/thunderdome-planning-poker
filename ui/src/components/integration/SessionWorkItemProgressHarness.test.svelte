<script lang="ts">
  // provides what a storyboard page does, for testing what is shown below it
  import { untrack } from 'svelte';
  import SessionWorkItemProgress from './SessionWorkItemProgress.svelte';
  import { provideIssueLinks } from './issueLinks';

  let { xfetch, notifications }: { xfetch: any; notifications: any } = $props();

  const session = provideIssueLinks(
    () => '/api/storyboards/s1',
    // the same for the life of the harness
    untrack(() => xfetch),
    untrack(() => notifications),
  );
  session.loadWorkItems();
</script>

<SessionWorkItemProgress />
