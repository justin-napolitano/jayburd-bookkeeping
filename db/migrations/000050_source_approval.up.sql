-- Explicit owner renewal of local acquisition approval; credentials/cursors are preserved.
BEGIN;
SET LOCAL ROLE bookkeeping_owner;
CREATE TABLE integration.source_approval (
 entity_id uuid NOT NULL,book_id uuid NOT NULL,approval_id uuid NOT NULL DEFAULT gen_random_uuid(),
 stream_id uuid NOT NULL,sync_item_id uuid NOT NULL,actor_id uuid NOT NULL REFERENCES ledger.principal,
 previous_evidence_ref uuid NOT NULL,previous_item_generation bigint NOT NULL CHECK(previous_item_generation>0),
 expires_at timestamptz NOT NULL,resume boolean NOT NULL,recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 database_actor name NOT NULL DEFAULT session_user,
 PRIMARY KEY(entity_id,book_id,approval_id),
 FOREIGN KEY(entity_id,book_id,stream_id) REFERENCES integration.sync_stream,
 FOREIGN KEY(entity_id,book_id,sync_item_id) REFERENCES integration.sync_item,
 CHECK(isfinite(expires_at) AND expires_at>recorded_at)
);
CREATE TRIGGER immutable BEFORE UPDATE OR DELETE ON integration.source_approval FOR EACH ROW EXECUTE FUNCTION ledger.immutable_row();

-- A single original owner may renew exactly one already-authorized stream, never expand it.
CREATE FUNCTION integration.renew_source_approval(actor uuid,e uuid,b uuid,id uuid,k text,raw text)
RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,pg_temp AS $$
DECLARE t integration.sync_stream;i integration.sync_item;s banking.source_account;
 v jsonb;norm jsonb;rec integration.connection_receipt;result_value jsonb;
 principal_value uuid;expiry timestamptz;approval uuid:=gen_random_uuid();resume_value boolean;
BEGIN
 PERFORM set_config('lock_timeout','1s',true);
 -- Match ordinary stream controls: all principal locks precede the book lock.
 FOR principal_value IN SELECT DISTINCT p FROM (
 SELECT actor p UNION ALL SELECT w.service_principal FROM integration.connection_worker w WHERE w.entity_id=e AND w.book_id=b
 UNION ALL SELECT x.service_principal FROM integration.sync_stream x WHERE x.entity_id=e AND x.book_id=b AND x.stream_id=id
 UNION ALL SELECT z.consent_principal FROM integration.sync_stream x JOIN integration.sync_item z USING(entity_id,book_id,sync_item_id)
 WHERE x.entity_id=e AND x.book_id=b AND x.stream_id=id) q ORDER BY p
 LOOP PERFORM 1 FROM ledger.principal WHERE principal_id=principal_value FOR SHARE;END LOOP;
 PERFORM integration.connection_authorize(actor,e,b);
 PERFORM integration.connection_key(k);v:=integration.connection_json(raw,2048);
 PERFORM ledger.keys(v,ARRAY['expected_item_generation','expected_binding_revision','expected_stream_revision','expires_at','resume']);
 PERFORM banking.import_revision(v->'expected_item_generation');
 PERFORM banking.import_revision(v->'expected_binding_revision');
 PERFORM banking.import_revision(v->'expected_stream_revision');
 IF (v->>'expires_at') !~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$' THEN PERFORM integration.connection_ops_error('P2800');END IF;
 expiry:=integration.connection_expiry(v->'expires_at');
 IF jsonb_typeof(v->'resume') IS DISTINCT FROM 'boolean' THEN PERFORM integration.connection_ops_error('P2800');END IF;
 resume_value:=(v->>'resume')::boolean;norm:=v||jsonb_build_object('stream_id',id);
 SELECT * INTO t FROM integration.sync_stream WHERE entity_id=e AND book_id=b AND stream_id=id;
 IF NOT FOUND THEN PERFORM integration.connection_ops_error('P2801');END IF;
 PERFORM integration.connection_source(actor,e,b,t.source_account_id);
 SELECT * INTO s FROM banking.source_account WHERE entity_id=e AND book_id=b AND source_account_id=t.source_account_id FOR SHARE;
 SELECT * INTO i FROM integration.sync_item WHERE entity_id=e AND book_id=b AND sync_item_id=t.sync_item_id FOR UPDATE;
 SELECT * INTO t FROM integration.sync_stream WHERE entity_id=e AND book_id=b AND stream_id=id FOR UPDATE;
 -- Renewal is not delegated management, provider reauthentication or resource revival.
 IF i.consent_principal<>actor OR i.state NOT IN ('active','paused') OR t.state NOT IN ('active','paused')
 OR (SELECT count(*) FROM integration.sync_stream WHERE entity_id=e AND book_id=b AND sync_item_id=i.sync_item_id)<>1
 THEN PERFORM integration.connection_ops_error('P2801');END IF;
 PERFORM integration.sync_authority(e,b,t.source_account_id,i.consent_principal,t.service_principal);
 PERFORM 1 FROM banking.source_namespace WHERE entity_id=e AND book_id=b AND namespace_id=t.namespace_id AND state='active' FOR SHARE;
 IF NOT FOUND THEN PERFORM integration.connection_ops_error('P2801');END IF;
 SELECT * INTO rec FROM integration.connection_receipt WHERE entity_id=e AND book_id=b AND actor_id=actor
 AND operation='source_approval_renewal' AND idempotency_key=k;
 IF FOUND THEN
  IF rec.body<>norm THEN PERFORM integration.connection_ops_error('P2802');END IF;
  RETURN rec.result;
 END IF;
 IF i.generation<>banking.import_revision(v->'expected_item_generation')
 OR s.binding_revision<>banking.import_revision(v->'expected_binding_revision')
 OR t.stream_revision<>banking.import_revision(v->'expected_stream_revision')
 THEN PERFORM integration.connection_ops_error('P2803');END IF;
 IF expiry<=clock_timestamp() OR expiry>clock_timestamp()+interval '7 days' OR expiry<=i.consent_expires_at
 THEN PERFORM integration.connection_ops_error('P2800');END IF;
 IF i.generation=9223372036854775807 OR t.stream_revision=9223372036854775807 OR t.fence=9223372036854775807
 THEN PERFORM integration.connection_ops_error('P2805');END IF;
 INSERT INTO integration.source_approval(entity_id,book_id,approval_id,stream_id,sync_item_id,actor_id,previous_evidence_ref,previous_item_generation,expires_at,resume)
 VALUES(e,b,approval,id,i.sync_item_id,actor,i.consent_evidence_ref,i.generation,expiry,resume_value);
 UPDATE integration.sync_set SET state='abandoned',reason='item_changed'
 WHERE entity_id=e AND book_id=b AND set_id=t.current_set AND state='staging';
 UPDATE integration.sync_item SET consent_evidence_ref=approval,consent_expires_at=expiry,generation=generation+1,
 state=CASE WHEN resume_value THEN 'active' ELSE state END
 WHERE entity_id=e AND book_id=b AND sync_item_id=i.sync_item_id;
 UPDATE integration.sync_stream SET stream_revision=stream_revision+CASE WHEN resume_value AND state='paused' THEN 1 ELSE 0 END,fence=fence+1,current_set=NULL,lease_until=NULL,
 state=CASE WHEN resume_value THEN 'active' ELSE state END
 WHERE entity_id=e AND book_id=b AND stream_id=id RETURNING * INTO t;
 IF resume_value THEN
  t:=integration.signal_authorize(e,b,id);
  PERFORM integration.signal_sync(t,'api:'||encode(sha256(convert_to(actor::text||':'||k||':approval','UTF8')),'hex'),'manual');
 END IF;
 SELECT * INTO t FROM integration.sync_stream WHERE entity_id=e AND book_id=b AND stream_id=id;
 result_value:=integration.render_stream_status(t)||jsonb_build_object('approval_id',approval,'approval_expires_at',expiry);
 INSERT INTO integration.connection_receipt(entity_id,book_id,actor_id,operation,idempotency_key,body,result)
 VALUES(e,b,actor,'source_approval_renewal',k,norm,result_value);
 RETURN result_value;
EXCEPTION WHEN SQLSTATE 'P2601' THEN PERFORM integration.connection_ops_error('P2801');
 WHEN SQLSTATE 'P2100' OR SQLSTATE 'P2400' OR SQLSTATE 'P2700' THEN PERFORM integration.connection_ops_error('P2800');
END $$;
REVOKE ALL ON FUNCTION integration.renew_source_approval(uuid,uuid,uuid,uuid,text,text) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION integration.renew_source_approval(uuid,uuid,uuid,uuid,text,text) TO bookkeeping_api;
COMMIT;
