DELETE FROM redemptions WHERE id IN ('R-7001', 'R-7002');
DELETE FROM vouchers WHERE id IN ('V-5001', 'V-5002', 'V-5003', 'V-5004', 'V-5005');
DELETE FROM campaigns__outlets WHERE campaign_id IN ('C-1001', 'C-1002', 'C-1003', 'C-1004', 'C-1005');
DELETE FROM campaigns WHERE id IN ('C-1001', 'C-1002', 'C-1003', 'C-1004', 'C-1005');
DELETE FROM staff_memberships WHERE id IN ('SM-3001', 'SM-3002');
DELETE FROM outlets WHERE id LIKE 'O-0%';
DELETE FROM merchants WHERE id IN ('M-01', 'M-02', 'M-03', 'M-04', 'M-05');
DELETE FROM sessions WHERE token IN ('dev-session-rani', 'dev-session-dewi', 'dev-session-hendra');
DELETE FROM users WHERE id IN ('U-2001', 'U-2002', 'U-2003', 'U-2004', 'U-2005', 'U-3001', 'U-3002', 'U-9001');
