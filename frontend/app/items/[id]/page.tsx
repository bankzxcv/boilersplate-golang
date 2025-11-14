'use client';

import React, { use } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useItem } from '@/lib/hooks/useItems';
import { itemsApi } from '@/lib/api/items';
import { Card } from '@/components/ui/Card';
import { Button } from '@/components/ui/Button';
import { LoadingSpinner } from '@/components/ui/LoadingSpinner';
import { Alert } from '@/components/ui/Alert';
import { formatDate, formatCurrency } from '@/lib/utils/formatters';
import toast from 'react-hot-toast';

export default function ItemDetailPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const router = useRouter();
  const { item, loading, error } = useItem(id);

  const handleDelete = async () => {
    if (!confirm('Are you sure you want to delete this item?')) return;

    try {
      await itemsApi.delete(id);
      toast.success('Item deleted successfully');
      router.push('/items');
    } catch (error) {
      console.error('Error deleting item:', error);
      toast.error('Failed to delete item');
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
    <div className="max-w-4xl mx-auto">
      <div className="mb-6">
        <Link href="/items">
          <Button variant="outline" size="sm">
            &larr; Back to Items
          </Button>
        </Link>
      </div>

      <Card>
        <div className="mb-6">
          <h1 className="text-4xl font-bold text-gray-900 mb-6">
            {item.name}
          </h1>

          <div className="grid grid-cols-1 md:grid-cols-2 gap-6 mb-6 pb-6 border-b">
            <div className="bg-primary-50 rounded-lg p-6">
              <div className="text-sm text-gray-600 mb-1">Price</div>
              <div className="text-3xl font-bold text-primary-600">
                {formatCurrency(item.price)}
              </div>
            </div>
            <div className="bg-gray-50 rounded-lg p-6">
              <div className="text-sm text-gray-600 mb-1">Quantity</div>
              <div className="text-3xl font-bold text-gray-900">
                {item.quantity} units
              </div>
            </div>
          </div>

          <div className="mb-6">
            <h2 className="text-lg font-semibold text-gray-900 mb-2">
              Description
            </h2>
            <p className="text-gray-700 leading-relaxed whitespace-pre-wrap">
              {item.description}
            </p>
          </div>

          <div className="flex items-center text-sm text-gray-500 space-x-6">
            <div className="flex items-center">
              <svg
                className="w-5 h-5 mr-2"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={2}
                  d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z"
                />
              </svg>
              <span>Created: {formatDate(item.created_at)}</span>
            </div>
            <div className="flex items-center">
              <svg
                className="w-5 h-5 mr-2"
                fill="none"
                stroke="currentColor"
                viewBox="0 0 24 24"
              >
                <path
                  strokeLinecap="round"
                  strokeLinejoin="round"
                  strokeWidth={2}
                  d="M4 4v5h.582m15.356 2A8.001 8.001 0 004.582 9m0 0H9m11 11v-5h-.581m0 0a8.003 8.003 0 01-15.357-2m15.357 2H15"
                />
              </svg>
              <span>Updated: {formatDate(item.updated_at)}</span>
            </div>
          </div>
        </div>

        <div className="flex space-x-4 pt-6 border-t">
          <Link href={`/items/${item.id}/edit`} className="flex-1">
            <Button variant="primary" fullWidth>
              Edit Item
            </Button>
          </Link>
          <Button variant="danger" onClick={handleDelete}>
            Delete
          </Button>
        </div>
      </Card>
    </div>
  );
}
