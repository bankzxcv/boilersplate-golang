import React from 'react';

export interface TextAreaProps extends Omit<React.TextareaHTMLAttributes<HTMLTextAreaElement>, 'onChange'> {
  label: string;
  name: string;
  error?: string;
  touched?: boolean;
  onChange: (value: string) => void;
  onBlur?: () => void;
  helperText?: string;
}

export const TextArea: React.FC<TextAreaProps> = ({
  label,
  name,
  value,
  error,
  touched,
  onChange,
  onBlur,
  required,
  disabled,
  placeholder,
  helperText,
  rows = 4,
  className = '',
  ...props
}) => {
  const showError = touched && error;
  const textareaId = 'textarea-' + name;

  return (
    <div className={'form-group ' + className}>
      <label htmlFor={textareaId} className="form-label">
        {label}
        {required && <span className="text-red-500 ml-1">*</span>}
      </label>

      <textarea
        id={textareaId}
        name={name}
        value={value || ''}
        onChange={(e) => onChange(e.target.value)}
        onBlur={onBlur}
        disabled={disabled}
        placeholder={placeholder}
        rows={rows}
        className={'form-textarea w-full px-4 py-2 border rounded-md focus:outline-none focus:ring-2 focus:ring-blue-500 ' + (showError ? 'border-red-500' : 'border-gray-300') + ' ' + (disabled ? 'bg-gray-100 cursor-not-allowed' : 'bg-white')}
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

export default TextArea;
