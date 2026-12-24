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

// what people also call a shape, so that a search for it finds it
const aliases: Partial<Record<DiagramNodeType, string>> = {
  rounded: 'service microservice api app',
  diamond: 'condition branch',
  group: 'boundary vpc subnet zone region cluster',
  database: 'db sql postgres mysql nosql datastore',
  cache: 'redis memcached',
  queue: 'mq message broker topic stream kafka event bus',
  storage: 'bucket s3 blob object file',
  server: 'vm host machine compute',
  container: 'docker pod kubernetes k8s',
  function: 'lambda serverless faas',
  gateway: 'api proxy ingress',
  loadbalancer: 'lb proxy',
  firewall: 'waf security',
  cloud: 'external internet third party saas',
  browser: 'web client spa frontend',
  mobile: 'phone app ios android',
  user: 'person actor customer',
  document: 'file report',
};

/** whether a shape is one of those a search is for, by its translated name, its own or another it goes by */
export function shapeMatches(LL: TranslationFunctions, type: DiagramNodeType, search: string): boolean {
  const words = search.trim().toLocaleLowerCase().split(/\s+/);
  const known = `${shapeName(LL, type)} ${type} ${aliases[type] ?? ''}`.toLocaleLowerCase();

  return words.every(word => known.includes(word));
}

export function colorName(LL: TranslationFunctions, color: DiagramColor): string {
  const names: Record<DiagramColor, () => string> = {
    default: LL.diagramColorDefault,
    gray: LL.diagramColorGray,
    orange: LL.diagramColorOrange,
    teal: LL.diagramColorTeal,
    indigo: LL.diagramColorIndigo,
    pink: LL.diagramColorPink,
    blue: LL.diagramColorBlue,
    green: LL.diagramColorGreen,
    yellow: LL.diagramColorYellow,
    red: LL.diagramColorRed,
    purple: LL.diagramColorPurple,
  };

  return names[color]();
}
