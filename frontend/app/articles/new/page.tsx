'use client';

import React from 'react';
import { useRouter } from 'next/navigation';
import Link from 'next/link';
import { articlesApi } from '@/lib/api/articles';
import { CreateArticleRequest } from '@/types/article';
import { ArticleForm } from '@/components/articles/ArticleForm';
import { Card } from '@/components/ui/Card';
import { Button } from '@/components/ui/Button';
import toast from 'react-hot-toast';

export default function NewArticlePage() {
  const router = useRouter();

  const handleSubmit = async (data: CreateArticleRequest) => {
    try {
      await articlesApi.create(data);
      toast.success('Article created successfully');
      router.push('/articles');
    } catch (error) {
      console.error('Error creating article:', error);
      toast.error('Failed to create article');
      throw error;
    }
  };

  return (
    <div className="max-w-3xl mx-auto">
      <div className="mb-6">
        <Link href="/articles">
          <Button variant="outline" size="sm">
            &larr; Back to Articles
          </Button>
        </Link>
      </div>

      <Card>
        <h1 className="text-3xl font-bold text-gray-900 mb-6">
          Create New Article
        </h1>
        <ArticleForm
          onSubmit={handleSubmit}
          onCancel={() => router.push('/articles')}
        />
      </Card>
    </div>
  );
}
