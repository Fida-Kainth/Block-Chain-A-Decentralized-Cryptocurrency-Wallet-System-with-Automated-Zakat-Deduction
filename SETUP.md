# Setup and Run Instructions

## Prerequisites

1. **Go 1.21 or later** - [Download here](https://golang.org/dl/)
2. **Node.js 18+ and npm** - [Download here](https://nodejs.org/)
3. **Database** (choose one):
   - Firestore
   - Supabase
   - Neon
   - MongoDB Atlas

## Backend Setup

1. Navigate to backend directory:
   ```powershell
   cd backend
   ```

2. Install Go dependencies:
   ```powershell
   go mod download
   ```

3. Create `.env` file in backend directory with:
   ```
   PORT=8080
   ENVIRONMENT=development
   DATABASE_TYPE=firestore
   DATABASE_URL=your_database_url
   JWT_SECRET=your-super-secret-jwt-key-change-in-production
   OTP_SECRET=your-otp-secret
   ENCRYPTION_KEY=your-encryption-key-32-chars-long!!
   BLOCKCHAIN_DIFFICULTY=5
   MINING_REWARD=10.0
   ZAKAT_POOL_WALLET_ID=your-zakat-pool-wallet-id
   ```

4. Run the backend server:
   ```powershell
   go run main.go
   ```

   The server will start on `http://localhost:8080`

## Frontend Setup

1. Navigate to frontend directory:
   ```powershell
   cd frontend
   ```

2. Install npm dependencies:
   ```powershell
   npm install
   ```

3. Create `.env.local` file in frontend directory with:
   ```
   NEXT_PUBLIC_API_URL=http://localhost:8080
   ```

4. Run the development server:
   ```powershell
   npm run dev
   ```

   The frontend will start on `http://localhost:3000`

## Running Both Servers

Open two terminal windows:

**Terminal 1 (Backend):**
```powershell
cd backend
go run main.go
```

**Terminal 2 (Frontend):**
```powershell
cd frontend
npm run dev
```

## Access the Application

- Frontend: http://localhost:3000
- Backend API: http://localhost:8080
- Health Check: http://localhost:8080/health

## First Steps

1. Open http://localhost:3000
2. Click "Register" to create an account
3. Enter your details and verify OTP
4. Generate a wallet from the Wallet page
5. Start using the system!

## Troubleshooting

### Go not found
- Install Go from https://golang.org/dl/
- Add Go to your PATH environment variable
- Restart your terminal

### Node.js not found
- Install Node.js from https://nodejs.org/
- Restart your terminal

### Database connection errors
- Make sure your database is running
- Check DATABASE_URL in .env file
- Verify database credentials

### Port already in use
- Change PORT in backend/.env
- Update NEXT_PUBLIC_API_URL in frontend/.env.local

