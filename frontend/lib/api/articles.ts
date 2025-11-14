import { api } from './client';
import { Article, CreateArticleRequest, UpdateArticleRequest } from '@/types/article';

const ARTICLES_ENDPOINT = '/articles';

export const articlesApi = {
  /**
   * Get all articles
   */
  getAll: async (): Promise<Article[]> => {
    return api.get<Article[]>(ARTICLES_ENDPOINT);
  },

  /**
   * Get article by ID
   */
  getById: async (id: string): Promise<Article> => {
    return api.get<Article>(`${ARTICLES_ENDPOINT}/${id}`);
  },

  /**
   * Create new article
   */
  create: async (data: CreateArticleRequest): Promise<Article> => {
    return api.post<Article>(ARTICLES_ENDPOINT, data);
  },

  /**
   * Update article
   */
  update: async (id: string, data: UpdateArticleRequest): Promise<Article> => {
    return api.put<Article>(`${ARTICLES_ENDPOINT}/${id}`, data);
  },

  /**
   * Delete article
   */
  delete: async (id: string): Promise<void> => {
    return api.delete<void>(`${ARTICLES_ENDPOINT}/${id}`);
  },
};
