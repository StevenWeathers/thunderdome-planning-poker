<script lang="ts">
  // provides what a retro page does, for testing what is shown below it
  import { untrack } from 'svelte';
  import SessionWorkItemBadge from './SessionWorkItemBadge.svelte';
  import SessionWorkItemForm from './SessionWorkItemForm.svelte';
  import { provideIssueLinks } from './issueLinks';

  let { xfetch, notifications, recordId = 'a1' }: { xfetch: any; notifications: any; recordId?: string } = $props();

  const session = provideIssueLinks(
    () => '/api/retros/r1',
    // the same for the life of the harness
    untrack(() => xfetch),
    untrack(() => notifications),
  );
  session.loadWorkItems();
</script>

<SessionWorkItemForm records="actions" {recordId} />
<SessionWorkItemBadge {recordId} />
