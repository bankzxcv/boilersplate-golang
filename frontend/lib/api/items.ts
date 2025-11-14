import { api } from './client';
import { Item, CreateItemRequest, UpdateItemRequest } from '@/types/item';

const ITEMS_ENDPOINT = '/items';

export const itemsApi = {
  /**
   * Get all items
   */
  getAll: async (): Promise<Item[]> => {
    return api.get<Item[]>(ITEMS_ENDPOINT);
  },

  /**
   * Get item by ID
   */
  getById: async (id: string): Promise<Item> => {
    return api.get<Item>(`${ITEMS_ENDPOINT}/${id}`);
  },

  /**
   * Create new item
   */
  create: async (data: CreateItemRequest): Promise<Item> => {
    return api.post<Item>(ITEMS_ENDPOINT, data);
  },

  /**
   * Update item
   */
  update: async (id: string, data: UpdateItemRequest): Promise<Item> => {
    return api.put<Item>(`${ITEMS_ENDPOINT}/${id}`, data);
  },

  /**
   * Delete item
   */
  delete: async (id: string): Promise<void> => {
    return api.delete<void>(`${ITEMS_ENDPOINT}/${id}`);
  },
};
