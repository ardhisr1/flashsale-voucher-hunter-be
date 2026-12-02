-- Sample data from "Flash Voucher Hunter Participant Brief 1.pdf" (Chapter 3.2).
-- Demo-ready time windows relative to migration time.
-- Code hashes use the documented dev HMAC key below; it must match the app's
-- VOUCHER_CODE_HMAC_KEY default (see README). Normalization before hashing:
-- TrimSpace + ToUpper (codes below are already normalized).

CREATE EXTENSION IF NOT EXISTS pgcrypto;

INSERT INTO users (id, name, email, role) VALUES
  ('U-2001', 'Rani Wulandari', 'rani.w@example.com', 'CUSTOMER'),
  ('U-2002', 'Bagas Pratama', 'bagas.p@example.com', 'CUSTOMER'),
  ('U-2003', 'Mei Lin', 'mei.lin@example.com', 'CUSTOMER'),
  ('U-2004', 'Andi Saputra', 'andi.s@example.com', 'CUSTOMER'),
  ('U-2005', 'Sari Dewi', 'sari.d@example.com', 'CUSTOMER'),
  ('U-3001', 'Dewi Wahyuni', 'dewi@pizzapalazzo.example', 'CASHIER'),
  ('U-3002', 'Hendra Gunawan', 'hendra@pizzapalazzo.example', 'MERCHANT_MANAGER'),
  ('U-9001', 'Platform Admin', 'admin@flashvoucherhunter.example', 'OPERATOR');

INSERT INTO sessions (token, user_id, expires_at) VALUES
  ('dev-session-rani', 'U-2001', now() + interval '30 days'),
  ('dev-session-dewi', 'U-3001', now() + interval '30 days'),
  ('dev-session-hendra', 'U-3002', now() + interval '30 days');

INSERT INTO merchants (id, name, category) VALUES
  ('M-01', 'Pizza Palazzo', 'FOOD_BEVERAGE'),
  ('M-02', 'Kopi Senja', 'FOOD_BEVERAGE'),
  ('M-03', 'Sushi Hanabi', 'FOOD_BEVERAGE'),
  ('M-04', 'Urban Stride', 'RETAIL_FOOTWEAR'),
  ('M-05', 'Glow Lab', 'LIFESTYLE_BEAUTY');

INSERT INTO outlets (id, merchant_id, name) VALUES
  ('O-0101', 'M-01', 'Senayan City'),
  ('O-0102', 'M-01', 'Grand Indonesia'),
  ('O-0103', 'M-01', 'Kota Kasablanka'),
  ('O-0104', 'M-01', 'PIK Avenue'),
  ('O-0201', 'M-02', 'Blok M'),
  ('O-0202', 'M-02', 'Sudirman'),
  ('O-0203', 'M-02', 'Kemang'),
  ('O-0204', 'M-02', 'Tebet'),
  ('O-0301', 'M-03', 'Plaza Indonesia'),
  ('O-0302', 'M-03', 'Pondok Indah Mall'),
  ('O-0401', 'M-04', 'Central Park'),
  ('O-0402', 'M-04', 'Gandaria City'),
  ('O-0403', 'M-04', 'Kelapa Gading'),
  ('O-0501', 'M-05', 'Senayan City'),
  ('O-0502', 'M-05', 'Mall Taman Anggrek');

INSERT INTO staff_memberships (id, user_id, merchant_id, outlet_id) VALUES
  ('SM-3001', 'U-3001', 'M-01', 'O-0101'),
  ('SM-3002', 'U-3002', 'M-01', NULL);

-- Campaign states at seed time: C-1001/C-1002 LIVE, C-1003/C-1004 UPCOMING, C-1005 ENDED.
INSERT INTO campaigns (
  id, merchant_id, title,
  benefit_kind, benefit_label, benefit_value, benefit_conditions,
  min_transaction_idr, allocation, issued_count,
  starts_at, ends_at, expires_at,
  publication_status, claim_limit_per_customer, terms, version
) VALUES
  (
    'C-1001', 'M-01', 'Lunch Rush – Pizza 50%',
    'PERCENTAGE', '50% off', 50, 'Dine-in pizza orders only.',
    100000, 100, 4,
    now() - interval '45 minutes',
    now() + interval '13 minutes',
    (date_trunc('day', now() AT TIME ZONE 'Asia/Jakarta') + interval '23 hours 59 minutes') AT TIME ZONE 'Asia/Jakarta',
    'PUBLISHED', 1,
    ARRAY['Valid for dine-in pizza at participating outlets.', 'Show voucher before payment.'],
    1
  ),
  (
    'C-1002', 'M-02', 'Afternoon Latte – Buy 1 Get 1',
    'BUY_ONE_GET_ONE', 'Buy 1 Get 1', NULL, 'Any handcrafted latte at participating outlets.',
    45000, 500, 1,
    now() - interval '30 minutes',
    now() + interval '4 hours 30 minutes',
    (date_trunc('day', now() AT TIME ZONE 'Asia/Jakarta') + interval '23 hours 59 minutes') AT TIME ZONE 'Asia/Jakarta',
    'PUBLISHED', 1,
    ARRAY['Redeem at any Kopi Senja outlet.', 'One voucher per bill.'],
    1
  ),
  (
    'C-1003', 'M-03', 'Omakase Set – 30% Off',
    'PERCENTAGE', '30% off', 30, 'Omakase set menu only.',
    250000, 80, 0,
    now() + interval '6 hours',
    now() + interval '6 hours 30 minutes',
    (date_trunc('day', now() AT TIME ZONE 'Asia/Jakarta') + interval '23 hours 59 minutes') AT TIME ZONE 'Asia/Jakarta',
    'PUBLISHED', 1,
    ARRAY['Valid at Sushi Hanabi outlets.', 'Not valid with other promotions.'],
    1
  ),
  (
    'C-1004', 'M-04', 'Weekend Drop – IDR 150K Off',
    'FIXED_AMOUNT', 'IDR 150K off', 150000, 'Footwear items only.',
    899000, 60, 0,
    (date_trunc('day', now() AT TIME ZONE 'Asia/Jakarta')
      + (((6 - EXTRACT(DOW FROM now() AT TIME ZONE 'Asia/Jakarta')::int + 7) % 7) * interval '1 day')
      + interval '10 hours') AT TIME ZONE 'Asia/Jakarta',
    (date_trunc('day', now() AT TIME ZONE 'Asia/Jakarta')
      + (((6 - EXTRACT(DOW FROM now() AT TIME ZONE 'Asia/Jakarta')::int + 7) % 7) * interval '1 day')
      + interval '10 hours 30 minutes') AT TIME ZONE 'Asia/Jakarta',
    (date_trunc('day', now() AT TIME ZONE 'Asia/Jakarta')
      + (((6 - EXTRACT(DOW FROM now() AT TIME ZONE 'Asia/Jakarta')::int + 7) % 7) * interval '1 day')
      + interval '23 hours 59 minutes') AT TIME ZONE 'Asia/Jakarta',
    'PUBLISHED', 1,
    ARRAY['Valid at Urban Stride outlets.', 'Weekend campaign only.'],
    1
  ),
  (
    'C-1005', 'M-05', 'Skincare Hour – 40% Off',
    'PERCENTAGE', '40% off', 40, 'Skincare products only.',
    200000, 150, 0,
    now() - interval '3 hours',
    now() - interval '2 hours',
    (date_trunc('day', now() AT TIME ZONE 'Asia/Jakarta') + interval '23 hours 59 minutes') AT TIME ZONE 'Asia/Jakarta',
    'PUBLISHED', 1,
    ARRAY['Valid at Glow Lab outlets.', 'Skincare items only.'],
    1
  );

-- Assumption: every seeded outlet of a merchant participates in its campaigns.
INSERT INTO campaigns__outlets (campaign_id, outlet_id)
SELECT c.id, o.id
FROM campaigns c
JOIN merchants m ON m.id = c.merchant_id
JOIN outlets o ON o.merchant_id = m.id
WHERE c.id IN ('C-1001', 'C-1002', 'C-1003', 'C-1004', 'C-1005');

-- Voucher codes per the brief; EXPIRED is computed from expires_at (V-5005 is expired).
INSERT INTO vouchers (id, campaign_id, customer_id, code_hash, expires_at, state, claimed_at, redeemed_at) VALUES
  (
    'V-5001', 'C-1001', 'U-2001',
    encode(hmac('PZ-LR50-8F3K-2Q9X', 'dev-flash-voucher-hmac-key', 'sha256'), 'hex'),
    (date_trunc('day', now() AT TIME ZONE 'Asia/Jakarta') + interval '23 hours 59 minutes') AT TIME ZONE 'Asia/Jakarta',
    'ACTIVE', now() - interval '40 minutes', NULL
  ),
  (
    'V-5002', 'C-1001', 'U-2002',
    encode(hmac('PZ-LR50-7M1D-4B6N', 'dev-flash-voucher-hmac-key', 'sha256'), 'hex'),
    (date_trunc('day', now() AT TIME ZONE 'Asia/Jakarta') + interval '23 hours 59 minutes') AT TIME ZONE 'Asia/Jakarta',
    'REDEEMED', now() - interval '38 minutes', now() - interval '30 minutes'
  ),
  (
    'V-5003', 'C-1001', 'U-2003',
    encode(hmac('PZ-LR50-4T8C-1H5V', 'dev-flash-voucher-hmac-key', 'sha256'), 'hex'),
    (date_trunc('day', now() AT TIME ZONE 'Asia/Jakarta') + interval '23 hours 59 minutes') AT TIME ZONE 'Asia/Jakarta',
    'REDEEMED', now() - interval '36 minutes', now() - interval '20 minutes'
  ),
  (
    'V-5004', 'C-1002', 'U-2001',
    encode(hmac('KS-LAT1-3Z7P-9R2W', 'dev-flash-voucher-hmac-key', 'sha256'), 'hex'),
    (date_trunc('day', now() AT TIME ZONE 'Asia/Jakarta') + interval '23 hours 59 minutes') AT TIME ZONE 'Asia/Jakarta',
    'ACTIVE', now() - interval '25 minutes', NULL
  ),
  (
    'V-5005', 'C-1001', 'U-2004',
    encode(hmac('PZ-LR50-9A5H-6Q3L', 'dev-flash-voucher-hmac-key', 'sha256'), 'hex'),
    (date_trunc('day', (now() - interval '1 day') AT TIME ZONE 'Asia/Jakarta') + interval '23 hours 59 minutes') AT TIME ZONE 'Asia/Jakarta',
    'ACTIVE', now() - interval '1 day', NULL
  );

INSERT INTO redemptions (id, voucher_id, staff_id, outlet_id, bill_amount_idr, redeemed_at) VALUES
  ('R-7001', 'V-5002', 'U-3001', 'O-0101', 215500, now() - interval '30 minutes'),
  ('R-7002', 'V-5003', 'U-3001', 'O-0101', 142000, now() - interval '20 minutes');
