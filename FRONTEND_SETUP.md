# Frontend Setup Guide

This guide provides complete information about the Next.js frontend application that has been created for your Go API backend.

## What Has Been Created

A complete, production-ready Next.js frontend application with the following features:

### Technology Stack

- **Next.js 14**: React framework with App Router
- **TypeScript**: Full type safety throughout the application
- **Tailwind CSS**: Utility-first CSS framework for styling
- **Axios**: HTTP client for API requests
- **React Hot Toast**: Toast notifications for user feedback
- **Jest & React Testing Library**: Testing framework

### Project Structure

```
frontend/
├── app/                          # Next.js 14 App Router
│   ├── layout.tsx               # Root layout with header/footer
│   ├── page.tsx                 # Home page (dashboard)
│   ├── globals.css              # Global styles with Tailwind
│   ├── articles/                # Article management
│   │   ├── page.tsx            # List all articles
│   │   ├── [id]/
│   │   │   ├── page.tsx        # View article detail
│   │   │   └── edit/
│   │   │       └── page.tsx    # Edit article
│   │   └── new/
│   │       └── page.tsx        # Create new article
│   └── items/                   # Item management
│       ├── page.tsx            # List all items
│       ├── [id]/
│       │   ├── page.tsx        # View item detail
│       │   └── edit/
│       │       └── page.tsx    # Edit item
│       └── new/
│           └── page.tsx        # Create new item
├── components/
│   ├── ui/                      # Reusable UI components
│   │   ├── Button.tsx          # Button with variants
│   │   ├── Input.tsx           # Input, Textarea, Select
│   │   ├── Card.tsx            # Card container
│   │   ├── Modal.tsx           # Modal dialog
│   │   ├── LoadingSpinner.tsx  # Loading indicator
│   │   └── Alert.tsx           # Alert messages
│   ├── layout/
│   │   ├── Header.tsx          # Top navigation
│   │   └── Footer.tsx          # Footer
│   ├── articles/
│   │   ├── ArticleCard.tsx     # Article card display
│   │   ├── ArticleForm.tsx     # Article create/edit form
│   │   └── ArticleList.tsx     # Articles grid with search
│   └── items/
│       ├── ItemCard.tsx        # Item card display
│       ├── ItemForm.tsx        # Item create/edit form
│       └── ItemList.tsx        # Items grid with search
├── lib/
│   ├── api/
│   │   ├── client.ts           # Axios client with interceptors
│   │   ├── articles.ts         # Article API functions
│   │   └── items.ts            # Item API functions
│   ├── hooks/
│   │   ├── useArticles.ts      # Article data hooks
│   │   └── useItems.ts         # Item data hooks
│   └── utils/
│       ├── validation.ts       # Form validation logic
│       └── formatters.ts       # Date, currency, text formatters
├── types/
│   ├── article.ts              # Article TypeScript types
│   └── item.ts                 # Item TypeScript types
├── __tests__/
│   └── components/
│       └── Button.test.tsx     # Example test
├── public/
│   └── images/                 # Static images
├── .env.local.example          # Environment variables template
├── .env.local                  # Environment variables (local)
├── .gitignore                  # Git ignore rules
├── package.json                # Dependencies and scripts
├── tsconfig.json               # TypeScript configuration
├── next.config.js              # Next.js configuration
├── tailwind.config.js          # Tailwind CSS configuration
├── postcss.config.js           # PostCSS configuration
├── jest.config.js              # Jest configuration
├── jest.setup.js               # Jest setup
└── README.md                   # Complete documentation
```

## Features Implemented

### 1. Articles Management (Full CRUD)

- **List Articles** (`/articles`):
  - Grid view of all articles
  - Search by title, content, or author
  - Filter by status (draft, published, archived)
  - Status badges with color coding
  - Quick actions (View, Edit, Delete)

- **View Article** (`/articles/:id`):
  - Full article details
  - Author and date information
  - Status display
  - Edit and delete actions

- **Create Article** (`/articles/new`):
  - Form with validation
  - Fields: title, content, author, status
  - Client-side validation
  - Success/error notifications

- **Edit Article** (`/articles/:id/edit`):
  - Pre-populated form
  - Same validation as create
  - Update confirmation

### 2. Items Management (Full CRUD)

- **List Items** (`/items`):
  - Grid view of all items
  - Search by name or description
  - Price and quantity display
  - Quick actions

- **View Item** (`/items/:id`):
  - Detailed item view
  - Large price and quantity displays
  - Created/updated timestamps

- **Create Item** (`/items/new`):
  - Form with validation
  - Fields: name, description, price, quantity
  - Number validation for price and quantity

- **Edit Item** (`/items/:id/edit`):
  - Pre-populated form
  - Same validation as create

### 3. Home Page Dashboard

- Welcome section
- Quick action cards for Articles and Items
- Features showcase
- Navigation to all sections

### 4. Reusable Components

All components are built with best practices:

- **Type-safe**: Full TypeScript support
- **Accessible**: Semantic HTML and ARIA labels
- **Responsive**: Mobile-first design
- **Customizable**: Props for variants and sizes
- **Consistent**: Unified design system

### 5. API Integration

- **Axios Client**: Configured with interceptors
- **Error Handling**: Global error handling with user-friendly messages
- **Type Safety**: Generic API methods with TypeScript
- **Environment Config**: API URL from environment variables

### 6. Form Validation

- **Client-side**: Immediate validation feedback
- **Required Fields**: All required fields validated
- **Custom Rules**: Length limits, number ranges, etc.
- **Error Display**: Inline error messages

### 7. User Feedback

- **Toast Notifications**: Success/error messages for all actions
- **Loading States**: Spinners during API calls
- **Confirmation Modals**: Delete confirmations
- **Empty States**: Helpful messages when no data

### 8. Responsive Design

- **Mobile-First**: Works on all screen sizes
- **Breakpoints**: sm, md, lg, xl
- **Grid Layouts**: Responsive grid for cards
- **Touch-Friendly**: Large tap targets on mobile

## Getting Started

### 1. Install Dependencies

```bash
cd frontend
npm install
```

### 2. Configure Environment

The `.env.local` file is already created with:

```env
NEXT_PUBLIC_API_URL=http://localhost:3000/api/v1
```

Update this if your Go API runs on a different URL.

### 3. Start Development Server

```bash
npm run dev
```

The app will start on http://localhost:3001 (or next available port).

### 4. Start Go Backend

Make sure your Go API backend is running on port 3000 (or the port specified in .env.local).

## Available Scripts

```bash
npm run dev          # Start development server
npm run build        # Build for production
npm start            # Start production server
npm run lint         # Run ESLint
npm test             # Run tests
npm run test:watch   # Run tests in watch mode
```

## API Endpoints Expected

The frontend expects these endpoints from your Go backend:

### Articles
- `GET /api/v1/articles` - List all articles
- `GET /api/v1/articles/:id` - Get article by ID
- `POST /api/v1/articles` - Create article
- `PUT /api/v1/articles/:id` - Update article
- `DELETE /api/v1/articles/:id` - Delete article

### Items
- `GET /api/v1/items` - List all items
- `GET /api/v1/items/:id` - Get item by ID
- `POST /api/v1/items` - Create item
- `PUT /api/v1/items/:id` - Update item
- `DELETE /api/v1/items/:id` - Delete item

## Data Types

### Article Type
```typescript
{
  id: string;
  title: string;
  content: string;
  author: string;
  status: 'draft' | 'published' | 'archived';
  created_at: string;  // ISO date string
  updated_at: string;  // ISO date string
}
```

### Item Type
```typescript
{
  id: string;
  name: string;
  description: string;
  price: number;
  quantity: number;
  created_at: string;  // ISO date string
  updated_at: string;  // ISO date string
}
```

## Customization Guide

### Change Primary Color

Edit `tailwind.config.js`:

```javascript
theme: {
  extend: {
    colors: {
      primary: {
        // Change these values
        50: '#f0f9ff',
        500: '#0ea5e9',
        600: '#0284c7',
        // ...
      },
    },
  },
}
```

### Add New Features

1. **Create Types**: Add to `types/`
2. **Create API Client**: Add to `lib/api/`
3. **Create Hook**: Add to `lib/hooks/`
4. **Create Components**: Add to `components/`
5. **Create Pages**: Add to `app/`

### Modify Validation Rules

Edit `lib/utils/validation.ts` to change validation logic.

### Change API URL

Update `NEXT_PUBLIC_API_URL` in `.env.local`.

## Testing

Example test is provided in `__tests__/components/Button.test.tsx`.

Add more tests:

```bash
# Create test file
touch __tests__/components/ArticleCard.test.tsx

# Run tests
npm test
```

## Production Deployment

### Build

```bash
npm run build
```

### Deploy to Vercel

1. Push to GitHub
2. Import in Vercel
3. Set `NEXT_PUBLIC_API_URL` environment variable
4. Deploy

### Deploy to Other Platforms

- **Netlify**: Build command `npm run build`, publish `.next`
- **Docker**: Use Node.js base image
- **VPS**: Use PM2 or similar

## Troubleshooting

### CORS Issues

If you get CORS errors:

1. Add CORS middleware to Go backend
2. Allow origin from frontend URL
3. Allow headers: Content-Type, Authorization

Example Go CORS middleware:
```go
w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3001")
w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE, OPTIONS")
w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")
```

### API Not Connecting

1. Check backend is running: `curl http://localhost:3000/api/v1/articles`
2. Check `.env.local` has correct URL
3. Check browser console for errors
4. Check network tab in DevTools

### Build Errors

```bash
# Clear cache
rm -rf .next node_modules

# Reinstall
npm install

# Try build again
npm run build
```

## Best Practices

### State Management

- Use React hooks (useState, useEffect)
- Custom hooks for data fetching
- Context API for global state (if needed)

### Performance

- Use React.memo for expensive components
- Implement pagination for large lists
- Use lazy loading for images
- Code splitting with dynamic imports

### Security

- Sanitize user input
- Use HTTPS in production
- Set proper CORS headers
- Validate on both client and server

### Accessibility

- Use semantic HTML
- Add ARIA labels
- Ensure keyboard navigation
- Test with screen readers

## Future Enhancements

Consider adding:

1. **Authentication**: Login/logout, protected routes
2. **Pagination**: For large datasets
3. **Advanced Filtering**: More filter options
4. **Sorting**: Sort by different fields
5. **Image Upload**: For articles/items
6. **Rich Text Editor**: For article content
7. **Dark Mode**: Theme toggle
8. **Internationalization**: Multi-language support
9. **Analytics**: Track user behavior
10. **PWA**: Offline support

## Support

For questions or issues:

1. Check README.md in frontend directory
2. Check this setup guide
3. Review component documentation
4. Check Next.js documentation: https://nextjs.org/docs
5. Check Tailwind documentation: https://tailwindcss.com/docs

## Summary

You now have a complete, production-ready Next.js frontend that:

- Integrates with your Go API backend
- Provides full CRUD for Articles and Items
- Has beautiful, responsive UI
- Includes form validation and error handling
- Is fully type-safe with TypeScript
- Has proper project structure
- Includes testing setup
- Is ready for production deployment

**Next Steps:**

1. Install dependencies: `cd frontend && npm install`
2. Start development server: `npm run dev`
3. Start your Go backend
4. Open http://localhost:3001
5. Start building!

Happy coding! 🚀
