CREATE TABLE merchants (
  id text PRIMARY KEY,
  name text NOT NULL,
  category text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE outlets (
  id text PRIMARY KEY,
  merchant_id text NOT NULL,
  name text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT outlets_merchant_id_fkey FOREIGN KEY (merchant_id) REFERENCES merchants (id)
);

CREATE INDEX outlets_merchant_id_INDEX ON outlets (merchant_id);

CREATE TABLE staff_memberships (
  id text PRIMARY KEY,
  user_id text NOT NULL,
  merchant_id text NOT NULL,
  outlet_id text,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT staff_memberships_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id),
  CONSTRAINT staff_memberships_merchant_id_fkey FOREIGN KEY (merchant_id) REFERENCES merchants (id),
  CONSTRAINT staff_memberships_outlet_id_fkey FOREIGN KEY (outlet_id) REFERENCES outlets (id)
);

CREATE UNIQUE INDEX staff_memberships_user_merchant_outlet_INDEX
  ON staff_memberships (user_id, merchant_id, outlet_id) NULLS NOT DISTINCT;

CREATE INDEX staff_memberships_merchant_id_INDEX ON staff_memberships (merchant_id);
CREATE INDEX staff_memberships_outlet_id_INDEX ON staff_memberships (outlet_id);
