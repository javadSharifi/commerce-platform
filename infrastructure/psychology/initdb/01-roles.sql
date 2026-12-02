-- Run by the PostgreSQL image on an empty data directory.
\set ON_ERROR_STOP on
\set app_password ''
\set lookup_password ''
\set worker_password ''
\getenv app_password DB_APP_PASSWORD
\getenv lookup_password DB_LOOKUP_PASSWORD
\getenv worker_password DB_WORKER_PASSWORD

-- Avoid logging password-bearing statements, including on role creation errors.
BEGIN;
SET LOCAL log_statement = 'none';
SET LOCAL log_min_error_statement = 'panic';

SELECT length(:'app_password') > 0
   AND length(:'lookup_password') > 0
   AND length(:'worker_password') > 0 AS role_passwords_present \gset
\if :role_passwords_present
\else
DO $$ BEGIN
    RAISE EXCEPTION 'DB_APP_PASSWORD, DB_LOOKUP_PASSWORD and DB_WORKER_PASSWORD are required';
END $$;
\endif

CREATE ROLE app_user LOGIN NOSUPERUSER NOBYPASSRLS PASSWORD :'app_password';
CREATE ROLE lookup_user LOGIN NOSUPERUSER NOBYPASSRLS PASSWORD :'lookup_password';
CREATE ROLE worker_user LOGIN NOSUPERUSER NOBYPASSRLS PASSWORD :'worker_password';

COMMIT;
