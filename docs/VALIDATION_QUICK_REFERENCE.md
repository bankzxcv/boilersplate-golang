# Validation Quick Reference Guide

## Backend (Go)

### Common Validation Tags

\`\`\`go
// Required field
Field string \`validate:"required"\`

// String length
Title string \`validate:"min=3,max=200"\`

// Number range
Price float64 \`validate:"gte=0,lte=1000000"\`
Quantity int \`validate:"gte=0"\`

// Email
Email string \`validate:"required,email"\`

// URL
URL string \`validate:"omitempty,url"\`

// One of values
Status string \`validate:"oneof=draft published archived"\`

// Custom validators
Status string \`validate:"article_status"\`

// Array validation
Tags []string \`validate:"max=10,dive,min=2,max=30"\`
\`\`\`

### Using Validator in Handlers

\`\`\`go
import (
    "github.com/bankzxcv/streamproject/internal/application/dto"
    "github.com/bankzxcv/streamproject/internal/infrastructure/http/middleware"
)

func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
    var req dto.CreateRequest
    
    // Validate request
    if err := middleware.ValidateRequest(h.validator, w, r, &req); err != nil {
        return // Error response already sent
    }
    
    // Process valid request
    // ...
}
\`\`\`

### Error Response

\`\`\`json
{
  "error": "Validation failed",
  "details": [
    {
      "field": "title",
      "message": "Title must be at least 3 characters"
    }
  ]
}
\`\`\`

---

## Frontend (TypeScript/React)

### Validation Rules

\`\`\`typescript
import { articleValidationRules } from '@/lib/utils/validation';

const rules = {
  title: {
    required: 'Title is required',
    minLength: { value: 3, message: 'Too short' },
    maxLength: { value: 200, message: 'Too long' }
  },
  email: {
    required: 'Email is required',
    pattern: {
      value: /^[^\s@]+@[^\s@]+\.[^\s@]+$/,
      message: 'Invalid email'
    }
  },
  price: {
    required: 'Price is required',
    min: { value: 0, message: 'Must be positive' },
    max: { value: 1000000, message: 'Too high' }
  },
  status: {
    custom: (value) => {
      if (!['draft', 'published'].includes(value)) {
        return 'Invalid status';
      }
    }
  }
};
\`\`\`

### useForm Hook

\`\`\`typescript
import { useForm } from '@/lib/hooks/useForm';

const {
  values,
  errors,
  touched,
  isSubmitting,
  handleChange,
  handleBlur,
  handleSubmit,
  resetForm
} = useForm({
  initialValues: { title: '', content: '' },
  validationRules: articleValidationRules,
  onSubmit: async (values) => {
    await api.submit(values);
  },
  validateOnChange: true,
  validateOnBlur: true
});
\`\`\`

### Form Components

\`\`\`typescript
// Input
<Input
  label="Title"
  name="title"
  value={values.title}
  error={errors.title}
  touched={touched.title}
  onChange={(v) => handleChange('title', v)}
  onBlur={() => handleBlur('title')}
  required
/>

// TextArea
<TextArea
  label="Content"
  name="content"
  value={values.content}
  error={errors.content}
  touched={touched.content}
  onChange={(v) => handleChange('content', v)}
  onBlur={() => handleBlur('content')}
  rows={10}
/>

// Select
<Select
  label="Status"
  name="status"
  value={values.status}
  options={[
    { value: 'draft', label: 'Draft' },
    { value: 'published', label: 'Published' }
  ]}
  error={errors.status}
  touched={touched.status}
  onChange={(v) => handleChange('status', v)}
  onBlur={() => handleBlur('status')}
/>
\`\`\`

### Validation Functions

\`\`\`typescript
import {
  validateEmail,
  validateRequired,
  validateMinLength,
  validateMaxLength,
  validateRange,
  validateURL,
  validatePasswordStrength
} from '@/lib/utils/validation';

// Email
if (!validateEmail(email)) {
  // Invalid email
}

// Required
if (!validateRequired(value)) {
  // Field is required
}

// Length
if (!validateMinLength(text, 3)) {
  // Too short
}

// Range
if (!validateRange(price, 0, 1000000)) {
  // Out of range
}

// URL
if (!validateURL(url)) {
  // Invalid URL
}

// Password
const { valid, message } = validatePasswordStrength(password);
if (!valid) {
  console.log(message);
}
\`\`\`

---

## Validation Rules Mapping

| Field | Backend | Frontend |
|-------|---------|----------|
| Article Title | \`validate:"required,min=3,max=200"\` | \`minLength: 3, maxLength: 200\` |
| Article Content | \`validate:"required,min=10,max=10000"\` | \`minLength: 10, maxLength: 10000\` |
| Author Email | \`validate:"required,email"\` | \`pattern: emailRegex\` |
| Article Status | \`validate:"required,article_status"\` | \`custom: articleStatusValidator\` |
| Item Price | \`validate:"required,gte=0,lte=1000000"\` | \`min: 0, max: 1000000\` |
| Item Quantity | \`validate:"gte=0,lte=100000"\` | \`min: 0, max: 100000\` |
| Item SKU | \`validate:"omitempty,min=3,max=50"\` | \`minLength: 3, maxLength: 50\` |
| Image URL | \`validate:"omitempty,url"\` | \`pattern: urlRegex\` |

---

## Testing

### Backend

\`\`\`bash
cd internal/pkg/validator
go test -v
\`\`\`

### Frontend

\`\`\`bash
cd frontend
npm test
\`\`\`

---

## Common Patterns

### Optional Field with Validation

**Backend:**
\`\`\`go
Field string \`validate:"omitempty,min=3,max=50"\`
\`\`\`

**Frontend:**
\`\`\`typescript
field: {
  minLength: { value: 3, message: 'Too short' },
  maxLength: { value: 50, message: 'Too long' }
}
\`\`\`

### Array with Item Validation

**Backend:**
\`\`\`go
Tags []string \`validate:"max=10,dive,min=2,max=30"\`
\`\`\`

**Frontend:**
\`\`\`typescript
tags: {
  custom: (value: string[]) => {
    if (value.length > 10) return 'Max 10 tags';
    if (value.some(t => t.length < 2)) return 'Tags too short';
  }
}
\`\`\`

### Conditional Validation

**Backend:**
\`\`\`go
// Use custom validator
func validateConditional(fl validator.FieldLevel) bool {
  // Custom logic
}
\`\`\`

**Frontend:**
\`\`\`typescript
field: {
  custom: (value, allValues) => {
    if (allValues.otherField && !value) {
      return 'Required when other field is set';
    }
  }
}
\`\`\`
