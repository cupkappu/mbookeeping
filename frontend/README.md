# MBookkeeping Frontend

A modern React/Next.js frontend for the MBookkeeping personal finance management system.

## Tech Stack

- **Framework**: Next.js 14 (App Router)
- **UI Library**: Ant Design 5
- **State Management**: Zustand
- **HTTP Client**: Axios
- **Language**: TypeScript

## Getting Started

### Prerequisites

- Node.js 18+
- npm or yarn

### Installation

```bash
# Install dependencies
npm install

# Copy environment file
cp .env.example .env.local

# Start development server
npm run dev
```

The application will be available at `http://localhost:3000`.

## Project Structure

```
src/
├── app/                    # Next.js App Router pages
│   ├── (auth)/            # Authentication pages
│   ├── (dashboard)/       # Dashboard pages
│   └── api/               # API routes
├── components/            # React components
│   ├── ui/               # Reusable UI components
│   ├── layout/           # Layout components
│   ├── forms/            # Form components
│   └── charts/           # Chart components
├── lib/                   # Utilities and API clients
├── stores/                # Zustand state stores
├── types/                 # TypeScript type definitions
└── hooks/                 # Custom React hooks
```

## Features

- Dashboard with balance overview and recent transactions
- Transaction management (create, view, delete)
- Category management
- Financial reports (summary, AA debts, trends)
- Responsive design with Ant Design components

## API Integration

The frontend connects to backend services via Next.js API routes:

- `/api/transactions` - Transaction management
- `/api/categories` - Category management
- `/api/reports` - Financial reports

Configure API endpoints in `next.config.js`.
