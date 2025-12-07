# Blockchain Zakat System - Backend

Backend service for the Blockchain Zakat System built with Go.

## Milestone 1 Features

- ✅ Project setup and structure
- ✅ Server configuration
- ✅ Database abstraction layer (Firestore, Supabase, Neon, MongoDB Atlas)
- 🔄 User authentication system (Email + OTP, Google OAuth)
- 🔄 User profile management
- 🔄 Cryptographic keypair generation
- 🔄 Wallet ID generation and validation
- 🔄 Secure private key encryption (AES-256-GCM)
- 🔄 Authentication & security logs

## Project Structure

```
backend/
├── internal/
│   ├── config/          # Configuration management
│   ├── server/          # HTTP server setup
│   ├── handlers/        # Request handlers
│   ├── middleware/      # HTTP middleware
│   ├── database/        # Database abstraction layer
│   ├── crypto/          # Cryptographic operations
│   └── otp/             # OTP generation and validation
├── main.go              # Application entry point
├── go.mod               # Go dependencies
└── .env.example         # Environment variables template
```

## Setup

1. Install Go 1.21 or later
2. Copy `.env.example` to `.env` and fill in your configuration
3. Install dependencies:
   ```bash
   go mod download
   ```
4. Run the server:
   ```bash
   go run main.go
   ```

## Environment Variables

See `.env.example` for required environment variables.

## API Endpoints

### Authentication
- `POST /api/auth/register` - User registration
- `POST /api/auth/login` - User login
- `POST /api/auth/verify-otp` - Verify OTP
- `POST /api/auth/resend-otp` - Resend OTP
- `GET /api/auth/google` - Google OAuth initiation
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

## Database Support

The backend supports multiple database providers:
- Firestore
- Supabase
- Neon
- MongoDB Atlas

Configure using `DATABASE_TYPE` environment variable.

