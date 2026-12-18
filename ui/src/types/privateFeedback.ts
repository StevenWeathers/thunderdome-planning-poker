export type PrivateFeedbackUser = {
  id: string;
  name: string;
  avatar: string;
  gravatarHash: string;
  pictureUrl: string;
  /** in the list of people, unset for those who couldn't answer a request */
  canAsk?: boolean;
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
};

export type PrivateFeedbackRequests = {
  incoming: PrivateFeedbackRequest[];
  outgoing: PrivateFeedbackRequest[];
};
