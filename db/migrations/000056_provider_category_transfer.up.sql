-- 542: independently identified PFC evidence; immutable financial v1 facts remain unchanged.
BEGIN;
SET LOCAL ROLE bookkeeping_owner;
LOCK TABLE banking.provider_category_revision,banking.transfer_change IN SHARE ROW EXCLUSIVE MODE;
ALTER TABLE banking.transfer_change DROP CONSTRAINT transfer_change_kind_check;
ALTER TABLE banking.transfer_change ADD CONSTRAINT transfer_change_kind_check CHECK(kind IN ('transaction','source_account','provider_category'));
ALTER TABLE banking.transfer_change DROP CONSTRAINT transfer_change_check;
ALTER TABLE banking.transfer_change ADD CONSTRAINT transfer_change_check CHECK(
 (kind IN ('transaction','provider_category'))=(observation_id IS NOT NULL AND revision IS NOT NULL));
CREATE UNIQUE INDEX transfer_category_identity ON banking.transfer_change(entity_id,book_id,observation_id,(payload->>'metadata_revision')) WHERE kind='provider_category';
-- Both current publication and retained-sidecar seeding use one provenance mapping.
CREATE FUNCTION banking.transfer_category_payload(p banking.provider_category_revision) RETURNS jsonb
 LANGUAGE sql STABLE SET search_path=pg_catalog,pg_temp AS $$
 SELECT jsonb_build_object('entity_id',p.entity_id,'book_id',p.book_id,'source_account_id',p.source_account_id,
 'observation_id',p.observation_id,'observation_revision',p.observation_revision::text,
 'metadata_revision',p.metadata_revision::text,'recorded_at',p.recorded_at,
 'source_profile','jayburd-plaid-pfc-attribution/1','set_id',p.set_id,'page_index',p.page_index,
 'source_page_sha256',p.source_page_sha256,'personal_finance_category',p.category,
 'booked_date',to_char(v.booked_date,'YYYY-MM-DD'))
 FROM banking.observation_revision v WHERE v.entity_id=p.entity_id AND v.book_id=p.book_id
 AND v.observation_id=p.observation_id AND v.revision=p.observation_revision
$$;
CREATE FUNCTION banking.transfer_category_capture() RETURNS trigger
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,pg_temp AS $$
BEGIN
 PERFORM banking.transfer_append(NEW.entity_id,NEW.book_id,NEW.source_account_id,'provider_category',
 NEW.observation_id,NEW.observation_revision,banking.transfer_category_payload(NEW));
 RETURN NEW;
END $$;
CREATE TRIGGER transfer_category_capture AFTER INSERT ON banking.provider_category_revision
 FOR EACH ROW EXECUTE FUNCTION banking.transfer_category_capture();
-- No raw evidence read, source revision rewrite, provider call or bank cursor change.
DO $$ DECLARE p banking.provider_category_revision;BEGIN
 FOR p IN SELECT * FROM banking.provider_category_revision ORDER BY entity_id,book_id,source_account_id,observation_id,metadata_revision LOOP
  PERFORM banking.transfer_append(p.entity_id,p.book_id,p.source_account_id,'provider_category',p.observation_id,
   p.observation_revision,banking.transfer_category_payload(p));
 END LOOP;
END $$;
CREATE OR REPLACE FUNCTION banking.query_transfer(subject text,email text,e uuid,b uuid,raw text) RETURNS jsonb
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,pg_temp AS $$
DECLARE v jsonb;g banking.transfer_grant;head bigint;hi bigint;lo bigint:=0;n integer;mode text;start_date date;end_date date;
 token jsonb;c jsonb;rows_value jsonb;last_value bigint;has_more boolean;selector jsonb;next_token text;checkpoint text;
BEGIN
 v:=integration.connection_json(raw,8192);
 PERFORM banking.transfer_keys(v,ARRAY['profile','grant_id','mode','starts_on','through_date','cursor','limit']);
 IF v->>'profile' IS NULL OR v->>'profile' NOT IN ('analytics-transfer-v1','analytics-transfer-v2') THEN PERFORM banking.transfer_error('P7T00');END IF;
 SELECT * INTO g FROM banking.transfer_grant WHERE grant_id=ledger.uuid_value(v->'grant_id') AND entity_id=e AND book_id=b
 AND workload_subject=subject AND workload_email=email AND revoked_at IS NULL AND expires_at>clock_timestamp();
 IF NOT FOUND THEN PERFORM banking.transfer_error('P7T01');END IF;
 PERFORM banking.transfer_owner(g.owner_id,e,b,g.source_account_id);
 -- Revocation shares the grant lock with every page; authorization always precedes cursors.
 PERFORM 1 FROM banking.transfer_grant WHERE grant_id=g.grant_id AND revoked_at IS NULL AND expires_at>clock_timestamp() FOR SHARE;
 IF NOT FOUND THEN PERFORM banking.transfer_error('P7T01');END IF;
 mode:=v->>'mode';
 IF jsonb_typeof(v->'mode') IS DISTINCT FROM 'string' OR mode NOT IN ('inventory','changes') OR jsonb_typeof(v->'limit') IS DISTINCT FROM 'number' OR v->>'limit' !~ '^[1-9][0-9]{0,2}$' THEN PERFORM banking.transfer_error('P7T00');END IF;
 n:=(v->>'limit')::integer;IF n>100 THEN PERFORM banking.transfer_error('P7T00');END IF;
 IF mode='inventory' THEN
  IF jsonb_typeof(v->'starts_on') IS DISTINCT FROM 'string' OR jsonb_typeof(v->'through_date') IS DISTINCT FROM 'string' OR v->>'starts_on' !~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' OR v->>'through_date' !~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}$' THEN PERFORM banking.transfer_error('P7T00');END IF;
  start_date:=(v->>'starts_on')::date;end_date:=(v->>'through_date')::date;
  IF start_date>end_date OR end_date-start_date>59 THEN PERFORM banking.transfer_error('P7T00');END IF;
 ELSE
  IF v->'starts_on'<>'null'::jsonb OR v->'through_date'<>'null'::jsonb THEN PERFORM banking.transfer_error('P7T00');END IF;
 END IF;
 selector:=jsonb_build_object('grant',g.grant_id,'mode',mode,'starts_on',v->'starts_on','through_date',v->'through_date');
 IF v->>'profile'='analytics-transfer-v2' THEN selector:=selector||jsonb_build_object('profile','analytics-transfer-v2');END IF;
 SELECT sequence INTO head FROM banking.transfer_head WHERE entity_id=e AND book_id=b AND source_account_id=g.source_account_id;
 head:=coalesce(head,0);hi:=head;
 IF v->'cursor'<>'null'::jsonb THEN
  IF jsonb_typeof(v->'cursor')<>'string' OR length(v->>'cursor')>4096 OR v->>'cursor' !~ '^([a-f0-9]{2})+$' THEN PERFORM banking.transfer_error('P7T00');END IF;
  BEGIN token:=integration.connection_json(convert_from(decode(v->>'cursor','hex'),'UTF8'),4096);EXCEPTION WHEN OTHERS THEN PERFORM banking.transfer_error('P7T00');END;
  PERFORM banking.transfer_keys(token,ARRAY['selector','after','through']);
  IF token->'selector'<>selector OR jsonb_typeof(token->'after') IS DISTINCT FROM 'string' OR token->>'after' !~ '^(0|[1-9][0-9]{0,18})$' THEN PERFORM banking.transfer_error('P7T00');END IF;
  lo:=(token->>'after')::bigint;
  IF token->'through'<>'null'::jsonb THEN
   IF token->>'through' !~ '^(0|[1-9][0-9]{0,18})$' THEN PERFORM banking.transfer_error('P7T00');END IF;
   hi:=(token->>'through')::bigint;
  ELSIF mode<>'changes' THEN PERFORM banking.transfer_error('P7T00');END IF;
 END IF;
 IF lo>hi OR hi>head THEN PERFORM banking.transfer_error('P7T03');END IF;
 WITH candidates AS (
  SELECT x.* FROM banking.transfer_change x WHERE x.entity_id=e AND x.book_id=b AND x.source_account_id=g.source_account_id AND x.sequence<=hi
  AND (v->>'profile'='analytics-transfer-v2' OR x.kind<>'provider_category')
  AND (mode='changes' OR x.kind IN ('source_account','provider_category') OR x.kind='transaction' AND NOT EXISTS(
   SELECT FROM banking.transfer_change newer WHERE newer.entity_id=e AND newer.book_id=b AND newer.source_account_id=g.source_account_id
   AND newer.observation_id=x.observation_id AND newer.kind='transaction' AND newer.sequence>x.sequence AND newer.sequence<=hi))
 ), page AS (
 SELECT * FROM candidates x WHERE x.sequence>lo AND (mode='changes' OR x.kind IN ('source_account','provider_category')
 OR (x.payload->>'booked_date')::date BETWEEN start_date AND end_date) ORDER BY x.sequence LIMIT n+1
 ), bounded AS (SELECT * FROM page ORDER BY sequence LIMIT n)
 SELECT coalesce(jsonb_agg(jsonb_build_object('sequence',sequence::text,'kind',kind,'record_id',
 CASE WHEN kind='transaction' THEN observation_id::text||':'||revision::text WHEN kind='provider_category' THEN observation_id::text||':pfc:'||(payload->>'metadata_revision') ELSE source_account_id::text||':'||sequence::text END,
 'payload',payload) ORDER BY sequence),'[]'::jsonb),coalesce(max(sequence),lo),(SELECT count(*)>n FROM page)
 INTO rows_value,last_value,has_more FROM bounded;
 IF has_more THEN next_token:=encode(convert_to(jsonb_build_object('selector',selector,'after',last_value::text,'through',hi::text)::text,'UTF8'),'hex');END IF;
 IF NOT has_more THEN checkpoint:=encode(convert_to(jsonb_build_object('selector',jsonb_build_object('grant',g.grant_id,'mode','changes','starts_on',NULL,'through_date',NULL)||CASE WHEN v->>'profile'='analytics-transfer-v2' THEN jsonb_build_object('profile','analytics-transfer-v2') ELSE '{}'::jsonb END,'after',hi::text,'through',NULL)::text,'UTF8'),'hex');END IF;
 RETURN jsonb_build_object('profile',v->>'profile','grant_id',g.grant_id,'source_account_id',g.source_account_id,
 'through',hi::text,'records',rows_value,'next_cursor',next_token,'checkpoint',checkpoint,'bank_history_guaranteed',false);
EXCEPTION WHEN SQLSTATE 'P2100' OR SQLSTATE 'P2700' OR invalid_text_representation OR datetime_field_overflow OR numeric_value_out_of_range THEN PERFORM banking.transfer_error('P7T00');
END $$;

REVOKE ALL ON FUNCTION banking.transfer_category_payload(banking.provider_category_revision),banking.transfer_category_capture()
 FROM PUBLIC,bookkeeping_api,bookkeeping_sync,bookkeeping_webhook,bookkeeping_observer,bookkeeping_publisher,bookkeeping_verifier,bookkeeping_identity_operator;
COMMIT;
