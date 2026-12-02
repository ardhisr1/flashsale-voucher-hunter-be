CREATE TABLE vouchers (
  id text PRIMARY KEY,
  campaign_id text NOT NULL,
  customer_id text NOT NULL,
  code_hash char(64) NOT NULL,
  protected_code bytea,
  expires_at timestamptz NOT NULL,
  state text NOT NULL DEFAULT 'ACTIVE' CHECK (state IN ('ACTIVE', 'REDEEMED')),
  claimed_at timestamptz NOT NULL,
  redeemed_at timestamptz,
  created_at timestamptz NOT NULL DEFAULT now(),
  updated_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT vouchers_campaign_id_fkey FOREIGN KEY (campaign_id) REFERENCES campaigns (id),
  CONSTRAINT vouchers_customer_id_fkey FOREIGN KEY (customer_id) REFERENCES users (id),
  CONSTRAINT vouchers_redeemed_state_check CHECK (
    (state = 'ACTIVE' AND redeemed_at IS NULL)
    OR (state = 'REDEEMED' AND redeemed_at IS NOT NULL)
  )
);

CREATE UNIQUE INDEX vouchers_code_hash_INDEX ON vouchers (code_hash);
CREATE INDEX vouchers_campaign_id_INDEX ON vouchers (campaign_id);
CREATE INDEX vouchers_customer_id_INDEX ON vouchers (customer_id);

CREATE TABLE redemptions (
  id text PRIMARY KEY,
  voucher_id text NOT NULL,
  staff_id text NOT NULL,
  outlet_id text NOT NULL,
  bill_amount_idr bigint NOT NULL CHECK (bill_amount_idr >= 0),
  redeemed_at timestamptz NOT NULL,
  created_at timestamptz NOT NULL DEFAULT now(),
  CONSTRAINT redemptions_voucher_id_fkey FOREIGN KEY (voucher_id) REFERENCES vouchers (id),
  CONSTRAINT redemptions_staff_id_fkey FOREIGN KEY (staff_id) REFERENCES users (id),
  CONSTRAINT redemptions_outlet_id_fkey FOREIGN KEY (outlet_id) REFERENCES outlets (id)
);

CREATE UNIQUE INDEX redemptions_voucher_id_INDEX ON redemptions (voucher_id);
CREATE INDEX redemptions_outlet_id_INDEX ON redemptions (outlet_id);
CREATE INDEX redemptions_staff_id_INDEX ON redemptions (staff_id);
