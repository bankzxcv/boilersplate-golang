import React from 'react';

export interface SelectOption {
  value: string;
  label: string;
}

export interface SelectProps extends Omit<React.SelectHTMLAttributes<HTMLSelectElement>, 'onChange'> {
  label: string;
  name: string;
  options: SelectOption[];
  error?: string;
  touched?: boolean;
  onChange: (value: string) => void;
  onBlur?: () => void;
  helperText?: string;
  placeholder?: string;
}

export const Select: React.FC<SelectProps> = ({
  label,
  name,
  value,
  options,
  error,
  touched,
  onChange,
  onBlur,
  required,
  disabled,
  helperText,
  placeholder = 'Select an option',
  className = '',
  ...props
}) => {
  const showError = touched && error;
  const selectId = 'select-' + name;

  return (
    <div className={'form-group ' + className}>
      <label htmlFor={selectId} className="form-label">
        {label}
        {required && <span className="text-red-500 ml-1">*</span>}
      </label>

      <select
        id={selectId}
        name={name}
        value={value || ''}
        onChange={(e) => onChange(e.target.value)}
        onBlur={onBlur}
        disabled={disabled}
        className={'form-select w-full px-4 py-2 border rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 ' + (showError ? 'border-red-500' : 'border-gray-300') + ' ' + (disabled ? 'bg-gray-100 cursor-not-allowed' : 'bg-white')}
        {...props}
      >
        <option value="">{placeholder}</option>
        {options.map((option) => (
          <option key={option.value} value={option.value}>
            {option.label}
          </option>
        ))}
      </select>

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

export default Select;
