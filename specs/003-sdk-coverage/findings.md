# Findings: spec 003 fail records (GOAL 14)

Perimeter commit f3cbf08f2959782e496a37b97cda0b94497e4def (checkout %TEMP%\perimeter-research\confidential-agent-monitor,
read only). Perimeter source is cited by file and line; copies of the cited files are in `.scratch/g14-perimeter/`.
A record is classified **Perimeter behaviour** when the pinned SDK sends a request its own API accepts as written and
the Perimeter's preset at f3cbf08 does not match it to the expected operation, and **harness defect** when the harness
built a request the SDK's API does not accept (a required value missing or malformed).

## Perimeter matching rules used below

- Body kind (connector/web/preset.go:224-268, http.go:29-38 and 325-370): an operation with no `body` field has body
  kind `none` and matches only a request with an empty body; `json` needs a non-empty body with a JSON media type that
  decodes; a multipart/form-data body has kind `opaque`, which only an operation with body `any` matches. Checked with
  parallax grounded_verify against the copies in `.scratch/g14-perimeter/` (supported, confidence 1).
- Body selectors (core/facts/select.go:26-33, preset.go:692): after an operation matches, each scope value read from
  the body must be present with its type unless marked optional, else "the request has no <name> of the expected
  type". `request` (from body, at "", type object) is the whole body as an object.
- Query (preset.go:219-222): a query key the operation does not declare, with no open parameters, makes the operation
  not match.
- Trailing slash (preset.go:430-445): a request path is also tried with a trailing "/" only when the preset sets
  `trailing_slash`; connector/catalog/presets/aws_ses.json does not set it (5 presets do).

## GOAL 13 fail records not analysed in GOAL 13 (30)

Requests recorded with the GOAL 13 harness (commit 53ab7fd) through an in-process recorder, first request of each call
(`.scratch/probe/g14req/main.go`, output `.scratch/g14-requests.jsonl`). Each call has 2 records, one per credential
variant (unrecognized, placeholder), both under the shipped connection config, both with the same request.

| Preset | SDK method | Request | Query | Content type | Body keys | Preset operations compared | Records | Classification (cause) |
|---|---|---|---|---|---|---|---|---|
| openai | AudioVoiceService.New | POST api.openai.com/v1/audio/voices | none | multipart/form-data | audio_sample, consent, name (multipart parts) | `createVoice` POST /v1/audio/voices, body json, body selectors name (string), request (object) | 2 | Perimeter behaviour (multipart) |
| openai | BetaAgentAutomationService.New | POST api.openai.com/v1/agents/automations | none | application/json | `null` | `createAgentAutomation` POST /v1/agents/automations, body json, body selectors request (object) | 2 | harness defect (null) |
| openai | ImageService.Edit | POST api.openai.com/v1/images/edits | none | multipart/form-data | image, prompt (multipart parts) | `createImageEdit` POST /v1/images/edits, body json, body selectors request (object), user (string, optional) | 2 | Perimeter behaviour (multipart) |
| openai | ImageService.EditStreaming | POST api.openai.com/v1/images/edits | none | multipart/form-data | image, prompt, stream (multipart parts) | `createImageEdit` POST /v1/images/edits, body json, body selectors request (object), user (string, optional) | 2 | Perimeter behaviour (multipart) |
| openai | SkillService.New | POST api.openai.com/v1/skills | none | multipart/form-data | no parts | `CreateSkill` POST /v1/skills, body none (no body field); `CreateSkill.json.7f99ad511db8` POST /v1/skills, body json, body selectors request (object) | 2 | Perimeter behaviour (multipart) |
| openai | VideoService.New | POST api.openai.com/v1/videos | none | multipart/form-data | prompt (multipart parts) | `createVideo` POST /v1/videos, body none (no body field); `createVideo.json.9f5bb2c14fb9` POST /v1/videos, body json, body selectors request (object) | 2 | Perimeter behaviour (multipart) |
| openai | VideoService.Edit | POST api.openai.com/v1/videos/edits | none | multipart/form-data | prompt, video (multipart parts) | `CreateVideoEdit` POST /v1/videos/edits, body none (no body field); `CreateVideoEdit.json.5eaec28b6a56` POST /v1/videos/edits, body json, body selectors request (object) | 2 | Perimeter behaviour (multipart) |
| openai | VideoService.Extend | POST api.openai.com/v1/videos/extensions | none | multipart/form-data | prompt, seconds, video (multipart parts) | `CreateVideoExtend` POST /v1/videos/extensions, body none (no body field); `CreateVideoExtend.json.939b17e058c5` POST /v1/videos/extensions, body json, body selectors request (object) | 2 | Perimeter behaviour (multipart) |
| cloudflare_api | AccountProfileService.Update | PUT api.cloudflare.com/client/v4/accounts/harness/profile | none | application/json | `{}` | `Accounts_modifyAccountProfile` PUT /client/v4/accounts/{account_id}/profile, body json, body selectors business_email (string), business_name (string) | 2 | Perimeter behaviour (optional) |
| customer_io | CustomerIO.SuppressCtx | POST track.customer.io/api/v1/customers/harness-customer/suppress | none | application/json | `{}` | `suppress` POST /api/v1/customers/{identifier}/suppress, body none (no body field) | 2 | Perimeter behaviour (emptyobj) |
| customer_io | CustomerIO.UnsuppressCtx | POST track.customer.io/api/v1/customers/harness-customer/unsuppress | none | application/json | `{}` | `unsuppress` POST /api/v1/customers/{identifier}/unsuppress, body none (no body field) | 2 | Perimeter behaviour (emptyobj) |
| google_business_profile | AccountsGetNotificationSettingCall.doRequest | GET mybusinessnotifications.googleapis.com/v1/harness | alt=json, prettyPrint=false | none | no body | `accounts.getNotificationSetting` GET /v1/accounts/{accountsId}/notificationSetting, body none (no body field) | 2 | harness defect (plus) |
| google_firebase_cloud_firestore | ProjectsDatabasesBackupSchedulesCreateCall.doRequest | POST firestore.googleapis.com/v1/harness/backupSchedules | alt=json, prettyPrint=false | application/json | createTime | `projects.databases.backupSchedules.create` POST /v1/projects/{projectsId}/databases/{databasesId}/backupSchedules, body json | 2 | harness defect (plus) |
| google_firebase_cloud_firestore | ProjectsDatabasesBackupSchedulesListCall.doRequest | GET firestore.googleapis.com/v1/harness/backupSchedules | alt=json, prettyPrint=false | none | no body | `projects.databases.backupSchedules.list` GET /v1/projects/{projectsId}/databases/{databasesId}/backupSchedules, body none (no body field) | 2 | harness defect (plus) |
| google_gemini | FileSearchStores.Create | POST generativelanguage.googleapis.com/v1beta/fileSearchStores | none | application/json | empty body (0 bytes) | `fileSearchStores.create` POST /v1beta/fileSearchStores, body json, body selectors request (object); `fileSearchStores.create.json.3416e74f85f1` POST /v1/fileSearchStores, body json, body selectors request (object) | 2 | Perimeter behaviour (nobody) |

Causes:
- **multipart** (14 records): the SDK sends multipart/form-data (body kind `opaque`); the compared operations declare
  body `json` or no body, so none matches ("no operation matched"). openai-go v3.108.0 sends these endpoints only as
  multipart.
- **optional** (2): cloudflare-go v7.15.0 marks business_email and business_name optional
  (accounts/accountprofile.go:104-111, no `api:"required"`); the call without them sends `{}`; the operation matches
  and its selectors require both as strings.
- **emptyobj** (4): go-customerio v3.13.0 customerio.go:149 (and UnsuppressCtx) always sends the JSON body `{}`; the
  operations declare no body (kind `none`).
- **nobody** (2): genai v1.79.1 FileSearchStores.Create with a nil config (every config field optional,
  types.go:7271-7279) sends no body (api_client.go:341 writes a body only when it has fields); the operations require a
  JSON body.
- **null** (2, harness defect): BetaAgentAutomationNewParams' body is the untagged union CreateAutomationParams, written
  as the root object by MarshalJSON; the harness left it empty and the SDK sent `null`, which is not the object the
  `request` selector requires. Fixed by decisions.md D-IM-31 (`TestNoNullBody` failed before, passes after); the call
  now sends a periodic schedule with its required members, and out/g14 records it as pass.
- **plus** (6, harness defect): the harness filled the `{+name}` and `{+parent}` path arguments with "harness"; the
  SDK documents them as accounts/{account}/notificationSetting and projects/{project}/databases/{database}, and the
  request /v1/harness fits no operation. Fixed by decisions.md D-IM-30 (`TestRequestFitsExpectedOperation` failed
  before, passes after); the calls now send /v1/accounts/harness/notificationSetting and
  /v1/projects/harness/databases/harness/backupSchedules, and out/g14 records them as pass.

Of the 30 records, 22 are Perimeter behaviour and 8 harness
defects; both harness defects are fixed.

## sesv2 call-table defect (GOAL 13, 16 records)

The call table expected 14 sesv2 calls as the SES v1 operation with the same name (for example CreateConfigurationSet,
POST /) while the SDK sends the v2 REST request (CreateConfigurationSet.any.a256f0d0d1c1, POST
/v2/email/configuration-sets): harness defect, fixed by decisions.md D-IM-28 (`TestClassifySESv2ByRequest` failed
before, passes after); out/g14 records these calls as pass. The other 2 are listed below as Perimeter behaviour.

## Fail-record groups in out/g14

Commands, exit statuses and summaries: `.scratch/g14-scenario1.txt`, `.scratch/g14-scenario2.txt`,
out/g14/tinfoil-sdk-summary.md, out/g14/sdk-summary.md; groups counted in `.scratch/g14-fail-groups.txt`.

| Summary | Group | Fail records | Cause | Classification |
|---|---|---|---|---|
| sdk-summary.md | aws_comprehend (85), aws_textract (25), aws_transcribe (44): every judged call | 154 | The pinned modules use the Smithy RPCv2 CBOR protocol (comprehend v1.50.2, textract v1.51.2, transcribe v1.68.2 api_client.go: `options.Protocol = rpcv2.NewCBOR(...)`) and send POST /service/<service>/operation/<operation> (scenario 2 log: 170, 76 and 90 such requests); the three presets have 85, 25 and 44 operations, all POST / with an X-Amz-Target header matcher and none with a /service/ path (`.scratch/g14-cbor.txt`); no operation matched | Perimeter behaviour |
| sdk-summary.md | aws_ses GetEmailAddressInsights, GetMessageInsights (sesv2) | 2 | sesv2 v1.80.2 schemas.go sends POST /v2/email/email-address-insights and GET /v2/email/insights/{MessageId}; aws_ses.json:649 and 660 declare the paths with a trailing "/" and the preset does not set trailing_slash; no operation matched (decisions.md D-IM-29) | Perimeter behaviour |
| sdk-summary.md | openai AudioVoiceService.New, ImageService.Edit, ImageService.EditStreaming, SkillService.New, VideoService.New, VideoService.Edit, VideoService.Extend | 14 | multipart request body (cause multipart above) | Perimeter behaviour |
| sdk-summary.md | cloudflare_api AccountProfileService.Update | 2 | selectors require fields the SDK marks optional (cause optional above) | Perimeter behaviour |
| sdk-summary.md | customer_io CustomerIO.SuppressCtx, CustomerIO.UnsuppressCtx | 4 | JSON body `{}` on operations without a body (cause emptyobj above) | Perimeter behaviour |
| sdk-summary.md | google_gemini FileSearchStores.Create | 2 | no body on an operation that requires JSON (cause nobody above) | Perimeter behaviour |
| tinfoil-sdk-summary.md | tinfoil BetaResponseInputTokenService.Count | 2 | openai-go v3.42.0 betaresponseinputtoken.go:48 sends POST /v1/responses/input_tokens?beta=true; the tinfoil operation responses.input_tokens declares no query parameters, so the `beta` key makes it not match (preset.go:219-222); no operation matched | Perimeter behaviour |

sdk-summary.md: 178 fail records (154 + 2 + 14 + 2 + 4 + 2); tinfoil-sdk-summary.md: 2. No fail record in out/g14 is
classified as a harness defect.

Each of the two sesv2 calls has one fail record: its unrecognized-credential record is not_judged under decisions.md
D-IM-24 (refused at the credential slot before matching).

## Build-list drift (sdk-summary.md, SC-017)

| Module | cmd/perimeter at f3cbf08 | sdk run | Required by (go mod graph, `.scratch/g14-drift.txt`) |
|---|---|---|---|
| golang.org/x/crypto | v0.57.0 | v0.59.0 | google.golang.org/api v0.317.0 requires v0.59.0; openai-go v3.108.0 requires v0.58.0 (genai v1.79.1 v0.50.0, anthropic-sdk-go v1.84.0 v0.40.0) |
| golang.org/x/net | v0.60.0 | v0.63.0 | google.golang.org/api v0.317.0 requires v0.63.0; openai-go v3.108.0 requires v0.62.0 (genai v1.79.1 v0.53.0, anthropic-sdk-go v1.84.0 v0.41.0) |

Both modules are on the Perimeter's path (drift.OnPath), so the summary marks them drift and contracts/cli.md gives
exit 1 (decisions.md D-IM-25, D-IM-27). The Tinfoil SDK run lists 419 differences and marks none drift.
