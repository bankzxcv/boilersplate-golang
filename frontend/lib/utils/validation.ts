export const validateArticle = (data: {
  title: string;
  content: string;
  author: string;
  status: string;
}) => {
  const errors: Record<string, string> = {};

  if (!data.title || data.title.trim().length === 0) {
    errors.title = 'Title is required';
  } else if (data.title.length > 200) {
    errors.title = 'Title must be less than 200 characters';
  }

  if (!data.content || data.content.trim().length === 0) {
    errors.content = 'Content is required';
  }

  if (!data.author || data.author.trim().length === 0) {
    errors.author = 'Author is required';
  } else if (data.author.length > 100) {
    errors.author = 'Author must be less than 100 characters';
  }

  if (!data.status || !['draft', 'published', 'archived'].includes(data.status)) {
    errors.status = 'Invalid status';
  }

  return {
    isValid: Object.keys(errors).length === 0,
    errors,
  };
};

export const validateItem = (data: {
  name: string;
  description: string;
  price: number;
  quantity: number;
}) => {
  const errors: Record<string, string> = {};

  if (!data.name || data.name.trim().length === 0) {
    errors.name = 'Name is required';
  } else if (data.name.length > 100) {
    errors.name = 'Name must be less than 100 characters';
  }

  if (!data.description || data.description.trim().length === 0) {
    errors.description = 'Description is required';
  }

  if (data.price === undefined || data.price === null) {
    errors.price = 'Price is required';
  } else if (data.price < 0) {
    errors.price = 'Price must be positive';
  }

  if (data.quantity === undefined || data.quantity === null) {
    errors.quantity = 'Quantity is required';
  } else if (data.quantity < 0) {
    errors.quantity = 'Quantity must be positive';
  } else if (!Number.isInteger(data.quantity)) {
    errors.quantity = 'Quantity must be an integer';
  }

  return {
    isValid: Object.keys(errors).length === 0,
    errors,
  };
};
