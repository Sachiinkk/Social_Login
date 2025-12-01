# Google OAuth Login (Go + Echo) — Documentation

# 1.Purpose 

 -->Let users login using their Google account (no password required)
 -->Fetches user details: email, name, picture, google_id
 -->Saves or updates user info in PostgreSQL (Upsert)
 -->Generates a secure JWT token
 -->Stores the JWT inside a session cookie
 -->Protects routes using JWT middleware
 --> Returns currently logged-in user




 -----> Routes <------

     1. GET /auth/google/login
     2. GET /auth/google/callback
    3.  GET /me
    main.go → Start server

    .env ->Environment varibales

    config/ →  Database

    utils/ → OAuth + JWT helper functions

    controller/ → Login + Callback + User actions

    middleware/ → JWT validation

    repository/ → DB queries

    model/ → Structs

    router/ → All routes    

# Code Flow
Application Startup
    |
    ▼
Load .env variables
    |
    ▼
Connect PostgreSQL
    |
    ▼
Initialize OAuth config
    |
    ▼
Setup Echo middlewares
    |
    ▼
Register routes
    |
    ▼
Start server

# 2.Exection

                User clicks Login 
│ Client App │ ─────────────────────────> │ /auth/google │
                                                |
                                                ▼
                                    Redirect to Google Login
                                                │
                                                ▼
                                    User grants Google permissions
                                                │
                                                ▼
                            Google redirects back to /auth/google/callback
                                                │
                                                ▼
                                    Exchange code → Access Token + ID Token
                                                │
                                                ▼
                                    Verify ID Token + extract user data
                                                │
                                                ▼
                                    Save/Update user in PostgreSQL (Upsert)
                                                │
                                                ▼
                                    Generate JWT and set as session cookie
                                                │
                                                ▼
                                    Return { message: "login success" }



