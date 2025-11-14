import React from 'react';
import { useForm } from '../../lib/hooks/useForm';
import { itemValidationRules } from '../../lib/utils/validation';
import { Input } from '../ui/Input';
import { TextArea } from '../ui/TextArea';
import { Select, SelectOption } from '../ui/Select';

interface ItemFormData {
  name: string;
  description: string;
  price: number;
  quantity: number;
  sku: string;
  category: string;
  status: string;
  imageUrl: string;
}

interface ItemFormProps {
  initialValues?: Partial<ItemFormData>;
  onSubmit: (values: ItemFormData) => Promise<void>;
  submitLabel?: string;
}

const statusOptions: SelectOption[] = [
  { value: 'active', label: 'Active' },
  { value: 'inactive', label: 'Inactive' },
  { value: 'discontinued', label: 'Discontinued' },
];

export const ItemForm: React.FC<ItemFormProps> = ({
  initialValues,
  onSubmit,
  submitLabel = 'Submit',
}) => {
  const defaultValues: ItemFormData = {
    name: '',
    description: '',
    price: 0,
    quantity: 0,
    sku: '',
    category: '',
    status: 'active',
    imageUrl: '',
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
  } = useForm<ItemFormData>({
    initialValues: defaultValues,
    validationRules: itemValidationRules,
    onSubmit,
    validateOnChange: true,
    validateOnBlur: true,
  });

  return (
    <form onSubmit={handleSubmit} className="space-y-4">
      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <Input
          label="Item Name"
          name="name"
          value={values.name}
          error={errors.name}
          touched={touched.name}
          onChange={(value) => handleChange('name', value)}
          onBlur={() => handleBlur('name')}
          required
          placeholder="Enter item name"
          helperText="Minimum 2 characters, maximum 100 characters"
        />

        <Input
          label="SKU"
          name="sku"
          value={values.sku}
          error={errors.sku}
          touched={touched.sku}
          onChange={(value) => handleChange('sku', value)}
          onBlur={() => handleBlur('sku')}
          placeholder="Enter SKU"
          helperText="Optional: Minimum 3 characters"
        />
      </div>

      <TextArea
        label="Description"
        name="description"
        value={values.description}
        error={errors.description}
        touched={touched.description}
        onChange={(value) => handleChange('description', value)}
        onBlur={() => handleBlur('description')}
        rows={4}
        placeholder="Enter item description"
        helperText="Optional: Maximum 500 characters"
      />

      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <Input
          label="Price"
          name="price"
          type="number"
          step="0.01"
          value={String(values.price)}
          error={errors.price}
          touched={touched.price}
          onChange={(value) => handleChange('price', parseFloat(value) || 0)}
          onBlur={() => handleBlur('price')}
          required
          placeholder="0.00"
          helperText="Price must be between 0 and 1,000,000"
        />

        <Input
          label="Quantity"
          name="quantity"
          type="number"
          value={String(values.quantity)}
          error={errors.quantity}
          touched={touched.quantity}
          onChange={(value) => handleChange('quantity', parseInt(value) || 0)}
          onBlur={() => handleBlur('quantity')}
          placeholder="0"
          helperText="Quantity must be between 0 and 100,000"
        />
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 gap-4">
        <Input
          label="Category"
          name="category"
          value={values.category}
          error={errors.category}
          touched={touched.category}
          onChange={(value) => handleChange('category', value)}
          onBlur={() => handleBlur('category')}
          placeholder="Enter category"
          helperText="Optional: Minimum 2 characters"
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
      </div>

      <Input
        label="Image URL"
        name="imageUrl"
        type="url"
        value={values.imageUrl}
        error={errors.imageUrl}
        touched={touched.imageUrl}
        onChange={(value) => handleChange('imageUrl', value)}
        onBlur={() => handleBlur('imageUrl')}
        placeholder="https://example.com/image.jpg"
        helperText="Optional: Must be a valid URL"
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

export default ItemForm;
