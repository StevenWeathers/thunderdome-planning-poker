import { getContext, setContext } from 'svelte';

import { AppConfig } from '../../config';
import type { ApiClient } from '../../types/apiclient';
import type { NotificationService } from '../../types/notifications';
import type { RiskOrigin } from '../../types/risk';

export interface RiskCapture {
  type: RiskOrigin['type'];
  /** the retro or storyboard */
  sessionId: () => string;
  xfetch: ApiClient;
  /** read when used, as the app's notifications may not be there yet when the page starts */
  notifications: () => NotificationService;
}

const key = Symbol('riskCapture');

/** lets the items of a retro or storyboard below be made into risks, where the instance has risk registers */
export function provideRiskCapture(
  type: RiskOrigin['type'],
  sessionId: () => string,
  xfetch: ApiClient,
  notifications: () => NotificationService,
): void {
  if (AppConfig.FeatureRisks) {
    setContext<RiskCapture>(key, { type, sessionId, xfetch, notifications });
  }
}

/** undefined where items can't be made into risks */
export function useRiskCapture(): RiskCapture | undefined {
  return getContext<RiskCapture | undefined>(key);
}
