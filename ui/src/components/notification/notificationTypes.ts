import { appRoutes } from '../../config';
import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { UserNotification } from '../../types/userNotification';

type NotificationType = {
  message: (LL: TranslationFunctions, name: string) => string;
  // the message includes the name, so it is not shown again below it
  namesSubject?: boolean;
  href: (item: UserNotification) => string;
  // shown as a button, without one the whole notification is the link
  action?: (LL: TranslationFunctions) => string;
};

const supportTicket = (message: NotificationType['message']): NotificationType => ({
  message,
  namesSubject: true,
  href: item => `${appRoutes.adminSupportTickets}/${item.referenceId}`,
  action: LL => LL.notificationViewTicket(),
});

const invite = (kind: string, message: NotificationType['message']): NotificationType => ({
  message,
  href: item => `${appRoutes.invite}/${kind}/${item.referenceId}`,
});

// How to show each notification type. Types missing here, such as from a newer server, are not shown.
export const notificationTypes: Record<string, NotificationType> = {
  ORGANIZATION_INVITE: invite('organization', LL => LL.inviteReceivedOrganization()),
  DEPARTMENT_INVITE: invite('department', LL => LL.inviteReceivedDepartment()),
  TEAM_INVITE: invite('team', LL => LL.inviteReceivedTeam()),
  PROJECT_INVITE: invite('project', LL => LL.inviteReceivedProject()),
  TEAM_ADDED: {
    message: (LL, name) => LL.notificationAddedToTeam({ name }),
    namesSubject: true,
    href: ({ referenceId, data }) => {
      const department = data.departmentId ? `/department/${data.departmentId}` : '';

      return `${appRoutes.organization}/${data.organizationId}${department}/team/${referenceId}`;
    },
    action: LL => LL.notificationViewTeam(),
  },
  SUPPORT_TICKET_NEW: supportTicket((LL, name) => LL.notificationNewSupportTicket({ name })),
  SUPPORT_TICKET_ASSIGNED: supportTicket((LL, name) => LL.notificationSupportTicketAssigned({ name })),
};
