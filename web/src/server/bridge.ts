/** Runtime routing is fixed by the operator, never by request headers, URL parameters or ADC. */
type BridgeConfig = { api: string; origin: string; cloud: boolean };
type Transport = typeof fetch;
const limit = 1 << 20;
const tokenPattern = /^[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+\.[A-Za-z0-9_-]+$/;
const uuid = '[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}';
const commandAction = new RegExp(`^/v1/commands/${uuid}/(?:execute|cancel|acknowledge)$`, 'i');
const inaccessibleCommandAction = '/v1/commands/pending/clear';
const bookPath = `/v1/entities/${uuid}/books/${uuid}`;
// Connection paths are case-sensitive canonical UUID routes, matching the Go boundary.
const connectionRead = new RegExp(`^${bookPath}/(?:connections|connection-attempts(?:/${uuid}(?:/registration)?)?|connections/streams/${uuid}/status)$`);
// Coverage and idempotent category backfill use bounded JSON with no caller key.
const boundedStreamPost = new RegExp(`^${bookPath}/connections/streams/${uuid}/(?:coverage|category-backfill)$`);
const connectionWrite = new RegExp(`^${bookPath}/(?:connection-attempts|connection-attempts/${uuid}/(?:execute|complete|reconcile|abandon|bindings|registration)|connections/streams/${uuid}/(?:disconnect|operations|renew-approval))$`);
// Selection preparation has a smaller closed JSON boundary than provider handoffs.
const registrationPreparation = new RegExp(`^${bookPath}/connection-attempts/${uuid}/registration$`);
// Private search values travel only in a bounded no-store POST read body.
const reviewQuery = new RegExp(`^${bookPath}/(?:review-items|source-activity)/query$`);
// Only owner grant controls pass through the human gateway; workloads read the API directly.
const transferOwner = new RegExp(`^${bookPath}/transaction-transfers/grants(?:/${uuid}/revoke)?$`);
// Configuration carries its own body key; no automatic execution route exists.
const accountingPolicy = new RegExp(`^${bookPath}/automatic-accounting$`);
const accountingStatus = new RegExp(`^${bookPath}/automatic-accounting/status$`);
const accountingRoute = (path: string) => accountingPolicy.test(path) || accountingStatus.test(path);
// Private collection commands carry their persisted identity in a closed JSON body.
const collectionPath = `/v[123]/collections/${uuid}`;
const collectionRead = new RegExp(`^${collectionPath}/(?:taxonomy|label-commands/pending)$`);
const collectionQuery = new RegExp(`^${collectionPath}/review/query$`);
const collectionPreview = new RegExp(`^${collectionPath}/labels/preview$`);
const collectionPrepare = new RegExp(`^${collectionPath}/label-commands$`);
const collectionTransition = new RegExp(`^${collectionPath}/label-commands/${uuid}/(?:execute|cancel|acknowledge)$`);
// Automatic settings remain one v1 private route; trusted worker results are never browser-addressable.
const collectionAutomation = new RegExp(`^/v1/collections/${uuid}/automation$`);
// v3 adds richer reads/rules; old command recovery keeps its explicit version.
const collectionV3Read = new RegExp(`^/v3/collections/${uuid}/taxonomy$`);
const collectionV3Query = new RegExp(`^/v3/collections/${uuid}/review/(?:query|detail)$`);
const collectionActivation = '/v1/collection-activation/adopt';
// Self-service onboarding has global recovery before a private workspace exists.
const onboardingRoot = '/v1/collection-onboarding';
const onboardingRead = new RegExp(`^${onboardingRoot}(?:/commands/pending)?$`);
const onboardingWrite = new RegExp(`^${onboardingRoot}/(?:previews|commands|commands/${uuid}/(?:execute|cancel|acknowledge)|recovery/clear)$`);
/** Exact private route membership prevents unrelated POSTs inheriting body-key semantics. */
function collectionRoute(path: string): boolean {
  return collectionAutomation.test(path) || onboardingRead.test(path) || onboardingWrite.test(path) || path === '/v1/collection' || path === '/v1/collection-recovery' || path === '/v1/collection-recovery/clear' || path === collectionActivation || collectionV3Read.test(path) || collectionV3Query.test(path) || collectionRead.test(path) || collectionQuery.test(path) || collectionPreview.test(path) || collectionPrepare.test(path) || collectionTransition.test(path);
}
/** Taxonomy editions have a larger bounded preview than a selection/query/transition. */
function collectionBodyLimit(path: string): number {
  return path === onboardingRoot + '/previews' ? 8192 : path === onboardingRoot + '/commands' ? 4096 : collectionPreview.test(path) ? 524288 : collectionQuery.test(path) || collectionV3Query.test(path) ? 8192 : collectionPrepare.test(path) ? 4096 : 1024;
}
const connectionAction = new RegExp(`^${bookPath}/connection-attempts/${uuid}/(?:execute|complete|reconcile|abandon)$`);
const reportPath = new RegExp(`^${bookPath}/reports/(trial-balance|general-ledger|balance-sheet|profit-and-loss)$`, 'i');

const exportPath = new RegExp(`^${bookPath}/reports/(trial-balance|general-ledger|balance-sheet|profit-and-loss)/export\\.csv$`, 'i');
const journalReportPath = new RegExp(`^${bookPath}/reports/general-ledger/journals/${uuid}$`, 'i');

/** Read only named configuration and reject ambiguous transport or ambient credential overrides. */
function configuration(env: Record<string, string | undefined>): BridgeConfig {
  if (['GOOGLE_APPLICATION_CREDENTIALS', 'GCE_METADATA_HOST', 'GCE_METADATA_IP', 'FIREBASE_AUTH_EMULATOR_HOST'].some(name => env[name] !== undefined)) throw new Error('configuration');
  const cloud = env.BOOKKEEPING_API_MODE === 'cloud-run';
  if (!cloud && (env.BOOKKEEPING_API_MODE !== 'loopback' || env.K_SERVICE !== undefined)) throw new Error('configuration');
  const api = new URL(env.BOOKKEEPING_API_ORIGIN ?? '');
  const origin = new URL(env.BOOKKEEPING_PUBLIC_ORIGIN ?? '');
  for (const url of [api, origin]) {
    if (url.username || url.password || url.pathname !== '/' || url.search || url.hash) throw new Error('configuration');
    if (cloud ? url.protocol !== 'https:' || !!url.port : url.protocol !== 'http:' || !['127.0.0.1', 'localhost'].includes(url.hostname)) throw new Error('configuration');
  }
  if (cloud && !/^[a-z0-9-]+(?:\.[a-z0-9-]+)*\.run\.app$/.test(api.hostname)) throw new Error('configuration');
  if (api.origin === origin.origin) throw new Error('configuration');
  return {api: api.origin, origin: origin.origin, cloud};
}

/** Permit only currently implemented bookkeeping routes; deferred close/admin paths stay unavailable. */
function allowed(url: URL, method: string): boolean {
  if (url.pathname.length + url.search.length > 4096) return false;
  if (transferOwner.test(url.pathname)) return method === 'POST' && !url.href.includes('?') && !url.hash;
  if (accountingRoute(url.pathname)) return !url.href.includes('?') && !url.hash && (method === 'GET' || method === 'POST' && accountingPolicy.test(url.pathname));
  if (collectionRoute(url.pathname)) {
    if (url.href.includes('?') || url.hash) return false;
    return method === 'GET' ? collectionAutomation.test(url.pathname) || onboardingRead.test(url.pathname) || url.pathname === '/v1/collection' || url.pathname === '/v1/collection-recovery' || collectionRead.test(url.pathname) || collectionV3Read.test(url.pathname) : method === 'POST' && (collectionAutomation.test(url.pathname) || onboardingWrite.test(url.pathname) || url.pathname === '/v1/collection-recovery/clear' || url.pathname === collectionActivation || collectionV3Query.test(url.pathname) || collectionQuery.test(url.pathname) || collectionPreview.test(url.pathname) || collectionPrepare.test(url.pathname) || collectionTransition.test(url.pathname));
  }
  // Discovery permits only bounded, duplicate-free keyset parameters.
  if (method === 'GET' && new RegExp(`^${bookPath}/connection-attempts$`).test(url.pathname)) {
    if (url.hash || (url.href.includes('?') && !url.search) || /%(?![0-9a-f]{2})/i.test(url.search)) return false;
    const seen = new Set<string>();
    for (const [key, value] of url.searchParams) {
      if (seen.has(key)) return false;
      seen.add(key);
      if (key === 'limit') { if (!/^[1-9][0-9]{0,2}$/.test(value) || Number(value) > 100) return false; }
      else if (key === 'before') { if (!new RegExp(`^${uuid}$`).test(value) || value === '00000000-0000-0000-0000-000000000000') return false; }
      else return false;
    }
    return true;
  }
  if (connectionRead.test(url.pathname) || connectionWrite.test(url.pathname) || boundedStreamPost.test(url.pathname)) {
    return !url.href.includes('?') && !url.hash &&
      (method === 'GET' && connectionRead.test(url.pathname) || method === 'POST' && (connectionWrite.test(url.pathname) || boundedStreamPost.test(url.pathname)));
  }
  if (method === 'GET' && new RegExp(`^${bookPath}/trial-balance$`, 'i').test(url.pathname)) {
    return [...url.searchParams.keys()].length === 1 && /^\d{4}-\d{2}-\d{2}$/.test(url.searchParams.get('through_date') ?? '');
  }
  if (method === 'GET' && (reportPath.test(url.pathname) || exportPath.test(url.pathname) || journalReportPath.test(url.pathname))) {
    const csv = exportPath.test(url.pathname);
    const journal = journalReportPath.test(url.pathname);
    if ((csv || journal) && !url.searchParams.has('snapshot_revision')) return false;
    if (csv && (url.searchParams.has('cursor') || url.searchParams.has('limit'))) return false;
    if (journal && (['account_id','starts_on','ends_before','line_number','snapshot_revision'].some(key=>!url.searchParams.has(key)) || [...url.searchParams.keys()].some(key=>!['account_id','starts_on','ends_before','line_number','snapshot_revision'].includes(key)))) return false;
    // The API validates accounting semantics; the bridge bounds the named wire surface.
    if (/%(?![0-9a-f]{2})/i.test(url.search)) return false;
    const seen = new Set<string>();
    for (const [key, value] of url.searchParams) {
      if (seen.has(key)) return false;
      seen.add(key);
      if (['through_date', 'starts_on', 'ends_before', 'compare_through_date', 'compare_starts_on', 'compare_ends_before'].includes(key)) {
        if (!/^\d{4}-\d{2}-\d{2}$/.test(value)) return false;
      } else if (key === 'account_id') {
        if (!new RegExp(`^${uuid}$`, 'i').test(value)) return false;
      } else if (key === 'snapshot_revision') {
        if (!/^(0|[1-9][0-9]{0,18})$/.test(value)) return false;
      } else if (key === 'line_number' && journal) {
        if (!/^[1-9][0-9]{0,3}$/.test(value) || Number(value) > 1000) return false;
      } else if (key === 'limit') {
        if (!/^[1-9][0-9]{0,2}$/.test(value) || Number(value) > 500) return false;
      } else if (key === 'cursor') {
        if (!/^[A-Za-z0-9_-]{1,2048}$/.test(value)) return false;
      } else return false;
    }
    return true;
  }
  if (
    method === "GET" &&
    new RegExp(`^${bookPath}/review-items$`, "i").test(url.pathname)
  ) {
    if (
      /%(?![0-9a-f]{2})/i.test(url.search) ||
      !url.searchParams.has("source_account_id")
    )
      return false;
    const seen = new Set<string>();
    for (const [key, value] of url.searchParams) {
      if (seen.has(key) || !value) return false;
      seen.add(key);
      if (key === "source_account_id") {
        if (!new RegExp(`^${uuid}$`).test(value)) return false;
      } else if (key === "state") {
        if (
          !["needs_review", "overlap_hold", "correction_hold", "draft_ready", "posted"].includes(
            value,
          )
        )
          return false;
      } else if (key === "limit") {
        if (!/^[1-9][0-9]{0,2}$/.test(value) || Number(value) > 100)
          return false;
      } else if (key === "sort") {
        if (!["date", "description", "direction", "amount", "status"].includes(value)) return false;
      } else if (key === "order") {
        if (!["asc", "desc"].includes(value)) return false;
      } else if (key === "cursor") {
        if (value.length > 2048) return false;
      } else return false;
    }
    return url.searchParams.has("sort") === url.searchParams.has("order");
  }
  if (
    !url.search &&
    method === "GET" &&
    new RegExp(
      `^${bookPath}/(?:sources|review-items/${uuid}(?:/categories)?)$`,
      "i",
    ).test(url.pathname)
  )
    return true;
  if (
    !url.search &&
    method === "POST" &&
    new RegExp(`^${bookPath}/review-items/${uuid}/drafts$`, "i").test(
      url.pathname,
    )
  )
    return true;
  if (url.search) return false;
  if (method === 'POST' && reviewQuery.test(url.pathname)) return !url.href.includes('?') && !url.hash;
  return method === 'GET' && (url.pathname === '/v1/workspace' || url.pathname === '/v1/commands/pending' || new RegExp(`^${bookPath}/journals/${uuid}$`, 'i').test(url.pathname)) ||
    method === 'POST' && (url.pathname === '/v1/setup' || url.pathname === '/v1/commands' || url.pathname === inaccessibleCommandAction || commandAction.test(url.pathname) || new RegExp(`^${bookPath}/journals(?:/${uuid}/reversals)?$`, 'i').test(url.pathname));
}

/** Bound streamed bodies and enforce cancellation even if an upstream stalls between chunks. */
async function read(stream: ReadableStream<Uint8Array> | null, maximum: number, signal: AbortSignal): Promise<Uint8Array> {
  if (!stream) return new Uint8Array();
  const reader = stream.getReader();
  const buffer = new Uint8Array(maximum);
  let length = 0;
  const abort = () => { void reader.cancel().catch(() => {}); };
  signal.addEventListener('abort', abort, {once: true});
  try {
    signal.throwIfAborted();
    while (true) {
      const {done, value} = await reader.read();
      signal.throwIfAborted();
      if (done) break;
      length += value.byteLength;
      if (length > maximum) throw new RangeError('body limit');
      buffer.set(value, length - value.byteLength);
    }
    return buffer.slice(0, length);
  } finally {
    signal.removeEventListener('abort', abort);
    void reader.cancel().catch(() => {});
    reader.releaseLock();
  }
}

/** Fixed errors never relay provider messages, tokens, cookies or financial descriptions. */
function failure(status: number): Response {
  return Response.json({type: 'about:blank', title: 'Request unavailable', status}, {
    status, headers: {'Cache-Control': 'no-store', 'Content-Type': 'application/problem+json'},
  });
}

/** Only the fixed metadata endpoint can supply the service token; no redirects, files or fallback credentials. */
async function serviceToken(api: string, transport: Transport, signal: AbortSignal): Promise<string> {
  const endpoint = new URL('http://metadata.google.internal/computeMetadata/v1/instance/service-accounts/default/identity');
  endpoint.searchParams.set('audience', api);
  const deadline = AbortSignal.any([signal, AbortSignal.timeout(3000)]);
  const response = await transport(endpoint, {headers: {'Metadata-Flavor': 'Google'}, cache: 'no-store', redirect: 'error', signal: deadline});
  if (!response.ok || response.headers.get('Metadata-Flavor') !== 'Google') {
    void response.body?.cancel(); throw new Error('metadata');
  }
  const token = new TextDecoder().decode(await read(response.body, 16384, deadline));
  if (!tokenPattern.test(token)) throw new Error('metadata');
  return token;
}

/** A process-local admission bound complements Cloud Run limits; tests inject transport without a runtime bypass. */
export function createBridge(transport: Transport = fetch, environment: () => Record<string, string | undefined> = () => process.env) {
  let active = 0;
  return async function forward(request: Request): Promise<Response> {
    if (active >= 32) return failure(503);
    active++;
    try {
      let config: BridgeConfig;
      try { config = configuration(environment()); } catch { return failure(503); }
      const url = new URL(request.url);
      if (!allowed(url, request.method)) return failure(404);
      const origin = request.headers.get('Origin');
      const site = request.headers.get('Sec-Fetch-Site');
      if (origin !== null && origin !== config.origin || site !== null && site !== 'same-origin') return failure(403);
      const bearer = request.headers.get('Authorization') ?? '';
      if (bearer.length > 16384 || !bearer.startsWith('Bearer ') || !tokenPattern.test(bearer.slice(7))) return failure(401);
      const accounting = accountingRoute(url.pathname);
      if (accounting && (request.headers.has('Idempotency-Key') || request.headers.has('Content-Encoding'))) return failure(400);
      if (accounting && request.method === 'GET' && request.headers.has('Content-Length') && request.headers.get('Content-Length') !== '0') return failure(400);
      const collection = collectionRoute(url.pathname);
      if (collection && (request.headers.has('Idempotency-Key') || request.headers.has('Content-Encoding'))) return failure(400);
      if (collectionAutomation.test(url.pathname) && request.method === 'GET' && request.headers.has('Content-Length') && request.headers.get('Content-Length') !== '0') return failure(400);
      const signal = AbortSignal.any([request.signal, AbortSignal.timeout(12000)]);
      const csv = exportPath.test(url.pathname);
      const headers = new Headers({Authorization: bearer, Origin: config.origin, Accept: csv ? 'text/csv' : 'application/json'});
      let body: Uint8Array | undefined;
      if (request.method === 'POST') {
        if (accounting && request.headers.get('Content-Type') !== 'application/json') return failure(415);
        if (!/^application\/json(?:\s*;\s*charset=utf-8)?$/i.test(request.headers.get('Content-Type') ?? '')) return failure(415);
        if (registrationPreparation.test(url.pathname) && ((request.headers.get('Content-Type') ?? '').toLowerCase() !== 'application/json' || request.headers.has('Content-Encoding'))) return failure(400);
        // Durable command and connection transitions carry their own persisted operation identity.
        const key = request.headers.get('Idempotency-Key');
        if ((transferOwner.test(url.pathname) || reviewQuery.test(url.pathname) || boundedStreamPost.test(url.pathname) || collection) && (key !== null || request.headers.has('Content-Encoding') || request.headers.get('Content-Type') !== 'application/json')) return failure(400);
        if (!transferOwner.test(url.pathname) && !accounting && !collection && !reviewQuery.test(url.pathname) && !boundedStreamPost.test(url.pathname) && (key !== null || !(url.pathname === inaccessibleCommandAction || commandAction.test(url.pathname) || connectionAction.test(url.pathname))) && !/^[A-Za-z0-9._:-]{1,128}$/.test(key ?? '')) return failure(400);
        headers.set('Content-Type', 'application/json');
        if (key !== null) headers.set('Idempotency-Key', key);
        try { body = await read(request.body, transferOwner.test(url.pathname) ? 8192 : accounting ? 128 << 10 : collection ? collectionBodyLimit(url.pathname) : boundedStreamPost.test(url.pathname) ? 512 : reviewQuery.test(url.pathname) ? 8192 : registrationPreparation.test(url.pathname) ? 16 << 10 : connectionWrite.test(url.pathname) ? 32 << 10 : limit, signal); } catch (error) { return failure(error instanceof RangeError ? 413 : 504); }
      } else if (request.body !== null) return failure(400);
      if (config.cloud) headers.set('X-Serverless-Authorization', `Bearer ${await serviceToken(config.api, transport, signal)}`);
      const upstream = await transport(config.api + url.pathname + url.search, {
        method: request.method, headers, body: body as BodyInit | undefined, redirect: 'manual', cache: 'no-store', signal,
      });
      if (!upstream.ok) {
        // Preserve one reviewed category-read code while discarding every raw diagnostic field.
        if (request.method === 'GET' && new RegExp(`^${bookPath}/review-items/${uuid}/categories$`).test(url.pathname) && upstream.status === 422 && /^application\/problem\+json(?:\s*;.*)?$/i.test(upstream.headers.get('Content-Type') ?? '')) {
          try {
            const bytes = await read(upstream.body, 2048, signal);
            const value: unknown = JSON.parse(new TextDecoder('utf-8', {fatal:true}).decode(bytes));
            if (value !== null && typeof value === 'object' && !Array.isArray(value) && 'code' in value && value.code === 'unsupported_policy') return new Response('{"code":"unsupported_policy"}', {status:422, headers:{'Content-Type':'application/problem+json','Cache-Control':'no-store','X-Content-Type-Options':'nosniff'}});
          } catch { /* Invalid/oversized diagnostics retain only the original safe status. */ }
        }
        void upstream.body?.cancel();
        return failure([400,401,403,404,409,413,415,422,429,503,504].includes(upstream.status) ? upstream.status : 502);
      }
      if (csv) {
        if (upstream.status !== 200 || upstream.headers.get('Content-Type') !== 'text/csv; charset=utf-8; header=present') {
          void upstream.body?.cancel(); return failure(502);
        }
        const bytes = await read(upstream.body, 10 * limit, signal);
        new TextDecoder('utf-8', {fatal:true}).decode(bytes);
        return new Response(bytes as BodyInit, {status:200,headers:{'Content-Type':'text/csv; charset=utf-8; header=present','Content-Disposition':'attachment; filename="financial-reporting-review.csv"','Cache-Control':'no-store','X-Content-Type-Options':'nosniff'}});
      }
      if (!/^application\/json(?:\s*;.*)?$/i.test(upstream.headers.get('Content-Type') ?? '') || ![200,201].includes(upstream.status)) {
        void upstream.body?.cancel(); return failure(502);
      }
      const bytes = await read(upstream.body, (reportPath.test(url.pathname) || journalReportPath.test(url.pathname)) ? 2 * limit : limit, signal);
      // Validate framing, retaining original bytes so exact decimal strings and receipts never change.
      JSON.parse(new TextDecoder('utf-8', {fatal:true}).decode(bytes));
      return new Response(bytes as BodyInit, {status: upstream.status, headers: {'Content-Type':'application/json', 'Cache-Control':'no-store', 'X-Content-Type-Options':'nosniff'}});
    } catch { return failure(502); }
    finally { active--; }
  };
}
