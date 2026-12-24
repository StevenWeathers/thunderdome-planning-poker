import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { DiagramColor, DiagramHead, DiagramNodeType, DiagramSide } from '../../types/diagram';

/** what a shape is called among all of them, C4's saying so as some share a name with a plain one */
export function shapeName(LL: TranslationFunctions, type: DiagramNodeType): string {
  return type.startsWith('c4') ? `C4 ${elementName(LL, type)}` : elementName(LL, type);
}

/** what a new shape is labelled */
export function elementName(LL: TranslationFunctions, type: DiagramNodeType): string {
  const names: Record<DiagramNodeType, () => string> = {
    image: LL.diagramShapeImage,
    rectangle: LL.diagramShapeRectangle,
    rounded: LL.diagramShapeService,
    ellipse: LL.diagramShapeEllipse,
    diamond: LL.diagramShapeDecision,
    text: LL.diagramShapeText,
    note: LL.diagramShapeNote,
    group: LL.diagramShapeGroup,
    swimlane: LL.diagramShapeSwimlane,
    lane: LL.diagramShapeLane,
    card: LL.diagramShapeCard,
    table: LL.diagramShapeTable,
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
    c4Person: LL.diagramShapeC4Person,
    c4System: LL.diagramShapeC4System,
    c4Container: LL.diagramShapeC4Container,
    c4Component: LL.diagramShapeC4Component,
    c4Database: LL.diagramShapeC4Database,
    c4Queue: LL.diagramShapeC4Queue,
    c4External: LL.diagramShapeC4External,
    c4Boundary: LL.diagramShapeC4Boundary,
  };

  return names[type]();
}

// what people also call a shape, so that a search for it finds it
const aliases: Partial<Record<DiagramNodeType, string>> = {
  c4Person: 'c4 actor user role',
  c4System: 'c4 context',
  c4Container: 'c4 application service',
  c4Component: 'c4 module',
  c4Database: 'c4 db datastore',
  c4Queue: 'c4 mq message broker topic',
  c4External: 'c4 third party',
  c4Boundary: 'c4 enterprise group',
  rounded: 'service microservice api app',
  diamond: 'condition branch',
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
  group: 'vpc subnet zone region cluster group',
  card: 'step box task process',
  table: 'entity schema erd database columns',
  swimlane: 'column lane',
  lane: 'row swimlane',
  note: 'sticky post-it comment',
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

export function headName(LL: TranslationFunctions, head: DiagramHead): string {
  const names: Record<DiagramHead, () => string> = {
    none: LL.diagramArrowNone,
    arrow: LL.diagramHeadArrow,
    open: LL.diagramHeadOpen,
    triangle: LL.diagramHeadTriangle,
    diamond: LL.diagramHeadDiamond,
    diamondFilled: LL.diagramHeadDiamondFilled,
    one: LL.diagramHeadOne,
    many: LL.diagramHeadMany,
    oneOrMany: LL.diagramHeadOneOrMany,
    zeroOrOne: LL.diagramHeadZeroOrOne,
    zeroOrMany: LL.diagramHeadZeroOrMany,
  };

  return names[head]();
}

export function sideName(LL: TranslationFunctions, side: DiagramSide): string {
  const names: Record<DiagramSide, () => string> = {
    top: LL.diagramSideTop,
    right: LL.diagramSideRight,
    bottom: LL.diagramSideBottom,
    left: LL.diagramSideLeft,
  };

  return names[side]();
}
