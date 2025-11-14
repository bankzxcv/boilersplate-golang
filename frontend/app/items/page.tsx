'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useItems } from '@/lib/hooks/useItems';
import { itemsApi } from '@/lib/api/items';
import { ItemList } from '@/components/items/ItemList';
import { Button } from '@/components/ui/Button';
import { LoadingSpinner } from '@/components/ui/LoadingSpinner';
import { Alert } from '@/components/ui/Alert';
import { Modal } from '@/components/ui/Modal';
import toast from 'react-hot-toast';

export default function ItemsPage() {
  const { items, loading, error, refetch } = useItems();
  const [deleteId, setDeleteId] = useState<string | null>(null);
  const [isDeleting, setIsDeleting] = useState(false);

  const handleDelete = async (id: string) => {
    setDeleteId(id);
  };

  const confirmDelete = async () => {
    if (!deleteId) return;

    setIsDeleting(true);
    try {
      await itemsApi.delete(deleteId);
      toast.success('Item deleted successfully');
      refetch();
      setDeleteId(null);
    } catch (error) {
      console.error('Error deleting item:', error);
      toast.error('Failed to delete item');
    } finally {
      setIsDeleting(false);
    }
  };

  if (loading) {
    return <LoadingSpinner fullScreen />;
  }

  if (error) {
    return (
      <div>
        <Alert type="error">{error}</Alert>
        <Button onClick={refetch}>Retry</Button>
      </div>
    );
  }

  return (
    <div>
      <div className="flex justify-between items-center mb-8">
        <h1 className="text-4xl font-bold text-gray-900">Items</h1>
        <Link href="/items/new">
          <Button variant="primary">Create New Item</Button>
        </Link>
      </div>

      <ItemList items={items} onDelete={handleDelete} />

      {/* Delete Confirmation Modal */}
      <Modal
        isOpen={!!deleteId}
        onClose={() => setDeleteId(null)}
        title="Confirm Delete"
      >
        <p className="mb-6">
          Are you sure you want to delete this item? This action cannot be undone.
        </p>
        <div className="flex space-x-4">
          <Button
            variant="danger"
            onClick={confirmDelete}
            isLoading={isDeleting}
            fullWidth
          >
            Delete
          </Button>
          <Button
            variant="outline"
            onClick={() => setDeleteId(null)}
            disabled={isDeleting}
            fullWidth
          >
            Cancel
          </Button>
        </div>
      </Modal>
    </div>
  );
}
