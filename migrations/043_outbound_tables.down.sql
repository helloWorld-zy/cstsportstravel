DROP TABLE IF EXISTS visa_material_template CASCADE;
DROP TABLE IF EXISTS country CASCADE;
ALTER TABLE product DROP COLUMN IF EXISTS product_type;
ALTER TABLE product DROP COLUMN IF EXISTS destination_country_id;
ALTER TABLE product DROP COLUMN IF EXISTS visa_info;
ALTER TABLE product DROP COLUMN IF EXISTS international_flight_info;
ALTER TABLE product DROP COLUMN IF EXISTS insurance_requirements;
ALTER TABLE product DROP COLUMN IF EXISTS pre_trip_services;
