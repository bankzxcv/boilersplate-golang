import React from 'react';
import Link from 'next/link';
import { Item } from '@/types/item';
import { Card } from '@/components/ui/Card';
import { Button } from '@/components/ui/Button';
import { formatDate, formatCurrency, truncateText } from '@/lib/utils/formatters';

interface ItemCardProps {
  item: Item;
  onDelete?: (id: string) => void;
}

export const ItemCard: React.FC<ItemCardProps> = ({ item, onDelete }) => {
  return (
    <Card className="hover:shadow-lg transition-shadow">
      <div className="flex flex-col h-full">
        <h3 className="text-xl font-semibold text-gray-900 mb-3">
          <Link
            href={`/items/${item.id}`}
            className="hover:text-primary-600 transition-colors"
          >
            {item.name}
          </Link>
        </h3>

        <p className="text-gray-600 mb-4 flex-1">
          {truncateText(item.description, 120)}
        </p>

        <div className="space-y-2 mb-4">
          <div className="flex items-center justify-between">
            <span className="text-sm text-gray-500">Price:</span>
            <span className="text-lg font-semibold text-primary-600">
              {formatCurrency(item.price)}
            </span>
          </div>
          <div className="flex items-center justify-between">
            <span className="text-sm text-gray-500">Quantity:</span>
            <span className="font-medium text-gray-900">{item.quantity}</span>
          </div>
          <div className="text-xs text-gray-400 pt-2 border-t">
            Created: {formatDate(item.created_at)}
          </div>
        </div>

        <div className="flex space-x-2">
          <Link href={`/items/${item.id}`} className="flex-1">
            <Button variant="outline" fullWidth size="sm">
              View
            </Button>
          </Link>
          <Link href={`/items/${item.id}/edit`} className="flex-1">
            <Button variant="secondary" fullWidth size="sm">
              Edit
            </Button>
          </Link>
          {onDelete && (
            <Button
              variant="danger"
              size="sm"
              onClick={() => onDelete(item.id)}
            >
              Delete
            </Button>
          )}
        </div>
      </div>
    </Card>
  );
};
