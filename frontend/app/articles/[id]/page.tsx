'use client';

import React, { use } from 'react';
import Link from 'next/link';
import { useRouter } from 'next/navigation';
import { useArticle } from '@/lib/hooks/useArticles';
import { articlesApi } from '@/lib/api/articles';
import { Card } from '@/components/ui/Card';
import { Button } from '@/components/ui/Button';
import { LoadingSpinner } from '@/components/ui/LoadingSpinner';
import { Alert } from '@/components/ui/Alert';
import { formatDate, capitalizeFirst } from '@/lib/utils/formatters';
import clsx from 'clsx';
import toast from 'react-hot-toast';

export default function ArticleDetailPage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const router = useRouter();
  const { article, loading, error } = useArticle(id);

  const handleDelete = async () => {
    if (!confirm('Are you sure you want to delete this article?')) return;

    try {
      await articlesApi.delete(id);
      toast.success('Article deleted successfully');
      router.push('/articles');
    } catch (error) {
      console.error('Error deleting article:', error);
      toast.error('Failed to delete article');
    }
  };

  if (loading) {
    return <LoadingSpinner fullScreen />;
  }

  if (error || !article) {
    return (
      <div>
        <Alert type="error">{error || 'Article not found'}</Alert>
        <Link href="/articles">
          <Button>Back to Articles</Button>
        </Link>
      </div>
    );
  }

  const statusColors = {
    draft: 'bg-gray-100 text-gray-800',
    published: 'bg-green-100 text-green-800',
    archived: 'bg-red-100 text-red-800',
  };

  return (
    <div className="max-w-4xl mx-auto">
      <div className="mb-6">
        <Link href="/articles">
          <Button variant="outline" size="sm">
            &larr; Back to Articles
          </Button>
        </Link>
      </div>

      <Card>
        <div className="mb-6">
          <div className="flex items-start justify-between mb-4">
            <h1 className="text-4xl font-bold text-gray-900 flex-1">
              {article.title}
            </h1>
            <span
              className={clsx(
                'px-3 py-1 rounded-full text-sm font-medium ml-4',
                statusColors[article.status]
              )}
            >
              {capitalizeFirst(article.status)}
            </span>
          </div>

          <div className="flex items-center text-gray-600 space-x-4 mb-6 pb-6 border-b">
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
                  d="M16 7a4 4 0 11-8 0 4 4 0 018 0zM12 14a7 7 0 00-7 7h14a7 7 0 00-7-7z"
                />
              </svg>
              <span>{article.author}</span>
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
                  d="M8 7V3m8 4V3m-9 8h10M5 21h14a2 2 0 002-2V7a2 2 0 00-2-2H5a2 2 0 00-2 2v12a2 2 0 002 2z"
                />
              </svg>
              <span>{formatDate(article.created_at)}</span>
            </div>
          </div>

          <div className="prose max-w-none">
            <p className="text-gray-700 text-lg leading-relaxed whitespace-pre-wrap">
              {article.content}
            </p>
          </div>
        </div>

        <div className="flex space-x-4 pt-6 border-t">
          <Link href={`/articles/${article.id}/edit`} className="flex-1">
            <Button variant="primary" fullWidth>
              Edit Article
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
