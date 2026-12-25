import { AppConfig, appRoutes } from '../../config';
import type { TranslationFunctions } from '../../i18n/i18n-types';

// what the landing pages that write up Diagrams say about them
export function diagramFeature(LL: TranslationFunctions) {
  const { FeatureWiki, FeatureMCP, FeatureDiagramPublicLinks, SubscriptionsEnabled } = AppConfig;

  return {
    title: LL.landingDiagramsTitle(),
    description: LL.landingDiagramsDescription(),
    features: [
      LL.landingDiagramsShapes(),
      LL.landingDiagramsTogether(),
      LL.landingDiagramsImport(),
      LL.landingDiagramsExport(),
      ...(FeatureWiki ? [LL.landingDiagramsWiki()] : []),
      ...(FeatureMCP ? [LL.landingDiagramsAgents()] : []),
    ],
    badge: SubscriptionsEnabled
      ? FeatureDiagramPublicLinks
        ? LL.landingDiagramsBadge()
        : LL.landingDiagramsBadgeTemplates()
      : undefined,
    badgeHref: SubscriptionsEnabled ? appRoutes.subscriptionPricing : undefined,
    shot: { name: 'project_diagram', alt: LL.landingDiagramsAlt() },
  };
}
