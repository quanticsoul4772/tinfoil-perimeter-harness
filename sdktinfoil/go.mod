module perimeter-failclosed/sdktinfoil

go 1.27.3

// openai-go v3.42.0 is the client tinfoil-go@v0.16.4 embeds (research F-S3-02; decisions.md D-PL-05).
require (
	github.com/openai/openai-go/v3 v3.42.0
	perimeter-failclosed/sdkcore v0.0.0-00010101000000-000000000000
)

replace perimeter-failclosed/sdkcore => ../sdkcore
