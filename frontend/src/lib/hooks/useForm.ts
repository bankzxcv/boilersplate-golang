import { useState, useCallback, FormEvent } from 'react';
import { ValidationRule, validateField } from '../utils/validation';

/**
 * Form state and handlers
 */
interface UseFormReturn<T> {
  values: T;
  errors: Record<keyof T, string>;
  touched: Record<keyof T, boolean>;
  isSubmitting: boolean;
  handleChange: (field: keyof T, value: any) => void;
  handleBlur: (field: keyof T) => void;
  handleSubmit: (e: FormEvent) => Promise<void>;
  setFieldValue: (field: keyof T, value: any) => void;
  setFieldError: (field: keyof T, error: string) => void;
  setFieldTouched: (field: keyof T, touched: boolean) => void;
  resetForm: () => void;
  validateForm: () => boolean;
}

/**
 * Configuration for useForm hook
 */
interface UseFormConfig<T> {
  initialValues: T;
  validationRules?: Record<keyof T, ValidationRule>;
  onSubmit: (values: T) => Promise<void> | void;
  validateOnChange?: boolean;
  validateOnBlur?: boolean;
}

/**
 * Custom hook for form management with validation
 */
export function useForm<T extends Record<string, any>>({
  initialValues,
  validationRules = {} as Record<keyof T, ValidationRule>,
  onSubmit,
  validateOnChange = true,
  validateOnBlur = true,
}: UseFormConfig<T>): UseFormReturn<T> {
  const [values, setValues] = useState<T>(initialValues);
  const [errors, setErrors] = useState<Record<keyof T, string>>({} as Record<keyof T, string>);
  const [touched, setTouched] = useState<Record<keyof T, boolean>>({} as Record<keyof T, boolean>);
  const [isSubmitting, setIsSubmitting] = useState(false);

  /**
   * Validates a single field
   */
  const validateSingleField = useCallback(
    (field: keyof T, value: any): string => {
      const rules = validationRules[field];
      if (!rules) return '';

      const error = validateField(value, rules);
      return error || '';
    },
    [validationRules]
  );

  /**
   * Validates all fields in the form
   */
  const validateAllFields = useCallback((): boolean => {
    const newErrors: Record<string, string> = {};
    let isValid = true;

    for (const field in validationRules) {
      const error = validateSingleField(field, values[field]);
      if (error) {
        newErrors[field] = error;
        isValid = false;
      }
    }

    setErrors(newErrors as Record<keyof T, string>);
    return isValid;
  }, [validationRules, values, validateSingleField]);

  /**
   * Handles field value change
   */
  const handleChange = useCallback(
    (field: keyof T, value: any) => {
      setValues((prev) => ({ ...prev, [field]: value }));

      // Validate on change if enabled
      if (validateOnChange) {
        const error = validateSingleField(field, value);
        setErrors((prev) => ({ ...prev, [field]: error }));
      }
    },
    [validateOnChange, validateSingleField]
  );

  /**
   * Handles field blur event
   */
  const handleBlur = useCallback(
    (field: keyof T) => {
      setTouched((prev) => ({ ...prev, [field]: true }));

      // Validate on blur if enabled
      if (validateOnBlur) {
        const error = validateSingleField(field, values[field]);
        setErrors((prev) => ({ ...prev, [field]: error }));
      }
    },
    [validateOnBlur, validateSingleField, values]
  );

  /**
   * Handles form submission
   */
  const handleSubmit = useCallback(
    async (e: FormEvent) => {
      e.preventDefault();

      // Mark all fields as touched
      const allTouched: Record<string, boolean> = {};
      for (const field in initialValues) {
        allTouched[field] = true;
      }
      setTouched(allTouched as Record<keyof T, boolean>);

      // Validate all fields
      const isValid = validateAllFields();

      if (!isValid) {
        return;
      }

      // Submit form
      setIsSubmitting(true);
      try {
        await onSubmit(values);
      } catch (error) {
        console.error('Form submission error:', error);
      } finally {
        setIsSubmitting(false);
      }
    },
    [initialValues, validateAllFields, onSubmit, values]
  );

  /**
   * Sets a specific field value
   */
  const setFieldValue = useCallback((field: keyof T, value: any) => {
    setValues((prev) => ({ ...prev, [field]: value }));
  }, []);

  /**
   * Sets a specific field error
   */
  const setFieldError = useCallback((field: keyof T, error: string) => {
    setErrors((prev) => ({ ...prev, [field]: error }));
  }, []);

  /**
   * Sets a specific field touched state
   */
  const setFieldTouched = useCallback((field: keyof T, isTouched: boolean) => {
    setTouched((prev) => ({ ...prev, [field]: isTouched }));
  }, []);

  /**
   * Resets the form to initial state
   */
  const resetForm = useCallback(() => {
    setValues(initialValues);
    setErrors({} as Record<keyof T, string>);
    setTouched({} as Record<keyof T, boolean>);
    setIsSubmitting(false);
  }, [initialValues]);

  return {
    values,
    errors,
    touched,
    isSubmitting,
    handleChange,
    handleBlur,
    handleSubmit,
    setFieldValue,
    setFieldError,
    setFieldTouched,
    resetForm,
    validateForm: validateAllFields,
  };
}
