# Blockchain Zakat System - Frontend

Frontend application for the Blockchain Zakat System built with Next.js 14 and TypeScript.

## Milestone 1 Features

- ✅ Project setup with Next.js 14
- ✅ TypeScript configuration
- ✅ Tailwind CSS setup
- 🔄 Authentication UI (Login, Register, OTP verification)
- 🔄 Profile management UI
- 🔄 Wallet management UI
- 🔄 Beneficiary management UI
- 🔄 Zakat tracking UI

## Project Structure

```
frontend/
├── app/                 # Next.js app directory
│   ├── layout.tsx      # Root layout
│   ├── page.tsx        # Home page
│   └── globals.css     # Global styles
├── components/         # React components
│   └── auth/          # Authentication components
├── lib/               # Utilities and API clients
│   └── api/           # API client functions
├── package.json       # Dependencies
└── tsconfig.json      # TypeScript configuration
```

## Setup

1. Install Node.js 18+ and npm/yarn
2. Install dependencies:
   ```bash
   npm install
   # or
   yarn install
   ```
3. Copy `.env.example` to `.env.local` and configure:
   ```bash
   cp .env.example .env.local
   ```
4. Run the development server:
   ```bash
   npm run dev
   # or
   yarn dev
   ```
5. Open [http://localhost:3000](http://localhost:3000)

## Environment Variables

- `NEXT_PUBLIC_API_URL` - Backend API URL (default: http://localhost:8080)
- `NEXT_PUBLIC_GOOGLE_CLIENT_ID` - Google OAuth Client ID (optional)

## Features

### Authentication
- Email + OTP verification
- Google OAuth (optional)
- Protected routes

### User Profile
- View and update profile
- CNIC management
- Email re-verification on change

### Wallet
- Generate wallet
- View wallet ID and public key
- Secure key management

### Beneficiaries
- Add beneficiaries
- View beneficiary list
- Remove beneficiaries

### Zakat Tracking
- Record zakat transactions
- View zakat history
- Track beneficiaries

## Tech Stack

- **Framework**: Next.js 14 (App Router)
- **Language**: TypeScript
- **Styling**: Tailwind CSS
- **Forms**: React Hook Form + Zod
- **HTTP Client**: Axios

