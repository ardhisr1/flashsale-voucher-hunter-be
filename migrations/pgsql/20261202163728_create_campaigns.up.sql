CREATE TABLE campaigns (
  id text PRIMARY KEY,
  merchant_id text NOT NULL,
  title text NOT NULL,
  benefit_kind text NOT NULL CHECK (benefit_kind IN ('PERCENTAGE', 'FIXED_AMOUNT', 'BUY_ONE_GET_ONE')),
  benefit_label text NOT NULL,
  benefit_value integer,
  benefit_conditions text NOT NULL,
  min_transaction_idr bigint NOT NULL CHECK (min_transaction_idr >= 0),
  allocation integer NOT NULL CHECK (allocation > 0),
  issued_count integer NOT NULL DEFAULT 0 CHECK (issued_count >= 0),
  starts_at timestamptz NOT NULL,
  ends_at timestamptz NOT NULL,
  expires_at timestamptz NOT NULL,
  publication_status text NOT NULL DEFAULT 'DRAFT' CHECK (publication_status IN ('DRAFT', 'PUBLISHED')),
  claim_limit_per_customer integer,
  terms text[] NOT NULL DEFAULT '{}',
  version integer NOT NULL DEFAULT 1,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT campaigns_merchant_id_fkey FOREIGN KEY (merchant_id) REFERENCES merchants (id),
  CONSTRAINT campaigns_issued_count_allocation_check CHECK (issued_count <= allocation)
);

CREATE INDEX campaigns_merchant_id_INDEX ON campaigns (merchant_id);

CREATE TABLE campaigns__outlets (
  campaign_id text NOT NULL,
  outlet_id text NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  PRIMARY KEY (campaign_id, outlet_id),
  CONSTRAINT campaigns__outlets_campaign_id_fkey FOREIGN KEY (campaign_id) REFERENCES campaigns (id),
  CONSTRAINT campaigns__outlets_outlet_id_fkey FOREIGN KEY (outlet_id) REFERENCES outlets (id)
);

CREATE INDEX campaigns__outlets_outlet_id_INDEX ON campaigns__outlets (outlet_id);
