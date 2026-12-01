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

  switch (code) {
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
