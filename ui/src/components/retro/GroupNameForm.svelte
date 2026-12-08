<script lang="ts">
  import { onDestroy } from 'svelte';
  import LL from '../../i18n/i18n-svelte';
  import { useViewOnly } from '../global/viewOnly';
  import { CLAIM_HEARTBEAT_MS, type Claimer } from './claims';

  interface Props {
    groupId?: string;
    groupName?: string;
    handleGroupNameChange?: any;
    sendSocketEvent?: any;
    // someone else is renaming this group
    lockedBy?: Claimer | null;
  }

  let {
    groupId = '',
    groupName = $bindable(''),
    handleGroupNameChange = () => {},
    sendSocketEvent = (event: string, value: any) => {},
    lockedBy = null,
  }: Props = $props();

  const viewOnly = useViewOnly();

  function handleChange(e) {
    e.preventDefault();

    handleGroupNameChange(groupId, groupName);
  }

  // claim the group while its name has focus, renewed since the server drops a claim that goes quiet
  let heartbeat: ReturnType<typeof setInterval> | undefined;
  const claim = () => JSON.stringify({ groupId });

  function startEditing() {
    if (viewOnly() || heartbeat) {
      return;
    }
    sendSocketEvent('group_edit_start', claim());
    heartbeat = setInterval(() => sendSocketEvent('group_edit_start', claim()), CLAIM_HEARTBEAT_MS);
  }

  function stopEditing() {
    if (!heartbeat) {
      return;
    }
    clearInterval(heartbeat);
    heartbeat = undefined;
    sendSocketEvent('group_edit_end', claim());
  }

  onDestroy(stopEditing);
</script>

<form onsubmit={handleChange}>
  <input
    bind:value={groupName}
    onchange={handleChange}
    onfocus={startEditing}
    onblur={stopEditing}
    placeholder={$LL.groupName()}
    aria-label={$LL.groupName()}
    class="dark:bg-gray-800 border-gray-300 dark:border-gray-700 border-2 appearance-none rounded py-2
                    px-3 text-gray-700 dark:text-gray-200 leading-tight focus:outline-none text-center
                    focus:bg-white dark:focus:bg-gray-700 focus:border-indigo-500 dark:focus:border-yellow-400 w-full"
    id="groupName_{groupId}"
    name="groupName"
    type="text"
    disabled={viewOnly() || !!lockedBy}
    aria-describedby={lockedBy ? `groupClaim_${groupId}` : undefined}
    style:border-color={lockedBy?.color}
  />
  {#if lockedBy}
    <p
      id="groupClaim_{groupId}"
      class="mt-1 text-xs font-semibold text-center"
      style:color={lockedBy.color}
      role="status"
      data-testid="retro-group-claimed"
    >
      {$LL.retroGroupBeingRenamed({ name: lockedBy.name })}
    </p>
  {/if}
  <button type="submit" class="hidden" tabindex="-1" aria-hidden="true">{$LL.save()}</button>
</form>
