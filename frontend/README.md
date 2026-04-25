# 🎨 Verdict Frontend

A premium, interactive user interface for the Verdict CP platform.

## 🛠️ Tech Stack
- **Next.js 15**: Leveraging App Router for optimized performance.
- **React 19**: Utilizing the latest React features and hooks.
- **React Flow**: Powering the interactive roadmap graph.
- **Tailwind CSS 4.0**: Modern, utility-first styling with high performance.
- **Lucide React**: For beautiful, consistent iconography.

## ✨ Key Features
- **Interactive Roadmap**: A zoomable, pannable directed graph of learning topics.
- **Dynamic Dashboard**: Personalized progress tracking with activity heatmaps.
- **Responsive Design**: Fully optimized for desktop and mobile viewing.
- **Dark Mode First**: Premium aesthetic designed for long coding sessions.

## 🚀 Development Setup

### 1. Install Dependencies
```bash
bun install
# or
npm install
```

### 2. Environment Setup
Create a `.env.local` file:
```env
NEXT_PUBLIC_API_URL=http://localhost:8080/api
```

### 3. Run Development Server
```bash
bun dev
# or
npm run dev
```

## 📂 Structure
- `/app`: Routing and layout logic.
- `/components`: UI components (including `/ui` for shadcn elements).
- `/lib`: API client hooks and utility functions.
- `/public`: Static assets and branding.
