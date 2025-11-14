import React from 'react';
import { useForm } from '../../lib/hooks/useForm';
import { articleValidationRules } from '../../lib/utils/validation';
import { Input } from '../ui/Input';
import { TextArea } from '../ui/TextArea';
import { Select, SelectOption } from '../ui/Select';

interface ArticleFormData {
  title: string;
  content: string;
  author: string;
  status: string;
}

interface ArticleFormProps {
  initialValues?: Partial<ArticleFormData>;
  onSubmit: (values: ArticleFormData) => Promise<void>;
  submitLabel?: string;
}

const statusOptions: SelectOption[] = [
  { value: 'draft', label: 'Draft' },
  { value: 'published', label: 'Published' },
  { value: 'archived', label: 'Archived' },
];

export const ArticleForm: React.FC<ArticleFormProps> = ({
  initialValues,
  onSubmit,
  submitLabel = 'Submit',
}) => {
  const defaultValues: ArticleFormData = {
    title: '',
    content: '',
    author: '',
    status: 'draft',
    ...initialValues,
  };

  const {
    values,
    errors,
    touched,
    isSubmitting,
    handleChange,
    handleBlur,
    handleSubmit,
  } = useForm<ArticleFormData>({
    initialValues: defaultValues,
    validationRules: articleValidationRules,
    onSubmit,
    validateOnChange: true,
    validateOnBlur: true,
  });

  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      <Input
        label="Title"
        name="title"
        value={values.title}
        error={errors.title}
        touched={touched.title}
        onChange={(value) => handleChange('title', value)}
        onBlur={() => handleBlur('title')}
        required
        placeholder="Enter article title"
        helperText="Minimum 3 characters, maximum 200 characters"
      />

      <TextArea
        label="Content"
        name="content"
        value={values.content}
        error={errors.content}
        touched={touched.content}
        onChange={(value) => handleChange('content', value)}
        onBlur={() => handleBlur('content')}
        required
        rows={10}
        placeholder="Write your article content here"
        helperText="Minimum 10 characters, maximum 10,000 characters"
      />

      <Input
        label="Author Email"
        name="author"
        type="email"
        value={values.author}
        error={errors.author}
        touched={touched.author}
        onChange={(value) => handleChange('author', value)}
        onBlur={() => handleBlur('author')}
        required
        placeholder="author@example.com"
        helperText="Enter a valid email address"
      />

      <Select
        label="Status"
        name="status"
        value={values.status}
        options={statusOptions}
        error={errors.status}
        touched={touched.status}
        onChange={(value) => handleChange('status', value)}
        onBlur={() => handleBlur('status')}
        required
      />

      <div className="flex justify-end space-x-2">
        <button
          type="submit"
          disabled={isSubmitting}
          className={'px-6 py-2 bg-blue-500 text-white rounded-md hover:bg-blue-600 focus:outline-none focus:ring-2 focus:ring-blue-500 focus:ring-offset-2 disabled:opacity-50 disabled:cursor-not-allowed'}
        >
          {isSubmitting ? 'Submitting...' : submitLabel}
        </button>
      </div>
    </form>
  );
};

export default ArticleForm;
