import React from 'react';
import { Input } from '../../design-system';

/** A labelled number typed as text, so an unfinished value is never rewritten. */
export const NumberField: React.FC<{
  label: string;
  value: string;
  onChange: (value: string) => void;
  whole?: boolean;
}> = ({ label, value, onChange, whole }) => (
  <label>
    <span>{label}</span>
    <Input value={value} onChange={onChange} inputMode={whole ? 'numeric' : 'decimal'} />
  </label>
);
