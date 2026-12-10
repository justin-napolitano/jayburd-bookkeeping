-- Current-source aggregate evidence and explicit read-only provider comparison; no cursor mutation.
BEGIN;
SET LOCAL ROLE bookkeeping_owner;
CREATE FUNCTION integration.connection_coverage_context(actor uuid,e uuid,b uuid,id uuid,first_day date,last_day date) RETURNS jsonb
LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,pg_temp AS $$
DECLARE t integration.sync_stream;i integration.sync_item;s banking.source_account;c reference.currency;
 versions jsonb;summary jsonb;batches jsonb;pins jsonb;kind text;subtype_value text;terminal_value text;can_compare boolean;
BEGIN
 IF first_day IS NULL OR last_day IS NULL OR first_day>last_day OR last_day-first_day>=90
 OR last_day>(clock_timestamp() AT TIME ZONE 'UTC')::date OR first_day<(clock_timestamp() AT TIME ZONE 'UTC')::date-730
 THEN PERFORM integration.connection_ops_error('P2800');END IF;
 PERFORM integration.connection_authorize(actor,e,b);
 SELECT * INTO t FROM integration.sync_stream WHERE entity_id=e AND book_id=b AND stream_id=id;
 IF NOT FOUND THEN PERFORM integration.connection_ops_error('P2801');END IF;
 PERFORM integration.connection_source(actor,e,b,t.source_account_id);
 SELECT * INTO i FROM integration.sync_item WHERE entity_id=e AND book_id=b AND sync_item_id=t.sync_item_id FOR SHARE;
 SELECT * INTO t FROM integration.sync_stream WHERE entity_id=e AND book_id=b AND stream_id=id FOR SHARE;
 SELECT * INTO s FROM banking.source_account WHERE entity_id=e AND book_id=b AND source_account_id=t.source_account_id;
 SELECT * INTO c FROM reference.currency WHERE currency_version_id=s.currency_version_id;
 SELECT jsonb_agg(jsonb_build_object('code',h.alphabetic_code,'version_id',h.currency_version_id,'minor_unit',h.minor_unit,
 'valid_from',to_char(h.valid_from,'YYYY-MM-DD'),'valid_to',to_char(h.valid_to,'YYYY-MM-DD')) ORDER BY h.valid_from,h.currency_version_id) INTO versions
 FROM (SELECT h.* FROM reference.currency h WHERE h.alphabetic_code=c.alphabetic_code AND h.numeric_code IS NOT DISTINCT FROM c.numeric_code AND h.minor_unit IS NOT NULL ORDER BY h.valid_from,h.currency_version_id LIMIT 33) h;
 IF versions IS NULL OR jsonb_array_length(versions)>32 THEN PERFORM integration.connection_ops_error('P2805');END IF;
 SELECT z.value->>'type',z.value->>'subtype' INTO kind,subtype_value FROM integration.connection_attempt a
 CROSS JOIN LATERAL jsonb_array_elements(a.manifest->'accounts') z WHERE a.entity_id=e AND a.book_id=b AND a.sync_item_id=i.sync_item_id
 AND a.state='active' AND z.value->>'account_id'=t.account_id ORDER BY a.item_generation DESC NULLS LAST LIMIT 1;
 can_compare:=coalesce(i.consent_principal=actor AND integration.signal_eligible(t) AND t.completed_generation>0
 AND t.requested_generation=t.completed_generation AND t.current_set IS NULL AND t.readiness='HISTORICAL_UPDATE_COMPLETE'
 AND i.environment=integration.provider_environment(e,b)
 AND EXISTS(SELECT FROM banking.source_namespace n WHERE n.entity_id=e AND n.book_id=b AND n.namespace_id=t.namespace_id AND n.environment=i.environment AND n.state='active'),false);
 pins:=jsonb_build_object('item_generation',i.generation::text,'stream_revision',t.stream_revision::text,'binding_revision',s.binding_revision::text,
 'source_revision',s.source_revision::text,'requested_generation',t.requested_generation::text,'completed_generation',t.completed_generation::text,
 'credential_ref',i.credential_ref,'credential_version',i.credential_version::text,'item_id',i.item_id,'environment',i.environment,
 'provider_scope_revision',(SELECT p.revision::text FROM integration.provider_scope p WHERE p.entity_id=e AND p.book_id=b),
 'currency_catalog',encode(sha256(convert_to(versions::text,'UTF8')),'hex'));
 SELECT jsonb_build_object('transaction_count',count(*)FILTER(WHERE q.source_state<>'removed')::text,
 'booked_count',count(*)FILTER(WHERE q.source_state='booked')::text,'pending_count',count(*)FILTER(WHERE q.source_state='pending')::text,
 'removed_count',count(*)FILTER(WHERE q.source_state='removed')::text,
 'first_date',min(q.booked_date)FILTER(WHERE q.source_state<>'removed'),'last_date',max(q.booked_date)FILTER(WHERE q.source_state<>'removed'),
 'duplicate_identity_count',(count(*)FILTER(WHERE q.source_state<>'removed')-count(DISTINCT o.external_entry_id)FILTER(WHERE q.source_state<>'removed'))::text) INTO summary
 FROM banking.source_observation o JOIN banking.observation_revision q ON(q.entity_id,q.book_id,q.observation_id,q.revision)=(o.entity_id,o.book_id,o.observation_id,o.current_revision)
 WHERE o.entity_id=e AND o.book_id=b AND o.namespace_id=t.namespace_id AND q.booked_date BETWEEN first_day AND last_day;
 SELECT coalesce(jsonb_agg(z.v ORDER BY z.g DESC),'[]'::jsonb) INTO batches FROM
 (SELECT x.target_generation g,jsonb_build_object('generation',x.target_generation::text,'started_at',x.created_at,
 'changed_count',r.result->>'changed_count','source_revision',r.result->>'source_revision','page_count',x.page_count) v
 FROM integration.sync_completion r JOIN integration.sync_set x USING(entity_id,book_id,set_id)
 WHERE x.entity_id=e AND x.book_id=b AND x.stream_id=id AND x.state='completed' ORDER BY x.target_generation DESC,x.created_at DESC LIMIT 2) z;
 SELECT o.terminal_code INTO terminal_value FROM integration.sync_delivery_operation o WHERE o.entity_id=e AND o.book_id=b AND o.stream_id=id
 AND NOT EXISTS(SELECT FROM integration.sync_delivery_recovery r WHERE r.operation_id=o.operation_id) ORDER BY o.created_at DESC,o.operation_id DESC LIMIT 1;
 RETURN jsonb_build_object('pins',pins,'can_compare',can_compare,'account_id',t.account_id,'account_type',coalesce(kind,'depository'),
 'account_subtype',subtype_value,'currency_versions',versions,'public',jsonb_build_object('profile','sync-coverage-v1',
 'window',jsonb_build_object('start_date',first_day,'end_date',last_day,'days',last_day-first_day+1,'time_zone','UTC'),
 'stored',summary,'sync',jsonb_build_object('state',t.state,'requested_generation',t.requested_generation::text,'completed_generation',t.completed_generation::text,
 'queued',t.requested_generation>t.completed_generation,'last_completed_at',t.last_completed_at,'readiness',t.readiness,'source_revision',s.source_revision::text,
 'delivery_terminal_code',terminal_value,'last_batches',batches),
 'provider_comparison',jsonb_build_object('state','not_requested','pagination_complete',false,'stable_repeat',false),
 'evidence_scope','currently_available_provider_transactions','bank_history_guaranteed',false,'checked_at',clock_timestamp()));
END $$;
-- A dedicated current-stream capability avoids reviving stale enrollment attempts or taking a sync lease.
CREATE FUNCTION integration.coverage_bank_credential(actor uuid,e uuid,b uuid,id uuid,first_day date,last_day date,raw text) RETURNS jsonb
LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,pg_temp AS $$
DECLARE ctx jsonb;v jsonb;p jsonb;envelope_value jsonb;
BEGIN
 ctx:=integration.connection_coverage_context(actor,e,b,id,first_day,last_day);
 v:=integration.connection_json(raw,4096);p:=ctx->'pins';
 IF ctx->'can_compare'<>'true'::jsonb THEN PERFORM integration.connection_ops_error('P2801');END IF;
 IF p<>v THEN PERFORM integration.connection_ops_error('P2803');END IF;
 SELECT envelope INTO envelope_value FROM integration.bank_credential WHERE entity_id=e AND book_id=b AND credential_ref=(p->>'credential_ref')::uuid
 AND credential_version=(p->>'credential_version')::bigint AND item_id=p->>'item_id' AND environment=p->>'environment';
 IF NOT FOUND THEN PERFORM integration.connection_ops_error('P2801');END IF;
 RETURN jsonb_build_object('envelope',envelope_value);
END $$;
-- Compare only normalized core financial facts; source and provider rows never leave this function's result.
CREATE FUNCTION integration.compare_connection_coverage(actor uuid,e uuid,b uuid,id uuid,first_day date,last_day date,pin_text text,row_text text) RETURNS jsonb
LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,pg_temp AS $$
DECLARE ctx jsonb;v jsonb;r jsonb;t integration.sync_stream;s banking.source_account;missing_value bigint;extra_value bigint;mismatch_value bigint;
BEGIN
 ctx:=integration.connection_coverage_context(actor,e,b,id,first_day,last_day);
 IF ctx->'can_compare'<>'true'::jsonb THEN PERFORM integration.connection_ops_error('P2801');END IF;
 IF integration.connection_json(pin_text,4096)<>ctx->'pins' THEN PERFORM integration.connection_ops_error('P2803');END IF;
 IF row_text IS NULL OR octet_length(row_text)>2097152 THEN PERFORM integration.connection_ops_error('P2805');END IF;
 v:=row_text::jsonb;
 IF jsonb_typeof(v)<>'array' OR jsonb_array_length(v)>1000 THEN PERFORM integration.connection_ops_error('P2805');END IF;
 SELECT * INTO t FROM integration.sync_stream WHERE entity_id=e AND book_id=b AND stream_id=id;
 SELECT * INTO s FROM banking.source_account WHERE entity_id=e AND book_id=b AND source_account_id=t.source_account_id;
 FOR r IN SELECT value FROM jsonb_array_elements(v) LOOP
  IF NOT EXISTS(SELECT FROM jsonb_array_elements(ctx->'currency_versions') h WHERE h->>'version_id'=r->>'currency_version_id') THEN PERFORM integration.connection_ops_error('P2800');END IF;
  PERFORM integration.sync_row(r,t.account_id,(r->>'currency_version_id')::uuid,false);
  IF (r->>'date')::date NOT BETWEEN first_day AND last_day THEN PERFORM integration.connection_ops_error('P2800');END IF;
 END LOOP;
 IF EXISTS(SELECT FROM jsonb_array_elements(v) z GROUP BY value->>'transaction_id' HAVING count(*)>1) THEN PERFORM integration.connection_ops_error('P2800');END IF;
 WITH actual AS(SELECT o.external_entry_id id,q.* FROM banking.source_observation o JOIN banking.observation_revision q
 ON(q.entity_id,q.book_id,q.observation_id,q.revision)=(o.entity_id,o.book_id,o.observation_id,o.current_revision)
 WHERE o.entity_id=e AND o.book_id=b AND o.namespace_id=t.namespace_id AND q.source_state<>'removed' AND q.booked_date BETWEEN first_day AND last_day),
 expected AS(SELECT value v FROM jsonb_array_elements(v))
 SELECT count(*)FILTER(WHERE a.id IS NULL),count(*)FILTER(WHERE x.v IS NULL),
 count(*)FILTER(WHERE a.id IS NOT NULL AND x.v IS NOT NULL AND
 ((a.source_state='pending') IS DISTINCT FROM (x.v->>'pending')::boolean OR a.booked_date IS DISTINCT FROM (x.v->>'date')::date
 OR a.currency_version_id IS DISTINCT FROM (x.v->>'currency_version_id')::uuid OR a.amount IS DISTINCT FROM (x.v->>'amount')::numeric
 OR a.direction IS DISTINCT FROM x.v->>'direction' OR a.provider_fields->>'pending_transaction_id' IS DISTINCT FROM x.v->>'pending_transaction_id'))
 INTO missing_value,extra_value,mismatch_value FROM expected x FULL JOIN actual a ON a.id=x.v->>'transaction_id';
 RETURN (ctx->'public')||jsonb_build_object('provider_comparison',jsonb_build_object('state',CASE WHEN missing_value+extra_value+mismatch_value=0 THEN 'matched' ELSE 'different' END,
 'comparison_profile','id-state-date-currency-amount-lineage-v1','provider_count',jsonb_array_length(v)::text,
 'missing_count',missing_value::text,'extra_count',extra_value::text,'field_mismatch_count',mismatch_value::text,'pagination_complete',true,'stable_repeat',true));
EXCEPTION WHEN SQLSTATE 'P2600' OR SQLSTATE 'P2604' OR invalid_text_representation OR numeric_value_out_of_range THEN PERFORM integration.connection_ops_error('P2800');END $$;
REVOKE ALL ON FUNCTION integration.connection_coverage_context(uuid,uuid,uuid,uuid,date,date),integration.coverage_bank_credential(uuid,uuid,uuid,uuid,date,date,text),integration.compare_connection_coverage(uuid,uuid,uuid,uuid,date,date,text,text) FROM PUBLIC,bookkeeping_api,bookkeeping_sync,bookkeeping_publisher,bookkeeping_webhook,bookkeeping_observer,bookkeeping_verifier;
GRANT EXECUTE ON FUNCTION integration.connection_coverage_context(uuid,uuid,uuid,uuid,date,date),integration.coverage_bank_credential(uuid,uuid,uuid,uuid,date,date,text),integration.compare_connection_coverage(uuid,uuid,uuid,uuid,date,date,text,text) TO bookkeeping_api;
COMMIT;
