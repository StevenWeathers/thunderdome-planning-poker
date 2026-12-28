<script lang="ts">
  // provides what a retro or storyboard page does, for testing what is shown below it
  import IssueLinks from './IssueLinks.svelte';
  import { provideIssueLinks } from './issueLinks';

  let { xfetch, notifications }: { xfetch: any; notifications: any } = $props();

  provideIssueLinks(
    () => '/api/retros/r1',
    xfetch,
    () => notifications,
  );
</script>

<IssueLinks records="actions" recordId="a1" draft={() => ({ title: 'Fix the build', description: 'It breaks' })} />
