-- Restore the prior notification authorization contract; retain all source data/grants.
BEGIN;
SET LOCAL ROLE bookkeeping_owner;
CREATE OR REPLACE FUNCTION banking.transfer_notifications(binding uuid) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,pg_temp AS $$
DECLARE b integration.observer_binding;result_value jsonb;
BEGIN
 b:=integration.observer_binding_lock(binding,true);
 IF NOT integration.observer_authorized(b) THEN PERFORM banking.transfer_error('P7T01');END IF;
 SELECT coalesce(jsonb_agg(jsonb_build_object('entity_id',h.entity_id,'book_id',h.book_id,'source_account_id',h.source_account_id,'through',h.sequence::text,
 'recorded_at',(SELECT recorded_at FROM banking.transfer_change z WHERE z.entity_id=h.entity_id AND z.book_id=h.book_id AND z.source_account_id=h.source_account_id AND z.sequence=h.sequence))
 ORDER BY h.source_account_id),'[]'::jsonb) INTO result_value FROM (
 SELECT x.* FROM banking.transfer_head x WHERE x.entity_id=b.entity_id AND x.book_id=b.book_id AND x.sequence>x.published_through
 AND EXISTS(SELECT FROM banking.transfer_grant g WHERE g.entity_id=x.entity_id AND g.book_id=x.book_id AND g.source_account_id=x.source_account_id
 AND g.revoked_at IS NULL AND g.expires_at>clock_timestamp()) ORDER BY x.source_account_id LIMIT 25) h;
 RETURN result_value;
END $$;
CREATE OR REPLACE FUNCTION banking.ack_transfer_notification(binding uuid,s uuid,through_sequence bigint) RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,pg_temp AS $$
DECLARE b integration.observer_binding;
BEGIN
 b:=integration.observer_binding_lock(binding,true);
 IF NOT integration.observer_authorized(b) THEN PERFORM banking.transfer_error('P7T01');END IF;
 UPDATE banking.transfer_head SET published_through=greatest(published_through,through_sequence)
 WHERE entity_id=b.entity_id AND book_id=b.book_id AND source_account_id=s AND through_sequence BETWEEN 1 AND sequence;
 IF NOT FOUND THEN PERFORM banking.transfer_error('P7T00');END IF;
END $$;
COMMIT;
