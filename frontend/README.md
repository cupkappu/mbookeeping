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
- Transaction management (create, complete, delete)
- Category management
- Financial reports (summary, AA debts, trends)
- Account management for the chart of accounts
- Manual journal entry creation/posting and trial balance review
- Responsive design with Ant Design components

## API Integration

The frontend connects to backend services via Next.js API routes:

- `/api/transactions` - Transaction management
- `/api/categories` - Category management
- `/api/reports` - Financial reports
- `/api/journal/graphql` - Accounts, journal entries, and trial balance (GraphQL)

Configure API endpoints in `next.config.js`.

## Test Assets

The repository keeps browser smoke and visual checks in two places:

- `frontend/test_business_flows.js` for end-to-end business flow assertions and JSON results
- `tests/frontend_e2e.js` for a broader UI smoke pass from the repo root
- `tests/frontend_visual_check.js` and `tests/frontend_visual_check.py` for screenshot-based visual review

Default assumptions:

- Frontend URL defaults to `http://127.0.0.1:3000`
- No seeded UI account is required; the scripts self-register a fresh user on each run
- Visual outputs and JSON reports are written under `frontend/test-results/`

Example commands:

```bash
node frontend/test_business_flows.js
node tests/frontend_e2e.js
node tests/frontend_visual_check.js
python3 tests/frontend_visual_check.py
```
