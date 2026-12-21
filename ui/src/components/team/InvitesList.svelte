<script lang="ts">
  import TableContainer from '../table/TableContainer.svelte';
  import TableNav from '../table/TableNav.svelte';
  import Table from '../table/Table.svelte';
  import LL from '../../i18n/i18n-svelte';
  import HeadCol from '../table/HeadCol.svelte';
  import TableRow from '../table/TableRow.svelte';
  import RowCol from '../table/RowCol.svelte';
  import DeleteConfirmation from '../global/DeleteConfirmation.svelte';
  import { onMount } from 'svelte';
  import CrudActions from '../table/CrudActions.svelte';
  import HollowButton from '../global/HollowButton.svelte';
  import Badge from '../global/Badge.svelte';
  import { apiErrorCode } from '../workitem/itemLookups';

  import type { NotificationService } from '../../types/notifications';
  import type { ApiClient } from '../../types/apiclient';

  interface Props {
    xfetch: ApiClient;
    router: any;
    notifications: NotificationService;
    teamPrefix?: String;
    pageType?: String;
    /** reloads the members when resending an invite added one */
    getUsers?: () => void;
  }

  let { xfetch, router, notifications, teamPrefix = '', pageType = '', getUsers }: Props = $props();
  let resendingInviteId = $state('');

  function resendInvite(inviteId: string) {
    resendingInviteId = inviteId;
    xfetch(`${teamPrefix}/invites/${inviteId}/resend`, { method: 'POST' })
      .then(res => res.json())
      .then(function (result) {
        if (result.meta?.email_queued) {
          notifications.warning($LL.userInviteQueued());
        } else {
          notifications.success(result.meta?.user_added ? $LL.userAddSuccess() : $LL.userInviteSent());
        }
        // reloading the members also reloads the invites
        if (result.meta?.user_added && getUsers) {
          getUsers();
        } else {
          getInvites();
        }
      })
      .catch(async function (error) {
        const code = await apiErrorCode(error);
        if (code.includes('MEMBER_DISABLED')) {
          notifications.danger($LL.memberDisabledRefused());
          return;
        }
        notifications.danger(
          code.includes('SUBSCRIPTION_REQUIRED') ? $LL.projectOutsideInviteSubscribe() : $LL.inviteResendError(),
        );
      })
      .finally(function () {
        resendingInviteId = '';
      });
  }

  export const f = (event: string) => {
    if (event === 'user-invited') {
      getInvites();
    }
  };

  let invites = $state<any[]>([]);
  let showDeleteInvite = $state(false);
  let deleteInviteId = '';

  const toggleDeleteInvite = (inviteId: string | null) => () => {
    showDeleteInvite = !showDeleteInvite;
    deleteInviteId = inviteId || '';
  };

  function getInvites() {
    xfetch(`${teamPrefix}/invites`)
      .then(res => res.json())
      .then(function (result) {
        invites = result.data;
      })
      .catch(function () {
        notifications.danger(`error getting ${pageType} invites`);
      });
  }

  function handleDeleteInvite() {
    xfetch(`${teamPrefix}/invites/${deleteInviteId}`, {
      method: 'DELETE',
    })
      .then(function () {
        toggleDeleteInvite(null)();
        notifications.success('Successfully deleted user invite');
        getInvites();
      })
      .catch(function () {
        notifications.danger('Error deleting user invite');
      });
  }

  onMount(() => {
    getInvites();
  });
</script>

<TableContainer>
  <TableNav title={$LL.userInvites()} createBtnEnabled={false} />
  <Table>
    {#snippet header()}
      <tr>
        <HeadCol>{$LL.email()}</HeadCol>
        <HeadCol>{$LL.role()}</HeadCol>
        <HeadCol>{$LL.dateCreated()}</HeadCol>
        <HeadCol>{$LL.expireDate()}</HeadCol>
        <HeadCol />
      </tr>
    {/snippet}
    {#snippet body({ class: className })}
      <tbody class={className}>
        {#each invites as item, i}
          <TableRow itemIndex={i}>
            <RowCol>
              <span data-testid="invite-user-email">{item.email}</span>
            </RowCol>
            <RowCol>
              {item.role}
            </RowCol>
            <RowCol>
              {new Date(item.created_date).toLocaleString()}
            </RowCol>
            <RowCol>
              {new Date(item.expire_date).toLocaleString()}
              {#if item.expired}
                <Badge label={$LL.inviteExpired()} color="red" testId="invite-expired" class="ms-2" />
              {/if}
            </RowCol>
            <RowCol type="action">
              <CrudActions editBtnEnabled={false} deleteBtnClickHandler={toggleDeleteInvite(item.invite_id)}>
                  <HollowButton
                    onClick={() => resendInvite(item.invite_id)}
                    disabled={resendingInviteId === item.invite_id}
                    testid="invite-resend"
                  >
                    {$LL.inviteResend()}
                  </HollowButton>
              </CrudActions>
            </RowCol>
          </TableRow>
        {/each}
      </tbody>
    {/snippet}
  </Table>
</TableContainer>

{#if showDeleteInvite}
  <DeleteConfirmation
    toggleDelete={toggleDeleteInvite(null)}
    handleDelete={handleDeleteInvite}
    confirmText={$LL.userInviteConfirmDelete()}
    confirmBtnText={$LL.userInviteDelete()}
  />
{/if}
