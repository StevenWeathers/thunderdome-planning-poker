import { AppConfig, appRoutes } from '../../config';
import type { TranslationFunctions } from '../../i18n/i18n-types';

// what the landing page says about Sketchboard
export function sketchboardFeature(LL: TranslationFunctions) {
  const { FeatureWiki, FeatureSketchboardPublicLinks, SubscriptionsEnabled } = AppConfig;

  return {
    title: LL.landingSketchTitle(),
    description: LL.landingSketchDescription(),
    features: [
      LL.landingSketchShapes(),
      LL.landingSketchTogether(),
      LL.landingSketchReview(),
      LL.landingSketchExport(),
      ...(FeatureWiki ? [LL.landingSketchWiki()] : []),
    ],
    badge: SubscriptionsEnabled
      ? FeatureSketchboardPublicLinks
        ? LL.landingSketchBadge()
        : LL.landingSketchBadgeTemplates()
      : undefined,
    badgeHref: SubscriptionsEnabled ? appRoutes.subscriptionPricing : undefined,
    shot: { name: 'sketchboard', alt: LL.landingSketchAlt() },
  };
}
