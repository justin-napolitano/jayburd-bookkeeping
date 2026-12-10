-- Refuse loss of recorded provider lineage, including known-parent references.
BEGIN;
SET LOCAL ROLE bookkeeping_owner;
DO $$BEGIN IF EXISTS(SELECT FROM banking.provider_pending_reference) THEN RAISE EXCEPTION USING ERRCODE='P2602',MESSAGE='pending_reference_evidence_exists';END IF;END $$;
CREATE OR REPLACE FUNCTION integration.complete_sync(e uuid,b uuid,id uuid,set_value uuid,f bigint) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,pg_temp AS $$
DECLARE t integration.sync_stream; x integration.sync_set; result_value jsonb; row_value record; changed integer:=0; sr bigint; readiness_value text; pending_id uuid; child_id uuid; old_link uuid;
BEGIN
 t:=integration.sync_authorize(e,b,id);
 SELECT c.result INTO result_value FROM integration.sync_completion c JOIN integration.sync_set s USING(entity_id,book_id,set_id) WHERE c.entity_id=e AND c.book_id=b AND c.set_id=set_value AND s.stream_id=id AND c.fence=f;
 IF FOUND THEN RETURN result_value; END IF;
 x:=integration.sync_attempt(t,set_value,f); IF NOT x.final_page OR x.page_count=0 THEN PERFORM integration.sync_error('P2604'); END IF;
 IF EXISTS(SELECT FROM integration.sync_page p CROSS JOIN LATERAL (SELECT z.value FROM jsonb_array_elements(p.body->'added') z UNION ALL SELECT z.value FROM jsonb_array_elements(p.body->'modified') z UNION ALL SELECT z.value FROM jsonb_array_elements(p.body->'removed') z) rows WHERE p.entity_id=e AND p.book_id=b AND p.set_id=set_value GROUP BY rows.value->>'transaction_id' HAVING count(*)>1) THEN PERFORM integration.sync_error('P2604'); END IF;
 FOR row_value IN SELECT p.page_index,changes.op,changes.v FROM integration.sync_page p CROSS JOIN LATERAL (SELECT 'added'::text op,z.value v FROM jsonb_array_elements(p.body->'added') z UNION ALL SELECT 'modified',z.value FROM jsonb_array_elements(p.body->'modified') z UNION ALL SELECT 'removed',z.value FROM jsonb_array_elements(p.body->'removed') z) changes WHERE p.entity_id=e AND p.book_id=b AND p.set_id=set_value ORDER BY p.page_index,changes.op,changes.v->>'transaction_id' LOOP
  IF integration.publish_sync_row(t,set_value,row_value.page_index,row_value.op,row_value.v) THEN changed:=changed+1; END IF;
 END LOOP;
 -- Resolve lineage only after all pages are published inside this uncommitted transaction.
 FOR row_value IN SELECT z.value v FROM integration.sync_page p CROSS JOIN LATERAL jsonb_array_elements((p.body->'added')||(p.body->'modified')) z WHERE p.entity_id=e AND p.book_id=b AND p.set_id=set_value AND z.value->'pending_transaction_id'<>'null'::jsonb LOOP
  SELECT observation_id INTO pending_id FROM banking.source_observation WHERE entity_id=e AND book_id=b AND namespace_id=t.namespace_id AND external_entry_id=row_value.v->>'pending_transaction_id';
  SELECT observation_id INTO child_id FROM banking.source_observation WHERE entity_id=e AND book_id=b AND namespace_id=t.namespace_id AND external_entry_id=row_value.v->>'transaction_id';
  IF pending_id IS NULL OR pending_id=child_id OR NOT EXISTS(SELECT FROM banking.observation_revision WHERE entity_id=e AND book_id=b AND observation_id=pending_id AND source_state='pending') THEN PERFORM integration.sync_error('P2604'); END IF;
  SELECT booked_observation_id INTO old_link FROM banking.provider_pending_link WHERE entity_id=e AND book_id=b AND pending_observation_id=pending_id;
  IF FOUND THEN IF old_link<>child_id THEN PERFORM integration.sync_error('P2604'); END IF;
  ELSE
   IF EXISTS(SELECT FROM banking.provider_pending_link WHERE entity_id=e AND book_id=b AND booked_observation_id=child_id) THEN PERFORM integration.sync_error('P2604'); END IF;
   INSERT INTO banking.provider_pending_link VALUES(e,b,pending_id,child_id,set_value);
  END IF;
 END LOOP;
 SELECT source_revision INTO sr FROM banking.source_account WHERE entity_id=e AND book_id=b AND source_account_id=t.source_account_id;
 IF changed>0 THEN IF sr=9223372036854775807 THEN PERFORM integration.sync_error('P2605'); END IF; UPDATE banking.source_account SET source_revision=source_revision+1 WHERE entity_id=e AND book_id=b AND source_account_id=t.source_account_id RETURNING source_revision INTO sr; END IF;
 SELECT body->>'transactions_update_status' INTO readiness_value FROM integration.sync_page WHERE entity_id=e AND book_id=b AND set_id=set_value ORDER BY page_index DESC LIMIT 1;
 UPDATE integration.sync_set SET state='completed' WHERE entity_id=e AND book_id=b AND set_id=set_value;
 UPDATE integration.sync_stream SET cursor_value=x.continuation_cursor,completed_generation=x.target_generation,current_set=NULL,lease_until=NULL,last_completed_at=clock_timestamp(),readiness=readiness_value WHERE entity_id=e AND book_id=b AND stream_id=id;
 result_value:=jsonb_build_object('stream_id',id,'set_id',set_value,'cursor',x.continuation_cursor,'completed_generation',x.target_generation::text,'source_revision',sr::text,'changed_count',changed::text,'readiness',readiness_value);
 INSERT INTO integration.sync_completion VALUES(e,b,set_value,f,result_value); RETURN result_value;
END $$;
DROP TABLE banking.provider_pending_reference;
COMMIT;
