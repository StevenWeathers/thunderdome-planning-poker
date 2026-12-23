import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { DiagramColor, DiagramNodeType } from '../../types/diagram';

export function shapeName(LL: TranslationFunctions, type: DiagramNodeType): string {
  const names: Record<DiagramNodeType, () => string> = {
    rectangle: LL.diagramShapeRectangle,
    rounded: LL.diagramShapeService,
    ellipse: LL.diagramShapeEllipse,
    diamond: LL.diagramShapeDecision,
    text: LL.diagramShapeText,
    note: LL.diagramShapeNote,
    group: LL.diagramShapeGroup,
    database: LL.diagramShapeDatabase,
    cache: LL.diagramShapeCache,
    queue: LL.diagramShapeQueue,
    storage: LL.diagramShapeStorage,
    server: LL.diagramShapeServer,
    container: LL.diagramShapeContainer,
    function: LL.diagramShapeFunction,
    gateway: LL.diagramShapeGateway,
    loadbalancer: LL.diagramShapeLoadBalancer,
    firewall: LL.diagramShapeFirewall,
    cloud: LL.diagramShapeCloud,
    browser: LL.diagramShapeBrowser,
    mobile: LL.diagramShapeMobile,
    user: LL.diagramShapeUser,
    document: LL.diagramShapeDocument,
  };

  return names[type]();
}

export function colorName(LL: TranslationFunctions, color: DiagramColor): string {
  const names: Record<DiagramColor, () => string> = {
    default: LL.diagramColorDefault,
    gray: LL.diagramColorGray,
    blue: LL.diagramColorBlue,
    green: LL.diagramColorGreen,
    yellow: LL.diagramColorYellow,
    red: LL.diagramColorRed,
    purple: LL.diagramColorPurple,
  };

  return names[color]();
}
