/**
 * WebSocket Types
 */

export interface Article {
  id: string;
  title: string;
  content: string;
  author: string;
  status: string;
  tags?: string[];
  created_at: string;
  updated_at: string;
}

export interface Item {
  id: string;
  name: string;
  description: string;
  price: number;
  quantity: number;
  sku: string;
  category: string;
  is_active: boolean;
  created_at: string;
  updated_at: string;
}

export interface ConnectionStatus {
  connected: boolean;
  error?: string;
  reconnecting?: boolean;
  reconnectAttempts?: number;
}

export interface SystemMessage {
  message: string;
  client_id?: string;
}

export interface ErrorMessage {
  message: string;
  code?: string;
  details?: any;
}
