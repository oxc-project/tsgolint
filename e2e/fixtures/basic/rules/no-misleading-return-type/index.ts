export function getStatus(): string | null {
  return 'ready';
}

export function getStatuses(): (string | null)[] {
  return ['ready'];
}

export function findStatus(found: boolean): string | null {
  return found ? 'ready' : null;
}
