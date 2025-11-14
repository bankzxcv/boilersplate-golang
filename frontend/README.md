# Frontend - Next.js Application

This is the frontend application built with Next.js, TypeScript, and Tailwind CSS.

## Getting Started

### Installation

\`\`\`bash
npm install
\`\`\`

### Development

\`\`\`bash
npm run dev
\`\`\`

Open [http://localhost:3000](http://localhost:3000) in your browser.

### Build

\`\`\`bash
npm run build
npm start
\`\`\`

### Testing

\`\`\`bash
npm test
npm run test:watch
\`\`\`

## Project Structure

\`\`\`
frontend/
├── src/
│   ├── components/
│   │   ├── ui/              # Reusable UI components
│   │   │   ├── Input.tsx    # Input component with validation
│   │   │   ├── TextArea.tsx # TextArea component with validation
│   │   │   └── Select.tsx   # Select component with validation
│   │   └── forms/           # Form components
│   │       ├── ArticleForm.tsx
│   │       └── ItemForm.tsx
│   ├── lib/
│   │   ├── hooks/           # Custom React hooks
│   │   │   └── useForm.ts   # Form management hook
│   │   └── utils/           # Utility functions
│   │       └── validation.ts # Validation utilities
│   └── __tests__/           # Test files
│       └── validation.test.ts
├── package.json
├── tsconfig.json
└── tailwind.config.js
\`\`\`

## Validation

### Form Validation

This project includes comprehensive form validation that matches backend validation rules.

#### Using the useForm Hook

\`\`\`typescript
import { useForm } from '@/lib/hooks/useForm';
import { articleValidationRules } from '@/lib/utils/validation';

function MyForm() {
  const form = useForm({
    initialValues: { title: '', content: '' },
    validationRules: articleValidationRules,
    onSubmit: async (values) => {
      // Handle submission
    }
  });

  return (
    <form onSubmit={form.handleSubmit}>
      <Input
        label="Title"
        name="title"
        value={form.values.title}
        error={form.errors.title}
        touched={form.touched.title}
        onChange={(value) => form.handleChange('title', value)}
        onBlur={() => form.handleBlur('title')}
      />
    </form>
  );
}
\`\`\`

#### Validation Rules

Available validation rules:
- **Article**: Title, Content, Author (email), Status
- **Item**: Name, Description, Price, Quantity, SKU, Category, Status, ImageURL

See `src/lib/utils/validation.ts` for complete rules.

#### Validation Functions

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

// Example usage
if (!validateEmail(email)) {
  // Handle error
}
\`\`\`

### Form Components

#### Input Component

\`\`\`typescript
<Input
  label="Title"
  name="title"
  value={value}
  error={error}
  touched={touched}
  onChange={handleChange}
  onBlur={handleBlur}
  required
  placeholder="Enter title"
  helperText="Helper text here"
/>
\`\`\`

#### TextArea Component

\`\`\`typescript
<TextArea
  label="Content"
  name="content"
  value={value}
  error={error}
  touched={touched}
  onChange={handleChange}
  onBlur={handleBlur}
  rows={10}
/>
\`\`\`

#### Select Component

\`\`\`typescript
<Select
  label="Status"
  name="status"
  value={value}
  options={[
    { value: 'draft', label: 'Draft' },
    { value: 'published', label: 'Published' }
  ]}
  error={error}
  touched={touched}
  onChange={handleChange}
  onBlur={handleBlur}
/>
\`\`\`

## Features

- **Form Validation**: Real-time validation with helpful error messages
- **Accessibility**: ARIA attributes for screen readers
- **TypeScript**: Full type safety
- **Tailwind CSS**: Utility-first styling
- **Testing**: Jest and React Testing Library

## Documentation

See [VALIDATION.md](../docs/VALIDATION.md) for comprehensive validation documentation.

## Dependencies

- **next**: React framework
- **react**: UI library
- **typescript**: Type safety
- **tailwindcss**: Styling
- **axios**: HTTP client
- **react-hot-toast**: Notifications
