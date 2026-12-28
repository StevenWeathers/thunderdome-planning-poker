declare global {
  interface Window {
    appConfig: any;
  }
}

const locales = {
  de: 'Deutsch',
  en: 'English',
  es: 'Español',
  fr: 'Français',
  pt: 'Português',
  ru: 'Русский',
  fa: 'Persian',
  it: 'Italiano',
};
const rtlLanguages = ['fa'];

const AppConfig =
  typeof window.appConfig != 'undefined'
    ? window.appConfig
    : {
        PathPrefix: '',
        DefaultLocale: 'en',
        Subscription: {},
        RetroDefaultTemplateID: '',
      };

const { PathPrefix, DefaultLocale } = AppConfig;

// how many of the latest games, retros and storyboards the team page previews
export const TEAM_PREVIEW_LIMIT = 5;

const adminPrefix = `${PathPrefix}/admin`;
const appRoutes = {
  landing: `${PathPrefix}/`,
  dashboard: `${PathPrefix}/dashboard`,
  myWork: `${PathPrefix}/my-work`,
  register: `${PathPrefix}/register`,
  login: `${PathPrefix}/login`,
  resetPwd: `${PathPrefix}/reset-password`,
  verifyAct: `${PathPrefix}/verify-account`,
  magicLink: `${PathPrefix}/magic-link`,
  orgSSOConfirm: `${PathPrefix}/sso/confirm`,
  authorizeApp: `${PathPrefix}/authorize-app`,
  profile: `${PathPrefix}/profile`,
  battles: `${PathPrefix}/battles`,
  battle: `${PathPrefix}/battle`,
  games: `${PathPrefix}/games`,
  game: `${PathPrefix}/game`,
  retros: `${PathPrefix}/retros`,
  retro: `${PathPrefix}/retro`,
  sprintReviews: `${PathPrefix}/sprint-reviews`,
  sprintReview: `${PathPrefix}/sprint-review`,
  storyboards: `${PathPrefix}/storyboards`,
  storyboard: `${PathPrefix}/storyboard`,
  teams: `${PathPrefix}/teams`,
  myGrowth: `${PathPrefix}/my-growth`,
  shoutouts: `${PathPrefix}/shoutouts`,
  privateFeedback: `${PathPrefix}/private-feedback`,
  goals: `${PathPrefix}/goals`,
  growth: `${PathPrefix}/growth`,
  competencies: `${PathPrefix}/competencies`,
  oneOnOnes: `${PathPrefix}/one-on-ones`,
  myReviews: `${PathPrefix}/my-reviews`,
  reviewPeers: `${PathPrefix}/review-peers`,
  reviewResults: `${PathPrefix}/review-results`,
  organization: `${PathPrefix}/organization`,
  team: `${PathPrefix}/team`,
  admin: adminPrefix,
  adminSupportTickets: `${adminPrefix}/support-tickets`,
  adminPublicLinks: `${adminPrefix}/public-links`,
  adminDelivery: `${adminPrefix}/delivery`,
  adminSystem: `${adminPrefix}/system`,
  adminMaintenance: `${adminPrefix}/maintenance`,
  adminPokerGames: `${adminPrefix}/games`,
  adminRetros: `${adminPrefix}/retros`,
  adminStoryboards: `${adminPrefix}/storyboards`,
  adminTeams: `${adminPrefix}/teams`,
  adminOrganizations: `${adminPrefix}/organizations`,
  adminOrganizationSSO: `${adminPrefix}/organization-sso`,
  adminApiKeys: `${adminPrefix}/apikeys`,
  adminAlerts: `${adminPrefix}/alerts`,
  adminUsers: `${adminPrefix}/users`,
  adminSubscriptions: `${adminPrefix}/subscriptions`,
  adminStorage: `${adminPrefix}/storage`,
  adminTrends: `${adminPrefix}/trends`,
  adminStatistics: `${adminPrefix}/statistics`,
  adminEstimationScales: `${adminPrefix}/estimation-scales`,
  adminRetroTemplates: `${adminPrefix}/retro-templates`,
  adminRetroTags: `${adminPrefix}/retro-tags`,
  adminPersonaTemplates: `${adminPrefix}/persona-templates`,
  adminStoryboardTemplates: `${adminPrefix}/storyboard-templates`,
  adminHealthCheckTemplates: `${adminPrefix}/health-check-templates`,
  adminProjects: `${adminPrefix}/projects`,
  forTeams: `${PathPrefix}/for-teams`,
  dailyStandup: `${PathPrefix}/daily-standup`,
  forOrganizations: `${PathPrefix}/for-organizations`,
  subscriptionPricing: `${PathPrefix}/subscriptions/pricing`,
  subscriptionConfirmation: `${PathPrefix}/subscriptions/confirmation`,
  privacyPolicy: `${PathPrefix}/privacy-policy`,
  termsConditions: `${PathPrefix}/terms-conditions`,
  support: `${PathPrefix}/support`,
  supportTickets: `${PathPrefix}/support/tickets`,
  openSource: `${PathPrefix}/open-source`,
  selfHosting: `${PathPrefix}/self-hosting`,
  guides: `${PathPrefix}/guides`,
  invite: `${PathPrefix}/invite`,
  sharedDiagram: `${PathPrefix}/shared/diagrams`,
  sharedRoadmap: `${PathPrefix}/shared/roadmaps`,
  sharedSketchboard: `${PathPrefix}/shared/sketchboards`,
  /** a board by its ID alone, which leads on to wherever it now is */
  sketchboard: `${PathPrefix}/sketchboards`,
  diagram: `${PathPrefix}/diagrams`,
  sharedStoryboard: `${PathPrefix}/shared/storyboards`,
  sharedWikiPage: `${PathPrefix}/shared/wiki`,
  feedbackPortal: `${PathPrefix}/feedback`,
  feedbackUnsubscribe: `${PathPrefix}/feedback/unsubscribe`,
  projects: `${PathPrefix}/projects`,
};

export { locales, DefaultLocale, appRoutes, PathPrefix, AppConfig, rtlLanguages };
