-- 534: scoped API transfer and transactional source-change notification index.
BEGIN;
SET LOCAL ROLE bookkeeping_owner;
LOCK TABLE banking.source_account,banking.source_observation,banking.observation_revision IN SHARE ROW EXCLUSIVE MODE;
CREATE TABLE banking.transfer_head (
 entity_id uuid NOT NULL,book_id uuid NOT NULL,source_account_id uuid NOT NULL,
 sequence bigint NOT NULL DEFAULT 0 CHECK(sequence>=0),published_through bigint NOT NULL DEFAULT 0 CHECK(published_through BETWEEN 0 AND sequence),
 PRIMARY KEY(entity_id,book_id,source_account_id),FOREIGN KEY(entity_id,book_id,source_account_id) REFERENCES banking.source_account
);
CREATE TABLE banking.transfer_change (
 entity_id uuid NOT NULL,book_id uuid NOT NULL,source_account_id uuid NOT NULL,sequence bigint NOT NULL CHECK(sequence>0),
 kind text NOT NULL CHECK(kind IN ('transaction','source_account')),observation_id uuid,revision bigint,
 payload jsonb NOT NULL CHECK(jsonb_typeof(payload)='object' AND octet_length(payload::text)<=16384),
 recorded_at timestamptz NOT NULL DEFAULT clock_timestamp() CHECK(isfinite(recorded_at)),
 PRIMARY KEY(entity_id,book_id,source_account_id,sequence),
 FOREIGN KEY(entity_id,book_id,source_account_id) REFERENCES banking.source_account,
 FOREIGN KEY(entity_id,book_id,observation_id,revision) REFERENCES banking.observation_revision,
 CHECK((kind='transaction')=(observation_id IS NOT NULL AND revision IS NOT NULL))
);
CREATE UNIQUE INDEX transfer_revision_identity ON banking.transfer_change(entity_id,book_id,observation_id,revision) WHERE kind='transaction';
CREATE TRIGGER immutable BEFORE UPDATE OR DELETE ON banking.transfer_change FOR EACH ROW EXECUTE FUNCTION ledger.immutable_row();
CREATE TABLE banking.transfer_grant (
 grant_id uuid PRIMARY KEY,entity_id uuid NOT NULL,book_id uuid NOT NULL,source_account_id uuid NOT NULL,
 owner_id uuid NOT NULL REFERENCES ledger.principal,workload_subject text NOT NULL CHECK(workload_subject ~ '^[0-9]{10,30}$'),
 workload_email text NOT NULL CHECK(workload_email ~ '^[a-z][a-z0-9-]{4,62}@[a-z][a-z0-9-]{4,62}\.iam\.gserviceaccount\.com$'),
 expires_at timestamptz NOT NULL CHECK(isfinite(expires_at)),revoked_at timestamptz CHECK(isfinite(revoked_at)),
 request jsonb NOT NULL,created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
 FOREIGN KEY(entity_id,book_id,source_account_id) REFERENCES banking.source_account,
 CHECK(expires_at>created_at AND expires_at<=created_at+interval '60 days')
);
-- Metadata enters the same change order; money is never cast through float or JSON number.
CREATE FUNCTION banking.transfer_append(e uuid,b uuid,s uuid,k text,o uuid,r bigint,p jsonb) RETURNS void
 LANGUAGE plpgsql SET search_path=pg_catalog,pg_temp AS $$
DECLARE n bigint;
BEGIN
 INSERT INTO banking.transfer_head AS h(entity_id,book_id,source_account_id,sequence) VALUES(e,b,s,1)
 ON CONFLICT(entity_id,book_id,source_account_id) DO UPDATE SET sequence=h.sequence+1 RETURNING sequence INTO n;
 INSERT INTO banking.transfer_change(entity_id,book_id,source_account_id,sequence,kind,observation_id,revision,payload)
 VALUES(e,b,s,n,k,o,r,p);
END $$;
CREATE FUNCTION banking.transfer_revision_payload(e uuid,b uuid,o uuid,r bigint) RETURNS jsonb
 LANGUAGE sql STABLE SET search_path=pg_catalog,pg_temp AS $$
 SELECT jsonb_build_object('entity_id',e,'book_id',b,'source_account_id',x.source_account_id,
 'observation_id',o,'revision',v.revision::text,'previous_revision',v.previous_revision::text,
 'namespace_id',x.namespace_id,'external_entry_id',x.external_entry_id,'source_state',v.source_state,
 'booked_date',to_char(v.booked_date,'YYYY-MM-DD'),'direction',v.direction,'amount',v.amount::text,
 'amount_lexeme',v.amount_lexeme,'provider_amount_lexeme',v.provider_amount_lexeme,
 'description',v.description,'source_profile',v.adapter_profile,'recorded_at',v.recorded_at,
 'merchant_name',v.provider_fields->'merchant_name','pending_external_entry_id',v.provider_fields->'pending_transaction_id',
 'authorized_date',v.provider_fields->'authorized_date','transaction_datetime',v.provider_fields->'datetime',
 'authorized_datetime',v.provider_fields->'authorized_datetime','original_description',v.provider_fields->'original_description','currency',to_jsonb(c))
 FROM banking.source_observation x JOIN banking.observation_revision v USING(entity_id,book_id,observation_id)
 JOIN reference.currency c USING(currency_version_id)
 WHERE x.entity_id=e AND x.book_id=b AND x.observation_id=o AND v.revision=r
$$;
CREATE FUNCTION banking.transfer_capture() RETURNS trigger LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,pg_temp AS $$
DECLARE s uuid;p jsonb;
BEGIN
 IF TG_TABLE_NAME='observation_revision' THEN
  SELECT source_account_id INTO STRICT s FROM banking.source_observation WHERE entity_id=NEW.entity_id AND book_id=NEW.book_id AND observation_id=NEW.observation_id;
  p:=banking.transfer_revision_payload(NEW.entity_id,NEW.book_id,NEW.observation_id,NEW.revision);
  PERFORM banking.transfer_append(NEW.entity_id,NEW.book_id,s,'transaction',NEW.observation_id,NEW.revision,p);
 ELSE
  p:=jsonb_build_object('entity_id',NEW.entity_id,'book_id',NEW.book_id,'source_account_id',NEW.source_account_id,
    'ledger_account_id',NEW.ledger_account_id,'state',NEW.state,'binding_revision',NEW.binding_revision::text,'source_revision',NEW.source_revision::text,
    'book_name',(SELECT name FROM ledger.book WHERE entity_id=NEW.entity_id AND book_id=NEW.book_id),
    'entity_name',(SELECT name FROM ledger.entity WHERE entity_id=NEW.entity_id),
    'account_name',(SELECT name FROM ledger.account WHERE entity_id=NEW.entity_id AND book_id=NEW.book_id AND account_id=NEW.ledger_account_id),
    'currency',(SELECT to_jsonb(c) FROM reference.currency c WHERE currency_version_id=NEW.currency_version_id));
  PERFORM banking.transfer_append(NEW.entity_id,NEW.book_id,NEW.source_account_id,'source_account',NULL,NULL,p);
 END IF;
 RETURN NEW;
END $$;
-- Seed only already committed history while source writers are excluded by table locks.
DO $$ DECLARE r record;BEGIN
 FOR r IN SELECT o.entity_id,o.book_id,o.source_account_id,v.observation_id,v.revision
 FROM banking.source_observation o JOIN banking.observation_revision v USING(entity_id,book_id,observation_id)
 ORDER BY o.entity_id,o.book_id,o.source_account_id,v.observation_id,v.revision LOOP
  PERFORM banking.transfer_append(r.entity_id,r.book_id,r.source_account_id,'transaction',r.observation_id,r.revision,
   banking.transfer_revision_payload(r.entity_id,r.book_id,r.observation_id,r.revision));
 END LOOP;
END $$;
CREATE TRIGGER transfer_capture AFTER INSERT ON banking.observation_revision FOR EACH ROW EXECUTE FUNCTION banking.transfer_capture();
CREATE TRIGGER transfer_capture AFTER INSERT OR UPDATE ON banking.source_account FOR EACH ROW EXECUTE FUNCTION banking.transfer_capture();
-- Existing accounts receive an immutable metadata record, through the same trigger.
DO $$ DECLARE s banking.source_account;BEGIN
 FOR s IN SELECT * FROM banking.source_account ORDER BY entity_id,book_id,source_account_id LOOP
  PERFORM banking.transfer_append(s.entity_id,s.book_id,s.source_account_id,'source_account',NULL,NULL,
   jsonb_build_object('entity_id',s.entity_id,'book_id',s.book_id,'source_account_id',s.source_account_id,
   'ledger_account_id',s.ledger_account_id,'state',s.state,'binding_revision',s.binding_revision::text,'source_revision',s.source_revision::text,
   'book_name',(SELECT name FROM ledger.book WHERE entity_id=s.entity_id AND book_id=s.book_id),
   'entity_name',(SELECT name FROM ledger.entity WHERE entity_id=s.entity_id),
   'account_name',(SELECT name FROM ledger.account WHERE entity_id=s.entity_id AND book_id=s.book_id AND account_id=s.ledger_account_id),
   'currency',(SELECT to_jsonb(c) FROM reference.currency c WHERE currency_version_id=s.currency_version_id)));
 END LOOP;
END $$;
CREATE FUNCTION banking.transfer_error(code text) RETURNS void LANGUAGE plpgsql SET search_path=pg_catalog,pg_temp AS $$
BEGIN RAISE EXCEPTION USING ERRCODE=code,MESSAGE='transfer_rejected';END $$;
-- Nullable private selectors need exact keys without ledger.keys' blanket null rejection.
CREATE FUNCTION banking.transfer_keys(v jsonb,required text[]) RETURNS void LANGUAGE plpgsql SET search_path=pg_catalog,pg_temp AS $$
BEGIN
 IF jsonb_typeof(v) IS DISTINCT FROM 'object' OR NOT v ?& required THEN PERFORM banking.transfer_error('P7T00');END IF;
 IF EXISTS(SELECT FROM jsonb_object_keys(v) k WHERE NOT k=ANY(required)) THEN PERFORM banking.transfer_error('P7T00');END IF;
END $$;
CREATE FUNCTION banking.transfer_grant_guard() RETURNS trigger LANGUAGE plpgsql SET search_path=pg_catalog,pg_temp AS $$
BEGIN
 IF TG_OP='DELETE' OR (to_jsonb(NEW)-'revoked_at') IS DISTINCT FROM (to_jsonb(OLD)-'revoked_at')
 OR OLD.revoked_at IS NOT NULL AND NEW.revoked_at IS DISTINCT FROM OLD.revoked_at
 THEN PERFORM banking.transfer_error('P7T02');END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER transfer_grant_guard BEFORE UPDATE OR DELETE ON banking.transfer_grant FOR EACH ROW EXECUTE FUNCTION banking.transfer_grant_guard();
-- Delegate only by original source creator with currently effective read/import authority.
CREATE FUNCTION banking.transfer_owner(actor uuid,e uuid,b uuid,s uuid) RETURNS void LANGUAGE plpgsql SET search_path=pg_catalog,pg_temp AS $$
DECLARE source banking.source_account;
BEGIN
 source:=banking.import_authorize(actor,e,b,s,false);
 PERFORM 1 FROM ledger.membership WHERE entity_id=e AND principal_id=actor AND permission='import' AND revoked_at IS NULL FOR SHARE;
 IF NOT FOUND THEN PERFORM banking.transfer_error('P7T01');END IF;
 PERFORM 1 FROM banking.source_permission WHERE entity_id=e AND book_id=b AND source_account_id=s AND principal_id=actor AND capability='import' AND revoked_at IS NULL FOR SHARE;
 IF NOT FOUND THEN PERFORM banking.transfer_error('P7T01');END IF;
 IF source.created_by<>actor OR source.state='retired' THEN PERFORM banking.transfer_error('P7T01');END IF;
EXCEPTION WHEN SQLSTATE 'P2401' OR SQLSTATE 'P2101' OR SQLSTATE 'P2102' THEN PERFORM banking.transfer_error('P7T01');
END $$;
CREATE FUNCTION banking.authorize_transfer(actor uuid,e uuid,b uuid,raw text) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,pg_temp AS $$
DECLARE v jsonb;g banking.transfer_grant;s uuid;id uuid;expiry timestamptz;
BEGIN
 v:=integration.connection_json(raw,4096);
 PERFORM ledger.keys(v,ARRAY['grant_id','source_account_id','workload_subject','workload_email','expires_at']);
 s:=ledger.uuid_value(v->'source_account_id');id:=ledger.uuid_value(v->'grant_id');
 PERFORM banking.transfer_owner(actor,e,b,s);
 IF jsonb_typeof(v->'workload_subject') IS DISTINCT FROM 'string' OR v->>'workload_subject' !~ '^[0-9]{10,30}$'
 OR jsonb_typeof(v->'workload_email') IS DISTINCT FROM 'string' OR v->>'workload_email' !~ '^[a-z][a-z0-9-]{4,62}@[a-z][a-z0-9-]{4,62}\.iam\.gserviceaccount\.com$'
 OR jsonb_typeof(v->'expires_at') IS DISTINCT FROM 'string' OR v->>'expires_at' !~ '^[0-9]{4}-[0-9]{2}-[0-9]{2}T[0-9]{2}:[0-9]{2}:[0-9]{2}Z$' THEN PERFORM banking.transfer_error('P7T00');END IF;
 expiry:=(v->>'expires_at')::timestamptz;
 SELECT * INTO g FROM banking.transfer_grant WHERE grant_id=id;
 IF FOUND THEN
  IF g.owner_id<>actor OR g.entity_id<>e OR g.book_id<>b OR g.request<>v THEN PERFORM banking.transfer_error('P7T02');END IF;
 ELSE
  IF expiry<=clock_timestamp() OR expiry>clock_timestamp()+interval '60 days' THEN PERFORM banking.transfer_error('P7T00');END IF;
  INSERT INTO banking.transfer_grant(grant_id,entity_id,book_id,source_account_id,owner_id,workload_subject,workload_email,expires_at,request)
  VALUES(id,e,b,s,actor,v->>'workload_subject',v->>'workload_email',expiry,v) RETURNING * INTO g;
  -- A new grant wakes an initial API backfill, without changing bank facts/cursor.
  PERFORM banking.transfer_append(e,b,s,'source_account',NULL,NULL,
    (SELECT payload FROM banking.transfer_change WHERE entity_id=e AND book_id=b AND source_account_id=s AND kind='source_account' ORDER BY sequence DESC LIMIT 1));
 END IF;
 RETURN jsonb_build_object('grant_id',g.grant_id,'source_account_id',g.source_account_id,'expires_at',g.expires_at,'revoked',g.revoked_at IS NOT NULL);
END $$;
CREATE FUNCTION banking.revoke_transfer(actor uuid,e uuid,b uuid,id uuid) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,pg_temp AS $$
DECLARE g banking.transfer_grant;
BEGIN
 SELECT * INTO g FROM banking.transfer_grant WHERE grant_id=id AND entity_id=e AND book_id=b AND owner_id=actor;
 IF NOT FOUND THEN PERFORM banking.transfer_error('P7T01');END IF;
 -- An active creator may always revoke their own grant, including after source read revocation.
 PERFORM 1 FROM ledger.principal WHERE principal_id=actor AND disabled_at IS NULL FOR SHARE;
 IF NOT FOUND THEN PERFORM banking.transfer_error('P7T01');END IF;
 UPDATE banking.transfer_grant SET revoked_at=coalesce(revoked_at,clock_timestamp()) WHERE grant_id=id;
 RETURN jsonb_build_object('grant_id',id,'revoked',true);
END $$;
-- This read receives only independently Google-verified workload identity, never an actor ID.
CREATE FUNCTION banking.query_transfer(subject text,email text,e uuid,b uuid,raw text) RETURNS jsonb
 LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,pg_temp AS $$
DECLARE v jsonb;g banking.transfer_grant;head bigint;hi bigint;lo bigint:=0;n integer;mode text;start_date date;end_date date;
 token jsonb;c jsonb;rows_value jsonb;last_value bigint;has_more boolean;selector jsonb;next_token text;checkpoint text;
BEGIN
 v:=integration.connection_json(raw,8192);
 PERFORM banking.transfer_keys(v,ARRAY['profile','grant_id','mode','starts_on','through_date','cursor','limit']);
 IF v->>'profile' IS DISTINCT FROM 'analytics-transfer-v1' THEN PERFORM banking.transfer_error('P7T00');END IF;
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
  AND (mode='changes' OR x.kind='source_account' OR x.kind='transaction' AND NOT EXISTS(
   SELECT FROM banking.transfer_change newer WHERE newer.entity_id=e AND newer.book_id=b AND newer.source_account_id=g.source_account_id
   AND newer.observation_id=x.observation_id AND newer.kind='transaction' AND newer.sequence>x.sequence AND newer.sequence<=hi))
 ), page AS (
 SELECT * FROM candidates x WHERE x.sequence>lo AND (mode='changes' OR x.kind='source_account'
 OR (x.payload->>'booked_date')::date BETWEEN start_date AND end_date) ORDER BY x.sequence LIMIT n+1
 ), bounded AS (SELECT * FROM page ORDER BY sequence LIMIT n)
 SELECT coalesce(jsonb_agg(jsonb_build_object('sequence',sequence::text,'kind',kind,'record_id',
 CASE WHEN kind='transaction' THEN observation_id::text||':'||revision::text ELSE source_account_id::text||':'||sequence::text END,
 'payload',payload) ORDER BY sequence),'[]'::jsonb),coalesce(max(sequence),lo),(SELECT count(*)>n FROM page)
 INTO rows_value,last_value,has_more FROM bounded;
 IF has_more THEN next_token:=encode(convert_to(jsonb_build_object('selector',selector,'after',last_value::text,'through',hi::text)::text,'UTF8'),'hex');END IF;
 IF NOT has_more THEN checkpoint:=encode(convert_to(jsonb_build_object('selector',jsonb_build_object('grant',g.grant_id,'mode','changes','starts_on',NULL,'through_date',NULL),'after',hi::text,'through',NULL)::text,'UTF8'),'hex');END IF;
 RETURN jsonb_build_object('profile','analytics-transfer-v1','grant_id',g.grant_id,'source_account_id',g.source_account_id,
 'through',hi::text,'records',rows_value,'next_cursor',next_token,'checkpoint',checkpoint,'bank_history_guaranteed',false);
EXCEPTION WHEN SQLSTATE 'P2100' OR SQLSTATE 'P2700' OR invalid_text_representation OR datetime_field_overflow OR numeric_value_out_of_range THEN PERFORM banking.transfer_error('P7T00');
END $$;
-- Existing publisher binding/login authorizes only metadata for its own book.
CREATE FUNCTION banking.transfer_notifications(binding uuid) RETURNS jsonb LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,pg_temp AS $$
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
CREATE FUNCTION banking.ack_transfer_notification(binding uuid,s uuid,through_sequence bigint) RETURNS void LANGUAGE plpgsql SECURITY DEFINER SET search_path=pg_catalog,pg_temp AS $$
DECLARE b integration.observer_binding;
BEGIN
 b:=integration.observer_binding_lock(binding,true);
 IF NOT integration.observer_authorized(b) THEN PERFORM banking.transfer_error('P7T01');END IF;
 UPDATE banking.transfer_head SET published_through=greatest(published_through,through_sequence)
 WHERE entity_id=b.entity_id AND book_id=b.book_id AND source_account_id=s AND through_sequence BETWEEN 1 AND sequence;
 IF NOT FOUND THEN PERFORM banking.transfer_error('P7T00');END IF;
END $$;
REVOKE ALL ON banking.transfer_head,banking.transfer_change,banking.transfer_grant FROM PUBLIC,bookkeeping_api,bookkeeping_publisher,bookkeeping_sync,bookkeeping_observer,bookkeeping_webhook;
REVOKE ALL ON FUNCTION banking.transfer_append(uuid,uuid,uuid,text,uuid,bigint,jsonb),banking.transfer_revision_payload(uuid,uuid,uuid,bigint),banking.transfer_capture(),banking.transfer_error(text),banking.transfer_keys(jsonb,text[]),banking.transfer_grant_guard(),banking.transfer_owner(uuid,uuid,uuid,uuid),banking.authorize_transfer(uuid,uuid,uuid,text),banking.revoke_transfer(uuid,uuid,uuid,uuid),banking.query_transfer(text,text,uuid,uuid,text),banking.transfer_notifications(uuid),banking.ack_transfer_notification(uuid,uuid,bigint) FROM PUBLIC;
GRANT EXECUTE ON FUNCTION banking.authorize_transfer(uuid,uuid,uuid,text),banking.revoke_transfer(uuid,uuid,uuid,uuid),banking.query_transfer(text,text,uuid,uuid,text) TO bookkeeping_api;
GRANT USAGE ON SCHEMA banking TO bookkeeping_publisher;
GRANT EXECUTE ON FUNCTION banking.transfer_notifications(uuid),banking.ack_transfer_notification(uuid,uuid,bigint) TO bookkeeping_publisher;
COMMIT;
