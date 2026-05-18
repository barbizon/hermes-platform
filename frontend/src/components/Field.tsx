import type { ReactNode } from 'react';
import { InfoIcon } from './InfoIcon';

type FieldProps = {
  label: string;
  required?: boolean;
  info?: ReactNode;
  children: ReactNode;
};

export function Field({ label, required, info, children }: FieldProps) {
  return (
    <div className="field">
      <label className="field-label">
        {label}
        {required && <span className="req">*</span>}
        {info && <InfoIcon>{info}</InfoIcon>}
      </label>
      {children}
    </div>
  );
}
