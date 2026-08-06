-- 000006_init_stations.down.sql
DROP TRIGGER IF EXISTS stations_set_updated_at ON stations;
DROP TABLE IF EXISTS stations;
DROP TABLE IF EXISTS station_operators;
