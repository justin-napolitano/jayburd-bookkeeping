-- Retain delivered source history/grants; reversal is only safe on an unused migration.
BEGIN;
SET LOCAL ROLE bookkeeping_owner;
DO $$ BEGIN IF EXISTS(SELECT FROM banking.transfer_grant) THEN RAISE EXCEPTION 'transfer_evidence_retained';END IF;END $$;
DROP TRIGGER transfer_grant_guard ON banking.transfer_grant;
DROP TRIGGER transfer_capture ON banking.observation_revision;
DROP TRIGGER transfer_capture ON banking.source_account;
DROP FUNCTION banking.ack_transfer_notification(uuid,uuid,bigint),banking.transfer_notifications(uuid),banking.query_transfer(text,text,uuid,uuid,text),banking.revoke_transfer(uuid,uuid,uuid,uuid),banking.authorize_transfer(uuid,uuid,uuid,text),banking.transfer_owner(uuid,uuid,uuid,uuid),banking.transfer_grant_guard(),banking.transfer_keys(jsonb,text[]),banking.transfer_error(text),banking.transfer_capture(),banking.transfer_revision_payload(uuid,uuid,uuid,bigint),banking.transfer_append(uuid,uuid,uuid,text,uuid,bigint,jsonb);
DROP TABLE banking.transfer_grant,banking.transfer_change,banking.transfer_head;
COMMIT;
