'use client';

import React, { useState } from 'react';
import Link from 'next/link';
import { useArticles } from '@/lib/hooks/useArticles';
import { articlesApi } from '@/lib/api/articles';
import { ArticleList } from '@/components/articles/ArticleList';
import { Button } from '@/components/ui/Button';
import { LoadingSpinner } from '@/components/ui/LoadingSpinner';
import { Alert } from '@/components/ui/Alert';
import { Modal } from '@/components/ui/Modal';
import toast from 'react-hot-toast';

export default function ArticlesPage() {
  const { articles, loading, error, refetch } = useArticles();
  const [deleteId, setDeleteId] = useState<string | null>(null);
  const [isDeleting, setIsDeleting] = useState(false);

  const handleDelete = async (id: string) => {
    setDeleteId(id);
  };

  const confirmDelete = async () => {
    if (!deleteId) return;

    setIsDeleting(true);
    try {
      await articlesApi.delete(deleteId);
      toast.success('Article deleted successfully');
      refetch();
      setDeleteId(null);
    } catch (error) {
      console.error('Error deleting article:', error);
      toast.error('Failed to delete article');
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
        <h1 className="text-4xl font-bold text-gray-900">Articles</h1>
        <Link href="/articles/new">
          <Button variant="primary">Create New Article</Button>
        </Link>
      </div>

      <ArticleList articles={articles} onDelete={handleDelete} />

      {/* Delete Confirmation Modal */}
      <Modal
        isOpen={!!deleteId}
        onClose={() => setDeleteId(null)}
        title="Confirm Delete"
      >
        <p className="mb-6">
          Are you sure you want to delete this article? This action cannot be undone.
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
