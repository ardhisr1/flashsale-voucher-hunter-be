CREATE TABLE idempotencies (
  id text PRIMARY KEY,
  actor_id text NOT NULL,
  operation text NOT NULL,
  key text NOT NULL,
  fingerprint text NOT NULL,
  status text NOT NULL DEFAULT 'IN_PROGRESS' CHECK (status IN ('IN_PROGRESS', 'COMPLETED')),
  response_status integer,
  response_body jsonb,
  resource_id text,
  expires_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT idempotencies_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES users (id)
);

CREATE UNIQUE INDEX idempotencies_actor_operation_key_INDEX
  ON idempotencies (actor_id, operation, key);

CREATE INDEX idempotencies_expires_at_INDEX ON idempotencies (expires_at);
