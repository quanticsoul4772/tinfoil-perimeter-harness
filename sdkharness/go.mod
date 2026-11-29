module perimeter-failclosed/sdkharness

go 1.27.3

// SDK versions are the ones the research counted (spec FR-020, decisions.md D-CL-04).
require (
	github.com/anthropics/anthropic-sdk-go v1.84.0
	github.com/aws/aws-sdk-go-v2/service/acm v1.52.2
	github.com/aws/aws-sdk-go-v2/service/bedrockruntime v1.64.2
	github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider v1.80.2
	github.com/aws/aws-sdk-go-v2/service/comprehend v1.50.2
	github.com/aws/aws-sdk-go-v2/service/dynamodb v1.74.3
	github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 v1.65.2
	github.com/aws/aws-sdk-go-v2/service/iam v1.68.2
	github.com/aws/aws-sdk-go-v2/service/lambda v1.118.2
	github.com/aws/aws-sdk-go-v2/service/rekognition v1.62.8
	github.com/aws/aws-sdk-go-v2/service/s3 v1.116.2
	github.com/aws/aws-sdk-go-v2/service/ses v1.43.2
	github.com/aws/aws-sdk-go-v2/service/sesv2 v1.80.2
	github.com/aws/aws-sdk-go-v2/service/sns v1.48.2
	github.com/aws/aws-sdk-go-v2/service/sqs v1.53.2
	github.com/aws/aws-sdk-go-v2/service/textract v1.51.2
	github.com/aws/aws-sdk-go-v2/service/transcribe v1.68.2
	github.com/cloudflare/cloudflare-go/v7 v7.15.0
	github.com/cohere-ai/cohere-go/v2 v2.20.1
	github.com/customerio/go-customerio/v3 v3.13.0
	github.com/modelcontextprotocol/go-sdk v1.8.0
	github.com/openai/openai-go/v3 v3.108.0
	gitlab.com/gitlab-org/api/client-go/v2 v2.64.0
	google.golang.org/api v0.317.0
	google.golang.org/genai v1.79.1
	perimeter-failclosed/sdkcore v0.0.0-00010101000000-000000000000
)

replace perimeter-failclosed/sdkcore => ../sdkcore
