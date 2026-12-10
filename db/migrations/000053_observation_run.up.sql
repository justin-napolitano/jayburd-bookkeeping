-- Owner-authorized finite Production observation and one-stream publisher health.
BEGIN;
SET LOCAL ROLE bookkeeping_owner;
-- The observed run crosses the installed local USD window; append, never rewrite its provenance.
CREATE FUNCTION reference.install_observation_usd() RETURNS void LANGUAGE plpgsql SET search_path=pg_catalog,pg_temp AS $$
DECLARE c reference.currency;
 anchor_id constant uuid:='7ecf239a-85c5-4320-adb8-8b416877c417';
 next_id constant uuid:='9b1ca154-0406-45dc-b80f-d7e394219532';
 source_value constant text:='SIX-list-one:2026-09-17:sha256:33139b438657d1cee116ba737807ea71d19d6de4b90f799a09c56f0cc6a1b0ff';
BEGIN
 PERFORM pg_advisory_xact_lock(77421,hashtext('USD'));
 SELECT * INTO c FROM reference.currency WHERE currency_version_id=anchor_id FOR SHARE;
 IF NOT FOUND OR ROW(c.alphabetic_code,c.numeric_code,c.minor_unit,c.valid_from,c.valid_to,c.source_release) IS DISTINCT FROM
 ROW('USD'::text,'840'::text,2::smallint,DATE '2026-09-17',DATE '2027-01-01',source_value)
 THEN RAISE EXCEPTION USING ERRCODE='P2804',MESSAGE='observation_reference_anchor_rejected';END IF;
 SELECT * INTO c FROM reference.currency WHERE currency_version_id=next_id;
 IF FOUND THEN
  IF ROW(c.alphabetic_code,c.numeric_code,c.minor_unit,c.valid_from,c.valid_to,c.source_release) IS DISTINCT FROM
   ROW('USD'::text,'840'::text,2::smallint,DATE '2027-01-01',DATE '2027-02-09',source_value||';local-observation532-v1')
  THEN RAISE EXCEPTION USING ERRCODE='P2804',MESSAGE='observation_reference_conflict';END IF;
 ELSE
  INSERT INTO reference.currency(currency_version_id,alphabetic_code,numeric_code,minor_unit,valid_from,valid_to,source_release)
  VALUES(next_id,'USD','840',2,'2027-01-01','2027-02-09',source_value||';local-observation532-v1');
 END IF;
END $$;
REVOKE ALL ON FUNCTION reference.install_observation_usd() FROM PUBLIC,bookkeeping_api,bookkeeping_sync,bookkeeping_webhook,bookkeeping_observer,bookkeeping_verifier,bookkeeping_publisher;
-- Only an existing exact Production reference is continued during managed migration.
DO $$ BEGIN IF current_database()='bookkeeping_prod' AND EXISTS(SELECT FROM reference.currency WHERE currency_version_id='7ecf239a-85c5-4320-adb8-8b416877c417')
 THEN PERFORM reference.install_observation_usd();END IF;END $$;
CREATE OR REPLACE FUNCTION integration.renew_source_approval(actor uuid,e uuid,b uuid,id uuid,k text,raw text)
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
 IF expiry<=clock_timestamp() OR expiry>clock_timestamp()+(CASE WHEN integration.provider_environment(e,b)='production' THEN interval '60 days' ELSE interval '7 days' END) OR expiry<=i.consent_expires_at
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

-- An explicit one-stream publisher opt-in requests at most one daily catch-up, never revives failed work.
CREATE FUNCTION integration.observation_catchup(id uuid,sid uuid) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,pg_temp AS $$
DECLARE d integration.sync_delivery_binding;t integration.sync_stream;
BEGIN
 d:=integration.sync_delivery_authorize(id,true);
 SELECT * INTO t FROM integration.sync_stream WHERE entity_id=d.entity_id AND book_id=d.book_id AND stream_id=sid FOR UPDATE;
 IF NOT FOUND OR t.worker_login<>d.worker_login OR t.service_principal<>d.service_principal THEN PERFORM integration.sync_delivery_error('P2901');END IF;
 IF NOT integration.signal_eligible(t) OR t.completed_generation=0 OR t.last_completed_at IS NULL OR t.last_completed_at>clock_timestamp()-interval '24 hours'
 OR t.requested_generation<>t.completed_generation OR t.current_set IS NOT NULL
 OR EXISTS(SELECT FROM integration.sync_delivery_operation o WHERE o.entity_id=t.entity_id AND o.book_id=t.book_id AND o.stream_id=sid AND o.state<>'succeeded'
 AND NOT EXISTS(SELECT FROM integration.sync_delivery_recovery r WHERE r.operation_id=o.operation_id))
 THEN RETURN jsonb_build_object('scheduled_count',0);END IF;
 t:=integration.signal_authorize(d.entity_id,d.book_id,sid);
 PERFORM integration.signal_sync(t,'observation:'||to_char(clock_timestamp() AT TIME ZONE 'UTC','YYYY-MM-DD'),'manual');
 RETURN jsonb_build_object('scheduled_count',1);
END $$;
-- Only operational state/ages leave SQL; no source facts, identities or provider diagnostics.
CREATE FUNCTION integration.observation_health(id uuid,sid uuid) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,pg_temp AS $$
DECLARE d integration.sync_delivery_binding;t integration.sync_stream;i integration.sync_item;age_value bigint;queue_age bigint;quarantine_count integer;status_value text;
BEGIN
 d:=integration.sync_delivery_authorize(id,true);
 SELECT * INTO t FROM integration.sync_stream WHERE entity_id=d.entity_id AND book_id=d.book_id AND stream_id=sid;
 IF NOT FOUND OR t.worker_login<>d.worker_login OR t.service_principal<>d.service_principal THEN PERFORM integration.sync_delivery_error('P2901');END IF;
 SELECT * INTO i FROM integration.sync_item WHERE entity_id=d.entity_id AND book_id=d.book_id AND sync_item_id=t.sync_item_id;
 age_value:=CASE WHEN t.last_completed_at IS NULL THEN 2147483647 ELSE greatest(0,floor(extract(epoch FROM clock_timestamp()-t.last_completed_at)))::bigint END;
 SELECT count(*) FILTER(WHERE o.state='quarantined'),coalesce(max(greatest(0,floor(extract(epoch FROM clock_timestamp()-o.created_at))))::bigint,0)
 INTO quarantine_count,queue_age FROM integration.sync_delivery_operation o WHERE o.entity_id=d.entity_id AND o.book_id=d.book_id AND o.stream_id=sid AND o.state<>'succeeded'
 AND NOT EXISTS(SELECT FROM integration.sync_delivery_recovery r WHERE r.operation_id=o.operation_id);
 status_value:=CASE WHEN t.state='paused' OR i.state='paused' THEN 'paused' WHEN i.consent_expires_at<=clock_timestamp() THEN 'expired'
 WHEN NOT integration.signal_eligible(t) THEN 'blocked'
 -- Predictable year-boundary reference gaps are unhealthy before collection reaches January.
 WHEN NOT EXISTS(SELECT FROM banking.source_account s JOIN reference.currency bound ON bound.currency_version_id=s.currency_version_id
 JOIN reference.currency c ON c.alphabetic_code=bound.alphabetic_code AND c.numeric_code IS NOT DISTINCT FROM bound.numeric_code
 WHERE s.entity_id=t.entity_id AND s.book_id=t.book_id AND s.source_account_id=t.source_account_id AND c.minor_unit IS NOT NULL
 AND c.valid_from<=DATE '2027-01-01' AND (c.valid_to IS NULL OR c.valid_to>=DATE '2027-02-09')) THEN 'blocked'
 WHEN quarantine_count>0 THEN 'quarantined' WHEN queue_age>900 THEN 'backlog'
 WHEN age_value>93600 THEN 'stale' ELSE 'healthy' END;
 RETURN jsonb_build_object('status',status_value,'queued',t.requested_generation>t.completed_generation,'completion_age_seconds',age_value,'queue_age_seconds',queue_age,'quarantined_count',quarantine_count);
END $$;
REVOKE ALL ON FUNCTION integration.observation_catchup(uuid,uuid),integration.observation_health(uuid,uuid) FROM PUBLIC,bookkeeping_api,bookkeeping_sync,bookkeeping_webhook,bookkeeping_observer,bookkeeping_verifier,bookkeeping_publisher;
GRANT EXECUTE ON FUNCTION integration.observation_catchup(uuid,uuid),integration.observation_health(uuid,uuid) TO bookkeeping_publisher;
COMMIT;
