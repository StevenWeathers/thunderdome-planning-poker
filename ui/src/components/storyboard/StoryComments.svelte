<script lang="ts">
  import LL from '../../i18n/i18n-svelte';
  import CommentsHeader from '../comments/CommentsHeader.svelte';
  import ThreadedComments from '../comments/ThreadedComments.svelte';
  import type { EmojiPickerItem } from '../global/emoji-picker';
  import type { StoryboardStory } from '../../types/storyboard';
  import type { UserDisplay } from '../../types/user';

  interface Props {
    story: StoryboardStory;
    userMap?: Map<string, UserDisplay>;
    /** the people who can be mentioned by typing @ */
    people?: { id: string; name: string }[];
    /** facilitators may remove what others wrote */
    isAdmin?: boolean;
    sendSocketEvent?: (event: string, value: string) => void;
  }

  let { story, userMap = new Map(), people = [], isAdmin = false, sendSocketEvent = () => {} }: Props = $props();

  const handleCreate = (comment: string, parentId?: string) => {
    if (comment.trim() !== '') {
      sendSocketEvent('add_story_comment', JSON.stringify({ storyId: story.id, comment, parentId }));
    }
  };

  const handleEdit = (commentId: string, comment: string) => {
    sendSocketEvent('edit_story_comment', JSON.stringify({ commentId, comment }));
  };

  const handleDelete = (commentId: string) => {
    sendSocketEvent('delete_story_comment', JSON.stringify({ commentId }));
  };

  const handleReaction = (commentId: string, reaction: EmojiPickerItem & { currentUserReactionId?: string }) => {
    if (reaction.currentUserReactionId) {
      sendSocketEvent('story_comment_reaction_delete', JSON.stringify({ reactionId: reaction.currentUserReactionId }));

      return;
    }
    sendSocketEvent('story_comment_reaction_add', JSON.stringify({ commentId, reaction: reaction.value }));
  };
</script>

<div
  class="flex flex-col gap-3 rounded-xl p-4 bg-gray-50 dark:bg-gray-700/30 border border-gray-200/50 dark:border-gray-600/30"
>
  <CommentsHeader commentsCount={story.comments ? story.comments.length : 0} />

  <ThreadedComments
    comments={story.comments ?? []}
    {userMap}
    {people}
    {isAdmin}
    emptyText={$LL.storyboardStoryNoComments()}
    onCreate={handleCreate}
    onEdit={handleEdit}
    onDelete={handleDelete}
    onReaction={handleReaction}
  />
</div>
