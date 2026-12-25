import type { TranslationFunctions } from '../../i18n/i18n-types';
import type { DiagramColor, DiagramData, DiagramEdge, DiagramNode, DiagramNodeType } from '../../types/diagram';

// The drawings any new diagram can start from. What a project saves as its own are kept by the server.
export interface DiagramTemplate {
  id: string;
  name: string;
  data: DiagramData;
}

function shape(
  id: string,
  type: DiagramNodeType,
  x: number,
  y: number,
  w: number,
  h: number,
  text: string,
  color: DiagramColor = 'default',
): DiagramNode {
  return { id, type, x, y, w, h, text, color };
}

function link(from: string, to: string, more: Partial<DiagramEdge> = {}): DiagramEdge {
  return { id: `${from}-${to}`, from, to, text: '', route: 'elbow', arrows: 'end', dashed: false, ...more };
}

/** a foreign key from the table holding it to the one it refers to, as SQL import draws one */
function key(parent: string, child: string, column: string): DiagramEdge {
  return link(parent, child, {
    arrows: 'none',
    startHead: 'one',
    endHead: 'zeroOrMany',
    keys: [{ columns: [column] }],
  });
}

export function builtInTemplates(LL: TranslationFunctions): DiagramTemplate[] {
  return [
    {
      id: 'web',
      name: LL.diagramTplWeb(),
      data: {
        nodes: [
          shape('user', 'user', 0, 150, 80, 100, LL.diagramTplUser()),
          shape('app', 'browser', 200, 140, 180, 120, LL.diagramTplWebApp(), 'blue'),
          shape('lb', 'loadbalancer', 500, 150, 140, 100, LL.diagramTplLoadBalancer()),
          shape('api', 'server', 760, 160, 160, 80, LL.diagramTplApi(), 'teal'),
          shape('cache', 'cache', 1060, 0, 120, 100, LL.diagramTplCache()),
          shape('db', 'database', 1060, 150, 120, 100, LL.diagramTplDatabase()),
          shape('queue', 'queue', 1040, 320, 160, 80, LL.diagramTplQueue()),
          shape('worker', 'server', 760, 320, 160, 80, LL.diagramTplWorker(), 'teal'),
        ],
        edges: [
          link('user', 'app'),
          link('app', 'lb'),
          link('lb', 'api'),
          link('api', 'cache'),
          link('api', 'db'),
          link('api', 'queue', { dashed: true }),
          link('queue', 'worker', { dashed: true }),
        ],
      },
    },
    {
      id: 'pipeline',
      name: LL.diagramTplPipeline(),
      data: {
        nodes: [
          shape('commit', 'rounded', 0, 0, 140, 80, LL.diagramTplCommit()),
          shape('build', 'rectangle', 220, 0, 140, 80, LL.diagramTplBuild()),
          shape('test', 'rectangle', 440, 0, 140, 80, LL.diagramTplTest()),
          shape('passed', 'diamond', 660, -10, 140, 100, LL.diagramTplPassed()),
          shape('staging', 'rectangle', 900, 0, 140, 80, LL.diagramTplStaging(), 'blue'),
          shape('production', 'rounded', 1120, 0, 140, 80, LL.diagramTplProduction(), 'green'),
          shape('fix', 'rectangle', 660, 180, 140, 80, LL.diagramTplFix(), 'red'),
        ],
        edges: [
          link('commit', 'build'),
          link('build', 'test'),
          link('test', 'passed'),
          link('passed', 'staging', { text: LL.diagramTplYes() }),
          link('passed', 'fix', { text: LL.diagramTplNo() }),
          link('staging', 'production'),
        ],
      },
    },
    {
      // column names are left as code writes them
      id: 'data',
      name: LL.diagramTplData(),
      data: {
        nodes: [
          shape('users', 'table', 0, 0, 200, 80, 'users\nid uuid PK\nemail text UQ'),
          shape('orders', 'table', 320, 0, 220, 100, 'orders\nid bigint PK\nuser_id uuid FK\nplaced timestamptz'),
          shape('items', 'table', 660, 0, 220, 100, 'order_items\norder_id bigint PK FK\nline int PK\nquantity int'),
        ],
        edges: [key('users', 'orders', 'user_id'), key('orders', 'items', 'order_id')],
      },
    },
    {
      id: 'c4',
      name: LL.diagramTplContext(),
      data: {
        nodes: [
          shape('person', 'c4Person', 0, 0, 180, 170, LL.diagramTplUser()),
          shape('system', 'c4System', 320, 25, 200, 120, LL.diagramTplSystem()),
          shape('external', 'c4External', 660, 25, 200, 120, LL.diagramTplExternal()),
        ],
        edges: [
          link('person', 'system', { text: LL.diagramTplUses() }),
          link('system', 'external', { text: LL.diagramTplCalls() }),
        ],
      },
    },
  ];
}
