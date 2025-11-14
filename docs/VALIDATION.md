# Validation Documentation

This document describes the comprehensive validation system implemented across both backend (Go) and frontend (Next.js).

## Table of Contents

1. [Backend Validation](#backend-validation)
2. [Frontend Validation](#frontend-validation)
3. [Validation Rules](#validation-rules)
4. [Custom Validators](#custom-validators)
5. [Error Handling](#error-handling)
6. [Testing](#testing)
7. [Best Practices](#best-practices)

---

## Backend Validation

### Overview

The backend uses go-playground/validator for struct validation with custom validators for domain-specific rules.

### Validator Package

Location: internal/pkg/validator/validator.go

#### Initialization

\`\`\`go
import "github.com/bankzxcv/streamproject/internal/pkg/validator"

// Create a new validator instance
v := validator.New()
\`\`\`

#### Validating Structs

\`\`\`go
// Validate a struct
err := v.ValidateStruct(myStruct)
if err != nil {
    // Handle validation errors
    if valErr, ok := err.(*validator.ValidationErrors); ok {
        // Access validation error details
        for _, detail := range valErr.Details {
            fmt.Printf("Field: %s, Message: %s\\n", detail.Field, detail.Message)
        }
    }
}
\`\`\`

### Available Validation Tags

| Tag | Description | Example |
|-----|-------------|---------|
| required | Field must not be empty | validate:"required" |
| min | Minimum length/value | validate:"min=3" |
| max | Maximum length/value | validate:"max=200" |
| gte | Greater than or equal | validate:"gte=0" |
| lte | Less than or equal | validate:"lte=1000000" |
| email | Valid email format | validate:"email" |
| url | Valid URL format | validate:"url" |
| oneof | Value must be one of | validate:"oneof=draft published" |
| article_status | Valid article status | validate:"article_status" |
| item_status | Valid item status | validate:"item_status" |
| alpha_spaces | Only letters and spaces | validate:"alpha_spaces" |
| url_optional | URL if provided | validate:"url_optional" |

### Entity Validation

#### Article Entity

\`\`\`go
type Article struct {
    Title     string    \`validate:"required,min=3,max=200"\`
    Content   string    \`validate:"required,min=10,max=10000"\`
    Author    string    \`validate:"required,email"\`
    Status    string    \`validate:"required,article_status"\`
    Tags      []string  \`validate:"max=10,dive,min=2,max=30"\`
}
\`\`\`

**Validation Rules:**
- Title: Required, 3-200 characters
- Content: Required, 10-10,000 characters
- Author: Required, valid email
- Status: Required, one of: draft, published, archived
- Tags: Maximum 10 tags, each 2-30 characters

#### Item Entity

\`\`\`go
type Item struct {
    Name        string  \`validate:"required,min=2,max=100"\`
    Description string  \`validate:"max=500"\`
    Price       float64 \`validate:"required,gte=0,lte=1000000"\`
    Quantity    int     \`validate:"gte=0,lte=100000"\`
    SKU         string  \`validate:"omitempty,min=3,max=50"\`
    Status      string  \`validate:"required,item_status"\`
    ImageURL    string  \`validate:"omitempty,url"\`
}
\`\`\`

**Validation Rules:**
- Name: Required, 2-100 characters
- Description: Optional, max 500 characters
- Price: Required, 0-1,000,000
- Quantity: Optional, 0-100,000
- SKU: Optional, 3-50 characters if provided
- Status: Required, one of: active, inactive, discontinued
- ImageURL: Optional, valid URL if provided

### Error Response Format

\`\`\`json
{
  "error": "Validation failed",
  "details": [
    {
      "field": "title",
      "message": "Title must be at least 3 characters"
    },
    {
      "field": "price",
      "message": "Price must be greater than or equal to 0"
    }
  ]
}
\`\`\`

---

## Frontend Validation

### Overview

The frontend uses custom validation utilities and hooks for form validation, matching backend validation rules.

### Validation Utilities

Location: frontend/src/lib/utils/validation.ts

### useForm Hook

Location: frontend/src/lib/hooks/useForm.ts

#### Usage Example

\`\`\`typescript
import { useForm } from '@/lib/hooks/useForm';
import { articleValidationRules } from '@/lib/utils/validation';

function MyForm() {
  const {
    values,
    errors,
    touched,
    isSubmitting,
    handleChange,
    handleBlur,
    handleSubmit,
  } = useForm({
    initialValues: {
      title: '',
      content: '',
      author: '',
      status: 'draft',
    },
    validationRules: articleValidationRules,
    onSubmit: async (values) => {
      await api.createArticle(values);
    },
    validateOnChange: true,
    validateOnBlur: true,
  });

  return (
    <form onSubmit={handleSubmit}>
      {/* Form fields */}
    </form>
  );
}
\`\`\`

### Form Components

Location: frontend/src/components/ui/

Components with built-in validation support:
- Input
- TextArea
- Select

---

## Testing

### Backend Tests

Location: internal/pkg/validator/validator_test.go

Run tests:
\`\`\`bash
cd internal/pkg/validator
go test -v
\`\`\`

### Frontend Tests

Location: frontend/src/__tests__/validation.test.ts

Run tests:
\`\`\`bash
cd frontend
npm test
\`\`\`

---

## Best Practices

### Backend

1. Always validate user input - Never trust data from clients
2. Use DTOs for API requests - Separate validation from domain entities
3. Return clear error messages - Help users understand what's wrong
4. Sanitize input - Remove potentially harmful characters
5. Validate at multiple layers - DTOs, entities, and business logic

### Frontend

1. Validate on blur and change - Provide immediate feedback
2. Show errors only after touch - Don't overwhelm users with errors on page load
3. Match backend validation - Keep frontend and backend rules in sync
4. Provide helpful messages - Explain what's expected, not just what's wrong
5. Disable submit when invalid - Prevent invalid form submissions
6. Use accessibility features - aria-invalid, aria-describedby for screen readers

### Security

1. Validate data types - Ensure numbers are numbers, emails are emails
2. Sanitize HTML - Prevent XSS attacks
3. Check ranges - Prevent integer overflow and unrealistic values
4. Validate file uploads - Check size, type, and content
5. Rate limit submissions - Prevent abuse

---

## Support

For questions or issues:
1. Check this documentation
2. Review test files for examples
3. Check validation utility source code
4. Consult go-playground/validator documentation (backend)
