/**
 * Validation utilities and rules for frontend forms
 * Matches backend validation rules for consistency
 */

// Validation error type
export interface ValidationError {
  field: string;
  message: string;
}

// Validation rule type
export interface ValidationRule {
  required?: string;
  minLength?: { value: number; message: string };
  maxLength?: { value: number; message: string };
  min?: { value: number; message: string };
  max?: { value: number; message: string };
  pattern?: { value: RegExp; message: string };
  custom?: (value: any) => string | undefined;
}

// Validation rules for articles
export const articleValidationRules = {
  title: {
    required: 'Title is required',
    minLength: { value: 3, message: 'Title must be at least 3 characters' },
    maxLength: { value: 200, message: 'Title must be less than 200 characters' }
  },
  content: {
    required: 'Content is required',
    minLength: { value: 10, message: 'Content must be at least 10 characters' },
    maxLength: { value: 10000, message: 'Content must be less than 10000 characters' }
  },
  author: {
    required: 'Author is required',
    pattern: {
      value: /^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$/,
      message: 'Must be a valid email address'
    }
  },
  status: {
    required: 'Status is required',
    custom: (value: string) => {
      const validStatuses = ['draft', 'published', 'archived'];
      if (!validStatuses.includes(value)) {
        return 'Status must be one of: draft, published, archived';
      }
      return undefined;
    }
  },
  tags: {
    custom: (value: string[]) => {
      if (value && value.length > 10) {
        return 'Maximum 10 tags allowed';
      }
      if (value && value.some(tag => tag.length < 2 || tag.length > 30)) {
        return 'Each tag must be between 2 and 30 characters';
      }
      return undefined;
    }
  }
};

// Validation rules for items
export const itemValidationRules = {
  name: {
    required: 'Name is required',
    minLength: { value: 2, message: 'Name must be at least 2 characters' },
    maxLength: { value: 100, message: 'Name must be less than 100 characters' }
  },
  description: {
    maxLength: { value: 500, message: 'Description must be less than 500 characters' }
  },
  price: {
    required: 'Price is required',
    min: { value: 0, message: 'Price must be greater than or equal to 0' },
    max: { value: 1000000, message: 'Price must be less than or equal to 1,000,000' },
    custom: (value: any) => {
      if (isNaN(Number(value))) {
        return 'Price must be a valid number';
      }
      return undefined;
    }
  },
  quantity: {
    min: { value: 0, message: 'Quantity cannot be negative' },
    max: { value: 100000, message: 'Quantity must be less than or equal to 100,000' },
    custom: (value: any) => {
      if (!Number.isInteger(Number(value))) {
        return 'Quantity must be a whole number';
      }
      return undefined;
    }
  },
  sku: {
    minLength: { value: 3, message: 'SKU must be at least 3 characters' },
    maxLength: { value: 50, message: 'SKU must be less than 50 characters' }
  },
  category: {
    minLength: { value: 2, message: 'Category must be at least 2 characters' },
    maxLength: { value: 50, message: 'Category must be less than 50 characters' }
  },
  status: {
    required: 'Status is required',
    custom: (value: string) => {
      const validStatuses = ['active', 'inactive', 'discontinued'];
      if (!validStatuses.includes(value)) {
        return 'Status must be one of: active, inactive, discontinued';
      }
      return undefined;
    }
  },
  imageUrl: {
    pattern: {
      value: /^https?:\/\/[^\s/$.?#].[^\s]*$/,
      message: 'Must be a valid URL'
    }
  }
};

// Validation helper functions

/**
 * Validates an email address
 */
export function validateEmail(email: string): boolean {
  const emailRegex = /^[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}$/;
  return emailRegex.test(email);
}

/**
 * Validates that a value is not empty
 */
export function validateRequired(value: any): boolean {
  if (value === null || value === undefined) return false;
  if (typeof value === 'string') return value.trim().length > 0;
  if (Array.isArray(value)) return value.length > 0;
  return true;
}

/**
 * Validates minimum length
 */
export function validateMinLength(value: string, min: number): boolean {
  return value.length >= min;
}

/**
 * Validates maximum length
 */
export function validateMaxLength(value: string, max: number): boolean {
  return value.length <= max;
}

/**
 * Validates a number is within range
 */
export function validateRange(value: number, min: number, max: number): boolean {
  return value >= min && value <= max;
}

/**
 * Validates a URL
 */
export function validateURL(url: string): boolean {
  const urlRegex = /^https?:\/\/[^\s/$.?#].[^\s]*$/;
  return urlRegex.test(url);
}

/**
 * Validates a phone number (basic international format)
 */
export function validatePhoneNumber(phone: string): boolean {
  const phoneRegex = /^\+?[1-9]\d{1,14}$/;
  return phoneRegex.test(phone);
}

/**
 * Validates password strength
 * Requires at least 8 characters, one uppercase, one lowercase, one number
 */
export function validatePasswordStrength(password: string): { valid: boolean; message: string } {
  if (password.length < 8) {
    return { valid: false, message: 'Password must be at least 8 characters long' };
  }

  const hasUpper = /[A-Z]/.test(password);
  const hasLower = /[a-z]/.test(password);
  const hasNumber = /[0-9]/.test(password);

  if (!hasUpper) {
    return { valid: false, message: 'Password must contain at least one uppercase letter' };
  }
  if (!hasLower) {
    return { valid: false, message: 'Password must contain at least one lowercase letter' };
  }
  if (!hasNumber) {
    return { valid: false, message: 'Password must contain at least one number' };
  }

  return { valid: true, message: '' };
}

/**
 * Validates a field against a validation rule
 */
export function validateField(value: any, rules: ValidationRule): string | undefined {
  // Check required
  if (rules.required && !validateRequired(value)) {
    return rules.required;
  }

  // If value is empty and not required, skip other validations
  if (!validateRequired(value)) {
    return undefined;
  }

  // Check minLength
  if (rules.minLength && typeof value === 'string' && !validateMinLength(value, rules.minLength.value)) {
    return rules.minLength.message;
  }

  // Check maxLength
  if (rules.maxLength && typeof value === 'string' && !validateMaxLength(value, rules.maxLength.value)) {
    return rules.maxLength.message;
  }

  // Check min
  if (rules.min !== undefined && Number(value) < rules.min.value) {
    return rules.min.message;
  }

  // Check max
  if (rules.max !== undefined && Number(value) > rules.max.value) {
    return rules.max.message;
  }

  // Check pattern
  if (rules.pattern && typeof value === 'string' && !rules.pattern.value.test(value)) {
    return rules.pattern.message;
  }

  // Check custom validation
  if (rules.custom) {
    return rules.custom(value);
  }

  return undefined;
}

/**
 * Validates an entire form object against validation rules
 */
export function validateForm<T extends Record<string, any>>(
  formData: T,
  validationRules: Record<keyof T, ValidationRule>
): Record<keyof T, string> {
  const errors: Record<string, string> = {};

  for (const field in validationRules) {
    const error = validateField(formData[field], validationRules[field]);
    if (error) {
      errors[field] = error;
    }
  }

  return errors as Record<keyof T, string>;
}

/**
 * Sanitizes a string to prevent XSS attacks
 */
export function sanitizeString(input: string): string {
  return input
    .replace(/</g, '&lt;')
    .replace(/>/g, '&gt;')
    .replace(/"/g, '&quot;')
    .replace(/'/g, '&#x27;')
    .replace(/\//g, '&#x2F;');
}

/**
 * Checks if a form has any validation errors
 */
export function hasErrors(errors: Record<string, string>): boolean {
  return Object.values(errors).some(error => error !== '');
}

/**
 * Gets the first error message from an errors object
 */
export function getFirstError(errors: Record<string, string>): string | undefined {
  for (const error of Object.values(errors)) {
    if (error) return error;
  }
  return undefined;
}
