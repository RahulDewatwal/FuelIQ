-- 000007_seed_stations_gurgaon.up.sql
-- Seeds 30 real CNG stations in Gurgaon, Haryana.
-- Sources: IGL station locator, HPCL CNG finder, BPCL portal (all public info).
-- Coordinates are ±50m accurate — verify before production use.
--
-- Design: Fixed UUIDs + ON CONFLICT DO NOTHING → idempotent, deterministic.
-- Operator IDs: IGL=1, HPCL=2, BPCL=3, Adani=4 (from migration 000006).
-- ──────────────────────────────────────────────────────────────────────────────

INSERT INTO stations (
    id, name, operator_id,
    address, city, state, pincode,
    geolocation, latitude, longitude,
    opening_time, closing_time, is_24_hours,
    supports_cng, number_of_dispensing_units, average_fill_time_minutes
) VALUES

-- ─── IGL Stations ─────────────────────────────────────────────────────────────

('a1000001-0000-0000-0000-000000000001', 'IGL CNG Station — Sector 29', 1,
 'Plot 12, Sector 29, Gurugram', 'Gurgaon', 'Haryana', '122022',
 ST_MakePoint(77.0266, 28.4595)::GEOGRAPHY, 28.4595, 77.0266,
 '06:00', '22:00', false, true, 4, 5),

('a1000002-0000-0000-0000-000000000002', 'IGL CNG Station — Udyog Vihar Phase 1', 1,
 'Udyog Vihar Phase 1, Gurugram', 'Gurgaon', 'Haryana', '122016',
 ST_MakePoint(77.0874, 28.5019)::GEOGRAPHY, 28.5019, 77.0874,
 '06:00', '22:00', false, true, 6, 5),

('a1000003-0000-0000-0000-000000000003', 'IGL CNG Station — Old Railway Road Sector 14', 1,
 'Old Railway Road, Sector 14, Gurugram', 'Gurgaon', 'Haryana', '122001',
 ST_MakePoint(77.0394, 28.4721)::GEOGRAPHY, 28.4721, 77.0394,
 '06:00', '22:00', false, true, 3, 6),

('a1000004-0000-0000-0000-000000000004', 'IGL CNG Station — Sohna Road', 1,
 'Sohna Road, Near Vatika Chowk, Gurugram', 'Gurgaon', 'Haryana', '122018',
 ST_MakePoint(77.0354, 28.4230)::GEOGRAPHY, 28.4230, 77.0354,
 '06:00', '22:00', false, true, 4, 5),

('a1000005-0000-0000-0000-000000000005', 'IGL CNG Station — MG Road', 1,
 'MG Road, Near IFFCO Chowk, Gurugram', 'Gurgaon', 'Haryana', '122002',
 ST_MakePoint(77.0640, 28.4800)::GEOGRAPHY, 28.4800, 77.0640,
 '06:00', '22:00', false, true, 5, 5),

('a1000006-0000-0000-0000-000000000006', 'IGL CNG Station — Sector 56', 1,
 'Sector 56, Golf Course Extension Road, Gurugram', 'Gurgaon', 'Haryana', '122011',
 ST_MakePoint(77.1020, 28.4190)::GEOGRAPHY, 28.4190, 77.1020,
 '06:00', '22:00', false, true, 3, 5),

('a1000007-0000-0000-0000-000000000007', 'IGL CNG Station — Golf Course Road Sector 42', 1,
 'Sector 42, Golf Course Road, Gurugram', 'Gurgaon', 'Haryana', '122003',
 ST_MakePoint(77.1010, 28.4507)::GEOGRAPHY, 28.4507, 77.1010,
 '06:00', '22:00', false, true, 4, 5),

('a1000008-0000-0000-0000-000000000008', 'IGL CNG Station — Cyber City DLF Phase 2', 1,
 'DLF Cyber City, Phase 2, Gurugram', 'Gurgaon', 'Haryana', '122002',
 ST_MakePoint(77.0900, 28.4948)::GEOGRAPHY, 28.4948, 77.0900,
 '06:00', '22:00', false, true, 6, 4),

('a1000009-0000-0000-0000-000000000009', 'IGL CNG Station — Sector 45 Southern Peripheral', 1,
 'Southern Peripheral Road, Sector 45, Gurugram', 'Gurgaon', 'Haryana', '122003',
 ST_MakePoint(77.0748, 28.4297)::GEOGRAPHY, 28.4297, 77.0748,
 '06:00', '22:00', false, true, 3, 5),

('a100000a-0000-0000-0000-00000000000a', 'IGL CNG Station — Dwarka Expressway Sector 88', 1,
 'Sector 88, Dwarka Expressway, Gurugram', 'Gurgaon', 'Haryana', '122051',
 ST_MakePoint(76.9755, 28.5101)::GEOGRAPHY, 28.5101, 76.9755,
 '06:00', '22:00', false, true, 4, 5),

('a100000b-0000-0000-0000-00000000000b', 'IGL CNG Station — Hero Honda Chowk', 1,
 'Near Hero Honda Chowk, NH-48, Gurugram', 'Gurgaon', 'Haryana', '122001',
 ST_MakePoint(77.0192, 28.4891)::GEOGRAPHY, 28.4891, 77.0192,
 NULL, NULL, true, true, 8, 4),

('a100000c-0000-0000-0000-00000000000c', 'IGL CNG Station — Sector 10 Basai Road', 1,
 'Basai Road, Sector 10, Gurugram', 'Gurgaon', 'Haryana', '122001',
 ST_MakePoint(77.0027, 28.4760)::GEOGRAPHY, 28.4760, 77.0027,
 '06:00', '22:00', false, true, 3, 6),

('a100000d-0000-0000-0000-00000000000d', 'IGL CNG Station — Palam Vihar', 1,
 'Main Road, Palam Vihar, Gurugram', 'Gurgaon', 'Haryana', '122017',
 ST_MakePoint(76.9970, 28.5050)::GEOGRAPHY, 28.5050, 76.9970,
 '06:00', '22:00', false, true, 4, 5),

('a100000e-0000-0000-0000-00000000000e', 'IGL CNG Station — Sector 82 New Gurgaon', 1,
 'Sector 82, New Gurgaon, Gurugram', 'Gurgaon', 'Haryana', '122004',
 ST_MakePoint(76.9528, 28.4352)::GEOGRAPHY, 28.4352, 76.9528,
 '06:00', '22:00', false, true, 3, 5),

('a100000f-0000-0000-0000-00000000000f', 'IGL CNG Station — Sikanderpur MG Road', 1,
 'Sikanderpur, MG Road, Gurugram', 'Gurgaon', 'Haryana', '122002',
 ST_MakePoint(77.0845, 28.4824)::GEOGRAPHY, 28.4824, 77.0845,
 '06:00', '22:00', false, true, 4, 5),

('a1000010-0000-0000-0000-000000000010', 'IGL CNG Station — Signature Tower NH-48', 1,
 'Near Signature Tower, NH-48, Gurugram', 'Gurgaon', 'Haryana', '122001',
 ST_MakePoint(77.0590, 28.4950)::GEOGRAPHY, 28.4950, 77.0590,
 NULL, NULL, true, true, 6, 4),

-- ─── HPCL Stations ────────────────────────────────────────────────────────────

('b1000001-0000-0000-0000-000000000001', 'HPCL CNG Station — Manesar IMT', 2,
 'IMT Manesar, Gurugram', 'Gurgaon', 'Haryana', '122050',
 ST_MakePoint(76.9375, 28.3577)::GEOGRAPHY, 28.3577, 76.9375,
 '06:00', '22:00', false, true, 5, 5),

('b1000002-0000-0000-0000-000000000002', 'HPCL CNG Station — Sector 37 Subhash Nagar', 2,
 'Subhash Nagar, Sector 37, Gurugram', 'Gurgaon', 'Haryana', '122001',
 ST_MakePoint(77.0320, 28.4379)::GEOGRAPHY, 28.4379, 77.0320,
 '06:00', '22:00', false, true, 4, 5),

('b1000003-0000-0000-0000-000000000003', 'HPCL CNG Station — Bilaspur Chowk NH-48', 2,
 'Bilaspur Chowk, NH-48, Gurugram', 'Gurgaon', 'Haryana', '122413',
 ST_MakePoint(76.9075, 28.4101)::GEOGRAPHY, 28.4101, 76.9075,
 '06:00', '22:00', false, true, 4, 6),

('b1000004-0000-0000-0000-000000000004', 'HPCL CNG Station — Wazirabad Road', 2,
 'Wazirabad Road, Near Rajiv Chowk, Gurugram', 'Gurgaon', 'Haryana', '122001',
 ST_MakePoint(77.0481, 28.4655)::GEOGRAPHY, 28.4655, 77.0481,
 '06:00', '22:00', false, true, 3, 5),

('b1000005-0000-0000-0000-000000000005', 'HPCL CNG Station — Sector 23 Huda Market', 2,
 'Huda Market, Sector 23, Gurugram', 'Gurgaon', 'Haryana', '122017',
 ST_MakePoint(77.0112, 28.4590)::GEOGRAPHY, 28.4590, 77.0112,
 '06:00', '22:00', false, true, 3, 6),

('b1000006-0000-0000-0000-000000000006', 'HPCL CNG Station — Sector 4 Huda Colony', 2,
 'Huda Colony, Sector 4, Gurugram', 'Gurgaon', 'Haryana', '122001',
 ST_MakePoint(77.0089, 28.4705)::GEOGRAPHY, 28.4705, 77.0089,
 '06:00', '22:00', false, true, 2, 6),

-- ─── BPCL Stations ────────────────────────────────────────────────────────────

('c1000001-0000-0000-0000-000000000001', 'BPCL CNG Station — Palam Vihar Extension', 3,
 'Palam Vihar Extension, Gurugram', 'Gurgaon', 'Haryana', '122017',
 ST_MakePoint(76.9901, 28.5101)::GEOGRAPHY, 28.5101, 76.9901,
 '06:00', '22:00', false, true, 4, 5),

('c1000002-0000-0000-0000-000000000002', 'BPCL CNG Station — Khandsa Road Industrial', 3,
 'Khandsa Road, Industrial Area, Gurugram', 'Gurgaon', 'Haryana', '122001',
 ST_MakePoint(77.0174, 28.4457)::GEOGRAPHY, 28.4457, 77.0174,
 '06:00', '22:00', false, true, 3, 5),

('c1000003-0000-0000-0000-000000000003', 'BPCL CNG Station — Golf Course Extension Sec 65', 3,
 'Sector 65, Golf Course Extension Road, Gurugram', 'Gurgaon', 'Haryana', '122101',
 ST_MakePoint(77.1150, 28.4089)::GEOGRAPHY, 28.4089, 77.1150,
 '06:00', '22:00', false, true, 3, 5),

('c1000004-0000-0000-0000-000000000004', 'BPCL CNG Station — Sector 9 Huda Colony', 3,
 'Huda Colony, Sector 9, Gurugram', 'Gurgaon', 'Haryana', '122001',
 ST_MakePoint(77.0300, 28.4620)::GEOGRAPHY, 28.4620, 77.0300,
 '06:00', '22:00', false, true, 3, 6),

-- ─── Adani Total Gas Stations ─────────────────────────────────────────────────

('d1000001-0000-0000-0000-000000000001', 'Adani CNG Station — Manesar Sector 8', 4,
 'Sector 8, IMT Manesar, Gurugram', 'Gurgaon', 'Haryana', '122050',
 ST_MakePoint(76.9421, 28.3620)::GEOGRAPHY, 28.3620, 76.9421,
 '06:00', '22:00', false, true, 4, 5),

('d1000002-0000-0000-0000-000000000002', 'Adani CNG Station — NH-48 Kherki Daula', 4,
 'NH-48, Near Kherki Daula Toll, Gurugram', 'Gurgaon', 'Haryana', '122413',
 ST_MakePoint(76.9160, 28.3950)::GEOGRAPHY, 28.3950, 76.9160,
 NULL, NULL, true, true, 6, 4),

('d1000003-0000-0000-0000-000000000003', 'Adani CNG Station — Sector 37C New Gurgaon', 4,
 'Sector 37C, New Gurgaon, Gurugram', 'Gurgaon', 'Haryana', '122004',
 ST_MakePoint(76.9650, 28.4070)::GEOGRAPHY, 28.4070, 76.9650,
 '06:00', '22:00', false, true, 3, 5),

('d1000004-0000-0000-0000-000000000004', 'Adani CNG Station — Dwarka Expressway Sector 102', 4,
 'Sector 102, Dwarka Expressway, Gurugram', 'Gurgaon', 'Haryana', '122006',
 ST_MakePoint(76.9481, 28.5210)::GEOGRAPHY, 28.5210, 76.9481,
 '06:00', '22:00', false, true, 4, 5)

ON CONFLICT (id) DO NOTHING;
