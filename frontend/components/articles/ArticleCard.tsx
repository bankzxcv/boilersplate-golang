import React from 'react';
import Link from 'next/link';
import { Article } from '@/types/article';
import { Card } from '@/components/ui/Card';
import { Button } from '@/components/ui/Button';
import { formatDate, truncateText, capitalizeFirst } from '@/lib/utils/formatters';
import clsx from 'clsx';

interface ArticleCardProps {
  article: Article;
  onDelete?: (id: string) => void;
}

export const ArticleCard: React.FC<ArticleCardProps> = ({ article, onDelete }) => {
  const statusColors = {
    draft: 'bg-gray-100 text-gray-800',
    published: 'bg-green-100 text-green-800',
    archived: 'bg-red-100 text-red-800',
  };

  return (
    <Card className="hover:shadow-lg transition-shadow">
      <div className="flex flex-col h-full">
        <div className="flex items-start justify-between mb-3">
          <h3 className="text-xl font-semibold text-gray-900 flex-1">
            <Link
              href={`/articles/${article.id}`}
              className="hover:text-primary-600 transition-colors"
            >
              {article.title}
            </Link>
          </h3>
          <span
            className={clsx(
              'px-2 py-1 rounded-full text-xs font-medium ml-2',
              statusColors[article.status]
            )}
          >
            {capitalizeFirst(article.status)}
          </span>
        </div>

        <p className="text-gray-600 mb-4 flex-1">
          {truncateText(article.content, 150)}
        </p>

        <div className="flex items-center justify-between text-sm text-gray-500 mb-4">
          <span>By {article.author}</span>
          <span>{formatDate(article.created_at)}</span>
        </div>

        <div className="flex space-x-2">
          <Link href={`/articles/${article.id}`} className="flex-1">
            <Button variant="outline" fullWidth size="sm">
              View
            </Button>
          </Link>
          <Link href={`/articles/${article.id}/edit`} className="flex-1">
            <Button variant="secondary" fullWidth size="sm">
              Edit
            </Button>
          </Link>
          {onDelete && (
            <Button
              variant="danger"
              size="sm"
              onClick={() => onDelete(article.id)}
            >
              Delete
            </Button>
          )}
        </div>
      </div>
    </Card>
  );
};
