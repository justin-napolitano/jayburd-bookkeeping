-- Only read functions are removed; source evidence, checkpoints and approval history remain untouched.
BEGIN;
SET LOCAL ROLE bookkeeping_owner;
DROP FUNCTION integration.compare_connection_coverage(uuid,uuid,uuid,uuid,date,date,text,text);
DROP FUNCTION integration.coverage_bank_credential(uuid,uuid,uuid,uuid,date,date,text);
DROP FUNCTION integration.connection_coverage_context(uuid,uuid,uuid,uuid,date,date);
COMMIT;
