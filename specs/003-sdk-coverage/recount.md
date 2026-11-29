# Recount: spec 003 call-table counts (GOAL 7)

Counts from a fresh `sdkcalls` run over the module cache (`.scratch/g7-sdkcalls-run.txt`; tables in
`.scratch/g7-calltables`, not committed; counts by `.scratch/g7_stats.py`) after the generator change of decisions.md
D-IM-07 and D-IM-08. Command (environment as in `README.md`, workspace `.scratch/go.work.003`):

```sh
go run ./sdkcore/cmd/sdkcalls -modcache .scratch/gomod -catalog harness/oracle/catalog-f3cbf08.json -out .scratch/g7-calltables
```

Units: an endpoint is one SDK call found in source (method and path, or the AWS operation name). A one-operation pair
is an endpoint and preset where the endpoint matches exactly one of the preset's operations; for tables matched
against one preset, one-operation pairs and one-operation endpoints are the same. Several: the endpoint matches more
than one operation of the preset. Unmatched: the endpoint matches no operation of any of the table's presets.

## Per call table

| Table | Endpoints | One-operation pairs | Several | Unmatched | Rows | Rows sent full | Rows sent as sample |
|---|---|---|---|---|---|---|---|
| anthropic | 337 | 141 | 193 | 3 | 337 | 334 | 0 |
| aws-acm | 40 | 40 | 0 | 0 | 40 | 40 | 0 |
| aws-bedrockruntime | 11 | 11 | 0 | 0 | 11 | 11 | 0 |
| aws-cognitoidentityprovider | 153 | 132 | 0 | 21 | 153 | 132 | 0 |
| aws-comprehend | 85 | 85 | 0 | 0 | 85 | 85 | 0 |
| aws-dynamodb | 62 | 58 | 0 | 4 | 62 | 58 | 0 |
| aws-elasticloadbalancingv2 | 51 | 51 | 0 | 0 | 51 | 51 | 0 |
| aws-iam | 181 | 180 | 0 | 1 | 181 | 180 | 0 |
| aws-lambda | 91 | 88 | 0 | 3 | 91 | 88 | 0 |
| aws-rekognition | 75 | 75 | 0 | 0 | 75 | 75 | 0 |
| aws-s3 | 112 | 108 | 0 | 4 | 112 | 108 | 0 |
| aws-ses | 71 | 71 | 0 | 0 | 71 | 71 | 0 |
| aws-sesv2 | 117 | 117 | 0 | 0 | 117 | 117 | 0 |
| aws-sns | 42 | 42 | 0 | 0 | 42 | 42 | 0 |
| aws-sqs | 23 | 23 | 0 | 0 | 23 | 23 | 0 |
| aws-textract | 38 | 25 | 0 | 13 | 38 | 25 | 0 |
| aws-transcribe | 45 | 44 | 0 | 1 | 45 | 44 | 0 |
| cloudflare | 2861 | 2727 | 0 | 115 | 117 | 0 | 2 |
| cohere | 16 | 16 | 0 | 0 | 16 | 16 | 0 |
| customerio | 11 | 10 | 0 | 1 | 11 | 10 | 0 |
| genai | 57 | 28 | 0 | 29 | 57 | 28 | 0 |
| gitlab | 1155 | 894 | 0 | 129 | 131 | 0 | 2 |
| googleapi | 2590 | 738 | 0 | 1667 | 1705 | 0 | 38 |
| openai | 119 | 96 | 23 | 0 | 119 | 119 | 0 |
| s3 | 112 | 104 | 0 | 8 | 112 | 104 | 0 |
| tinfoil | 85 | 15 | 0 | 70 | 85 | 15 | 0 |

## Per SDK (the groups of spec FR-018)

| SDK | Tables | Endpoints | One-operation pairs | Unmatched |
|---|---|---|---|---|
| Tinfoil SDK | tinfoil | 85 | 15 | 70 |
| anthropic | anthropic | 337 | 141 | 3 |
| openai | openai | 119 | 96 | 0 |
| cohere | cohere | 16 | 16 | 0 |
| customer.io | customerio | 11 | 10 | 1 |
| Google GenAI | genai | 57 | 28 | 29 |
| cloudflare | cloudflare | 2,861 | 2,727 | 115 |
| gitlab | gitlab | 1,155 | 894 | 129 |
| Google API | googleapi | 2,590 | 738 | 1,667 |
| AWS | 16 aws-* tables and s3 | 1,309 | 1,254 | 55 |

- Sent in full (fewer than 200 one-operation endpoints): Tinfoil SDK, anthropic, openai, cohere, customer.io, Google
  GenAI: 15 + 141 + 96 + 16 + 10 + 28 = 306 one-operation endpoints (spec SC-003).
- Other SDKs (the sample minimum of FR-018 applies): cloudflare 2,727, gitlab 894, Google API 738, AWS 1,254. The
  generator applies the 200 threshold per call table, so the cloudflare, gitlab and Google API tables are sampled and
  every AWS table (each under 200) is sent in full, which FR-018's "at least" allows (D-IM-07).
- Endpoints with no preset operation: 70 + 3 + 0 + 0 + 1 + 29 + 115 + 129 + 1,667 + 55 = 2,069 (spec SC-009).
- Tinfoil SDK: the 15 one-operation endpoints cover 8 of the tinfoil preset's 13 operations (audio.speech,
  audio.transcriptions, chat, completions, embeddings, models.list, responses, responses.input_tokens); 5 have no SDK
  call (chat.input_tokens, convert.file, decisions, messages, messages.count_tokens) (spec SC-002).
- Family presets: 21 of the 22 google presets (all but google_ads) and 16 of the 16 aws presets have a one-operation
  endpoint: 37 of the 38 family presets (spec FR-015, SC-010). The Google API table has rows for 20 google presets
  (all but google_ads and google_gemini; google_gemini is covered by the Google GenAI table).

## aws-s3: the smoke figures and the recount

- Smoke run of GOAL 6 (`.scratch/g6-sdkcalls-smoke.txt`): aws-s3 had 112 endpoints, 212 one-operation pairs and 8 rows.
  Cause: s3@v1.116.2 was one call table matched against two presets, aws_s3 and s3. Of its 112 operations, 108 match
  one aws_s3 operation by name and 104 match one s3 operation by name, so the table counted 108 + 104 = 212 pairs. 212
  passed the 200 threshold, so the table was sampled: 2 sample rows per preset plus the 4 operations matching neither
  preset gave 8 rows.
- After D-IM-07 the module gives one call table per preset. aws-s3 (preset aws_s3): 112 endpoints, 112 rows (one per
  endpoint): 108 one-operation pairs (the 108 operations whose name is an aws_s3 operation ID; the s3 operations'
  virtual-hosted forms are resolved by addressing variant when a request is sent, D-IM-06) and 4 unmatched. s3 (preset
  s3): 112 endpoints, 112 rows: 104 one-operation pairs and 8 unmatched. Both are under 200 and sent in full.

## Google API: packages on preset hosts

- Before (GOAL 6 smoke run): 24,168 endpoints and 19,350 rows, from every package of google.golang.org/api.
- After D-IM-08: only packages whose base-path host is a host of one of the table's presets (operation origins in the
  stored catalog, plus the shipped connection-config slot origins for presets whose operations use {origin}:
  bigquery.googleapis.com, firestore.googleapis.com): 2,590 endpoints, 738 one-operation pairs, 1,667 unmatched, 1,705
  rows (38 sample rows and the unmatched rows). The unmatched endpoints are packages on a preset host whose paths no
  preset operation has (for example other API versions served from www.googleapis.com).

## Old and new figures in the spec

| Place | Research figure | Recount |
|---|---|---|
| SC-002, FR-002, User Story 1 | 8 of 8 operations with a call, 5 of 5 without | unchanged: 8 and 5 |
| SC-003 | 286 (Tinfoil SDK 8, anthropic 135, openai 90, cohere 16, customer.io 10, Google GenAI 27) | 306 (15, 141, 96, 16, 10, 28) |
| SC-009 | 346 (anthropic 3, cloudflare 114, customer.io 1, Tinfoil SDK 66, gitlab 96, google_gemini 11, aws family 55) | 2,069 (anthropic 3, cloudflare 115, customer.io 1, Tinfoil SDK 70, gitlab 129, Google API 1,667, google_gemini 29, aws family 55) |
| SC-010, FR-015 | 37 of 37 over 38; 21 of 22 google, 16 aws | unchanged |
| FR-018 | full: 8, 135, 90, 16, 10, 27; other: cloudflare 2,699, gitlab 868, Google API 730, AWS 1,122 | full: 15, 141, 96, 16, 10, 28; other: 2,727, 894, 738, 1,254 |
| tasks.md T019, plan.md | 8 one-operation endpoints, 66 with no operation | 15 and 70 |
| tasks.md T024 | 20 google family presets with a package, 16 aws family presets | unchanged |
