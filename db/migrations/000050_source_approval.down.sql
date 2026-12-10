BEGIN;
SET LOCAL ROLE bookkeeping_owner;
-- Older binaries cannot erase or misrepresent a recorded current-owner approval.
DO $$ BEGIN
 IF EXISTS(SELECT FROM integration.source_approval) THEN
  RAISE EXCEPTION USING ERRCODE='P2804',MESSAGE='source_approval_rollback_refused';
 END IF;
END $$;
DROP FUNCTION integration.renew_source_approval(uuid,uuid,uuid,uuid,text,text);
DROP TABLE integration.source_approval;
COMMIT;
