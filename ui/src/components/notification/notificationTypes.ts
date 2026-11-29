import { appRoutes } from '../../config';
import type { TranslationFunctions } from '../../i18n/i18n-types';

// How to show each notification type. Types missing here, such as from a newer server, are not shown.
export const notificationTypes: Record<
  string,
  { message: (LL: TranslationFunctions) => string; href: (referenceId: string | null) => string }
> = {
  ORGANIZATION_INVITE: {
    message: LL => LL.inviteReceivedOrganization(),
    href: id => `${appRoutes.invite}/organization/${id}`,
  },
  DEPARTMENT_INVITE: {
    message: LL => LL.inviteReceivedDepartment(),
    href: id => `${appRoutes.invite}/department/${id}`,
  },
  TEAM_INVITE: {
    message: LL => LL.inviteReceivedTeam(),
    href: id => `${appRoutes.invite}/team/${id}`,
  },
  PROJECT_INVITE: {
    message: LL => LL.inviteReceivedProject(),
    href: id => `${appRoutes.invite}/project/${id}`,
  },
};
