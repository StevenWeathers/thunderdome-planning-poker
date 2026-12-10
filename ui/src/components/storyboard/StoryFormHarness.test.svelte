<script lang="ts">
  // provides what the storyboard page does, for testing the form below it
  import { untrack } from 'svelte';
  import StoryForm from './StoryForm.svelte';
  import { provideIssueLinks } from '../integration/issueLinks';
  import { provideReleases } from './releases';
  import { provideStoryData } from './storyData';

  let { xfetch, notifications, sendSocketEvent, story, projectId, releases = [], moderatesComments = false }: any =
    $props();

  provideIssueLinks(
    () => '/api/storyboards/sb1',
    // the same for the life of the harness
    untrack(() => xfetch),
    untrack(() => notifications),
  );
  provideReleases(() => releases);
  provideStoryData({
    storyboardId: 'sb1',
    labels: () => [],
    assignees: () => [],
    stories: () => [],
    storyMap: () => new Map(),
    releases: () => releases,
    isFacilitator: () => false,
    moderatesComments: () => moderatesComments,
    mentionable: () => [],
    relation: () => null,
  });
</script>

<StoryForm {notifications} {sendSocketEvent} {story} {projectId} />
