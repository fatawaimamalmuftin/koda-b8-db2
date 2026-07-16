# ERD E-Wallet
```mermaid
erDiagram

    ROLES {
        INT id PK
        VARCHAR name
        TIMESTAMP created_at
        TIMESTAMP updated_at
    }

    USERS {
        INT id PK
        VARCHAR full_name
        VARCHAR username
        VARCHAR password_hash
        BOOLEAN is_active
        TIMESTAMP created_at
        TIMESTAMP updated_at

        INT role_id FK
    }

    WALLETS {
        INT id PK
        DECIMAL balance
        TIMESTAMP created_at
        TIMESTAMP updated_at

        INT user_id FK
    }

    TRANSACTION_TYPES {
        INT id PK
        VARCHAR name
        TIMESTAMP created_at
    }

    TRANSACTIONS {
        INT id PK
        DECIMAL amount
        VARCHAR description
        TIMESTAMP created_at

        INT sender_wallet_id FK
        INT receiver_wallet_id FK
        INT transaction_type_id FK
    }

    PASSWORD_RESETS {
        INT id PK
        VARCHAR token
        BOOLEAN used
        TIMESTAMP expired_at
        TIMESTAMP created_at

        INT user_id FK
    }

    SESSIONS {
        INT id PK
        VARCHAR token
        TIMESTAMP expired_at
        TIMESTAMP created_at

        INT user_id FK
    }

    AUDIT_LOGS {
        INT id PK
        VARCHAR action
        TEXT description
        TIMESTAMP created_at
        
        INT user_id FK
    }

    ROLES ||--o{ USERS : memiliki

    USERS ||--|| WALLETS : memiliki

    USERS ||--o{ PASSWORD_RESETS : permintaan

    USERS ||--o{ SESSIONS : login

    USERS ||--o{ AUDIT_LOGS : melakukan

    TRANSACTION_TYPES ||--o{ TRANSACTIONS : type

    WALLETS ||--o{ TRANSACTIONS : pengirim

    WALLETS ||--o{ TRANSACTIONS : penerima
```