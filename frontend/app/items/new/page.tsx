'use client';

import React from 'react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { itemsApi } from '@/lib/api/items';
import { CreateItemRequest } from '@/types/item';
import { ItemForm } from '@/components/items/ItemForm';
import { Card } from '@/components/ui/Card';
import { Button } from '@/components/ui/Button';
import toast from 'react-hot-toast';

export default function NewItemPage() {
  const router = useRouter();

  const handleSubmit = async (data: CreateItemRequest) => {
    try {
      await itemsApi.create(data);
      toast.success('Item created successfully');
      router.push('/items');
    } catch (error) {
      console.error('Error creating item:', error);
      toast.error('Failed to create item');
      throw error;
    }
  };

  return (
    <div className="max-w-3xl mx-auto">
      <div className="mb-6">
        <Link href="/items">
          <Button variant="outline" size="sm">
            &larr; Back to Items
          </Button>
        </Link>
      </div>

      <Card>
        <h1 className="text-3xl font-bold text-gray-900 mb-6">
          Create New Item
        </h1>
        <ItemForm
          onSubmit={handleSubmit}
          onCancel={() => router.push('/items')}
        />
      </Card>
    </div>
  );
}
