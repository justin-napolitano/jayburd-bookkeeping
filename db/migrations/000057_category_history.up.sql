-- 544: retain category-only history evidence under current owner and revision fences.
BEGIN;
SET LOCAL ROLE bookkeeping_owner;

CREATE TABLE integration.category_history_artifact (
 entity_id uuid NOT NULL, book_id uuid NOT NULL, artifact_id uuid NOT NULL,
 source_account_id uuid NOT NULL, stream_id uuid NOT NULL,
 starts_on date NOT NULL, through_date date NOT NULL,
 recorded_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(entity_id,book_id,artifact_id),
 FOREIGN KEY(entity_id,book_id,source_account_id) REFERENCES banking.source_account,
 CHECK(through_date-starts_on BETWEEN 0 AND 89)
);
CREATE TRIGGER immutable BEFORE UPDATE OR DELETE ON integration.category_history_artifact
 FOR EACH ROW EXECUTE FUNCTION ledger.immutable_row();

ALTER TABLE banking.provider_category_revision ALTER COLUMN set_id DROP NOT NULL;
ALTER TABLE banking.provider_category_revision ADD COLUMN history_artifact_id uuid;
ALTER TABLE banking.provider_category_revision ADD CONSTRAINT provider_category_artifact_choice
 CHECK(num_nonnulls(set_id,history_artifact_id)=1);
ALTER TABLE banking.provider_category_revision ADD FOREIGN KEY(entity_id,book_id,history_artifact_id)
 REFERENCES integration.category_history_artifact;
REVOKE ALL ON integration.category_history_artifact FROM PUBLIC,bookkeeping_api,bookkeeping_sync;

CREATE OR REPLACE FUNCTION banking.transfer_category_payload(p banking.provider_category_revision) RETURNS jsonb
 LANGUAGE sql STABLE SET search_path=pg_catalog,pg_temp AS $$
 SELECT jsonb_build_object('entity_id',p.entity_id,'book_id',p.book_id,'source_account_id',p.source_account_id,
 'observation_id',p.observation_id,'observation_revision',p.observation_revision::text,
 'metadata_revision',p.metadata_revision::text,'recorded_at',p.recorded_at,
 'source_profile','jayburd-plaid-pfc-attribution/1','set_id',coalesce(p.set_id,p.history_artifact_id),'page_index',p.page_index,
 'source_page_sha256',p.source_page_sha256,'personal_finance_category',p.category,
 'booked_date',to_char(v.booked_date,'YYYY-MM-DD'))
 FROM banking.observation_revision v WHERE v.entity_id=p.entity_id AND v.book_id=p.book_id
 AND v.observation_id=p.observation_id AND v.revision=p.observation_revision
$$;

-- API callers supply decoded provider history only after two stable reads.
CREATE FUNCTION integration.publish_category_history(actor uuid,e uuid,b uuid,id uuid,first_day date,last_day date,pin_text text,row_text text)
 RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,pg_temp AS $$
DECLARE ctx jsonb; rows_value jsonb; r jsonb; cat jsonb; t integration.sync_stream;
        o banking.observation_revision; artifact uuid; metadata bigint;
        matched_count integer:=0; populated_count integer:=0; inserted_count integer:=0;
BEGIN
 -- Serialize competing backfills before taking the same short context locks as coverage.
 PERFORM pg_advisory_xact_lock(hashtextextended('category-history:'||e::text||':'||b::text||':'||id::text,0));
 ctx:=integration.connection_coverage_context(actor,e,b,id,first_day,last_day);
 IF ctx->'can_compare' IS DISTINCT FROM 'true'::jsonb THEN PERFORM integration.connection_ops_error('P2801'); END IF;
 IF integration.connection_json(pin_text,4096) IS DISTINCT FROM ctx->'pins' THEN PERFORM integration.connection_ops_error('P2803'); END IF;
 IF row_text IS NULL OR octet_length(row_text)>2097152 THEN PERFORM integration.connection_ops_error('P2805'); END IF;
 rows_value:=row_text::jsonb;
 IF jsonb_typeof(rows_value) IS DISTINCT FROM 'array' OR jsonb_array_length(rows_value)>1000
 THEN PERFORM integration.connection_ops_error('P2805'); END IF;
 IF EXISTS(SELECT FROM jsonb_array_elements(rows_value) z GROUP BY value->>'transaction_id' HAVING count(*)>1)
 THEN PERFORM integration.connection_ops_error('P2800'); END IF;
 SELECT * INTO STRICT t FROM integration.sync_stream WHERE entity_id=e AND book_id=b AND stream_id=id;
 FOR r IN SELECT value FROM jsonb_array_elements(rows_value) ORDER BY value->>'transaction_id' LOOP
  IF NOT EXISTS(SELECT FROM jsonb_array_elements(ctx->'currency_versions') h WHERE h->>'version_id'=r->>'currency_version_id')
    OR (r->>'date')::date NOT BETWEEN first_day AND last_day
    OR jsonb_typeof(r->'page_index') IS DISTINCT FROM 'number' OR r->>'page_index' NOT IN ('0','1')
    OR jsonb_typeof(r->'page_sha256') IS DISTINCT FROM 'string'
    OR (r->>'page_sha256') COLLATE "C" !~ '^[a-f0-9]{64}$'
  THEN PERFORM integration.connection_ops_error('P2800'); END IF;
  PERFORM integration.sync_row(r-'page_sha256'-'page_index'-'category',t.account_id,(r->>'currency_version_id')::uuid,false);
  cat:=banking.automatic_category_metadata(r->'category');
  SELECT q.* INTO o FROM banking.source_observation x JOIN banking.observation_revision q
   ON(q.entity_id,q.book_id,q.observation_id,q.revision)=(x.entity_id,x.book_id,x.observation_id,x.current_revision)
   WHERE x.entity_id=e AND x.book_id=b AND x.source_account_id=t.source_account_id AND x.namespace_id=t.namespace_id
   AND x.external_entry_id=r->>'transaction_id'
   AND q.source_state=CASE WHEN (r->>'pending')::boolean THEN 'pending' ELSE 'booked' END
   AND q.booked_date=(r->>'date')::date AND q.currency_version_id=(r->>'currency_version_id')::uuid
   AND q.amount=(r->>'amount')::numeric AND q.direction=r->>'direction'
   AND q.provider_fields->>'pending_transaction_id' IS NOT DISTINCT FROM r->>'pending_transaction_id';
  IF NOT FOUND THEN CONTINUE; END IF;
  matched_count:=matched_count+1;
  IF cat->>'primary' IS NULL THEN CONTINUE; END IF;
  populated_count:=populated_count+1;
  IF EXISTS(SELECT FROM banking.provider_category_revision p WHERE p.entity_id=e AND p.book_id=b
    AND p.observation_id=o.observation_id AND p.observation_revision=o.revision AND p.category->>'primary' IS NOT NULL)
  THEN CONTINUE; END IF;
  IF artifact IS NULL THEN
   artifact:=gen_random_uuid();
   INSERT INTO integration.category_history_artifact(entity_id,book_id,artifact_id,source_account_id,stream_id,starts_on,through_date)
    VALUES(e,b,artifact,t.source_account_id,id,first_day,last_day);
  END IF;
  SELECT coalesce(max(metadata_revision),0)+1 INTO metadata FROM banking.provider_category_revision
   WHERE entity_id=e AND book_id=b AND observation_id=o.observation_id;
  INSERT INTO banking.provider_category_revision(entity_id,book_id,source_account_id,observation_id,metadata_revision,
   observation_revision,history_artifact_id,page_index,category,source_page_sha256)
   VALUES(e,b,t.source_account_id,o.observation_id,metadata,o.revision,artifact,(r->>'page_index')::integer,cat,r->>'page_sha256');
  inserted_count:=inserted_count+1;
 END LOOP;
 RETURN jsonb_build_object('profile','plaid-category-history-v1','provider_count',jsonb_array_length(rows_value),
  'matched_count',matched_count,'matched_with_category',populated_count,'inserted_count',inserted_count,
  'start_date',first_day,'end_date',last_day);
EXCEPTION WHEN SQLSTATE 'P2600' OR SQLSTATE 'P2604' OR invalid_text_representation OR numeric_value_out_of_range
 THEN PERFORM integration.connection_ops_error('P2800');
END $$;
REVOKE ALL ON FUNCTION integration.publish_category_history(uuid,uuid,uuid,uuid,date,date,text,text)
 FROM PUBLIC,bookkeeping_sync,bookkeeping_publisher,bookkeeping_webhook,bookkeeping_observer,bookkeeping_verifier,bookkeeping_identity_operator;
GRANT EXECUTE ON FUNCTION integration.publish_category_history(uuid,uuid,uuid,uuid,date,date,text,text) TO bookkeeping_api;
COMMIT;
