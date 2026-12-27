<script lang="ts">
  import ViewStory from './ViewStory.svelte';
  import { provideStoryLinks, type StoryLinks } from '../session/storyLinks';

  let { links, storyId }: { links: StoryLinks; storyId: string } = $props();

  // svelte-ignore state_referenced_locally
  provideStoryLinks(links);
</script>

<ViewStory {storyId} />
