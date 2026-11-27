-- Runs once, when the Postgres container starts with an empty volume.
--
-- One server, three databases. Each service connects as its own user, which
-- owns its database and can't connect to the others, so "each service owns
-- its data" is enforced by Postgres and not just by convention.
-- The passwords are development defaults.

CREATE ROLE listing_svc LOGIN PASSWORD 'listing';
CREATE ROLE order_svc   LOGIN PASSWORD 'order';
CREATE ROLE payment_svc LOGIN PASSWORD 'payment';

CREATE DATABASE listing_db OWNER listing_svc;
CREATE DATABASE order_db   OWNER order_svc;
CREATE DATABASE payment_db OWNER payment_svc;

REVOKE CONNECT ON DATABASE listing_db FROM PUBLIC;
REVOKE CONNECT ON DATABASE order_db   FROM PUBLIC;
REVOKE CONNECT ON DATABASE payment_db FROM PUBLIC;
