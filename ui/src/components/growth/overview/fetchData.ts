import type { ApiClient } from '../../../types/apiclient';

export const fetchData = <T>(xfetch: ApiClient, url: string): Promise<T> =>
  xfetch(url)
    .then(res => res.json())
    .then(result => result.data as T);
