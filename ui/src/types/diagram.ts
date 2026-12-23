export type DiagramNodeType =
  | 'rectangle'
  | 'rounded'
  | 'ellipse'
  | 'diamond'
  | 'text'
  | 'note'
  | 'group'
  | 'database'
  | 'cache'
  | 'queue'
  | 'storage'
  | 'server'
  | 'container'
  | 'function'
  | 'gateway'
  | 'loadbalancer'
  | 'firewall'
  | 'cloud'
  | 'browser'
  | 'mobile'
  | 'user'
  | 'document';

export type DiagramColor = 'default' | 'gray' | 'blue' | 'green' | 'yellow' | 'red' | 'purple';
export type DiagramRoute = 'straight' | 'elbow';
export type DiagramArrows = 'none' | 'end' | 'both';

export interface DiagramNode {
  id: string;
  type: DiagramNodeType;
  x: number;
  y: number;
  w: number;
  h: number;
  text: string;
  color: DiagramColor;
}

export interface DiagramEdge {
  id: string;
  from: string;
  to: string;
  text: string;
  route: DiagramRoute;
  arrows: DiagramArrows;
  dashed: boolean;
}

export interface DiagramData {
  nodes: DiagramNode[];
  edges: DiagramEdge[];
}

export interface Diagram {
  id: string;
  projectId: string;
  name: string;
  data: DiagramData;
  revision: number;
  version: number;
  createdAt: string;
  updatedAt: string;
}

export interface DiagramVersion {
  version: number;
  name: string;
  note: string;
  createdBy: string;
  createdAt: string;
  data?: DiagramData;
}
