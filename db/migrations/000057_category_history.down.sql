-- An already published history artifact remains immutable.
BEGIN;
SET LOCAL ROLE bookkeeping_owner;
LOCK TABLE banking.provider_category_revision IN ACCESS EXCLUSIVE MODE;
DO $$ BEGIN
 IF EXISTS(SELECT FROM banking.provider_category_revision WHERE history_artifact_id IS NOT NULL) THEN
  RAISE EXCEPTION 'published category history is retained';
 END IF;
END $$;
DROP FUNCTION integration.publish_category_history(uuid,uuid,uuid,uuid,date,date,text,text);
CREATE OR REPLACE FUNCTION banking.transfer_category_payload(p banking.provider_category_revision) RETURNS jsonb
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
ALTER TABLE banking.provider_category_revision DROP CONSTRAINT provider_category_artifact_choice;
ALTER TABLE banking.provider_category_revision DROP COLUMN history_artifact_id;
ALTER TABLE banking.provider_category_revision ALTER COLUMN set_id SET NOT NULL;
DROP TABLE integration.category_history_artifact;
COMMIT;
