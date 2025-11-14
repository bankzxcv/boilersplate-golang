'use client';

import React, { use } from 'react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { useArticle } from '@/lib/hooks/useArticles';
import { articlesApi } from '@/lib/api/articles';
import { UpdateArticleRequest } from '@/types/article';
import { ArticleForm } from '@/components/articles/ArticleForm';
import { Card } from '@/components/ui/Card';
import { Button } from '@/components/ui/Button';
import { LoadingSpinner } from '@/components/ui/LoadingSpinner';
import { Alert } from '@/components/ui/Alert';
import toast from 'react-hot-toast';

export default function EditArticlePage({
  params,
}: {
  params: Promise<{ id: string }>;
}) {
  const { id } = use(params);
  const router = useRouter();
  const { article, loading, error } = useArticle(id);

  const handleSubmit = async (data: UpdateArticleRequest) => {
    try {
      await articlesApi.update(id, data);
      toast.success('Article updated successfully');
      router.push(`/articles/${id}`);
    } catch (error) {
      console.error('Error updating article:', error);
      toast.error('Failed to update article');
      throw error;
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

  return (
    <div className="max-w-3xl mx-auto">
      <div className="mb-6">
        <Link href={`/articles/${id}`}>
          <Button variant="outline" size="sm">
            &larr; Back to Article
          </Button>
        </Link>
      </div>

      <Card>
        <h1 className="text-3xl font-bold text-gray-900 mb-6">Edit Article</h1>
        <ArticleForm
          article={article}
          onSubmit={handleSubmit}
          onCancel={() => router.push(`/articles/${id}`)}
        />
      </Card>
    </div>
  );
}
