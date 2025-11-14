'use client';

import React, { useState, FormEvent } from 'react';
import { Article, CreateArticleRequest, ArticleStatus } from '@/types/article';
import { Input, Textarea, Select } from '@/components/ui/Input';
import { Button } from '@/components/ui/Button';
import { validateArticle } from '@/lib/utils/validation';

interface ArticleFormProps {
  article?: Article;
  onSubmit: (data: CreateArticleRequest) => Promise<void>;
  onCancel?: () => void;
}

export const ArticleForm: React.FC<ArticleFormProps> = ({
  article,
  onSubmit,
  onCancel,
}) => {
  const [formData, setFormData] = useState({
    title: article?.title || '',
    content: article?.content || '',
    author: article?.author || '',
    status: (article?.status || 'draft') as ArticleStatus,
  });

  const [errors, setErrors] = useState<Record<string, string>>({});
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleChange = (
    e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement | HTMLSelectElement>
  ) => {
    const { name, value } = e.target;
    setFormData((prev) => ({ ...prev, [name]: value }));
    // Clear error when user types
    if (errors[name]) {
      setErrors((prev) => ({ ...prev, [name]: '' }));
    }
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();

    // Validate form
    const validation = validateArticle(formData);
    if (!validation.isValid) {
      setErrors(validation.errors);
      return;
    }

    setIsSubmitting(true);
    try {
      await onSubmit(formData);
    } catch (error) {
      console.error('Error submitting form:', error);
    } finally {
      setIsSubmitting(false);
    }
  };

  return (
    <form onSubmit={handleSubmit} className="space-y-6">
      <Input
        label="Title"
        name="title"
        value={formData.title}
        onChange={handleChange}
        error={errors.title}
        placeholder="Enter article title"
        required
      />

      <Textarea
        label="Content"
        name="content"
        value={formData.content}
        onChange={handleChange}
        error={errors.content}
        placeholder="Enter article content"
        rows={8}
        required
      />

      <Input
        label="Author"
        name="author"
        value={formData.author}
        onChange={handleChange}
        error={errors.author}
        placeholder="Enter author name"
        required
      />

      <Select
        label="Status"
        name="status"
        value={formData.status}
        onChange={handleChange}
        error={errors.status}
        options={[
          { value: 'draft', label: 'Draft' },
          { value: 'published', label: 'Published' },
          { value: 'archived', label: 'Archived' },
        ]}
      />

      <div className="flex space-x-4">
        <Button type="submit" isLoading={isSubmitting} fullWidth>
          {article ? 'Update Article' : 'Create Article'}
        </Button>
        {onCancel && (
          <Button type="button" variant="outline" onClick={onCancel} fullWidth>
            Cancel
          </Button>
        )}
      </div>
    </form>
  );
};
