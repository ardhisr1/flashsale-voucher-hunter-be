CREATE TABLE activities (
  id text PRIMARY KEY,
  actor_id text NOT NULL,
  merchant_id text,
  outlet_id text,
  action text NOT NULL,
  resource_id text,
  result_code text NOT NULL,
  request_id text NOT NULL,
  occurred_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT activities_actor_id_fkey FOREIGN KEY (actor_id) REFERENCES users (id),
  CONSTRAINT activities_merchant_id_fkey FOREIGN KEY (merchant_id) REFERENCES merchants (id),
  CONSTRAINT activities_outlet_id_fkey FOREIGN KEY (outlet_id) REFERENCES outlets (id)
);

CREATE INDEX activities_actor_id_INDEX ON activities (actor_id);
CREATE INDEX activities_merchant_id_INDEX ON activities (merchant_id);
CREATE INDEX activities_occurred_at_INDEX ON activities (occurred_at);
