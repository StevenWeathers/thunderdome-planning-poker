<script lang="ts">
  import ViewStory from './ViewStory.svelte';
  import { provideStoryAttachments, type StoryAttachments } from '../session/storyAttachments';

  let { attachments, storyId }: { attachments: StoryAttachments; storyId: string } = $props();

  // svelte-ignore state_referenced_locally
  provideStoryAttachments(attachments);
</script>

<ViewStory {storyId} />
