# Quick Start Guide

## Get Started in 3 Steps

### 1. Install Dependencies

```bash
cd frontend
npm install
```

### 2. Start Development Server

```bash
npm run dev
```

### 3. Open Browser

Navigate to: **http://localhost:3001**

---

## Environment Variables

Already configured in `frontend/.env.local`:

```env
NEXT_PUBLIC_API_URL=http://localhost:3000/api/v1
```

---

## Available Scripts

```bash
npm run dev     # Development server
npm run build   # Production build
npm start       # Production server
npm run lint    # Lint code
npm test        # Run tests
```

---

## File Structure (Key Directories)

```
frontend/
├── app/              # Pages (Next.js 14 App Router)
├── components/       # React components
├── lib/              # API, hooks, utils
├── types/            # TypeScript types
└── public/           # Static files
```

---

## Pages Created

- `/` - Home dashboard
- `/articles` - Articles list
- `/articles/new` - Create article
- `/articles/:id` - View article
- `/articles/:id/edit` - Edit article
- `/items` - Items list
- `/items/new` - Create item
- `/items/:id` - View item
- `/items/:id/edit` - Edit item

---

## API Endpoints Required

Your Go backend needs these endpoints:

**Articles:**
- GET /api/v1/articles
- GET /api/v1/articles/:id
- POST /api/v1/articles
- PUT /api/v1/articles/:id
- DELETE /api/v1/articles/:id

**Items:**
- GET /api/v1/items
- GET /api/v1/items/:id
- POST /api/v1/items
- PUT /api/v1/items/:id
- DELETE /api/v1/items/:id

---

## Tech Stack

- Next.js 14
- TypeScript
- Tailwind CSS
- Axios
- React Hot Toast

---

## Documentation

- **Complete Guide**: `/frontend/README.md`
- **Setup Guide**: `/FRONTEND_SETUP.md`
- **Full Summary**: `/FRONTEND_COMPLETE.md`
- **This Guide**: `/QUICKSTART.md`

---

## Troubleshooting

**CORS Issues?**
Add CORS headers to your Go backend:
```go
w.Header().Set("Access-Control-Allow-Origin", "http://localhost:3001")
w.Header().Set("Access-Control-Allow-Methods", "GET, POST, PUT, DELETE")
```

**API Not Connecting?**
1. Check backend is running
2. Verify .env.local has correct URL
3. Check browser console

**Build Errors?**
```bash
rm -rf .next node_modules
npm install
npm run build
```

---

## That's It!

You're ready to start building. Check the complete documentation for more details.

Happy coding! 🚀
