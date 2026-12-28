ALTER TABLE IF EXISTS projections.idp_templates6_jwt
ADD COLUMN IF NOT EXISTS clock_skew bigint,
ADD COLUMN IF NOT EXISTS max_age bigint;
