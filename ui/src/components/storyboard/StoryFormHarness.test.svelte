<script lang="ts">
  // provides what the storyboard page does, for testing the form below it
  import { untrack } from 'svelte';
  import StoryForm from './StoryForm.svelte';
  import { provideIssueLinks } from '../integration/issueLinks';

  let { xfetch, notifications, sendSocketEvent, story, projectId }: any = $props();

  provideIssueLinks(
    () => '/api/storyboards/sb1',
    // the same for the life of the harness
    untrack(() => xfetch),
    untrack(() => notifications),
  );
</script>

<StoryForm {notifications} {sendSocketEvent} {story} {projectId} />
