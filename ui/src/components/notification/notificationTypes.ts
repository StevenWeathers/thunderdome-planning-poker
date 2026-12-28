import { appRoutes } from '../../config';
import { itemLookupName } from '../workitem/itemLookups';
import { diagramsRoute } from '../diagram/diagramScope';
import { roadmapOwner } from '../roadmap/roadmapScope';
import { agreementLocation } from '../team/agreement';
import { wikiPagePath } from '../wiki/wikiPath';
import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { UserNotification } from '../../types/userNotification';

type NotificationType = {
  message: (LL: TranslationFunctions, name: string, data: Record<string, string>) => string;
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

// told to the submitter of a ticket, whose inquiry is shown below the message
const ownSupportTicket = (message: NotificationType['message']): NotificationType => ({
  message,
  href: item => `${appRoutes.supportTickets}/${item.referenceId}`,
  action: LL => LL.notificationViewTicket(),
});

const invite = (kind: string, message: NotificationType['message']): NotificationType => ({
  message,
  href: item => `${appRoutes.invite}/${kind}/${item.referenceId}`,
});

// about a work item, whose key and title are shown below the message
const workItem = (message: (LL: TranslationFunctions, actor: string, data: Record<string, string>) => string) => ({
  message: (LL: TranslationFunctions, _: string, data: Record<string, string>) =>
    message(LL, data.actor || LL.commentDeletedUser(), data),
  href: ({ referenceId, data }: UserNotification) => `${appRoutes.projects}/${data.projectId}/items/${referenceId}`,
});

// a diagram, which the owner named in the data has
const diagramPath = (referenceId: string, data: Record<string, string>) => `${diagramsRoute(data)}/${referenceId}`;

// about the sign-off of a diagram version, which opens with it shown
const diagramSignOff = (message: (LL: TranslationFunctions, actor: string, version: string) => string) => ({
  message: (LL: TranslationFunctions, _: string, data: Record<string, string>) =>
    message(LL, data.actor || LL.commentDeletedUser(), data.version),
  href: ({ referenceId, data }: UserNotification) => `${diagramPath(referenceId, data)}?signoff=${data.version}`,
});

const diagramComment = (message: (LL: TranslationFunctions, actor: string) => string) => ({
  message: (LL: TranslationFunctions, _: string, data: Record<string, string>) =>
    message(LL, data.actor || LL.commentDeletedUser()),
  href: ({ referenceId, data }: UserNotification) => `${diagramPath(referenceId, data)}?comments`,
});

// about a sketchboard, which the owner named in the data has
const sketchboardPath = ({ referenceId, data }: UserNotification) =>
  `${roadmapOwner(data).route.replace(/\/roadmaps$/, '/sketchboards')}/${referenceId}`;

const sketchboardComment = (message: (LL: TranslationFunctions, actor: string) => string) => ({
  message: (LL: TranslationFunctions, _: string, data: Record<string, string>) =>
    message(LL, data.actor || LL.commentDeletedUser()),
  href: (notification: UserNotification) => `${sketchboardPath(notification)}?comments`,
});

// about a risk, which the owner named in the data has
const riskNotice = (message: (LL: TranslationFunctions, actor: string, name: string) => string) => ({
  message: (LL: TranslationFunctions, name: string, data: Record<string, string>) =>
    message(LL, data.actor || LL.commentDeletedUser(), name),
  namesSubject: true,
  href: ({ referenceId, data }: UserNotification) =>
    `${roadmapOwner(data).route.replace(/\/roadmaps$/, '/risks')}/${referenceId}`,
});

// about a comment on a storyboard story
// about the sign-off of a version of a sketchboard, which opens it
const sketchboardSignOff = (message: (LL: TranslationFunctions, actor: string, version: string) => string) => ({
  message: (LL: TranslationFunctions, _: string, data: Record<string, string>) =>
    message(LL, data.actor || LL.commentDeletedUser(), data.version),
  href: (notification: UserNotification) => `${sketchboardPath(notification)}?signoff=${notification.data.version}`,
});

const storyboardComment = (message: (LL: TranslationFunctions, actor: string) => string) => ({
  message: (LL: TranslationFunctions, _: string, data: Record<string, string>) =>
    message(LL, data.actor || LL.commentDeletedUser()),
  // the story the comment is on is opened when it is known
  href: ({ referenceId, data }: UserNotification) =>
    `${appRoutes.storyboard}/${referenceId}${data.storyId ? `?story=${data.storyId}` : ''}`,
});

// about feedback or notes of a Sprint Review, which opens on what they are on
const sprintReviewFeedback = (message: (LL: TranslationFunctions, actor: string) => string) => ({
  message: (LL: TranslationFunctions, _: string, data: Record<string, string>) =>
    message(LL, data.actor || LL.commentDeletedUser()),
  href: ({ referenceId, data }: UserNotification) =>
    `${appRoutes.sprintReview}/${referenceId}${data.itemId ? `?item=${data.itemId}` : ''}`,
});

// about a comment on a team's check-ins, whose reference is the team
const checkinComment = (message: (LL: TranslationFunctions, actor: string) => string) => ({
  message: (LL: TranslationFunctions, _: string, data: Record<string, string>) =>
    message(LL, data.actor || LL.commentDeletedUser()),
  href: ({ referenceId, data }: UserNotification) => {
    const department = data.departmentId ? `/department/${data.departmentId}` : '';
    const organization = data.organizationId ? `${appRoutes.organization}/${data.organizationId}${department}` : '';

    const page = organization
      ? `${organization}/team/${referenceId}/checkin`
      : `${appRoutes.team}/${referenceId}/checkin`;
    // the day and check-in the comment is on are opened when they are known
    const query = new URLSearchParams();
    if (data.checkinDate && data.checkinId) {
      query.set('date', data.checkinDate);
      query.set('checkin', data.checkinId);
    }

    return query.size ? `${page}?${query}` : page;
  },
});

// about a comment on a retro item or action item, which is opened when it is known
const retroComment = (message: (LL: TranslationFunctions, actor: string) => string) => ({
  message: (LL: TranslationFunctions, _: string, data: Record<string, string>) =>
    message(LL, data.actor || LL.commentDeletedUser()),
  href: ({ referenceId, data }: UserNotification) => {
    const query = data.itemId ? `?item=${data.itemId}` : data.actionId ? `?action=${data.actionId}` : '';

    return `${appRoutes.retro}/${referenceId}${query}`;
  },
});

// about the working agreement of a team, whose name is shown below the message
const teamAgreement = (message: (LL: TranslationFunctions) => string) => ({
  message,
  href: ({ data }: UserNotification) => agreementLocation(data).path,
});

// about a wiki page, whose title is shown below the message
const wikiPage = (message: (LL: TranslationFunctions, actor: string) => string) => ({
  message: (LL: TranslationFunctions, _: string, data: Record<string, string>) =>
    message(LL, data.actor || LL.commentDeletedUser()),
  href: ({ referenceId, data }: UserNotification) => wikiPagePath(data, referenceId!),
});

// about a question asked in a wiki, which is the reference and is opened in the wiki's questions
const wikiQuestion = (message: (LL: TranslationFunctions, actor: string) => string) => ({
  message: (LL: TranslationFunctions, _: string, data: Record<string, string>) =>
    message(LL, data.actor || LL.commentDeletedUser()),
  href: ({ referenceId, data }: UserNotification) => `${wikiPagePath(data, 'questions')}?question=${referenceId}`,
});

const statusName = (LL: TranslationFunctions, data: Record<string, string>) =>
  itemLookupName(
    { name: data.status, key: data.statusKey, isGlobal: data.statusGlobal === 'true' } as any,
    'statuses',
    LL,
  );

// How to show each notification type. Types missing here, such as from a newer server, are not shown.
export const notificationTypes: Record<string, NotificationType> = {
  ORGANIZATION_INVITE: invite('organization', LL => LL.inviteReceivedOrganization()),
  DEPARTMENT_INVITE: invite('department', LL => LL.inviteReceivedDepartment()),
  TEAM_INVITE: invite('team', LL => LL.inviteReceivedTeam()),
  PROJECT_INVITE: invite('project', LL => LL.inviteReceivedProject()),
  // someone sent the person private feedback, or asked them for it
  PRIVATE_FEEDBACK_RECEIVED: {
    message: (LL, _, data) => LL.notificationPrivateFeedbackReceived({ actor: data.actor || LL.commentDeletedUser() }),
    href: () => appRoutes.privateFeedback,
  },
  PRIVATE_FEEDBACK_SHARED: {
    message: (LL, _, data) => LL.notificationPrivateFeedbackShared({ actor: data.actor || LL.commentDeletedUser() }),
    href: () => `${appRoutes.privateFeedback}?tab=shared`,
  },
  PRIVATE_FEEDBACK_REQUESTED: {
    message: (LL, _, data) => LL.notificationPrivateFeedbackRequested({ actor: data.actor || LL.commentDeletedUser() }),
    href: () => `${appRoutes.privateFeedback}?tab=requests`,
  },
  // who the person reports to, or who reports to them, changed
  ORG_REPORTING_CHANGED: {
    message: LL => LL.notificationOrgReportingChanged(),
    href: ({ referenceId }) => `${appRoutes.organization}/${referenceId}/reporting`,
  },
  ORG_REPORTS_UNASSIGNED: {
    message: LL => LL.notificationOrgReportsUnassigned(),
    href: ({ referenceId }) => `${appRoutes.organization}/${referenceId}/reporting`,
  },
  // an admin removed part of the person's organization profile, or it is time they reviewed it
  ORG_PROFILE_REMOVED: {
    message: (LL, name) => LL.notificationOrgProfileRemoved({ name }),
    namesSubject: true,
    href: ({ referenceId, data }) => `${appRoutes.organization}/${referenceId}/people/${data.userId}`,
  },
  ORG_PROFILE_REVIEW: {
    message: (LL, name) => LL.notificationOrgProfileReview({ name }),
    namesSubject: true,
    href: ({ referenceId, data }) => `${appRoutes.organization}/${referenceId}/people/${data.userId}`,
  },
  // peers someone they lead named, awaiting approval
  REVIEW_PEERS_NAMED: {
    message: (LL, name) => LL.notificationReviewPeers({ name }),
    namesSubject: true,
    href: ({ referenceId }) => `${appRoutes.reviewPeers}/${referenceId}`,
  },
  // results to pass on, one's own being given, and a submitted review opened again
  REVIEW_RESULTS_TO_SHARE: {
    message: (LL, name) => LL.notificationReviewToShare({ name }),
    namesSubject: true,
    href: () => appRoutes.myWork,
  },
  REVIEW_RESULTS_SHARED: {
    message: (LL, name) => LL.notificationReviewShared({ name }),
    namesSubject: true,
    href: () => appRoutes.reviewResults,
  },
  REVIEW_REOPENED: {
    message: (LL, name) => LL.notificationReviewReopened({ name }),
    namesSubject: true,
    href: () => appRoutes.myWork,
  },
  // reviews the person has yet to write
  REVIEW_DUE: {
    message: (LL, name) => LL.notificationReviewDue({ name }),
    namesSubject: true,
    href: () => appRoutes.myWork,
  },
  REVIEW_OVERDUE: {
    message: (LL, name) => LL.notificationReviewOverdue({ name }),
    namesSubject: true,
    href: () => appRoutes.myWork,
  },
  // an admin turned down a skill the person suggested for the catalog
  ORG_SKILL_REJECTED: {
    message: (LL, name, data) => LL.notificationOrgSkillRejected({ name, skill: data.skill }),
    namesSubject: true,
    href: ({ referenceId }) => `${appRoutes.organization}/${referenceId}/skills`,
  },
  // an admin added or removed one of the person's certifications
  ORG_CREDENTIAL_ADDED: {
    message: (LL, name, data) => LL.notificationOrgCredentialAdded({ name, credential: data.credential }),
    namesSubject: true,
    href: ({ referenceId, data }) => `${appRoutes.organization}/${referenceId}/people/${data.userId}`,
  },
  ORG_CREDENTIAL_REMOVED: {
    message: (LL, name, data) => LL.notificationOrgCredentialRemoved({ name, credential: data.credential }),
    namesSubject: true,
    href: ({ referenceId, data }) => `${appRoutes.organization}/${referenceId}/people/${data.userId}`,
  },
  // a member changed a verified record, which admins may verify again
  ORG_CREDENTIAL_CHANGED: {
    message: (LL, name, data) =>
      LL.notificationOrgCredentialChanged({ name, user: data.userName, credential: data.credential }),
    namesSubject: true,
    href: ({ referenceId, data }) => `${appRoutes.organization}/${referenceId}/people/${data.userId}`,
  },
  // one of the person's certifications expires soon
  ORG_CREDENTIAL_EXPIRING: {
    message: (LL, name, data) =>
      LL.notificationOrgCredentialExpiring({ name, credential: data.credential, date: data.expiryDate }),
    namesSubject: true,
    href: ({ referenceId, data }) => `${appRoutes.organization}/${referenceId}/people/${data.userId}`,
  },
  TEAM_ADDED: {
    message: (LL, name) => LL.notificationAddedToTeam({ name }),
    namesSubject: true,
    href: ({ referenceId, data }) => {
      const department = data.departmentId ? `/department/${data.departmentId}` : '';

      return `${appRoutes.organization}/${data.organizationId}${department}/team/${referenceId}`;
    },
    action: LL => LL.notificationViewTeam(),
  },
  ITEM_ASSIGNED: workItem((LL, actor) => LL.notificationItemAssigned({ actor })),
  ITEM_MENTIONED: workItem((LL, actor) => LL.notificationItemMentioned({ actor })),
  ITEM_REPLY: workItem((LL, actor) => LL.notificationItemReply({ actor })),
  ITEM_COMMENT: workItem((LL, actor) => LL.notificationItemComment({ actor })),
  ITEM_STATUS: workItem((LL, actor, data) => LL.notificationItemStatus({ actor, status: statusName(LL, data) })),
  ITEM_ARCHIVED: workItem((LL, actor) => LL.notificationItemArchived({ actor })),
  ITEM_RESTORED: workItem((LL, actor) => LL.notificationItemRestored({ actor })),
  // a reviewer asked to sign a requirement off, and the answer to those who asked
  ITEM_APPROVAL_REQUESTED: workItem((LL, actor) => LL.notificationRequirementApprovalRequested({ actor })),
  ITEM_APPROVAL_DECIDED: workItem((LL, actor, data) =>
    data.decision === 'approved'
      ? LL.notificationRequirementApprovalApproved({ actor })
      : LL.notificationRequirementApprovalChanges({ actor }),
  ),
  // about a comment on a storyboard story, whose name is shown below the message
  STORYBOARD_MENTIONED: storyboardComment((LL, actor) => LL.notificationItemMentioned({ actor })),
  STORYBOARD_REPLY: storyboardComment((LL, actor) => LL.notificationItemReply({ actor })),
  // about feedback in a Sprint Review, whose name is shown below the message
  SPRINT_REVIEW_MENTIONED: sprintReviewFeedback((LL, actor) => LL.notificationItemMentioned({ actor })),
  SPRINT_REVIEW_REPLY: sprintReviewFeedback((LL, actor) => LL.notificationItemReply({ actor })),
  // about a comment on a team's check-ins, whose name is shown below the message
  CHECKIN_MENTIONED: checkinComment((LL, actor) => LL.notificationItemMentioned({ actor })),
  CHECKIN_REPLY: checkinComment((LL, actor) => LL.notificationItemReply({ actor })),
  // a parking lot topic of a team's check-ins assigned to the person, which the team's check-in page shows
  // a teammate offered to help with the person's blocker
  CHECKIN_HELP_OFFERED: checkinComment((LL, actor) => LL.notificationCheckinHelpOffered({ actor })),
  CHECKIN_PARKING_ASSIGNED: checkinComment((LL, actor) => LL.notificationParkingLotAssigned({ actor })),
  // the team waits on the person's check-in, whose name is shown below the message
  CHECKIN_REMINDER: checkinComment(LL => LL.notificationCheckinReminder()),
  TEAM_AGREEMENT_ACKNOWLEDGE: teamAgreement(LL => LL.notificationAgreementAcknowledge()),
  TEAM_AGREEMENT_REVIEW_DUE: teamAgreement(LL => LL.notificationAgreementReviewDue()),
  // about a comment in a retro, whose name is shown below the message
  RETRO_MENTIONED: retroComment((LL, actor) => LL.notificationItemMentioned({ actor })),
  RETRO_REPLY: retroComment((LL, actor) => LL.notificationItemReply({ actor })),
  // a new version of a diagram the person watches, whose name is shown below the message
  DIAGRAM_PUBLISHED: {
    message: (LL, _, data) =>
      LL.notificationDiagramPublished({ actor: data.actor || LL.commentDeletedUser(), version: data.version }),
    href: ({ referenceId, data }) => diagramPath(referenceId, data),
  },
  // comments on a diagram, which opens with them shown
  DIAGRAM_COMMENTED: diagramComment((LL, actor) => LL.notificationDiagramCommented({ actor })),
  DIAGRAM_COMMENT_MENTIONED: diagramComment((LL, actor) => LL.notificationItemMentioned({ actor })),
  DIAGRAM_COMMENT_REPLY: diagramComment((LL, actor) => LL.notificationItemReply({ actor })),
  DIAGRAM_APPROVAL_REQUESTED: diagramSignOff((LL, actor, version) =>
    LL.notificationDiagramApprovalRequested({ actor, version }),
  ),
  DIAGRAM_APPROVED: diagramSignOff((LL, actor, version) => LL.notificationDiagramApproved({ actor, version })),
  DIAGRAM_CHANGES_REQUESTED: diagramSignOff((LL, actor, version) =>
    LL.notificationDiagramChangesRequested({ actor, version }),
  ),
  // a new version of a sketchboard the person watches, and the comments on one
  SKETCHBOARD_PUBLISHED: {
    message: (LL, _, data) =>
      LL.notificationSketchboardPublished({ actor: data.actor || LL.commentDeletedUser(), version: data.version }),
    href: sketchboardPath,
  },
  SKETCHBOARD_APPROVAL_REQUESTED: sketchboardSignOff((LL, actor, version) =>
    LL.notificationSketchboardApprovalRequested({ actor, version }),
  ),
  SKETCHBOARD_APPROVED: sketchboardSignOff((LL, actor, version) =>
    LL.notificationSketchboardApproved({ actor, version }),
  ),
  SKETCHBOARD_CHANGES_REQUESTED: sketchboardSignOff((LL, actor, version) =>
    LL.notificationSketchboardChangesRequested({ actor, version }),
  ),
  TEST_CASE_ASSIGNED: {
    message: (LL, _, data) =>
      LL.notificationTestCaseAssigned({ actor: data.actor || LL.commentDeletedUser(), name: data.name }),
    href: ({ referenceId, data }) =>
      `${appRoutes.projects}/${data.projectId}/tests/runs/${referenceId}/cases/${data.caseId}`,
  },
  RISK_ASSIGNED: riskNotice((LL, actor, name) => LL.notificationRiskAssigned({ actor, name })),
  RISK_REVIEW_DUE: riskNotice((LL, _, name) => LL.notificationRiskReviewDue({ name })),
  RISK_COMMENTED: riskNotice((LL, actor, name) => LL.notificationRiskCommented({ actor, name })),
  RISK_COMMENT_MENTIONED: riskNotice((LL, actor) => LL.notificationItemMentioned({ actor })),
  RISK_COMMENT_REPLY: riskNotice((LL, actor) => LL.notificationItemReply({ actor })),
  // changes to a risk the person watches
  RISK_WATCHED_COMMENTED: riskNotice((LL, actor, name) => LL.notificationRiskWatchedCommented({ actor, name })),
  RISK_RATED: riskNotice((LL, actor, name) => LL.notificationRiskRated({ actor, name })),
  RISK_CLOSED: riskNotice((LL, actor, name) => LL.notificationRiskClosed({ actor, name })),
  RISK_REOPENED: riskNotice((LL, actor, name) => LL.notificationRiskReopened({ actor, name })),
  SKETCHBOARD_COMMENTED: sketchboardComment((LL, actor) => LL.notificationSketchboardCommented({ actor })),
  SKETCHBOARD_COMMENT_MENTIONED: sketchboardComment((LL, actor) => LL.notificationItemMentioned({ actor })),
  SKETCHBOARD_COMMENT_REPLY: sketchboardComment((LL, actor) => LL.notificationItemReply({ actor })),
  WIKI_MENTIONED: wikiPage((LL, actor) => LL.notificationItemMentioned({ actor })),
  WIKI_COMMENT_MENTIONED: wikiPage((LL, actor) => LL.notificationItemMentioned({ actor })),
  WIKI_COMMENT_REPLY: wikiPage((LL, actor) => LL.notificationItemReply({ actor })),
  // changes to a wiki page the person watches
  WIKI_PAGE_UPDATED: wikiPage((LL, actor) => LL.notificationWikiPageUpdated({ actor })),
  WIKI_PAGE_COMMENTED: wikiPage((LL, actor) => LL.notificationWikiPageCommented({ actor })),
  WIKI_PAGE_MOVED: wikiPage((LL, actor) => LL.notificationWikiPageMoved({ actor })),
  WIKI_PAGE_DELETED: wikiPage((LL, actor) => LL.notificationWikiPageDeleted({ actor })),
  // the owner of a page whose review date has come, so there is no one who did it
  WIKI_PAGE_REVIEW_DUE: wikiPage(LL => LL.notificationWikiPageReviewDue()),
  WIKI_PAGE_VERIFY_EXPIRING: wikiPage(LL => LL.notificationWikiPageVerifyExpiring()),
  WIKI_PAGE_VERIFY_EXPIRED: wikiPage(LL => LL.notificationWikiPageVerifyExpired()),
  // answers to a question the person asked or follows, the answer they wrote being chosen, and a mention in one
  WIKI_QUESTION_ANSWERED: wikiQuestion((LL, actor) => LL.notificationWikiQuestionAnswered({ actor })),
  WIKI_ANSWER_ACCEPTED: wikiQuestion((LL, actor) => LL.notificationWikiAnswerAccepted({ actor })),
  WIKI_QUESTION_MENTIONED: wikiQuestion((LL, actor) => LL.notificationItemMentioned({ actor })),
  // a reviewer asked to sign a page off, and the answer to those who asked
  WIKI_APPROVAL_REQUESTED: wikiPage((LL, actor) => LL.notificationWikiApprovalRequested({ actor })),
  WIKI_APPROVAL_DECIDED: wikiPage((LL, actor, data) =>
    data.decision === 'approved'
      ? LL.notificationWikiApprovalApproved({ actor })
      : LL.notificationWikiApprovalChanges({ actor }),
  ),
  // the roadmap's name is shown below the message
  ROADMAP_HEALTH: {
    message: (LL, _, data) => {
      const health =
        {
          on_track: LL.roadmapHealthOnTrack(),
          at_risk: LL.roadmapHealthAtRisk(),
          off_track: LL.roadmapHealthOffTrack(),
          completed: LL.roadmapHealthCompleted(),
          on_hold: LL.roadmapHealthOnHold(),
          cancelled: LL.roadmapHealthCancelled(),
        }[data.health] ?? data.health;

      return LL.notificationRoadmapHealth({ actor: data.actor || LL.commentDeletedUser(), health });
    },
    href: ({ referenceId, data }) => `${roadmapOwner(data).route}/${referenceId}`,
  },
  // the project's name is shown below the message
  PROJECT_HEALTH: {
    message: (LL, _, data) => {
      const health =
        {
          on_track: LL.roadmapHealthOnTrack(),
          at_risk: LL.roadmapHealthAtRisk(),
          off_track: LL.roadmapHealthOffTrack(),
          completed: LL.roadmapHealthCompleted(),
          on_hold: LL.roadmapHealthOnHold(),
          cancelled: LL.roadmapHealthCancelled(),
        }[data.health] ?? data.health;

      return LL.notificationProjectHealth({ actor: data.actor || LL.commentDeletedUser(), health });
    },
    href: ({ referenceId }) => `${appRoutes.projects}/${referenceId}`,
  },
  SUPPORT_TICKET_NEW: supportTicket((LL, name) => LL.notificationNewSupportTicket({ name })),
  SUPPORT_TICKET_ASSIGNED: supportTicket((LL, name) => LL.notificationSupportTicketAssigned({ name })),
  SUPPORT_TICKET_REPLY: supportTicket((LL, name) => LL.notificationSupportTicketReply({ name })),
  SUPPORT_TICKET_ANSWERED: ownSupportTicket(LL => LL.notificationSupportTicketAnswered()),
  SUPPORT_TICKET_RESOLVED: ownSupportTicket(LL => LL.notificationSupportTicketResolved()),
  // opens support, where it is contested
  PUBLIC_LINK_LOCKED: {
    message: (LL, name, data) =>
      data.itemType === 'feedback_portal'
        ? LL.notificationFeedbackPortalLocked({ name, reason: data.reason ?? '' })
        : LL.notificationPublicLinkLocked({ name, reason: data.reason ?? '' }),
    namesSubject: true,
    href: () => appRoutes.support,
    action: LL => LL.notificationContactSupport(),
  },
};
