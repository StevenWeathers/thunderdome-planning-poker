import { describe, expect, it } from 'vitest';
import { diagramFilesPrefix, diagramProjectId, diagramTargetRoute, isDiagramOwnerPath } from './diagramScope';

describe('diagramScope', () => {
  it('keeps the pictures of owners other than projects under diagram-files', () => {
    expect(diagramFilesPrefix('/api/projects/p')).toBe('/api/projects/p');
    expect(diagramFilesPrefix('/api/organizations/o/teams/t')).toBe('/api/organizations/o/teams/t/diagram-files');
  });

  it('names a project only for a project', () => {
    expect(diagramProjectId('/api/projects/p')).toBe('p');
    expect(diagramProjectId('/api/teams/p')).toBe('');
  });

  it('gives the page of each kind of target', () => {
    expect(diagramTargetRoute({ kind: 'project', id: 'p', name: '' })).toMatch(/\/projects\/p\/diagrams$/);
    expect(diagramTargetRoute({ kind: 'team', id: 't', name: '', organizationId: 'o', departmentId: 'd' })).toMatch(
      /\/organization\/o\/department\/d\/team\/t\/diagrams$/,
    );
    expect(diagramTargetRoute({ kind: 'organization', id: 'o', name: '' })).toMatch(/\/organization\/o\/diagrams$/);
  });

  it('takes only the paths of owners from what may have been written by anyone', () => {
    expect(isDiagramOwnerPath('/api/projects/a-1')).toBe(true);
    expect(isDiagramOwnerPath('/api/organizations/o/departments/d/teams/t')).toBe(true);
    for (const bad of ['', '/api/users/u', '/api/projects/../admin', '//evil.example', '/api/teams/t?x=1']) {
      expect(isDiagramOwnerPath(bad)).toBe(false);
    }
  });
});
