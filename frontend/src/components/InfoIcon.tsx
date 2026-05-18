import type { ReactNode } from 'react';

export function InfoIcon({ children }: { children: ReactNode }) {
  return (
    <span className="info-icon" aria-label="info">
      i
      <span className="tip">{children}</span>
    </span>
  );
}
