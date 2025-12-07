# Blockchain Zakat System

A decentralized zakat management system built with blockchain technology.

## Milestone 1: System Foundation, Auth & Wallet Infrastructure

### Goal
Establish core system, security, and user identity.

### Features

#### ✅ Completed
- Project setup and folder structure
- Backend setup with Go
- Frontend setup with Next.js 14
- Database abstraction layer (Firestore, Supabase, Neon, MongoDB Atlas)
- Cryptographic keypair generation
- Wallet ID generation and validation
- Secure private key encryption (AES-256-GCM)
- Basic API structure

#### 🔄 In Progress
- User authentication system (Email + OTP, Google OAuth)
- User profile management
- Database implementations
- Frontend UI components

## Project Structure

```
.
├── backend/          # Go backend service
│   ├── internal/     # Internal packages
│   │   ├── config/   # Configuration
│   │   ├── server/   # HTTP server
│   │   ├── handlers/ # Request handlers
│   │   ├── middleware/ # Middleware
│   │   ├── database/ # Database layer
│   │   ├── crypto/   # Cryptographic operations
│   │   └── otp/      # OTP management
│   └── main.go       # Entry point
│
└── frontend/         # Next.js frontend
    ├── app/          # Next.js app directory
    ├── components/   # React components
    └── lib/          # Utilities and API clients
```

## Getting Started

### Backend Setup

1. Navigate to backend directory:
   ```bash
   cd backend
   ```

2. Install Go dependencies:
   ```bash
   go mod download
   ```

3. Copy environment file:
   ```bash
   cp .env.example .env
   ```

4. Configure `.env` with your settings

5. Run the server:
   ```bash
   go run main.go
   ```

### Frontend Setup

1. Navigate to frontend directory:
   ```bash
   cd frontend
   ```

2. Install dependencies:
   ```bash
   npm install
   # or
   yarn install
   ```

3. Copy environment file:
   ```bash
   cp .env.example .env.local
   ```

4. Configure `.env.local` with your settings

5. Run the development server:
   ```bash
   npm run dev
   # or
   yarn dev
   ```

## Database Configuration

The backend supports multiple database providers:

- **Firestore**: Google Cloud Firestore
- **Supabase**: Supabase PostgreSQL
- **Neon**: Neon Serverless Postgres
- **MongoDB Atlas**: MongoDB cloud database

Configure using `DATABASE_TYPE` environment variable in backend `.env`.

## Security Features

- JWT-based authentication
- OTP verification via email
- AES-256-GCM encryption for private keys
- Ed25519 cryptographic keypairs
- SHA-256 hashing for Wallet ID generation
- Authentication and security logging

## API Endpoints

### Authentication
- `POST /api/auth/register` - User registration
- `POST /api/auth/login` - User login
- `POST /api/auth/verify-otp` - Verify OTP
- `POST /api/auth/resend-otp` - Resend OTP
- `GET /api/auth/google` - Google OAuth
- `GET /api/auth/google/callback` - Google OAuth callback

### Profile (Protected)
- `GET /api/profile` - Get user profile
- `PUT /api/profile` - Update user profile

### Wallet (Protected)
- `GET /api/wallet` - Get wallet information
- `POST /api/wallet/generate` - Generate new wallet

### Beneficiaries (Protected)
- `GET /api/beneficiaries` - Get beneficiary list
- `POST /api/beneficiaries` - Add beneficiary
- `DELETE /api/beneficiaries/:id` - Delete beneficiary

### Zakat (Protected)
- `GET /api/zakat` - Get zakat history
- `POST /api/zakat` - Record zakat transaction

## Next Steps

1. Implement database connections for chosen provider
2. Complete authentication handlers
3. Implement email service for OTP
4. Build frontend UI components
5. Add form validation
6. Implement Google OAuth
7. Add comprehensive error handling
8. Write unit tests
9. Set up CI/CD pipeline
10. Deploy to production

## License

[Your License Here]

