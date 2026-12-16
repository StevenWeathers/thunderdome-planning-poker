export type OnboardingScope = 'team' | 'department' | 'organization';

export type OnboardingTemplateStep = {
  id: string;
  text: string;
  /** a web address or a path of the app, empty for none */
  link: string;
  /** days after the checklist starts the step is due, 0 for no due date */
  dueOffsetDays: number;
};

export type OnboardingTemplate = {
  id: string;
  name: string;
  description: string;
  steps: OnboardingTemplateStep[];
  /** starts a checklist for each member who joins a team the template applies to */
  autoStart: boolean;
  /** who owns it, which a team's list includes those above it of */
  scope: OnboardingScope;
  createdAt: string;
  updatedAt: string;
};

export type OnboardingPerson = { id: string; name: string; avatar: string; gravatarHash: string; pictureUrl: string };

export type OnboardingStep = {
  id: string;
  position: number;
  text: string;
  link: string;
  /** YYYY-MM-DD, empty for none */
  dueOn: string;
  done: boolean;
  doneAt: string | null;
  doneBy: OnboardingPerson | null;
  overdue: boolean;
  workItemId: string;
  projectId: string;
};

export type Onboarding = {
  id: string;
  teamId: string;
  teamName: string;
  organizationId: string;
  departmentId: string;
  title: string;
  templateId: string;
  member: OnboardingPerson;
  buddy: OnboardingPerson | null;
  startedBy: OnboardingPerson | null;
  startedAt: string;
  completedAt: string | null;
  steps: OnboardingStep[];
  stepsTotal: number;
  stepsDone: number;
  stepsOverdue: number;
};
