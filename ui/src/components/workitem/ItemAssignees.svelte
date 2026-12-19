<script lang="ts">
  import UserAvatar from '../user/UserAvatar.svelte';
  import DisabledBadge from '../global/DisabledBadge.svelte';
  import LL from '../../i18n/i18n-svelte';
  import type { ItemAssignee } from '../../types/workitem';

  interface Props {
    assignees: ItemAssignee[];
    /** names are listed next to the avatars */
    showNames?: boolean;
  }

  let { assignees, showNames = false }: Props = $props();
</script>

<ul class="flex flex-wrap items-center {showNames ? 'gap-3' : 'gap-1'}">
  {#each assignees as assignee (assignee.id)}
    <li class="flex items-center gap-1.5" title={assignee.disabled ? `${assignee.name} (${$LL.memberDisabled()})` : assignee.name}>
      <UserAvatar
        warriorId={assignee.id}
        avatar={assignee.avatar}
        gravatarHash={assignee.gravatarHash}
        pictureUrl={assignee.pictureUrl}
        userName={assignee.name}
        width={24}
        class="h-6 w-6 rounded-full {assignee.disabled ? 'opacity-50 grayscale' : ''}"
      />
      <span class={showNames ? '' : 'sr-only'}>{assignee.name}</span>
      {#if assignee.disabled}
        {#if showNames}
          <DisabledBadge />
        {:else}
          <span class="sr-only">({$LL.memberDisabled()})</span>
        {/if}
      {/if}
    </li>
  {/each}
</ul>
