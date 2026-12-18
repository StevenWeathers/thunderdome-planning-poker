export type ReviewType = 'self' | 'reporting' | 'peer' | 'upward' | 'project';

export type ReviewAnswerType = 'text' | 'rating' | 'ratingText' | 'singleChoice' | 'multipleChoice' | 'competency';

export type ReviewQuestion = {
  /** none until saved */
  id: string;
  heading: string;
  statement: string;
  example: string;
  answerType: ReviewAnswerType;
  choices: string[];
  /** the competency a competency question was made from */
  competencyId?: string;
  required: boolean;
  hiddenFromSubject: boolean;
  reviewTypes: ReviewType[];
};

export type ReviewTemplateContent = {
  name: string;
  description: string;
  instructions: string;
  reviewTypes: ReviewType[];
  /** labels each point, lowest first */
  ratingScale: string[];
  questions: ReviewQuestion[];
};

export type ReviewTemplate = ReviewTemplateContent & {
  id: string;
  scope: 'organization' | 'department' | 'team';
  /** belongs to where it is listed, rather than to what that is within */
  own: boolean;
  version: number;
  createdDate: string;
  updatedDate: string;
};
