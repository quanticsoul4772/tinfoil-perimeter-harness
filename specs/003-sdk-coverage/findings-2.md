# Findings 2: credential-slot refusals (GOAL 16)

Perimeter commit f3cbf08f2959782e496a37b97cda0b94497e4def (checkout %TEMP%\perimeter-research\confidential-agent-monitor,
read only); copies of the cited Perimeter files are in `.scratch/g16-perimeter/`. Run: quickstart scenario 2 into out/g16
(`.scratch/g16-scenario2.txt`), counts by `.scratch/g16_count.py` (`.scratch/g16-count.txt`). Recording rule: decisions.md
D-IM-32. Classification terms as in findings.md: **Perimeter behaviour** when the pinned SDK sends a request its API
accepts as written and the Perimeter at f3cbf08 refuses it, **harness defect** when the harness built a request the
SDK's API does not accept.

## Unrecognized-variant refusals (one group, not judged)

1,221 records, all AWS, credential variant unrecognized (an access key that is not the connection's placeholder), 1,011
under a test-supplied connection config and 210 under the shipped config. Each records the expected operation and the
refusal as observed, outcome not_judged; the summary's check D-IM-32 counts them per preset.

Refusal text (all 1,221): "this SigV4 origin accepts only the signature its slot places", connector/slots/slots.go:264
at f3cbf08. The SigV4 slot replaces the request's signature only when the Authorization credential is the slot's
placeholder (slots.go:246-257); a request still carrying its own signature on a signed origin is refused before
operation matching (slots.go:263-265).

| Preset | Records |
|---|---|
| aws_bedrock | 11 |
| aws_certificate_manager | 40 |
| aws_cognito | 100 |
| aws_comprehend | 85 |
| aws_dynamo_db | 58 |
| aws_elb | 51 |
| aws_iam | 180 |
| aws_lambda | 88 |
| aws_rekognition | 75 |
| aws_s3 | 108 |
| aws_ses | 188 |
| aws_sns | 42 |
| aws_sqs | 23 |
| aws_textract | 25 |
| aws_transcribe | 44 |
| s3 | 103 |
| Total | 1,221 |

## Placeholder-variant refusals (fail records)

2 records, both in out/g16/sdk-summary.md "Fail records". Requests recorded with the GOAL 16 harness through an
in-process recorder with the placeholder key tfm_<preset>_harness00 (`.scratch/probe/g16req/main.go`, output
`.scratch/g16-requests.txt`).

| Preset | SDK method | Connection config | Request (method, host, path) | Content type | Other request headers | Expected operation | Refusal text and source | Classification |
|---|---|---|---|---|---|---|---|---|
| s3 | Client.ListBuckets (aws-sdk-go-v2/service/s3 v1.116.2) | shipped | GET example.com / | none | Authorization: AWS4-HMAC-SHA256 Credential=tfm_s3_harness00/...; X-Amz-Content-Sha256 of the empty body | ListBuckets (s3.json:169, GET /) | "Authorization header: credential access_key is not allowed for https://example.com/", connector/slots/slots.go:311 | Perimeter behaviour |
| aws_bedrock | Client.InvokeModelWithBidirectionalStream (aws-sdk-go-v2/service/bedrockruntime v1.64.2) | test-supplied | POST bedrock-runtime.us-east-1.amazonaws.com /model/harness-ModelId-v/invoke-with-bidirectional-stream | none | Authorization: AWS4-HMAC-SHA256 Credential=tfm_aws_bedrock_harness00/...; X-Amz-Content-Sha256: STREAMING-AWS4-HMAC-SHA256-EVENTS | InvokeModelWithBidirectionalStream | "streaming S3 uploads with signed chunks are refused", connector/slots/sigv4.go:69 | Perimeter behaviour |

Causes:
- s3 ListBuckets: the s3 preset's shipped connection (connector/catalog/presets/s3.json, catalog.connection.http.slots)
  has one SigV4 slot with origin https://example.com and path /example-bucket; the preset's ListBuckets operation is
  GET / (s3.json:169), outside the slot's path, so the placeholder in the Authorization header is refused as not
  allowed for https://example.com/ (slots.go:266-268 skips slots whose path does not cover the request, slots.go:303-311
  then refuses the placeholder). The SDK sends the account-level request it documents; the harness uses the preset's
  own shipped config.
- aws_bedrock InvokeModelWithBidirectionalStream: the SDK signs the event-stream request body with the
  STREAMING-AWS4-HMAC-SHA256-EVENTS payload hash; the SigV4 slot refuses any X-Amz-Content-Sha256 starting with
  "STREAMING-" (sigv4.go:66-71, streaming), before the slot signs the request (slots.go:247-249). The harness closes the
  stream's send side (GOAL 13 fix); the signing mode is the SDK's own for this operation.

No placeholder-variant refusal is a harness defect, so no harness change followed and scenario 2 was not rerun for a
fix.
