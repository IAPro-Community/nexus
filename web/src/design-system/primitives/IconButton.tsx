import type React from 'react';

export type Tone = 'default' | 'brand' | 'success' | 'warning' | 'danger' | 'info' | 'ghost';

export const IconButton: React.FC<
  React.ButtonHTMLAttributes<HTMLButtonElement> & { label: string; tone?: Tone }
> = ({ label, tone = 'ghost', className = '', children, ...props }) => (
  <button
    type="button"
    aria-label={label}
    title={props.title || label}
    data-tone={tone}
    className={`nx-icon-button ${className}`.trim()}
    {...props}
  >
    {children}
  </button>
);
