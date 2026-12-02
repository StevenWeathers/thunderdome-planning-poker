import { connectionErrorMessage } from '../../integration/connectionErrors';
import type { TranslationFunctions } from '../../../i18n/i18n-types';

/** the message for a failed import request, from the code the server answered with */
export async function importErrorMessage(error: any, LL: TranslationFunctions): Promise<string> {
  let code = '';
  try {
    // read from a copy, as what is left over goes on to the connection errors
    const response = error?.[1];
    code = (await (response?.clone ? response.clone() : response)?.json())?.error ?? '';
  } catch {
    // not every failure has a JSON body
  }

  switch (code) {
    case 'IMPORT_ACTIVE':
      return LL.projectImportErrorActive();
    case 'ORGANIZATION_OR_TEAM_SUBSCRIPTION_REQUIRED':
      return LL.projectImportErrorSubscription();
    case 'IMPORT_MAPPING_INVALID':
      return LL.projectImportErrorMapping();
    case 'IMPORT_CREATE_FORBIDDEN':
      return LL.projectImportErrorCreate();
    case 'IMPORT_NOT_FOUND':
    case 'IMPORT_STATE_INVALID':
      return LL.projectImportErrorState();
    case 'IMPORT_FILE_INVALID':
      return LL.projectImportErrorFileInvalid();
    case 'IMPORT_FILE_EMPTY':
      return LL.projectImportErrorFileEmpty();
    case 'IMPORT_FILE_TOO_LARGE':
      return LL.projectImportErrorFileTooLarge();
    case 'IMPORT_FILE_TOO_MANY':
      return LL.projectImportErrorFileTooMany();
    case 'IMPORT_FILE_DUPLICATE_KEY':
      return LL.projectImportErrorFileDuplicateKey();
    case 'IMPORT_FILE_DISABLED':
      return LL.projectImportErrorFileDisabled();
    default:
      return connectionErrorMessage(error, LL);
  }
}
