-- +goose Up
BEGIN;

INSERT INTO parking_lots (id, name, address, city, capacity) VALUES
  (1, 'Central Plaza', '10 Main St', 'Metroville', 120),
  (2, 'North Garage', '58 North Ave', 'Metroville', 80),
  (3, 'Airport Long Stay', '1 Skyway', 'Metroville', 300);

INSERT INTO parking_spots (id, lot_id, label, status, level) VALUES
  (1, 1, 'A-001', 'available', 'L1'),
  (2, 1, 'A-002', 'available', 'L1'),
  (3, 1, 'A-003', 'available', 'L1'),
  (4, 1, 'B-001', 'available', 'L2'),
  (5, 2, 'N-001', 'available', 'L1'),
  (6, 2, 'N-002', 'available', 'L1'),
  (7, 2, 'N-003', 'available', 'L1'),
  (8, 2, 'N-004', 'available', 'L2'),
  (9, 3, 'C-001', 'available', 'L1'),
  (10, 3, 'C-002', 'available', 'L1'),
  (11, 3, 'C-003', 'available', 'L2'),
  (12, 3, 'C-004', 'available', 'L2');

SELECT setval(pg_get_serial_sequence('parking_lots', 'id'), (SELECT MAX(id) FROM parking_lots));
SELECT setval(pg_get_serial_sequence('parking_spots', 'id'), (SELECT MAX(id) FROM parking_spots));

COMMIT;

-- +goose Down
BEGIN;
DELETE FROM parking_spots;
DELETE FROM parking_lots;
COMMIT;
