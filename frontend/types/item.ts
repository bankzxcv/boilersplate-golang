export interface Item {
  id: string;
  name: string;
  description: string;
  price: number;
  quantity: number;
  created_at: string;
  updated_at: string;
}

export interface CreateItemRequest {
  name: string;
  description: string;
  price: number;
  quantity: number;
}

export interface UpdateItemRequest {
  name?: string;
  description?: string;
  price?: number;
  quantity?: number;
}
