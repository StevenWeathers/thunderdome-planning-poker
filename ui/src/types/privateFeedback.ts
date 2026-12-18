export type PrivateFeedbackUser = {
  id: string;
  name: string;
  avatar: string;
  gravatarHash: string;
  pictureUrl: string;
  /** in the list of people, unset for those who couldn't answer a request */
  canAsk?: boolean;
  /** in the list of people, who feedback to them can also be shared with */
  leads?: PrivateFeedbackUser[];
};

export type PrivateFeedback = {
  id: string;
  /** null once their account is gone */
  author: PrivateFeedbackUser | null;
  recipient: PrivateFeedbackUser;
  /** plain text, empty until the recipient opens it */
  message: string;
  requested: boolean;
  /** what was asked about, if anything */
  prompt: string;
  read: boolean;
  /** who it is about, when a lead asked for it about someone linked to them */
  about?: PrivateFeedbackUser;
  /** those the recipient reports to that it was shared with */
  sharedWith?: PrivateFeedbackUser[];
  createdDate: string;
};

export type PrivateFeedbackRequest = {
  id: string;
  requester: PrivateFeedbackUser;
  responder: PrivateFeedbackUser;
  message: string;
  createdDate: string;
  /** false when the one asked can no longer send to the one asking */
  canAnswer: boolean;
  /** who the feedback is to be about, when it isn't the one asking */
  about?: PrivateFeedbackUser;
};

export type PrivateFeedbackSubject = {
  user: PrivateFeedbackUser;
  organizationId: string;
  organizationName: string;
  askIds: string[];
};

export type PrivateFeedbackRequests = {
  incoming: PrivateFeedbackRequest[];
  outgoing: PrivateFeedbackRequest[];
};
