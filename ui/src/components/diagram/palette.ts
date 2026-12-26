// the colors of diagrams, which sketchboards share
import type { DiagramColor } from '../../types/diagram';

export const palette: Record<'light' | 'dark', Record<DiagramColor, { fill: string; stroke: string }>> = {
  light: {
    default: { fill: '#ffffff', stroke: '#374151' },
    gray: { fill: '#f3f4f6', stroke: '#6b7280' },
    red: { fill: '#fee2e2', stroke: '#b91c1c' },
    orange: { fill: '#ffedd5', stroke: '#c2410c' },
    yellow: { fill: '#fef9c3', stroke: '#a16207' },
    green: { fill: '#dcfce7', stroke: '#15803d' },
    teal: { fill: '#ccfbf1', stroke: '#0f766e' },
    blue: { fill: '#dbeafe', stroke: '#1d4ed8' },
    indigo: { fill: '#e0e7ff', stroke: '#4338ca' },
    purple: { fill: '#f3e8ff', stroke: '#7e22ce' },
    pink: { fill: '#fce7f3', stroke: '#be185d' },
  },
  dark: {
    default: { fill: '#1f2937', stroke: '#d1d5db' },
    gray: { fill: '#374151', stroke: '#9ca3af' },
    red: { fill: '#450a0a', stroke: '#f87171' },
    orange: { fill: '#431407', stroke: '#fb923c' },
    yellow: { fill: '#422006', stroke: '#facc15' },
    green: { fill: '#052e16', stroke: '#4ade80' },
    teal: { fill: '#042f2e', stroke: '#2dd4bf' },
    blue: { fill: '#172554', stroke: '#60a5fa' },
    indigo: { fill: '#1e1b4b', stroke: '#818cf8' },
    purple: { fill: '#3b0764', stroke: '#c084fc' },
    pink: { fill: '#500724', stroke: '#f472b6' },
  },
};
