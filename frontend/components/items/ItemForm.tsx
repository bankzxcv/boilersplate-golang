'use client';

import React, { useState, FormEvent } from 'react';
import { Item, CreateItemRequest } from '@/types/item';
import { Input, Textarea } from '@/components/ui/Input';
import { Button } from '@/components/ui/Button';
import { validateItem } from '@/lib/utils/validation';

interface ItemFormProps {
  item?: Item;
  onSubmit: (data: CreateItemRequest) => Promise<void>;
  onCancel?: () => void;
}

export const ItemForm: React.FC<ItemFormProps> = ({
  item,
  onSubmit,
  onCancel,
}) => {
  const [formData, setFormData] = useState({
    name: item?.name || '',
    description: item?.description || '',
    price: item?.price || 0,
    quantity: item?.quantity || 0,
  });

  const [errors, setErrors] = useState<Record<string, string>>({});
  const [isSubmitting, setIsSubmitting] = useState(false);

  const handleChange = (
    e: React.ChangeEvent<HTMLInputElement | HTMLTextAreaElement>
  ) => {
    const { name, value } = e.target;
    const processedValue =
      name === 'price' || name === 'quantity' ? parseFloat(value) || 0 : value;

    setFormData((prev) => ({ ...prev, [name]: processedValue }));
    // Clear error when user types
    if (errors[name]) {
      setErrors((prev) => ({ ...prev, [name]: '' }));
    }
  };

  const handleSubmit = async (e: FormEvent) => {
    e.preventDefault();

    // Validate form
    const validation = validateItem(formData);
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
        label="Name"
        name="name"
        value={formData.name}
        onChange={handleChange}
        error={errors.name}
        placeholder="Enter item name"
        required
      />

      <Textarea
        label="Description"
        name="description"
        value={formData.description}
        onChange={handleChange}
        error={errors.description}
        placeholder="Enter item description"
        rows={4}
        required
      />

      <Input
        label="Price"
        name="price"
        type="number"
        step="0.01"
        min="0"
        value={formData.price}
        onChange={handleChange}
        error={errors.price}
        placeholder="0.00"
        required
      />

      <Input
        label="Quantity"
        name="quantity"
        type="number"
        min="0"
        value={formData.quantity}
        onChange={handleChange}
        error={errors.quantity}
        placeholder="0"
        required
      />

      <div className="flex space-x-4">
        <Button type="submit" isLoading={isSubmitting} fullWidth>
          {item ? 'Update Item' : 'Create Item'}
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
