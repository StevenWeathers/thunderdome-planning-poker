import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { DeliveryQueue } from '../../types/delivery';

export function deliveryQueueNames(LL: TranslationFunctions): Record<DeliveryQueue, string> {
  return {
    invite: LL.deliveryQueueInvite(),
    email: LL.deliveryQueueEmail(),
    notification: LL.deliveryQueueNotification(),
    feedback: LL.deliveryQueueFeedback(),
    webhook: LL.deliveryQueueWebhook(),
    integration: LL.deliveryQueueIntegration(),
  };
}

export function isEmailQueue(queue: DeliveryQueue): boolean {
  return queue !== 'webhook' && queue !== 'integration';
}

/** a job added later shows by its own name until it is given one here */
export function backgroundJobNames(LL: TranslationFunctions): Record<string, string> {
  return {
    integration_jobs: LL.systemJobIntegration(),
    invite_emails: LL.systemJobInviteEmails(),
    email_retries: LL.systemJobEmailRetries(),
    item_emails: LL.systemJobItemEmails(),
    feedback_portal: LL.systemJobFeedbackPortal(),
    team_digests: LL.systemJobTeamDigests(),
    checkin_reminders: LL.systemJobCheckinReminders(),
    project_webhooks: LL.systemJobProjectWebhooks(),
    org_sso_domains: LL.systemJobOrgSsoDomains(),
    scim_provisioning: LL.systemJobScim(),
    wiki_reviews: LL.systemJobWikiReviews(),
    risk_reviews: LL.systemJobRiskReviews(),
    agreement_reminders: LL.systemJobAgreementReminders(),
    profile_reminders: LL.systemJobProfileReminders(),
    review_reminders: LL.systemJobReviewReminders(),
    item_archiving: LL.systemJobItemArchiving(),
    daily_stats: LL.systemJobDailyStats(),
    file_sweep: LL.systemJobFileSweep(),
  };
}
