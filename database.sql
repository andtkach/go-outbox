CREATE TABLE orders (
    id uuid PRIMARY KEY,
    product varchar(255) NOT NULL,
    quantity int NOT NULL
);

CREATE TABLE outbox (
    id uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    topic varchar(255) NOT NULL,
    message jsonb NOT NULL,
    state varchar(50) NOT NULL DEFAULT 'pending',
    retry_count int NOT NULL DEFAULT 0,
    last_error text,
    created_at timestamptz NOT NULL DEFAULT now(),
    processed_at timestamptz
);

-- Partial index: only covers pending rows, so it stays small as processed rows accumulate.
CREATE INDEX ON outbox (created_at) WHERE state = 'pending';

-- Makes it easy to monitor and replay failed (poison pill) messages.
CREATE INDEX ON outbox (created_at) WHERE state = 'failed';
