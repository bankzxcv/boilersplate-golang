'use client';

import React, { use } from 'react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { useItem } from '@/lib/hooks/useItems';
import { itemsApi } from '@/lib/api/items';
import { UpdateItemRequest } from '@/types/item';
import { ItemForm } from '@/components/items/ItemForm';
import { Card } from '@/components/ui/Card';
import { Button } from '@/components/ui/Button';
import { LoadingSpinner } from '@/components/ui/LoadingSpinner';
import { Alert } from '@/components/ui/Alert';
import toast from 'react-hot-toast';

export default function EditItemPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const router = useRouter();
  const { item, loading, error } = useItem(id);

  const handleSubmit = async (data: UpdateItemRequest) => {
    try {
      await itemsApi.update(id, data);
      toast.success('Item updated successfully');
      router.push(`/items/${id}`);
    } catch (error) {
      console.error('Error updating item:', error);
      toast.error('Failed to update item');
      throw error;
    }
  };

  if (loading) {
    return <LoadingSpinner fullScreen />;
  }

  if (error || !item) {
    return (
      <div>
        <Alert type="error">{error || 'Item not found'}</Alert>
        <Link href="/items">
          <Button>Back to Items</Button>
        </Link>
      </div>
    );
  }

  return (
    <div className="max-w-3xl mx-auto">
      <div className="mb-6">
        <Link href={`/items/${id}`}>
          <Button variant="outline" size="sm">
            &larr; Back to Item
          </Button>
        </Link>
      </div>

      <Card>
        <h1 className="text-3xl font-bold text-gray-900 mb-6">Edit Item</h1>
        <ItemForm
          item={item}
          onSubmit={handleSubmit}
          onCancel={() => router.push(`/items/${id}`)}
        />
      </Card>
    </div>
  );
}
