# Recount 2: spec 003 call-table counts after D-RC-02 (GOAL 9)

Counts from a fresh `sdkcalls` run over the module cache (`.scratch/g9-sdkcalls-run.txt`; tables in
`.scratch/g9-calltables`, not committed; counts by `.scratch/g9_stats.py`; comparison with the GOAL 7 tables in
`.scratch/g9-compare.txt`) after the generator change of decisions.md D-RC-03, which applies D-RC-02: the Google API
call table keeps only google.golang.org/api packages that are on a preset host (D-IM-08) and have at least one
one-operation endpoint. Command (environment as in `README.md`, workspace `.scratch/go.work.003`):

```sh
go run ./sdkcore/cmd/sdkcalls -modcache .scratch/gomod -catalog harness/oracle/catalog-f3cbf08.json -out .scratch/g9-calltables
```

Units as in `recount.md`. recount.md stays as committed; this file supersedes its Google API and SC-009 figures.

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
| googleapi | 923 | 738 | 0 | 0 | 38 | 0 | 38 |
| openai | 119 | 96 | 23 | 0 | 119 | 119 | 0 |
| s3 | 112 | 104 | 0 | 8 | 112 | 104 | 0 |
| tinfoil | 85 | 15 | 0 | 70 | 85 | 15 | 0 |

25 of the 26 tables have the same endpoints, one-operation pairs, unmatched endpoints and rows as the GOAL 7 run
(recount.md); only googleapi differs.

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
| Google API | googleapi | 923 | 738 | 0 |
| AWS | 16 aws-* tables and s3 | 1,309 | 1,254 | 55 |

- Sent in full: Tinfoil SDK 15, anthropic 141, openai 96, cohere 16, customer.io 10, Google GenAI 28: 306 (spec
  SC-003, unchanged).
- Other SDKs: cloudflare 2,727, gitlab 894, Google API 738, AWS 1,254 (spec FR-018, unchanged).
- Endpoints with no preset operation: 70 + 3 + 0 + 0 + 1 + 29 + 115 + 129 + 0 + 55 = 402 (spec SC-009).
- Tinfoil SDK 8 of 13 operations with a call, 5 without (SC-002); 21 of 22 google and 16 of 16 aws presets with a
  one-operation endpoint, 37 of 38 (SC-010, FR-015); the Google API table has rows for 20 google presets (T024): all
  unchanged.

## Google API: GOAL 7 and GOAL 9

| Count | GOAL 7 (recount.md) | GOAL 9 (this file) |
|---|---|---|
| Endpoints | 2,590 | 923 |
| One-operation pairs | 738 | 738 |
| Unmatched endpoints | 1,667 | 0 |
| Rows (sample rows and unmatched rows) | 1,705 | 38 |

The 1,667 unmatched endpoints of GOAL 7 came from 55 packages on preset hosts, none with a one-operation endpoint
(for example dfareporting v2.7 to v3.2, analyticsadmin/v1alpha, drive/v2, storage/v1beta1 and v1beta2;
`.scratch/g7-google-unmatched.txt`, decisions.md D-RC-02). Every endpoint of the packages that remain matches at
least one preset operation, so the table has no unmatched rows; its 38 rows are the FR-018 sample.

## Old and new figures in the spec

| Place | recount.md (GOAL 7) | recount-2.md (GOAL 9) |
|---|---|---|
| SC-009 | 2,069 (anthropic 3, cloudflare 115, customer.io 1, Tinfoil SDK 70, gitlab 129, Google API 1,667, google_gemini 29, aws family 55) | 402 (anthropic 3, cloudflare 115, customer.io 1, Tinfoil SDK 70, gitlab 129, google_gemini 29, aws family 55) |
| plan.md Scale/Scope | 2,069 endpoints | 402 endpoints |
| quickstart.md scenario 2 | 2,069 unmatched endpoints | 402 unmatched endpoints |
| FR-018 | Google API 738 and the others | unchanged |
| SC-002, SC-003, SC-010, FR-015, tasks.md T019, T024 | as recount.md | unchanged |
