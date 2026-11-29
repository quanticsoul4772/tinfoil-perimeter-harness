# Recount 3: spec 003 call-table counts after D-IM-18 (GOAL 12)

Counts from a fresh `sdkcalls` run over the module cache (`.scratch/g12-sdkcalls-run.txt`; tables in
`.scratch/g12-calltables`, not committed; counts by `.scratch/g12_stats.py`; comparison with the GOAL 9 tables in
`.scratch/g12-compare.txt`) after the generator change of decisions.md D-RC-04, which applies D-IM-18: the gitlab
extractor finds a withMethod written after withPath inside the do[...] call (18 endpoints recorded as GET before:
9 integration Set* send PUT, 9 Delete* send DELETE). Command (environment as in `README.md`, workspace
`.scratch/go.work.003`):

```sh
go run ./sdkcore/cmd/sdkcalls -modcache .scratch/gomod -out .scratch/g12-calltables -harness sdkharness/sdk
```

Units as in `recount.md`. recount.md and recount-2.md stay as committed; this file supersedes their gitlab, FR-018
gitlab and SC-009 figures.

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
| gitlab | 1155 | 903 | 0 | 120 | 122 | 0 | 2 |
| googleapi | 923 | 738 | 0 | 0 | 38 | 0 | 38 |
| openai | 119 | 96 | 23 | 0 | 119 | 119 | 0 |
| s3 | 112 | 104 | 0 | 8 | 112 | 104 | 0 |
| tinfoil | 85 | 15 | 0 | 70 | 85 | 15 | 0 |

25 of the 26 tables have the same endpoints, one-operation pairs, unmatched endpoints and rows as recount-2.md; only
gitlab differs. Of the harness call tables (sdkharness/sdk/<name>/calltable.json), only gitlab changed.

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
| gitlab | gitlab | 1,155 | 903 | 120 |
| Google API | googleapi | 923 | 738 | 0 |
| AWS | 16 aws-* tables and s3 | 1,309 | 1,254 | 55 |

- Sent in full: 15 + 141 + 96 + 16 + 10 + 28 = 306 (spec SC-003, unchanged).
- Other SDKs: cloudflare 2,727, gitlab 903, Google API 738, AWS 1,254 (spec FR-018).
- Endpoints with no preset operation: 70 + 3 + 0 + 0 + 1 + 29 + 115 + 120 + 0 + 55 = 393 (spec SC-009).
- SC-002 8 and 5, SC-010 37 of 38, FR-015 21 of 22 and 16 of 16, tasks.md T019 15 and 70, T024 20 and 16: unchanged.

## gitlab: recount-2 and recount-3

| Count | recount-2.md | D-IM-18 measured | recount-3.md (this file) |
|---|---|---|---|
| Endpoints | 1,155 | 1,155 | 1,155 |
| One-operation pairs | 894 | 903 | 903 |
| Unmatched endpoints | 129 | 120 | 120 |
| Rows (2 sample rows and the unmatched rows) | 131 | 122 | 122 |

The 9 integration Set* endpoints (PUT) now each match one gitlab operation; the 9 Delete* endpoints are recorded as
DELETE and still match none.

## Old and new figures in the spec

| Place | recount-2.md (GOAL 9) | recount-3.md (GOAL 12) |
|---|---|---|
| FR-018 | gitlab 894 | gitlab 903 |
| SC-009 | 402 (anthropic 3, cloudflare 115, customer.io 1, Tinfoil SDK 70, gitlab 129, google_gemini 29, aws family 55) | 393 (anthropic 3, cloudflare 115, customer.io 1, Tinfoil SDK 70, gitlab 120, google_gemini 29, aws family 55) |
| plan.md Scale/Scope | 402 endpoints | 393 endpoints |
| quickstart.md scenario 2 | 402 unmatched endpoints | 393 unmatched endpoints |
| SC-002, SC-003, SC-010, FR-015, other FR-018 figures, tasks.md T019, T024 | as recount-2.md | unchanged |
