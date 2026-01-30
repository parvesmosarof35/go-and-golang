# Note App API Documentation

## Overview

A scalable REST API for note management with user authentication, JWT tokens, and MongoDB integration.

## Base URL

```
http://localhost:8080
```

## Authentication

The API uses JWT (JSON Web Tokens) for authentication. Include the token in the Authorization header:

```
Authorization: Bearer <your_jwt_token>
```

## Endpoints

### Authentication

#### Register User

**POST** `/auth/register`

Registers a new user and sends OTP verification email.

**Request Body:**

```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

**Response (201):**

```json
{
  "success": true,
  "data": {
    "_id": "64f8a1b2c3d4e5f6a7b8c9d0",
    "email": "user@example.com",
    "isVerified": false,
    "createdAt": "2024-01-15T10:30:00Z",
    "updatedAt": "2024-01-15T10:30:00Z"
  },
  "message": "User registered successfully"
}
```

#### Login User

**POST** `/auth/login`

Authenticates a user and returns JWT tokens.

**Request Body:**

```json
{
  "email": "user@example.com",
  "password": "password123"
}
```

**Response (200):**

```json
{
  "success": true,
  "data": {
    "accessToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "refreshToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "user": {
      "_id": "64f8a1b2c3d4e5f6a7b8c9d0",
      "email": "user@example.com",
      "isVerified": true,
      "createdAt": "2024-01-15T10:30:00Z",
      "updatedAt": "2024-01-15T10:30:00Z"
    },
    "expiresIn": 864000
  },
  "message": "Login successful"
}
```

#### Verify Email

**POST** `/auth/verify`

Verifies user email with OTP.

**Request Body:**

```json
{
  "email": "user@example.com",
  "otp": "123456"
}
```

**Response (200):**

```json
{
  "success": true,
  "data": null,
  "message": "Email verified successfully"
}
```

#### Refresh Token

**POST** `/auth/refresh`

Refreshes JWT access token using refresh token.

**Request Headers:**

```
Authorization: Bearer <refresh_token>
```

**Response (200):**

```json
{
  "success": true,
  "data": {
    "accessToken": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
    "expiresIn": 864000
  },
  "message": "Token refreshed successfully"
}
```

### Notes

#### Get All Notes

**GET** `/notes`

Retrieves all notes (public access).

**Response (200):**

```json
{
  "success": true,
  "data": [
    {
      "_id": "64f8a1b2c3d4e5f6a7b8c9d1",
      "title": "My First Note",
      "content": "This is my note content",
      "userId": "64f8a1b2c3d4e5f6a7b8c9d0",
      "createdAt": "2024-01-15T10:30:00Z",
      "updatedAt": "2024-01-15T10:30:00Z"
    }
  ],
  "message": "Notes retrieved successfully"
}
```

#### Get Specific Note

**GET** `/notes/{id}`

Retrieves a specific note by ID (public access).

**Path Parameters:**

- `id` (string): Note ID

**Response (200):**

```json
{
  "success": true,
  "data": {
    "_id": "64f8a1b2c3d4e5f6a7b8c9d1",
    "title": "My First Note",
    "content": "This is my note content",
    "userId": "64f8a1b2c3d4e5f6a7b8c9d0",
    "createdAt": "2024-01-15T10:30:00Z",
    "updatedAt": "2024-01-15T10:30:00Z"
  },
  "message": "Note retrieved successfully"
}
```

#### Create Note

**POST** `/notes/create`

Creates a new note (requires authentication).

**Request Headers:**

```
Authorization: Bearer <access_token>
```

**Request Body:**

```json
{
  "title": "My New Note",
  "content": "This is the content of my new note"
}
```

**Response (201):**

```json
{
  "success": true,
  "data": {
    "_id": "64f8a1b2c3d4e5f6a7b8c9d2",
    "title": "My New Note",
    "content": "This is the content of my new note",
    "userId": "64f8a1b2c3d4e5f6a7b8c9d0",
    "createdAt": "2024-01-15T10:35:00Z",
    "updatedAt": "2024-01-15T10:35:00Z"
  },
  "message": "Note created successfully"
}
```

#### Update Note

**PUT** `/notes/{id}`

Updates a specific note (requires authentication and ownership).

**Request Headers:**

```
Authorization: Bearer <access_token>
```

**Path Parameters:**

- `id` (string): Note ID

**Request Body:**

```json
{
  "title": "Updated Note Title",
  "content": "Updated note content"
}
```

**Response (200):**

```json
{
  "success": true,
  "data": {
    "_id": "64f8a1b2c3d4e5f6a7b8c9d1",
    "title": "Updated Note Title",
    "content": "Updated note content",
    "userId": "64f8a1b2c3d4e5f6a7b8c9d0",
    "createdAt": "2024-01-15T10:30:00Z",
    "updatedAt": "2024-01-15T10:40:00Z"
  },
  "message": "Note updated successfully"
}
```

#### Delete Note

**DELETE** `/notes/{id}`

Deletes a specific note (requires authentication and ownership).

**Request Headers:**

```
Authorization: Bearer <access_token>
```

**Path Parameters:**

- `id` (string): Note ID

**Response (200):**

```json
{
  "success": true,
  "data": null,
  "message": "Note deleted successfully"
}
```

### User Profile

#### Get User Profile

**GET** `/user/profile`

Retrieves the authenticated user's complete profile (requires authentication).

**Request Headers:**

```
Authorization: Bearer <access_token>
```

**Response (200):**

```json
{
  "success": true,
  "data": {
    "_id": "64f8a1b2c3d4e5f6a7b8c9d0",
    "email": "user@example.com",
    "isVerified": true,
    "avatarUrl": "https://res.cloudinary.com/demo/image/upload/avatars/user_64f8a1b2c3d4e5f6a7b8c9d0_avatar.jpg",
    "createdAt": "2024-01-15T10:30:00Z",
    "updatedAt": "2024-01-15T10:30:00Z"
  },
  "message": "Profile retrieved successfully"
}
```

#### Upload Avatar

**POST** `/user/upload-avatar`

Uploads user avatar image (requires authentication).

**Request Headers:**

```
Authorization: Bearer <access_token>
Content-Type: multipart/form-data
```

**Request Body:**

- `avatar` (file): Image file (max 10MB)

**Response (200):**

```json
{
  "success": true,
  "data": {
    "avatarUrl": "https://res.cloudinary.com/demo/image/upload/avatars/user_64f8a1b2c3d4e5f6a7b8c9d0_avatar.jpg",
    "message": "Avatar uploaded successfully"
  },
  "message": "Avatar uploaded successfully"
}
```

**Error Responses:**

- `400` - Invalid file type or size
- `401` - Unauthorized
- `500` - Upload failed

**File Requirements:**

- **Format**: JPG, JPEG, PNG, GIF, WebP
- **Size**: Maximum 10MB
- **Field Name**: `avatar`

## Error Responses

All endpoints return consistent error responses:

```json
{
  "success": false,
  "error": "Error message description"
}
```

### Common HTTP Status Codes

- `200` - OK: Request successful
- `201` - Created: Resource created successfully
- `400` - Bad Request: Invalid request data
- `401` - Unauthorized: Authentication required or invalid
- `403` - Forbidden: Access denied to resource
- `404` - Not Found: Resource not found
- `409` - Conflict: Resource already exists
- `500` - Internal Server Error: Server error

## Security Features

- **JWT Authentication**: Secure token-based authentication
- **Password Hashing**: Bcrypt with configurable salt rounds
- **Email Verification**: OTP-based email verification
- **Rate Limiting**: Protection against brute force attacks
- **CORS**: Cross-origin resource sharing configuration
- **Input Validation**: Request data validation and sanitization

## Environment Variables

Required environment variables:

```bash
# Server
PORT=8080

# Database
DBURL=mongodb+srv://username:password@cluster.mongodb.net/dbname

# JWT Security
JWT_ACCESS_SECRET=your_access_secret_key
JWT_REFRESH_SECRET=your_refresh_secret_key
EXPIRES_IN=10d
REFRESH_EXPIRES_IN=30d
BCRYPT_SALT_ROUNDS=12

# Email (Optional)
NODEMAILER_EMAIL=your_email@gmail.com
NODEMAILER_PASSWORD=your_app_password
```

## Usage Examples

### Register and Login Flow

1. **Register User:**

```bash
curl -X POST http://localhost:8080/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email": "user@example.com", "password": "password123"}'
```

2. **Login User:**

```bash
curl -X POST http://localhost:8080/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email": "user@example.com", "password": "password123"}'
```

3. **Create Note (with token):**

```bash
curl -X POST http://localhost:8080/notes/create \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..." \
  -d '{"title": "My Note", "content": "Note content"}'
```

## Rate Limiting

API endpoints are rate-limited to prevent abuse:

- Authentication endpoints: 5 requests per minute
- Note endpoints: 100 requests per minute
- User endpoints: 50 requests per minute

## Data Models

### User Model

```json
{
  "_id": "objectid",
  "email": "string",
  "isVerified": "boolean",
  "avatarUrl": "string",
  "createdAt": "datetime",
  "updatedAt": "datetime"
}
```

### Note Model

```json
{
  "_id": "objectid",
  "title": "string",
  "content": "string",
  "userId": "objectid",
  "createdAt": "datetime",
  "updatedAt": "datetime"
}
```

## Support

For API support and questions, please refer to the project documentation or create an issue in the repository.
