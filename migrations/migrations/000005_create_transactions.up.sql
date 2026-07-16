CREATE TABLE transactions(
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,

    reference_number VARCHAR(50) NOT NULL UNIQUE,

    sender_wallet_id BIGINT,

    receiver_wallet_id BIGINT,

    transaction_type_id BIGINT NOT NULL,

    amount NUMERIC(18,2)
        NOT NULL
        CHECK(amount > 0),

    status VARCHAR(20)
        NOT NULL
        DEFAULT 'SUCCESS',

    description TEXT,

    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

    CONSTRAINT fk_sender_wallet FOREIGN KEY(sender_wallet_id) REFERENCES wallets(id),

    CONSTRAINT fk_receiver_wallet FOREIGN KEY(receiver_wallet_id) REFERENCES wallets(id),

    CONSTRAINT fk_transaction_type FOREIGN KEY(transaction_type_id) REFERENCES transaction_types(id)
);