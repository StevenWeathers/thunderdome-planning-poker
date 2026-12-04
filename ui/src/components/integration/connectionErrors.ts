import { get } from 'svelte/store';
import { user } from '../../stores';
import type { TranslationFunctions } from '../../i18n/i18n-types';

/** the message for a failed connection request, from the code the server answered with */
export async function connectionErrorMessage(error: any, LL: TranslationFunctions): Promise<string> {
  let code = '';
  try {
    code = (await error?.[1]?.json())?.error ?? '';
  } catch {
    // not every failure has a JSON body
  }

  // the tool's own explanation of a rejected search follows the code
  const rejected = 'ISSUE_QUERY_REJECTED: ';
  if (code.startsWith(rejected)) {
    return LL.jiraImportQueryRejected({ message: code.slice(rejected.length) });
  }

  const refused = 'ISSUE_REFUSED: ';
  if (code.startsWith(refused)) {
    return LL.estimateReasonRefused({ message: code.slice(refused.length) });
  }

  switch (code) {
    case 'ISSUE_ALREADY_LINKED':
      return LL.issueErrorExists();
    case 'ISSUE_CREATION_PENDING':
      return LL.issueErrorPending();
    case 'ISSUE_OUTCOME_UNKNOWN':
      return LL.issueErrorUnknown();
    case 'PAGE_INVALID':
      return LL.retroPublishErrorInvalid();
    case 'PAGE_OUTCOME_UNKNOWN':
      return LL.retroPublishErrorUnknown();
    case 'ISSUE_INVALID':
      return LL.issueErrorInvalid();
    case 'ISSUE_TARGET_NOT_FOUND':
      return LL.issueErrorGone();
    case 'REQUIRES_FACILITATOR':
      return LL.jiraImportNotFacilitator();
    case 'CONNECTION_NOT_FOUND':
      return LL.estimateReasonNoConnection();
    case 'CONNECTION_READ_ONLY':
      return LL.estimateReasonReadOnly();
    case 'REQUIRES_SUBSCRIBED_USER':
      user.update({ ...get(user), subscribed: false });
      return LL.connectionErrorSubscription();
    case 'CONNECTION_UNAUTHORIZED':
      return LL.connectionErrorUnauthorized();
    case 'CONNECTION_FAILED':
      return LL.connectionErrorFailed();
    case 'CONNECTION_ADDRESS_INVALID':
      return LL.connectionErrorAddressInvalid();
    case 'CONNECTION_ADDRESS_NOT_ALLOWED':
      return LL.connectionErrorAddressNotAllowed();
    case 'CONNECTION_ACCOUNT_REQUIRED':
      return LL.connectionErrorAccountRequired();
    case 'CONNECTION_RECONNECT_REQUIRED':
      return LL.connectionErrorReconnect();
    default:
      return LL.connectionErrorGeneric();
  }
}
