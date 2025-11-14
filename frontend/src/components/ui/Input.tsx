import React from 'react';

export interface InputProps extends Omit<React.InputHTMLAttributes<HTMLInputElement>, 'onChange'> {
  label: string;
  name: string;
  error?: string;
  touched?: boolean;
  onChange: (value: string) => void;
  onBlur?: () => void;
  helperText?: string;
}

export const Input: React.FC<InputProps> = ({
  label,
  name,
  type = 'text',
  value,
  error,
  touched,
  onChange,
  onBlur,
  required,
  disabled,
  placeholder,
  helperText,
  className = '',
  ...props
}) => {
  const showError = touched && error;
  const inputId = 'input-' + name;

  return (
    <div className={'form-group ' + className}>
      <label htmlFor={inputId} className="form-label">
        {label}
        {required && <span className="text-red-500 ml-1">*</span>}
      </label>

      <input
        id={inputId}
        name={name}
        type={type}
        value={value || ''}
        onChange={(e) => onChange(e.target.value)}
        onBlur={onBlur}
        disabled={disabled}
        placeholder={placeholder}
        className={'form-input w-full px-4 py-2 border rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 ' + (showError ? 'border-red-500' : 'border-gray-300') + ' ' + (disabled ? 'bg-gray-100 cursor-not-allowed' : 'bg-white')}
        {...props}
      />

      {helperText && !showError && (
        <p className="mt-1 text-sm text-gray-500">
          {helperText}
        </p>
      )}

      {showError && (
        <p className="mt-1 text-sm text-red-500" role="alert">
          {error}
        </p>
      )}
    </div>
  );
};

export default Input;
