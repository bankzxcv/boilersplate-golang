export interface Article {
  id: string;
  title: string;
  content: string;
  author: string;
  status: 'draft' | 'published' | 'archived';
  created_at: string;
  updated_at: string;
}

export interface CreateArticleRequest {
  title: string;
  content: string;
  author: string;
  status: 'draft' | 'published' | 'archived';
}

export interface UpdateArticleRequest {
  title?: string;
  content?: string;
  author?: string;
  status?: 'draft' | 'published' | 'archived';
}

export type ArticleStatus = 'draft' | 'published' | 'archived';
