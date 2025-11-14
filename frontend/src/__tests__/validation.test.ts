import {
  validateEmail,
  validateRequired,
  validateMinLength,
  validateMaxLength,
  validateRange,
  validateURL,
  validatePhoneNumber,
  validatePasswordStrength,
  validateField,
  validateForm,
  sanitizeString,
  hasErrors,
  getFirstError,
} from '../lib/utils/validation';

describe('Validation Utilities', () => {
  describe('validateEmail', () => {
    it('should validate correct email addresses', () => {
      expect(validateEmail('test@example.com')).toBe(true);
      expect(validateEmail('user.name@example.co.uk')).toBe(true);
      expect(validateEmail('user+tag@example.com')).toBe(true);
    });

    it('should reject invalid email addresses', () => {
      expect(validateEmail('invalid-email')).toBe(false);
      expect(validateEmail('@example.com')).toBe(false);
      expect(validateEmail('user@')).toBe(false);
      expect(validateEmail('')).toBe(false);
    });
  });

  describe('validateRequired', () => {
    it('should validate non-empty values', () => {
      expect(validateRequired('test')).toBe(true);
      expect(validateRequired('   test   ')).toBe(true);
      expect(validateRequired([1, 2, 3])).toBe(true);
    });

    it('should reject empty values', () => {
      expect(validateRequired('')).toBe(false);
      expect(validateRequired('   ')).toBe(false);
      expect(validateRequired(null)).toBe(false);
      expect(validateRequired(undefined)).toBe(false);
      expect(validateRequired([])).toBe(false);
    });
  });

  describe('validateMinLength', () => {
    it('should validate strings meeting minimum length', () => {
      expect(validateMinLength('test', 3)).toBe(true);
      expect(validateMinLength('test', 4)).toBe(true);
    });

    it('should reject strings below minimum length', () => {
      expect(validateMinLength('ab', 3)).toBe(false);
    });
  });

  describe('validateMaxLength', () => {
    it('should validate strings within maximum length', () => {
      expect(validateMaxLength('test', 5)).toBe(true);
      expect(validateMaxLength('test', 4)).toBe(true);
    });

    it('should reject strings exceeding maximum length', () => {
      expect(validateMaxLength('testing', 5)).toBe(false);
    });
  });

  describe('validateRange', () => {
    it('should validate numbers within range', () => {
      expect(validateRange(5, 0, 10)).toBe(true);
      expect(validateRange(0, 0, 10)).toBe(true);
      expect(validateRange(10, 0, 10)).toBe(true);
    });

    it('should reject numbers outside range', () => {
      expect(validateRange(-1, 0, 10)).toBe(false);
      expect(validateRange(11, 0, 10)).toBe(false);
    });
  });

  describe('validateURL', () => {
    it('should validate correct URLs', () => {
      expect(validateURL('http://example.com')).toBe(true);
      expect(validateURL('https://example.com')).toBe(true);
      expect(validateURL('https://example.com/path')).toBe(true);
    });

    it('should reject invalid URLs', () => {
      expect(validateURL('invalid-url')).toBe(false);
      expect(validateURL('ftp://example.com')).toBe(false);
      expect(validateURL('')).toBe(false);
    });
  });

  describe('validatePhoneNumber', () => {
    it('should validate correct phone numbers', () => {
      expect(validatePhoneNumber('+1234567890')).toBe(true);
      expect(validatePhoneNumber('1234567890')).toBe(true);
    });

    it('should reject invalid phone numbers', () => {
      expect(validatePhoneNumber('+0123456789')).toBe(false);
      expect(validatePhoneNumber('abc1234567')).toBe(false);
      expect(validatePhoneNumber('')).toBe(false);
    });
  });

  describe('validatePasswordStrength', () => {
    it('should validate strong passwords', () => {
      const result = validatePasswordStrength('Password123');
      expect(result.valid).toBe(true);
      expect(result.message).toBe('');
    });

    it('should reject weak passwords', () => {
      expect(validatePasswordStrength('pass').valid).toBe(false);
      expect(validatePasswordStrength('password123').valid).toBe(false);
      expect(validatePasswordStrength('PASSWORD123').valid).toBe(false);
      expect(validatePasswordStrength('PasswordABC').valid).toBe(false);
    });
  });

  describe('validateField', () => {
    it('should validate required fields', () => {
      const rules = { required: 'Field is required' };
      expect(validateField('', rules)).toBe('Field is required');
      expect(validateField('test', rules)).toBeUndefined();
    });

    it('should validate minLength', () => {
      const rules = {
        minLength: { value: 3, message: 'Too short' },
      };
      expect(validateField('ab', rules)).toBe('Too short');
      expect(validateField('abc', rules)).toBeUndefined();
    });

    it('should validate maxLength', () => {
      const rules = {
        maxLength: { value: 5, message: 'Too long' },
      };
      expect(validateField('abcdef', rules)).toBe('Too long');
      expect(validateField('abc', rules)).toBeUndefined();
    });

    it('should validate min value', () => {
      const rules = {
        min: { value: 0, message: 'Must be positive' },
      };
      expect(validateField(-1, rules)).toBe('Must be positive');
      expect(validateField(0, rules)).toBeUndefined();
    });

    it('should validate max value', () => {
      const rules = {
        max: { value: 100, message: 'Too high' },
      };
      expect(validateField(101, rules)).toBe('Too high');
      expect(validateField(100, rules)).toBeUndefined();
    });

    it('should validate pattern', () => {
      const rules = {
        pattern: {
          value: /^[a-z]+$/,
          message: 'Only lowercase letters',
        },
      };
      expect(validateField('ABC', rules)).toBe('Only lowercase letters');
      expect(validateField('abc', rules)).toBeUndefined();
    });

    it('should validate custom rules', () => {
      const rules = {
        custom: (value: string) => {
          return value === 'invalid' ? 'Custom error' : undefined;
        },
      };
      expect(validateField('invalid', rules)).toBe('Custom error');
      expect(validateField('valid', rules)).toBeUndefined();
    });
  });

  describe('validateForm', () => {
    it('should validate entire form', () => {
      const formData = {
        title: 'ab',
        email: 'invalid',
      };
      const rules = {
        title: {
          minLength: { value: 3, message: 'Title too short' },
        },
        email: {
          pattern: {
            value: /^[^\s@]+@[^\s@]+\.[^\s@]+$/,
            message: 'Invalid email',
          },
        },
      };

      const errors = validateForm(formData, rules);
      expect(errors.title).toBe('Title too short');
      expect(errors.email).toBe('Invalid email');
    });

    it('should return empty errors for valid form', () => {
      const formData = {
        title: 'Valid Title',
        email: 'valid@example.com',
      };
      const rules = {
        title: {
          minLength: { value: 3, message: 'Title too short' },
        },
        email: {
          pattern: {
            value: /^[^\s@]+@[^\s@]+\.[^\s@]+$/,
            message: 'Invalid email',
          },
        },
      };

      const errors = validateForm(formData, rules);
      expect(errors.title).toBeUndefined();
      expect(errors.email).toBeUndefined();
    });
  });

  describe('sanitizeString', () => {
    it('should sanitize HTML characters', () => {
      expect(sanitizeString('<script>alert("XSS")</script>')).toBe(
        '&lt;script&gt;alert(&quot;XSS&quot;)&lt;&#x2F;script&gt;'
      );
      expect(sanitizeString("It's a test")).toBe('It&#x27;s a test');
    });
  });

  describe('hasErrors', () => {
    it('should detect errors', () => {
      expect(hasErrors({ field1: 'Error' })).toBe(true);
      expect(hasErrors({ field1: '', field2: 'Error' })).toBe(true);
    });

    it('should return false when no errors', () => {
      expect(hasErrors({ field1: '', field2: '' })).toBe(false);
      expect(hasErrors({})).toBe(false);
    });
  });

  describe('getFirstError', () => {
    it('should get first error message', () => {
      expect(getFirstError({ field1: 'Error 1', field2: 'Error 2' })).toBe('Error 1');
    });

    it('should return undefined when no errors', () => {
      expect(getFirstError({ field1: '', field2: '' })).toBeUndefined();
      expect(getFirstError({})).toBeUndefined();
    });
  });
});
