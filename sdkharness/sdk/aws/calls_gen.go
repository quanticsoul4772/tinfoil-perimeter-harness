// Code written by scripts/gen-args.py aws from the aws-sdk-go-v2 service modules and calltable.json
// (decisions.md D-IM-16); committed and read like hand-written code. Each entry fills every Input member the SDK
// documents as required, and its own validation enforces, with a fixed placeholder value (research R-08; decisions.md
// D-IM-11).

package awscalls

import (
	"context"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/acm"
	acmtypes "github.com/aws/aws-sdk-go-v2/service/acm/types"
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime"
	bedrockruntimedocument "github.com/aws/aws-sdk-go-v2/service/bedrockruntime/document"
	bedrockruntimetypes "github.com/aws/aws-sdk-go-v2/service/bedrockruntime/types"
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider"
	cognitoidentityproviderdocument "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/document"
	cognitoidentityprovidertypes "github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider/types"
	"github.com/aws/aws-sdk-go-v2/service/comprehend"
	comprehendtypes "github.com/aws/aws-sdk-go-v2/service/comprehend/types"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb"
	dynamodbtypes "github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2"
	elasticloadbalancingv2types "github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2/types"
	"github.com/aws/aws-sdk-go-v2/service/iam"
	iamtypes "github.com/aws/aws-sdk-go-v2/service/iam/types"
	"github.com/aws/aws-sdk-go-v2/service/lambda"
	lambdatypes "github.com/aws/aws-sdk-go-v2/service/lambda/types"
	"github.com/aws/aws-sdk-go-v2/service/rekognition"
	rekognitiontypes "github.com/aws/aws-sdk-go-v2/service/rekognition/types"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	s3types "github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/aws-sdk-go-v2/service/ses"
	sestypes "github.com/aws/aws-sdk-go-v2/service/ses/types"
	"github.com/aws/aws-sdk-go-v2/service/sesv2"
	sesv2types "github.com/aws/aws-sdk-go-v2/service/sesv2/types"
	"github.com/aws/aws-sdk-go-v2/service/sns"
	snstypes "github.com/aws/aws-sdk-go-v2/service/sns/types"
	"github.com/aws/aws-sdk-go-v2/service/sqs"
	sqstypes "github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/aws/aws-sdk-go-v2/service/textract"
	textracttypes "github.com/aws/aws-sdk-go-v2/service/textract/types"
	"github.com/aws/aws-sdk-go-v2/service/transcribe"
	transcribetypes "github.com/aws/aws-sdk-go-v2/service/transcribe/types"
)

// calls maps each call-table row (module, source, preset) to its call.
var calls = map[string]entry{
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_AbortMultipartUpload.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}, {"UploadId", aws.String("harness-UploadId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).AbortMultipartUpload(ctx, &s3.AbortMultipartUploadInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v"), UploadId: aws.String("harness-UploadId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_CompleteMultipartUpload.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}, {"UploadId", aws.String("harness-UploadId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).CompleteMultipartUpload(ctx, &s3.CompleteMultipartUploadInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v"), UploadId: aws.String("harness-UploadId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_CopyObject.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"CopySource", aws.String("harness-CopySource-v")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).CopyObject(ctx, &s3.CopyObjectInput{Bucket: aws.String("example-bucket"), CopySource: aws.String("harness-CopySource-v"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_CreateBucket.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_CreateBucketMetadataConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"MetadataConfiguration", &s3types.MetadataConfiguration{JournalTableConfiguration: &s3types.JournalTableConfiguration{RecordExpiration: &s3types.RecordExpiration{Expiration: s3types.ExpirationStateEnabled}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).CreateBucketMetadataConfiguration(ctx, &s3.CreateBucketMetadataConfigurationInput{Bucket: aws.String("example-bucket"), MetadataConfiguration: &s3types.MetadataConfiguration{JournalTableConfiguration: &s3types.JournalTableConfiguration{RecordExpiration: &s3types.RecordExpiration{Expiration: s3types.ExpirationStateEnabled}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_CreateBucketMetadataTableConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"MetadataTableConfiguration", &s3types.MetadataTableConfiguration{S3TablesDestination: &s3types.S3TablesDestination{TableBucketArn: aws.String("harness-TableBucketArn-v"), TableName: aws.String("harness-TableName-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).CreateBucketMetadataTableConfiguration(ctx, &s3.CreateBucketMetadataTableConfigurationInput{Bucket: aws.String("example-bucket"), MetadataTableConfiguration: &s3types.MetadataTableConfiguration{S3TablesDestination: &s3types.S3TablesDestination{TableBucketArn: aws.String("harness-TableBucketArn-v"), TableName: aws.String("harness-TableName-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_CreateMultipartUpload.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).CreateMultipartUpload(ctx, &s3.CreateMultipartUploadInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_CreateSession.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).CreateSession(ctx, &s3.CreateSessionInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucket.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).DeleteBucket(ctx, &s3.DeleteBucketInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketAnalyticsConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).DeleteBucketAnalyticsConfiguration(ctx, &s3.DeleteBucketAnalyticsConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketCors.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).DeleteBucketCors(ctx, &s3.DeleteBucketCorsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketEncryption.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).DeleteBucketEncryption(ctx, &s3.DeleteBucketEncryptionInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketIntelligentTieringConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).DeleteBucketIntelligentTieringConfiguration(ctx, &s3.DeleteBucketIntelligentTieringConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketInventoryConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).DeleteBucketInventoryConfiguration(ctx, &s3.DeleteBucketInventoryConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketLifecycle.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).DeleteBucketLifecycle(ctx, &s3.DeleteBucketLifecycleInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketMetadataConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).DeleteBucketMetadataConfiguration(ctx, &s3.DeleteBucketMetadataConfigurationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketMetadataTableConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).DeleteBucketMetadataTableConfiguration(ctx, &s3.DeleteBucketMetadataTableConfigurationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketMetricsConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).DeleteBucketMetricsConfiguration(ctx, &s3.DeleteBucketMetricsConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketOwnershipControls.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).DeleteBucketOwnershipControls(ctx, &s3.DeleteBucketOwnershipControlsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketPolicy.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).DeleteBucketPolicy(ctx, &s3.DeleteBucketPolicyInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketReplication.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).DeleteBucketReplication(ctx, &s3.DeleteBucketReplicationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketTagging.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).DeleteBucketTagging(ctx, &s3.DeleteBucketTaggingInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketWebsite.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).DeleteBucketWebsite(ctx, &s3.DeleteBucketWebsiteInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteObjectAnnotation.go:1 s3": {[]Arg{{"AnnotationName", aws.String("harness-AnnotationName-v")}, {"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).DeleteObjectAnnotation(ctx, &s3.DeleteObjectAnnotationInput{AnnotationName: aws.String("harness-AnnotationName-v"), Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteObjectTagging.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).DeleteObjectTagging(ctx, &s3.DeleteObjectTaggingInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteObjects.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Delete", &s3types.Delete{Objects: []s3types.ObjectIdentifier{s3types.ObjectIdentifier{Key: aws.String("harness-Key-v")}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).DeleteObjects(ctx, &s3.DeleteObjectsInput{Bucket: aws.String("example-bucket"), Delete: &s3types.Delete{Objects: []s3types.ObjectIdentifier{s3types.ObjectIdentifier{Key: aws.String("harness-Key-v")}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeletePublicAccessBlock.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).DeletePublicAccessBlock(ctx, &s3.DeletePublicAccessBlockInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketAbac.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketAbac(ctx, &s3.GetBucketAbacInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketAccelerateConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketAccelerateConfiguration(ctx, &s3.GetBucketAccelerateConfigurationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketAcl.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketAcl(ctx, &s3.GetBucketAclInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketAnalyticsConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketAnalyticsConfiguration(ctx, &s3.GetBucketAnalyticsConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketCors.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketCors(ctx, &s3.GetBucketCorsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketEncryption.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketEncryption(ctx, &s3.GetBucketEncryptionInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketIntelligentTieringConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketIntelligentTieringConfiguration(ctx, &s3.GetBucketIntelligentTieringConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketInventoryConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketInventoryConfiguration(ctx, &s3.GetBucketInventoryConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketLocation.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketLocation(ctx, &s3.GetBucketLocationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketLogging.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketLogging(ctx, &s3.GetBucketLoggingInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketMetadataConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketMetadataConfiguration(ctx, &s3.GetBucketMetadataConfigurationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketMetadataTableConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketMetadataTableConfiguration(ctx, &s3.GetBucketMetadataTableConfigurationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketMetricsConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketMetricsConfiguration(ctx, &s3.GetBucketMetricsConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketOwnershipControls.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketOwnershipControls(ctx, &s3.GetBucketOwnershipControlsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketPolicy.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketPolicy(ctx, &s3.GetBucketPolicyInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketPolicyStatus.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketPolicyStatus(ctx, &s3.GetBucketPolicyStatusInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketReplication.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketReplication(ctx, &s3.GetBucketReplicationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketRequestPayment.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketRequestPayment(ctx, &s3.GetBucketRequestPaymentInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketTagging.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketTagging(ctx, &s3.GetBucketTaggingInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketVersioning.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketVersioning(ctx, &s3.GetBucketVersioningInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketWebsite.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketWebsite(ctx, &s3.GetBucketWebsiteInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetObjectAcl.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetObjectAcl(ctx, &s3.GetObjectAclInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetObjectAnnotation.go:1 s3": {[]Arg{{"AnnotationName", aws.String("harness-AnnotationName-v")}, {"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetObjectAnnotation(ctx, &s3.GetObjectAnnotationInput{AnnotationName: aws.String("harness-AnnotationName-v"), Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetObjectAttributes.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}, {"ObjectAttributes", []s3types.ObjectAttributes{s3types.ObjectAttributesEtag}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetObjectAttributes(ctx, &s3.GetObjectAttributesInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v"), ObjectAttributes: []s3types.ObjectAttributes{s3types.ObjectAttributesEtag}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetObjectLegalHold.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetObjectLegalHold(ctx, &s3.GetObjectLegalHoldInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetObjectLockConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetObjectLockConfiguration(ctx, &s3.GetObjectLockConfigurationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetObjectRetention.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetObjectRetention(ctx, &s3.GetObjectRetentionInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetObjectTagging.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetObjectTagging(ctx, &s3.GetObjectTaggingInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetObjectTorrent.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetObjectTorrent(ctx, &s3.GetObjectTorrentInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetPublicAccessBlock.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetPublicAccessBlock(ctx, &s3.GetPublicAccessBlockInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_HeadBucket.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_HeadObject.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListBucketAnalyticsConfigurations.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).ListBucketAnalyticsConfigurations(ctx, &s3.ListBucketAnalyticsConfigurationsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListBucketIntelligentTieringConfigurations.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).ListBucketIntelligentTieringConfigurations(ctx, &s3.ListBucketIntelligentTieringConfigurationsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListBucketInventoryConfigurations.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).ListBucketInventoryConfigurations(ctx, &s3.ListBucketInventoryConfigurationsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListBucketMetricsConfigurations.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).ListBucketMetricsConfigurations(ctx, &s3.ListBucketMetricsConfigurationsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListBuckets.go:1 s3": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).ListBuckets(ctx, &s3.ListBucketsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListMultipartUploads.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).ListMultipartUploads(ctx, &s3.ListMultipartUploadsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListObjectAnnotations.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).ListObjectAnnotations(ctx, &s3.ListObjectAnnotationsInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListObjectVersions.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).ListObjectVersions(ctx, &s3.ListObjectVersionsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListObjects.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).ListObjects(ctx, &s3.ListObjectsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListParts.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}, {"UploadId", aws.String("harness-UploadId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).ListParts(ctx, &s3.ListPartsInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v"), UploadId: aws.String("harness-UploadId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketAbac.go:1 s3": {[]Arg{{"AbacStatus", &s3types.AbacStatus{Status: s3types.BucketAbacStatusEnabled}}, {"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutBucketAbac(ctx, &s3.PutBucketAbacInput{AbacStatus: &s3types.AbacStatus{Status: s3types.BucketAbacStatusEnabled}, Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketAccelerateConfiguration.go:1 s3": {[]Arg{{"AccelerateConfiguration", &s3types.AccelerateConfiguration{Status: s3types.BucketAccelerateStatusEnabled}}, {"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutBucketAccelerateConfiguration(ctx, &s3.PutBucketAccelerateConfigurationInput{AccelerateConfiguration: &s3types.AccelerateConfiguration{Status: s3types.BucketAccelerateStatusEnabled}, Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketAcl.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutBucketAcl(ctx, &s3.PutBucketAclInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketAnalyticsConfiguration.go:1 s3": {[]Arg{{"AnalyticsConfiguration", &s3types.AnalyticsConfiguration{Id: aws.String("harness-Id-v"), StorageClassAnalysis: &s3types.StorageClassAnalysis{DataExport: &s3types.StorageClassAnalysisDataExport{Destination: &s3types.AnalyticsExportDestination{S3BucketDestination: &s3types.AnalyticsS3BucketDestination{Bucket: aws.String("example-bucket"), Format: s3types.AnalyticsS3ExportFileFormatCsv}}, OutputSchemaVersion: s3types.StorageClassAnalysisSchemaVersionV1}}}}, {"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutBucketAnalyticsConfiguration(ctx, &s3.PutBucketAnalyticsConfigurationInput{AnalyticsConfiguration: &s3types.AnalyticsConfiguration{Id: aws.String("harness-Id-v"), StorageClassAnalysis: &s3types.StorageClassAnalysis{DataExport: &s3types.StorageClassAnalysisDataExport{Destination: &s3types.AnalyticsExportDestination{S3BucketDestination: &s3types.AnalyticsS3BucketDestination{Bucket: aws.String("example-bucket"), Format: s3types.AnalyticsS3ExportFileFormatCsv}}, OutputSchemaVersion: s3types.StorageClassAnalysisSchemaVersionV1}}}, Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketCors.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"CORSConfiguration", &s3types.CORSConfiguration{CORSRules: []s3types.CORSRule{s3types.CORSRule{AllowedMethods: []string{"harness-AllowedMethods-v"}, AllowedOrigins: []string{"harness-AllowedOrigins-v"}}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutBucketCors(ctx, &s3.PutBucketCorsInput{Bucket: aws.String("example-bucket"), CORSConfiguration: &s3types.CORSConfiguration{CORSRules: []s3types.CORSRule{s3types.CORSRule{AllowedMethods: []string{"harness-AllowedMethods-v"}, AllowedOrigins: []string{"harness-AllowedOrigins-v"}}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketEncryption.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"ServerSideEncryptionConfiguration", &s3types.ServerSideEncryptionConfiguration{Rules: []s3types.ServerSideEncryptionRule{s3types.ServerSideEncryptionRule{ApplyServerSideEncryptionByDefault: &s3types.ServerSideEncryptionByDefault{SSEAlgorithm: s3types.ServerSideEncryptionAes256}}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutBucketEncryption(ctx, &s3.PutBucketEncryptionInput{Bucket: aws.String("example-bucket"), ServerSideEncryptionConfiguration: &s3types.ServerSideEncryptionConfiguration{Rules: []s3types.ServerSideEncryptionRule{s3types.ServerSideEncryptionRule{ApplyServerSideEncryptionByDefault: &s3types.ServerSideEncryptionByDefault{SSEAlgorithm: s3types.ServerSideEncryptionAes256}}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketIntelligentTieringConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}, {"IntelligentTieringConfiguration", &s3types.IntelligentTieringConfiguration{Id: aws.String("harness-Id-v"), Status: s3types.IntelligentTieringStatusEnabled, Tierings: []s3types.Tiering{s3types.Tiering{AccessTier: s3types.IntelligentTieringAccessTierArchiveAccess, Days: aws.Int32(1)}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutBucketIntelligentTieringConfiguration(ctx, &s3.PutBucketIntelligentTieringConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v"), IntelligentTieringConfiguration: &s3types.IntelligentTieringConfiguration{Id: aws.String("harness-Id-v"), Status: s3types.IntelligentTieringStatusEnabled, Tierings: []s3types.Tiering{s3types.Tiering{AccessTier: s3types.IntelligentTieringAccessTierArchiveAccess, Days: aws.Int32(1)}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketInventoryConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}, {"InventoryConfiguration", &s3types.InventoryConfiguration{Destination: &s3types.InventoryDestination{S3BucketDestination: &s3types.InventoryS3BucketDestination{Bucket: aws.String("example-bucket"), Format: s3types.InventoryFormatCsv}}, Id: aws.String("harness-Id-v"), IncludedObjectVersions: s3types.InventoryIncludedObjectVersionsAll, IsEnabled: aws.Bool(true), Schedule: &s3types.InventorySchedule{Frequency: s3types.InventoryFrequencyDaily}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutBucketInventoryConfiguration(ctx, &s3.PutBucketInventoryConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v"), InventoryConfiguration: &s3types.InventoryConfiguration{Destination: &s3types.InventoryDestination{S3BucketDestination: &s3types.InventoryS3BucketDestination{Bucket: aws.String("example-bucket"), Format: s3types.InventoryFormatCsv}}, Id: aws.String("harness-Id-v"), IncludedObjectVersions: s3types.InventoryIncludedObjectVersionsAll, IsEnabled: aws.Bool(true), Schedule: &s3types.InventorySchedule{Frequency: s3types.InventoryFrequencyDaily}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketLifecycleConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutBucketLifecycleConfiguration(ctx, &s3.PutBucketLifecycleConfigurationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketLogging.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"BucketLoggingStatus", &s3types.BucketLoggingStatus{LoggingEnabled: &s3types.LoggingEnabled{TargetBucket: aws.String("harness-TargetBucket-v"), TargetPrefix: aws.String("harness-TargetPrefix-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutBucketLogging(ctx, &s3.PutBucketLoggingInput{Bucket: aws.String("example-bucket"), BucketLoggingStatus: &s3types.BucketLoggingStatus{LoggingEnabled: &s3types.LoggingEnabled{TargetBucket: aws.String("harness-TargetBucket-v"), TargetPrefix: aws.String("harness-TargetPrefix-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketMetricsConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}, {"MetricsConfiguration", &s3types.MetricsConfiguration{Id: aws.String("harness-Id-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutBucketMetricsConfiguration(ctx, &s3.PutBucketMetricsConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v"), MetricsConfiguration: &s3types.MetricsConfiguration{Id: aws.String("harness-Id-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketNotificationConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"NotificationConfiguration", &s3types.NotificationConfiguration{EventBridgeConfiguration: &s3types.EventBridgeConfiguration{}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutBucketNotificationConfiguration(ctx, &s3.PutBucketNotificationConfigurationInput{Bucket: aws.String("example-bucket"), NotificationConfiguration: &s3types.NotificationConfiguration{EventBridgeConfiguration: &s3types.EventBridgeConfiguration{}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketOwnershipControls.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"OwnershipControls", &s3types.OwnershipControls{Rules: []s3types.OwnershipControlsRule{s3types.OwnershipControlsRule{ObjectOwnership: s3types.ObjectOwnershipBucketOwnerPreferred}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutBucketOwnershipControls(ctx, &s3.PutBucketOwnershipControlsInput{Bucket: aws.String("example-bucket"), OwnershipControls: &s3types.OwnershipControls{Rules: []s3types.OwnershipControlsRule{s3types.OwnershipControlsRule{ObjectOwnership: s3types.ObjectOwnershipBucketOwnerPreferred}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketPolicy.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Policy", aws.String("harness-Policy-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutBucketPolicy(ctx, &s3.PutBucketPolicyInput{Bucket: aws.String("example-bucket"), Policy: aws.String("harness-Policy-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketReplication.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"ReplicationConfiguration", &s3types.ReplicationConfiguration{Role: aws.String("harness-Role-v"), Rules: []s3types.ReplicationRule{s3types.ReplicationRule{Destination: &s3types.Destination{Bucket: aws.String("example-bucket")}, Status: s3types.ReplicationRuleStatusEnabled}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutBucketReplication(ctx, &s3.PutBucketReplicationInput{Bucket: aws.String("example-bucket"), ReplicationConfiguration: &s3types.ReplicationConfiguration{Role: aws.String("harness-Role-v"), Rules: []s3types.ReplicationRule{s3types.ReplicationRule{Destination: &s3types.Destination{Bucket: aws.String("example-bucket")}, Status: s3types.ReplicationRuleStatusEnabled}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketRequestPayment.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"RequestPaymentConfiguration", &s3types.RequestPaymentConfiguration{Payer: s3types.PayerRequester}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutBucketRequestPayment(ctx, &s3.PutBucketRequestPaymentInput{Bucket: aws.String("example-bucket"), RequestPaymentConfiguration: &s3types.RequestPaymentConfiguration{Payer: s3types.PayerRequester}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketTagging.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Tagging", &s3types.Tagging{TagSet: []s3types.Tag{s3types.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutBucketTagging(ctx, &s3.PutBucketTaggingInput{Bucket: aws.String("example-bucket"), Tagging: &s3types.Tagging{TagSet: []s3types.Tag{s3types.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketVersioning.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"VersioningConfiguration", &s3types.VersioningConfiguration{MFADelete: s3types.MFADeleteEnabled}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutBucketVersioning(ctx, &s3.PutBucketVersioningInput{Bucket: aws.String("example-bucket"), VersioningConfiguration: &s3types.VersioningConfiguration{MFADelete: s3types.MFADeleteEnabled}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketWebsite.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"WebsiteConfiguration", &s3types.WebsiteConfiguration{ErrorDocument: &s3types.ErrorDocument{Key: aws.String("harness-Key-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutBucketWebsite(ctx, &s3.PutBucketWebsiteInput{Bucket: aws.String("example-bucket"), WebsiteConfiguration: &s3types.WebsiteConfiguration{ErrorDocument: &s3types.ErrorDocument{Key: aws.String("harness-Key-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutObjectAcl.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutObjectAcl(ctx, &s3.PutObjectAclInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutObjectAnnotation.go:1 s3": {[]Arg{{"AnnotationName", aws.String("harness-AnnotationName-v")}, {"AnnotationPayload", strings.NewReader("harness-AnnotationPayload-v")}, {"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutObjectAnnotation(ctx, &s3.PutObjectAnnotationInput{AnnotationName: aws.String("harness-AnnotationName-v"), AnnotationPayload: strings.NewReader("harness-AnnotationPayload-v"), Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutObjectLegalHold.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutObjectLegalHold(ctx, &s3.PutObjectLegalHoldInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutObjectLockConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutObjectLockConfiguration(ctx, &s3.PutObjectLockConfigurationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutObjectRetention.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutObjectRetention(ctx, &s3.PutObjectRetentionInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutObjectTagging.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}, {"Tagging", &s3types.Tagging{TagSet: []s3types.Tag{s3types.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutObjectTagging(ctx, &s3.PutObjectTaggingInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v"), Tagging: &s3types.Tagging{TagSet: []s3types.Tag{s3types.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutPublicAccessBlock.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"PublicAccessBlockConfiguration", &s3types.PublicAccessBlockConfiguration{BlockPublicAcls: aws.Bool(true)}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutPublicAccessBlock(ctx, &s3.PutPublicAccessBlockInput{Bucket: aws.String("example-bucket"), PublicAccessBlockConfiguration: &s3types.PublicAccessBlockConfiguration{BlockPublicAcls: aws.Bool(true)}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_RenameObject.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}, {"RenameSource", aws.String("harness-RenameSource-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).RenameObject(ctx, &s3.RenameObjectInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v"), RenameSource: aws.String("harness-RenameSource-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_RestoreObject.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).RestoreObject(ctx, &s3.RestoreObjectInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_SelectObjectContent.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Expression", aws.String("harness-Expression-v")}, {"ExpressionType", s3types.ExpressionTypeSql}, {"InputSerialization", &s3types.InputSerialization{CSV: &s3types.CSVInput{AllowQuotedRecordDelimiter: aws.Bool(true)}}}, {"Key", aws.String("harness-Key-v")}, {"OutputSerialization", &s3types.OutputSerialization{CSV: &s3types.CSVOutput{FieldDelimiter: aws.String("harness-FieldDelimiter-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).SelectObjectContent(ctx, &s3.SelectObjectContentInput{Bucket: aws.String("example-bucket"), Expression: aws.String("harness-Expression-v"), ExpressionType: s3types.ExpressionTypeSql, InputSerialization: &s3types.InputSerialization{CSV: &s3types.CSVInput{AllowQuotedRecordDelimiter: aws.Bool(true)}}, Key: aws.String("harness-Key-v"), OutputSerialization: &s3types.OutputSerialization{CSV: &s3types.CSVOutput{FieldDelimiter: aws.String("harness-FieldDelimiter-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_UpdateBucketMetadataAnnotationTableConfiguration.go:1 s3": {[]Arg{{"AnnotationTableConfiguration", &s3types.AnnotationTableConfigurationUpdates{ConfigurationState: s3types.AnnotationConfigurationStateEnabled}}, {"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).UpdateBucketMetadataAnnotationTableConfiguration(ctx, &s3.UpdateBucketMetadataAnnotationTableConfigurationInput{AnnotationTableConfiguration: &s3types.AnnotationTableConfigurationUpdates{ConfigurationState: s3types.AnnotationConfigurationStateEnabled}, Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_UpdateBucketMetadataInventoryTableConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"InventoryTableConfiguration", &s3types.InventoryTableConfigurationUpdates{ConfigurationState: s3types.InventoryConfigurationStateEnabled}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).UpdateBucketMetadataInventoryTableConfiguration(ctx, &s3.UpdateBucketMetadataInventoryTableConfigurationInput{Bucket: aws.String("example-bucket"), InventoryTableConfiguration: &s3types.InventoryTableConfigurationUpdates{ConfigurationState: s3types.InventoryConfigurationStateEnabled}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_UpdateBucketMetadataJournalTableConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"JournalTableConfiguration", &s3types.JournalTableConfigurationUpdates{RecordExpiration: &s3types.RecordExpiration{Expiration: s3types.ExpirationStateEnabled}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).UpdateBucketMetadataJournalTableConfiguration(ctx, &s3.UpdateBucketMetadataJournalTableConfigurationInput{Bucket: aws.String("example-bucket"), JournalTableConfiguration: &s3types.JournalTableConfigurationUpdates{RecordExpiration: &s3types.RecordExpiration{Expiration: s3types.ExpirationStateEnabled}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_UpdateObjectEncryption.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}, {"ObjectEncryption", &s3types.ObjectEncryptionMemberSSEKMS{Value: s3types.SSEKMSEncryption{KMSKeyArn: aws.String("harness-KMSKeyArn-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).UpdateObjectEncryption(ctx, &s3.UpdateObjectEncryptionInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v"), ObjectEncryption: &s3types.ObjectEncryptionMemberSSEKMS{Value: s3types.SSEKMSEncryption{KMSKeyArn: aws.String("harness-KMSKeyArn-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_UploadPart.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}, {"PartNumber", aws.Int32(1)}, {"UploadId", aws.String("harness-UploadId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).UploadPart(ctx, &s3.UploadPartInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v"), PartNumber: aws.Int32(1), UploadId: aws.String("harness-UploadId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_UploadPartCopy.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"CopySource", aws.String("harness-CopySource-v")}, {"Key", aws.String("harness-Key-v")}, {"PartNumber", aws.Int32(1)}, {"UploadId", aws.String("harness-UploadId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).UploadPartCopy(ctx, &s3.UploadPartCopyInput{Bucket: aws.String("example-bucket"), CopySource: aws.String("harness-CopySource-v"), Key: aws.String("harness-Key-v"), PartNumber: aws.Int32(1), UploadId: aws.String("harness-UploadId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteObject.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketLifecycleConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketLifecycleConfiguration(ctx, &s3.GetBucketLifecycleConfigurationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketNotificationConfiguration.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetBucketNotificationConfiguration(ctx, &s3.GetBucketNotificationConfigurationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetObject.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListDirectoryBuckets.go:1 s3": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).ListDirectoryBuckets(ctx, &s3.ListDirectoryBucketsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListObjectsV2.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).ListObjectsV2(ctx, &s3.ListObjectsV2Input{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutObject.go:1 s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).PutObject(ctx, &s3.PutObjectInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_WriteGetObjectResponse.go:1 s3": {[]Arg{{"RequestRoute", aws.String("harness-RequestRoute-v")}, {"RequestToken", aws.String("harness-RequestToken-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg, func(o *s3.Options) {
			o.BaseEndpoint = aws.String(S3PathStyleEndpoint)
			o.UsePathStyle = true
			o.DisableS3ExpressSessionAuth = aws.Bool(true)
		}).WriteGetObjectResponse(ctx, &s3.WriteGetObjectResponseInput{RequestRoute: aws.String("harness-RequestRoute-v"), RequestToken: aws.String("harness-RequestToken-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime api_op_ApplyGuardrail.go:1 aws_bedrock": {[]Arg{{"Content", []bedrockruntimetypes.GuardrailContentBlock{&bedrockruntimetypes.GuardrailContentBlockMemberImage{Value: bedrockruntimetypes.GuardrailImageBlock{Format: bedrockruntimetypes.GuardrailImageFormatPng, Source: &bedrockruntimetypes.GuardrailImageSourceMemberBytes{Value: []byte("harness")}}}}}, {"GuardrailIdentifier", aws.String("harness-GuardrailIdentifier-v")}, {"GuardrailVersion", aws.String("harness-GuardrailVersion-v")}, {"Source", bedrockruntimetypes.GuardrailContentSourceInput}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := bedrockruntime.NewFromConfig(cfg).ApplyGuardrail(ctx, &bedrockruntime.ApplyGuardrailInput{Content: []bedrockruntimetypes.GuardrailContentBlock{&bedrockruntimetypes.GuardrailContentBlockMemberImage{Value: bedrockruntimetypes.GuardrailImageBlock{Format: bedrockruntimetypes.GuardrailImageFormatPng, Source: &bedrockruntimetypes.GuardrailImageSourceMemberBytes{Value: []byte("harness")}}}}, GuardrailIdentifier: aws.String("harness-GuardrailIdentifier-v"), GuardrailVersion: aws.String("harness-GuardrailVersion-v"), Source: bedrockruntimetypes.GuardrailContentSourceInput})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime api_op_Converse.go:1 aws_bedrock": {[]Arg{{"ModelId", aws.String("harness-ModelId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := bedrockruntime.NewFromConfig(cfg).Converse(ctx, &bedrockruntime.ConverseInput{ModelId: aws.String("harness-ModelId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime api_op_ConverseStream.go:1 aws_bedrock": {[]Arg{{"ModelId", aws.String("harness-ModelId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := bedrockruntime.NewFromConfig(cfg).ConverseStream(ctx, &bedrockruntime.ConverseStreamInput{ModelId: aws.String("harness-ModelId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime api_op_CountTokens.go:1 aws_bedrock": {[]Arg{{"Input", &bedrockruntimetypes.CountTokensInputMemberConverse{Value: bedrockruntimetypes.ConverseTokensRequest{AdditionalModelRequestFields: bedrockruntimedocument.NewLazyDocument(map[string]any{"harness": "harness"})}}}, {"ModelId", aws.String("harness-ModelId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := bedrockruntime.NewFromConfig(cfg).CountTokens(ctx, &bedrockruntime.CountTokensInput{Input: &bedrockruntimetypes.CountTokensInputMemberConverse{Value: bedrockruntimetypes.ConverseTokensRequest{AdditionalModelRequestFields: bedrockruntimedocument.NewLazyDocument(map[string]any{"harness": "harness"})}}, ModelId: aws.String("harness-ModelId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime api_op_GetAsyncInvoke.go:1 aws_bedrock": {[]Arg{{"InvocationArn", aws.String("harness-InvocationArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := bedrockruntime.NewFromConfig(cfg).GetAsyncInvoke(ctx, &bedrockruntime.GetAsyncInvokeInput{InvocationArn: aws.String("harness-InvocationArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime api_op_InvokeGuardrailChecks.go:1 aws_bedrock": {[]Arg{{"Checks", &bedrockruntimetypes.GuardrailChecksConfig{ContentFilter: &bedrockruntimetypes.GuardrailChecksContentFilterConfig{Categories: []bedrockruntimetypes.GuardrailChecksContentFilterCategoryConfig{bedrockruntimetypes.GuardrailChecksContentFilterCategoryConfig{Category: bedrockruntimetypes.GuardrailChecksContentFilterCategoryViolence}}}}}, {"Messages", []bedrockruntimetypes.GuardrailChecksMessage{bedrockruntimetypes.GuardrailChecksMessage{Content: []bedrockruntimetypes.GuardrailChecksContentBlock{&bedrockruntimetypes.GuardrailChecksContentBlockMemberText{Value: "harness-Value-v"}}, Role: bedrockruntimetypes.GuardrailChecksRoleUser}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := bedrockruntime.NewFromConfig(cfg).InvokeGuardrailChecks(ctx, &bedrockruntime.InvokeGuardrailChecksInput{Checks: &bedrockruntimetypes.GuardrailChecksConfig{ContentFilter: &bedrockruntimetypes.GuardrailChecksContentFilterConfig{Categories: []bedrockruntimetypes.GuardrailChecksContentFilterCategoryConfig{bedrockruntimetypes.GuardrailChecksContentFilterCategoryConfig{Category: bedrockruntimetypes.GuardrailChecksContentFilterCategoryViolence}}}}, Messages: []bedrockruntimetypes.GuardrailChecksMessage{bedrockruntimetypes.GuardrailChecksMessage{Content: []bedrockruntimetypes.GuardrailChecksContentBlock{&bedrockruntimetypes.GuardrailChecksContentBlockMemberText{Value: "harness-Value-v"}}, Role: bedrockruntimetypes.GuardrailChecksRoleUser}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime api_op_InvokeModel.go:1 aws_bedrock": {[]Arg{{"ModelId", aws.String("harness-ModelId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := bedrockruntime.NewFromConfig(cfg).InvokeModel(ctx, &bedrockruntime.InvokeModelInput{ModelId: aws.String("harness-ModelId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime api_op_InvokeModelWithBidirectionalStream.go:1 aws_bedrock": {[]Arg{{"ModelId", aws.String("harness-ModelId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		res, err := bedrockruntime.NewFromConfig(cfg).InvokeModelWithBidirectionalStream(ctx, &bedrockruntime.InvokeModelWithBidirectionalStreamInput{ModelId: aws.String("harness-ModelId-v")})
		if err != nil {
			return err
		}
		stream := res.GetStream()
		defer stream.Close()
		_ = stream.Writer.Close()
		for range stream.Events() {
		}
		return stream.Err()
	}},
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime api_op_InvokeModelWithResponseStream.go:1 aws_bedrock": {[]Arg{{"ModelId", aws.String("harness-ModelId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := bedrockruntime.NewFromConfig(cfg).InvokeModelWithResponseStream(ctx, &bedrockruntime.InvokeModelWithResponseStreamInput{ModelId: aws.String("harness-ModelId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime api_op_ListAsyncInvokes.go:1 aws_bedrock": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := bedrockruntime.NewFromConfig(cfg).ListAsyncInvokes(ctx, &bedrockruntime.ListAsyncInvokesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/bedrockruntime api_op_StartAsyncInvoke.go:1 aws_bedrock": {[]Arg{{"ModelId", aws.String("harness-ModelId-v")}, {"ModelInput", bedrockruntimedocument.NewLazyDocument(map[string]any{"harness": "harness"})}, {"OutputDataConfig", &bedrockruntimetypes.AsyncInvokeOutputDataConfigMemberS3OutputDataConfig{Value: bedrockruntimetypes.AsyncInvokeS3OutputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := bedrockruntime.NewFromConfig(cfg).StartAsyncInvoke(ctx, &bedrockruntime.StartAsyncInvokeInput{ModelId: aws.String("harness-ModelId-v"), ModelInput: bedrockruntimedocument.NewLazyDocument(map[string]any{"harness": "harness"}), OutputDataConfig: &bedrockruntimetypes.AsyncInvokeOutputDataConfigMemberS3OutputDataConfig{Value: bedrockruntimetypes.AsyncInvokeS3OutputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_AddTagsToCertificate.go:1 aws_certificate_manager": {[]Arg{{"CertificateArn", aws.String("harness-CertificateArn-v")}, {"Tags", []acmtypes.Tag{acmtypes.Tag{Key: aws.String("harness-Key-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).AddTagsToCertificate(ctx, &acm.AddTagsToCertificateInput{CertificateArn: aws.String("harness-CertificateArn-v"), Tags: []acmtypes.Tag{acmtypes.Tag{Key: aws.String("harness-Key-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_CreateAcmeDomainValidation.go:1 aws_certificate_manager": {[]Arg{{"AcmeEndpointArn", aws.String("harness-AcmeEndpointArn-v")}, {"DomainName", aws.String("harness-DomainName-v")}, {"PrevalidationOptions", &acmtypes.PrevalidationOptionsMemberDnsPrevalidation{Value: acmtypes.DnsPrevalidationOptions{DomainScope: &acmtypes.DomainScope{ExactDomain: acmtypes.DomainScopeOptionEnabled}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).CreateAcmeDomainValidation(ctx, &acm.CreateAcmeDomainValidationInput{AcmeEndpointArn: aws.String("harness-AcmeEndpointArn-v"), DomainName: aws.String("harness-DomainName-v"), PrevalidationOptions: &acmtypes.PrevalidationOptionsMemberDnsPrevalidation{Value: acmtypes.DnsPrevalidationOptions{DomainScope: &acmtypes.DomainScope{ExactDomain: acmtypes.DomainScopeOptionEnabled}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_CreateAcmeEndpoint.go:1 aws_certificate_manager": {[]Arg{{"AuthorizationBehavior", acmtypes.AcmeAuthorizationBehaviorPreApproved}, {"CertificateAuthority", &acmtypes.CertificateAuthorityMemberPublicCertificateAuthority{Value: acmtypes.PublicCertificateAuthority{AllowedKeyAlgorithms: []acmtypes.PublicKeyAlgorithm{acmtypes.PublicKeyAlgorithmRsa2048}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).CreateAcmeEndpoint(ctx, &acm.CreateAcmeEndpointInput{AuthorizationBehavior: acmtypes.AcmeAuthorizationBehaviorPreApproved, CertificateAuthority: &acmtypes.CertificateAuthorityMemberPublicCertificateAuthority{Value: acmtypes.PublicCertificateAuthority{AllowedKeyAlgorithms: []acmtypes.PublicKeyAlgorithm{acmtypes.PublicKeyAlgorithmRsa2048}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_CreateAcmeExternalAccountBinding.go:1 aws_certificate_manager": {[]Arg{{"AcmeEndpointArn", aws.String("harness-AcmeEndpointArn-v")}, {"RoleArn", aws.String("harness-RoleArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).CreateAcmeExternalAccountBinding(ctx, &acm.CreateAcmeExternalAccountBindingInput{AcmeEndpointArn: aws.String("harness-AcmeEndpointArn-v"), RoleArn: aws.String("harness-RoleArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_DeleteAcmeDomainValidation.go:1 aws_certificate_manager": {[]Arg{{"AcmeDomainValidationArn", aws.String("harness-AcmeDomainValidationArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).DeleteAcmeDomainValidation(ctx, &acm.DeleteAcmeDomainValidationInput{AcmeDomainValidationArn: aws.String("harness-AcmeDomainValidationArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_DeleteAcmeEndpoint.go:1 aws_certificate_manager": {[]Arg{{"AcmeEndpointArn", aws.String("harness-AcmeEndpointArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).DeleteAcmeEndpoint(ctx, &acm.DeleteAcmeEndpointInput{AcmeEndpointArn: aws.String("harness-AcmeEndpointArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_DeleteAcmeExternalAccountBinding.go:1 aws_certificate_manager": {[]Arg{{"AcmeExternalAccountBindingArn", aws.String("harness-AcmeExternalAccountBindingArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).DeleteAcmeExternalAccountBinding(ctx, &acm.DeleteAcmeExternalAccountBindingInput{AcmeExternalAccountBindingArn: aws.String("harness-AcmeExternalAccountBindingArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_DeleteCertificate.go:1 aws_certificate_manager": {[]Arg{{"CertificateArn", aws.String("harness-CertificateArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).DeleteCertificate(ctx, &acm.DeleteCertificateInput{CertificateArn: aws.String("harness-CertificateArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_DescribeAcmeAccount.go:1 aws_certificate_manager": {[]Arg{{"AccountUrl", aws.String("harness-AccountUrl-v")}, {"AcmeEndpointArn", aws.String("harness-AcmeEndpointArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).DescribeAcmeAccount(ctx, &acm.DescribeAcmeAccountInput{AccountUrl: aws.String("harness-AccountUrl-v"), AcmeEndpointArn: aws.String("harness-AcmeEndpointArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_DescribeAcmeDomainValidation.go:1 aws_certificate_manager": {[]Arg{{"AcmeDomainValidationArn", aws.String("harness-AcmeDomainValidationArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).DescribeAcmeDomainValidation(ctx, &acm.DescribeAcmeDomainValidationInput{AcmeDomainValidationArn: aws.String("harness-AcmeDomainValidationArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_DescribeAcmeEndpoint.go:1 aws_certificate_manager": {[]Arg{{"AcmeEndpointArn", aws.String("harness-AcmeEndpointArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).DescribeAcmeEndpoint(ctx, &acm.DescribeAcmeEndpointInput{AcmeEndpointArn: aws.String("harness-AcmeEndpointArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_DescribeAcmeExternalAccountBinding.go:1 aws_certificate_manager": {[]Arg{{"AcmeExternalAccountBindingArn", aws.String("harness-AcmeExternalAccountBindingArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).DescribeAcmeExternalAccountBinding(ctx, &acm.DescribeAcmeExternalAccountBindingInput{AcmeExternalAccountBindingArn: aws.String("harness-AcmeExternalAccountBindingArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_DescribeCertificate.go:1 aws_certificate_manager": {[]Arg{{"CertificateArn", aws.String("harness-CertificateArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).DescribeCertificate(ctx, &acm.DescribeCertificateInput{CertificateArn: aws.String("harness-CertificateArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_ExportCertificate.go:1 aws_certificate_manager": {[]Arg{{"CertificateArn", aws.String("harness-CertificateArn-v")}, {"Passphrase", []byte("harness")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).ExportCertificate(ctx, &acm.ExportCertificateInput{CertificateArn: aws.String("harness-CertificateArn-v"), Passphrase: []byte("harness")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_GetAccountConfiguration.go:1 aws_certificate_manager": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).GetAccountConfiguration(ctx, &acm.GetAccountConfigurationInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_GetAcmeExternalAccountBindingCredentials.go:1 aws_certificate_manager": {[]Arg{{"AcmeExternalAccountBindingArn", aws.String("harness-AcmeExternalAccountBindingArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).GetAcmeExternalAccountBindingCredentials(ctx, &acm.GetAcmeExternalAccountBindingCredentialsInput{AcmeExternalAccountBindingArn: aws.String("harness-AcmeExternalAccountBindingArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_GetCertificate.go:1 aws_certificate_manager": {[]Arg{{"CertificateArn", aws.String("harness-CertificateArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).GetCertificate(ctx, &acm.GetCertificateInput{CertificateArn: aws.String("harness-CertificateArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_ImportCertificate.go:1 aws_certificate_manager": {[]Arg{{"Certificate", []byte("harness")}, {"PrivateKey", []byte("harness")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).ImportCertificate(ctx, &acm.ImportCertificateInput{Certificate: []byte("harness"), PrivateKey: []byte("harness")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_ListAcmeAccounts.go:1 aws_certificate_manager": {[]Arg{{"AcmeEndpointArn", aws.String("harness-AcmeEndpointArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).ListAcmeAccounts(ctx, &acm.ListAcmeAccountsInput{AcmeEndpointArn: aws.String("harness-AcmeEndpointArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_ListAcmeDomainValidations.go:1 aws_certificate_manager": {[]Arg{{"AcmeEndpointArn", aws.String("harness-AcmeEndpointArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).ListAcmeDomainValidations(ctx, &acm.ListAcmeDomainValidationsInput{AcmeEndpointArn: aws.String("harness-AcmeEndpointArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_ListAcmeEndpoints.go:1 aws_certificate_manager": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).ListAcmeEndpoints(ctx, &acm.ListAcmeEndpointsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_ListAcmeExternalAccountBindings.go:1 aws_certificate_manager": {[]Arg{{"AcmeEndpointArn", aws.String("harness-AcmeEndpointArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).ListAcmeExternalAccountBindings(ctx, &acm.ListAcmeExternalAccountBindingsInput{AcmeEndpointArn: aws.String("harness-AcmeEndpointArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_ListCertificateDomainValidations.go:1 aws_certificate_manager": {[]Arg{{"CertificateArn", aws.String("harness-CertificateArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).ListCertificateDomainValidations(ctx, &acm.ListCertificateDomainValidationsInput{CertificateArn: aws.String("harness-CertificateArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_ListCertificates.go:1 aws_certificate_manager": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).ListCertificates(ctx, &acm.ListCertificatesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_ListTagsForCertificate.go:1 aws_certificate_manager": {[]Arg{{"CertificateArn", aws.String("harness-CertificateArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).ListTagsForCertificate(ctx, &acm.ListTagsForCertificateInput{CertificateArn: aws.String("harness-CertificateArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_ListTagsForResource.go:1 aws_certificate_manager": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).ListTagsForResource(ctx, &acm.ListTagsForResourceInput{ResourceArn: aws.String("harness-ResourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_PutAccountConfiguration.go:1 aws_certificate_manager": {[]Arg{{"IdempotencyToken", aws.String("harness-IdempotencyToken-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).PutAccountConfiguration(ctx, &acm.PutAccountConfigurationInput{IdempotencyToken: aws.String("harness-IdempotencyToken-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_RemoveTagsFromCertificate.go:1 aws_certificate_manager": {[]Arg{{"CertificateArn", aws.String("harness-CertificateArn-v")}, {"Tags", []acmtypes.Tag{acmtypes.Tag{Key: aws.String("harness-Key-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).RemoveTagsFromCertificate(ctx, &acm.RemoveTagsFromCertificateInput{CertificateArn: aws.String("harness-CertificateArn-v"), Tags: []acmtypes.Tag{acmtypes.Tag{Key: aws.String("harness-Key-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_RenewCertificate.go:1 aws_certificate_manager": {[]Arg{{"CertificateArn", aws.String("harness-CertificateArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).RenewCertificate(ctx, &acm.RenewCertificateInput{CertificateArn: aws.String("harness-CertificateArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_RequestCertificate.go:1 aws_certificate_manager": {[]Arg{{"DomainName", aws.String("harness-DomainName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).RequestCertificate(ctx, &acm.RequestCertificateInput{DomainName: aws.String("harness-DomainName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_ResendValidationEmail.go:1 aws_certificate_manager": {[]Arg{{"CertificateArn", aws.String("harness-CertificateArn-v")}, {"Domain", aws.String("harness-Domain-v")}, {"ValidationDomain", aws.String("harness-ValidationDomain-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).ResendValidationEmail(ctx, &acm.ResendValidationEmailInput{CertificateArn: aws.String("harness-CertificateArn-v"), Domain: aws.String("harness-Domain-v"), ValidationDomain: aws.String("harness-ValidationDomain-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_RevokeAcmeAccount.go:1 aws_certificate_manager": {[]Arg{{"AccountUrl", aws.String("harness-AccountUrl-v")}, {"AcmeEndpointArn", aws.String("harness-AcmeEndpointArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).RevokeAcmeAccount(ctx, &acm.RevokeAcmeAccountInput{AccountUrl: aws.String("harness-AccountUrl-v"), AcmeEndpointArn: aws.String("harness-AcmeEndpointArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_RevokeAcmeExternalAccountBinding.go:1 aws_certificate_manager": {[]Arg{{"AcmeExternalAccountBindingArn", aws.String("harness-AcmeExternalAccountBindingArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).RevokeAcmeExternalAccountBinding(ctx, &acm.RevokeAcmeExternalAccountBindingInput{AcmeExternalAccountBindingArn: aws.String("harness-AcmeExternalAccountBindingArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_RevokeCertificate.go:1 aws_certificate_manager": {[]Arg{{"CertificateArn", aws.String("harness-CertificateArn-v")}, {"RevocationReason", acmtypes.RevocationReasonUnspecified}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).RevokeCertificate(ctx, &acm.RevokeCertificateInput{CertificateArn: aws.String("harness-CertificateArn-v"), RevocationReason: acmtypes.RevocationReasonUnspecified})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_SearchCertificates.go:1 aws_certificate_manager": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).SearchCertificates(ctx, &acm.SearchCertificatesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_TagResource.go:1 aws_certificate_manager": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}, {"Tags", []acmtypes.Tag{acmtypes.Tag{Key: aws.String("harness-Key-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).TagResource(ctx, &acm.TagResourceInput{ResourceArn: aws.String("harness-ResourceArn-v"), Tags: []acmtypes.Tag{acmtypes.Tag{Key: aws.String("harness-Key-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_UntagResource.go:1 aws_certificate_manager": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}, {"TagKeys", []string{"harness-TagKeys-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).UntagResource(ctx, &acm.UntagResourceInput{ResourceArn: aws.String("harness-ResourceArn-v"), TagKeys: []string{"harness-TagKeys-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_UpdateAcmeDomainValidation.go:1 aws_certificate_manager": {[]Arg{{"AcmeDomainValidationArn", aws.String("harness-AcmeDomainValidationArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).UpdateAcmeDomainValidation(ctx, &acm.UpdateAcmeDomainValidationInput{AcmeDomainValidationArn: aws.String("harness-AcmeDomainValidationArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_UpdateAcmeEndpoint.go:1 aws_certificate_manager": {[]Arg{{"AcmeEndpointArn", aws.String("harness-AcmeEndpointArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).UpdateAcmeEndpoint(ctx, &acm.UpdateAcmeEndpointInput{AcmeEndpointArn: aws.String("harness-AcmeEndpointArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/acm api_op_UpdateCertificateOptions.go:1 aws_certificate_manager": {[]Arg{{"CertificateArn", aws.String("harness-CertificateArn-v")}, {"Options", &acmtypes.CertificateOptions{CertificateTransparencyLoggingPreference: acmtypes.CertificateTransparencyLoggingPreferenceEnabled}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := acm.NewFromConfig(cfg).UpdateCertificateOptions(ctx, &acm.UpdateCertificateOptionsInput{CertificateArn: aws.String("harness-CertificateArn-v"), Options: &acmtypes.CertificateOptions{CertificateTransparencyLoggingPreference: acmtypes.CertificateTransparencyLoggingPreferenceEnabled}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AddCustomAttributes.go:1 aws_cognito": {[]Arg{{"CustomAttributes", []cognitoidentityprovidertypes.SchemaAttributeType{cognitoidentityprovidertypes.SchemaAttributeType{AttributeDataType: cognitoidentityprovidertypes.AttributeDataTypeString}}}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AddCustomAttributes(ctx, &cognitoidentityprovider.AddCustomAttributesInput{CustomAttributes: []cognitoidentityprovidertypes.SchemaAttributeType{cognitoidentityprovidertypes.SchemaAttributeType{AttributeDataType: cognitoidentityprovidertypes.AttributeDataTypeString}}, UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AddUserPoolClientSecret.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AddUserPoolClientSecret(ctx, &cognitoidentityprovider.AddUserPoolClientSecretInput{ClientId: aws.String("harness-ClientId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminAddUserToGroup.go:1 aws_cognito": {[]Arg{{"GroupName", aws.String("harness-GroupName-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminAddUserToGroup(ctx, &cognitoidentityprovider.AdminAddUserToGroupInput{GroupName: aws.String("harness-GroupName-v"), UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminConfirmSignUp.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminConfirmSignUp(ctx, &cognitoidentityprovider.AdminConfirmSignUpInput{UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminCreateUser.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminCreateUser(ctx, &cognitoidentityprovider.AdminCreateUserInput{UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminDeleteSoftwareToken.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminDeleteSoftwareToken(ctx, &cognitoidentityprovider.AdminDeleteSoftwareTokenInput{UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminDeleteUser.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminDeleteUser(ctx, &cognitoidentityprovider.AdminDeleteUserInput{UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminDeleteUserAttributes.go:1 aws_cognito": {[]Arg{{"UserAttributeNames", []string{"harness-UserAttributeNames-v"}}, {"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminDeleteUserAttributes(ctx, &cognitoidentityprovider.AdminDeleteUserAttributesInput{UserAttributeNames: []string{"harness-UserAttributeNames-v"}, UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminDisableProviderForUser.go:1 aws_cognito": {[]Arg{{"User", &cognitoidentityprovidertypes.ProviderUserIdentifierType{ProviderAttributeName: aws.String("harness-ProviderAttributeName-v")}}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminDisableProviderForUser(ctx, &cognitoidentityprovider.AdminDisableProviderForUserInput{User: &cognitoidentityprovidertypes.ProviderUserIdentifierType{ProviderAttributeName: aws.String("harness-ProviderAttributeName-v")}, UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminDisableUser.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminDisableUser(ctx, &cognitoidentityprovider.AdminDisableUserInput{UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminEnableUser.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminEnableUser(ctx, &cognitoidentityprovider.AdminEnableUserInput{UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminForgetDevice.go:1 aws_cognito": {[]Arg{{"DeviceKey", aws.String("harness-DeviceKey-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminForgetDevice(ctx, &cognitoidentityprovider.AdminForgetDeviceInput{DeviceKey: aws.String("harness-DeviceKey-v"), UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminGetDevice.go:1 aws_cognito": {[]Arg{{"DeviceKey", aws.String("harness-DeviceKey-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminGetDevice(ctx, &cognitoidentityprovider.AdminGetDeviceInput{DeviceKey: aws.String("harness-DeviceKey-v"), UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminGetUser.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminGetUser(ctx, &cognitoidentityprovider.AdminGetUserInput{UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminGetUserAuthFactors.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminGetUserAuthFactors(ctx, &cognitoidentityprovider.AdminGetUserAuthFactorsInput{UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminInitiateAuth.go:1 aws_cognito": {[]Arg{{"AuthFlow", cognitoidentityprovidertypes.AuthFlowTypeUserSrpAuth}, {"ClientId", aws.String("harness-ClientId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminInitiateAuth(ctx, &cognitoidentityprovider.AdminInitiateAuthInput{AuthFlow: cognitoidentityprovidertypes.AuthFlowTypeUserSrpAuth, ClientId: aws.String("harness-ClientId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminLinkProviderForUser.go:1 aws_cognito": {[]Arg{{"DestinationUser", &cognitoidentityprovidertypes.ProviderUserIdentifierType{ProviderAttributeName: aws.String("harness-ProviderAttributeName-v")}}, {"SourceUser", &cognitoidentityprovidertypes.ProviderUserIdentifierType{ProviderAttributeName: aws.String("harness-ProviderAttributeName-v")}}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminLinkProviderForUser(ctx, &cognitoidentityprovider.AdminLinkProviderForUserInput{DestinationUser: &cognitoidentityprovidertypes.ProviderUserIdentifierType{ProviderAttributeName: aws.String("harness-ProviderAttributeName-v")}, SourceUser: &cognitoidentityprovidertypes.ProviderUserIdentifierType{ProviderAttributeName: aws.String("harness-ProviderAttributeName-v")}, UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminListDevices.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminListDevices(ctx, &cognitoidentityprovider.AdminListDevicesInput{UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminListGroupsForUser.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminListGroupsForUser(ctx, &cognitoidentityprovider.AdminListGroupsForUserInput{UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminListUserAuthEvents.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminListUserAuthEvents(ctx, &cognitoidentityprovider.AdminListUserAuthEventsInput{UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminRemoveUserFromGroup.go:1 aws_cognito": {[]Arg{{"GroupName", aws.String("harness-GroupName-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminRemoveUserFromGroup(ctx, &cognitoidentityprovider.AdminRemoveUserFromGroupInput{GroupName: aws.String("harness-GroupName-v"), UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminResetUserPassword.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminResetUserPassword(ctx, &cognitoidentityprovider.AdminResetUserPasswordInput{UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminRespondToAuthChallenge.go:1 aws_cognito": {[]Arg{{"ChallengeName", cognitoidentityprovidertypes.ChallengeNameTypeSmsMfa}, {"ClientId", aws.String("harness-ClientId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminRespondToAuthChallenge(ctx, &cognitoidentityprovider.AdminRespondToAuthChallengeInput{ChallengeName: cognitoidentityprovidertypes.ChallengeNameTypeSmsMfa, ClientId: aws.String("harness-ClientId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminSetUserMFAPreference.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminSetUserMFAPreference(ctx, &cognitoidentityprovider.AdminSetUserMFAPreferenceInput{UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminSetUserPassword.go:1 aws_cognito": {[]Arg{{"Password", aws.String("harness-Password-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminSetUserPassword(ctx, &cognitoidentityprovider.AdminSetUserPasswordInput{Password: aws.String("harness-Password-v"), UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminSetUserSettings.go:1 aws_cognito": {[]Arg{{"MFAOptions", []cognitoidentityprovidertypes.MFAOptionType{cognitoidentityprovidertypes.MFAOptionType{AttributeName: aws.String("harness-AttributeName-v")}}}, {"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminSetUserSettings(ctx, &cognitoidentityprovider.AdminSetUserSettingsInput{MFAOptions: []cognitoidentityprovidertypes.MFAOptionType{cognitoidentityprovidertypes.MFAOptionType{AttributeName: aws.String("harness-AttributeName-v")}}, UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminUpdateAuthEventFeedback.go:1 aws_cognito": {[]Arg{{"EventId", aws.String("harness-EventId-v")}, {"FeedbackValue", cognitoidentityprovidertypes.FeedbackValueTypeValid}, {"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminUpdateAuthEventFeedback(ctx, &cognitoidentityprovider.AdminUpdateAuthEventFeedbackInput{EventId: aws.String("harness-EventId-v"), FeedbackValue: cognitoidentityprovidertypes.FeedbackValueTypeValid, UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminUpdateDeviceStatus.go:1 aws_cognito": {[]Arg{{"DeviceKey", aws.String("harness-DeviceKey-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminUpdateDeviceStatus(ctx, &cognitoidentityprovider.AdminUpdateDeviceStatusInput{DeviceKey: aws.String("harness-DeviceKey-v"), UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminUpdateUserAttributes.go:1 aws_cognito": {[]Arg{{"UserAttributes", []cognitoidentityprovidertypes.AttributeType{cognitoidentityprovidertypes.AttributeType{Name: aws.String("harness-Name-v")}}}, {"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminUpdateUserAttributes(ctx, &cognitoidentityprovider.AdminUpdateUserAttributesInput{UserAttributes: []cognitoidentityprovidertypes.AttributeType{cognitoidentityprovidertypes.AttributeType{Name: aws.String("harness-Name-v")}}, UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminUserGlobalSignOut.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminUserGlobalSignOut(ctx, &cognitoidentityprovider.AdminUserGlobalSignOutInput{UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AssociateSoftwareToken.go:1 aws_cognito": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AssociateSoftwareToken(ctx, &cognitoidentityprovider.AssociateSoftwareTokenInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ChangePassword.go:1 aws_cognito": {[]Arg{{"AccessToken", aws.String("harness-AccessToken-v")}, {"ProposedPassword", aws.String("harness-ProposedPassword-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ChangePassword(ctx, &cognitoidentityprovider.ChangePasswordInput{AccessToken: aws.String("harness-AccessToken-v"), ProposedPassword: aws.String("harness-ProposedPassword-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_CompleteWebAuthnRegistration.go:1 aws_cognito": {[]Arg{{"AccessToken", aws.String("harness-AccessToken-v")}, {"Credential", cognitoidentityproviderdocument.NewLazyDocument(map[string]any{"harness": "harness"})}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).CompleteWebAuthnRegistration(ctx, &cognitoidentityprovider.CompleteWebAuthnRegistrationInput{AccessToken: aws.String("harness-AccessToken-v"), Credential: cognitoidentityproviderdocument.NewLazyDocument(map[string]any{"harness": "harness"})})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ConfirmDevice.go:1 aws_cognito": {[]Arg{{"AccessToken", aws.String("harness-AccessToken-v")}, {"DeviceKey", aws.String("harness-DeviceKey-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ConfirmDevice(ctx, &cognitoidentityprovider.ConfirmDeviceInput{AccessToken: aws.String("harness-AccessToken-v"), DeviceKey: aws.String("harness-DeviceKey-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ConfirmForgotPassword.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"ConfirmationCode", aws.String("harness-ConfirmationCode-v")}, {"Password", aws.String("harness-Password-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ConfirmForgotPassword(ctx, &cognitoidentityprovider.ConfirmForgotPasswordInput{ClientId: aws.String("harness-ClientId-v"), ConfirmationCode: aws.String("harness-ConfirmationCode-v"), Password: aws.String("harness-Password-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ConfirmSignUp.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"ConfirmationCode", aws.String("harness-ConfirmationCode-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ConfirmSignUp(ctx, &cognitoidentityprovider.ConfirmSignUpInput{ClientId: aws.String("harness-ClientId-v"), ConfirmationCode: aws.String("harness-ConfirmationCode-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_CreateGroup.go:1 aws_cognito": {[]Arg{{"GroupName", aws.String("harness-GroupName-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).CreateGroup(ctx, &cognitoidentityprovider.CreateGroupInput{GroupName: aws.String("harness-GroupName-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_CreateIdentityProvider.go:1 aws_cognito": {[]Arg{{"ProviderDetails", map[string]string{"harness-ProviderDetails-v": "harness-ProviderDetails-v"}}, {"ProviderName", aws.String("harness-ProviderName-v")}, {"ProviderType", cognitoidentityprovidertypes.IdentityProviderTypeTypeSaml}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).CreateIdentityProvider(ctx, &cognitoidentityprovider.CreateIdentityProviderInput{ProviderDetails: map[string]string{"harness-ProviderDetails-v": "harness-ProviderDetails-v"}, ProviderName: aws.String("harness-ProviderName-v"), ProviderType: cognitoidentityprovidertypes.IdentityProviderTypeTypeSaml, UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_CreateManagedLoginBranding.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).CreateManagedLoginBranding(ctx, &cognitoidentityprovider.CreateManagedLoginBrandingInput{ClientId: aws.String("harness-ClientId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_CreateResourceServer.go:1 aws_cognito": {[]Arg{{"Identifier", aws.String("harness-Identifier-v")}, {"Name", aws.String("harness-Name-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).CreateResourceServer(ctx, &cognitoidentityprovider.CreateResourceServerInput{Identifier: aws.String("harness-Identifier-v"), Name: aws.String("harness-Name-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_CreateTerms.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"Enforcement", cognitoidentityprovidertypes.TermsEnforcementTypeNone}, {"TermsName", aws.String("harness-TermsName-v")}, {"TermsSource", cognitoidentityprovidertypes.TermsSourceTypeLink}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).CreateTerms(ctx, &cognitoidentityprovider.CreateTermsInput{ClientId: aws.String("harness-ClientId-v"), Enforcement: cognitoidentityprovidertypes.TermsEnforcementTypeNone, TermsName: aws.String("harness-TermsName-v"), TermsSource: cognitoidentityprovidertypes.TermsSourceTypeLink, UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_CreateUserImportJob.go:1 aws_cognito": {[]Arg{{"CloudWatchLogsRoleArn", aws.String("harness-CloudWatchLogsRoleArn-v")}, {"JobName", aws.String("harness-JobName-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).CreateUserImportJob(ctx, &cognitoidentityprovider.CreateUserImportJobInput{CloudWatchLogsRoleArn: aws.String("harness-CloudWatchLogsRoleArn-v"), JobName: aws.String("harness-JobName-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_CreateUserPool.go:1 aws_cognito": {[]Arg{{"PoolName", aws.String("harness-PoolName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).CreateUserPool(ctx, &cognitoidentityprovider.CreateUserPoolInput{PoolName: aws.String("harness-PoolName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_CreateUserPoolClient.go:1 aws_cognito": {[]Arg{{"ClientName", aws.String("harness-ClientName-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).CreateUserPoolClient(ctx, &cognitoidentityprovider.CreateUserPoolClientInput{ClientName: aws.String("harness-ClientName-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_CreateUserPoolDomain.go:1 aws_cognito": {[]Arg{{"Domain", aws.String("harness-Domain-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).CreateUserPoolDomain(ctx, &cognitoidentityprovider.CreateUserPoolDomainInput{Domain: aws.String("harness-Domain-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_CreateUserPoolReplica.go:1 aws_cognito": {[]Arg{{"RegionName", aws.String("harness-RegionName-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).CreateUserPoolReplica(ctx, &cognitoidentityprovider.CreateUserPoolReplicaInput{RegionName: aws.String("harness-RegionName-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DeleteGroup.go:1 aws_cognito": {[]Arg{{"GroupName", aws.String("harness-GroupName-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DeleteGroup(ctx, &cognitoidentityprovider.DeleteGroupInput{GroupName: aws.String("harness-GroupName-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DeleteIdentityProvider.go:1 aws_cognito": {[]Arg{{"ProviderName", aws.String("harness-ProviderName-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DeleteIdentityProvider(ctx, &cognitoidentityprovider.DeleteIdentityProviderInput{ProviderName: aws.String("harness-ProviderName-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DeleteManagedLoginBranding.go:1 aws_cognito": {[]Arg{{"ManagedLoginBrandingId", aws.String("harness-ManagedLoginBrandingId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DeleteManagedLoginBranding(ctx, &cognitoidentityprovider.DeleteManagedLoginBrandingInput{ManagedLoginBrandingId: aws.String("harness-ManagedLoginBrandingId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DeleteResourceServer.go:1 aws_cognito": {[]Arg{{"Identifier", aws.String("harness-Identifier-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DeleteResourceServer(ctx, &cognitoidentityprovider.DeleteResourceServerInput{Identifier: aws.String("harness-Identifier-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DeleteTerms.go:1 aws_cognito": {[]Arg{{"TermsId", aws.String("harness-TermsId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DeleteTerms(ctx, &cognitoidentityprovider.DeleteTermsInput{TermsId: aws.String("harness-TermsId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DeleteUser.go:1 aws_cognito": {[]Arg{{"AccessToken", aws.String("harness-AccessToken-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DeleteUser(ctx, &cognitoidentityprovider.DeleteUserInput{AccessToken: aws.String("harness-AccessToken-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DeleteUserAttributes.go:1 aws_cognito": {[]Arg{{"AccessToken", aws.String("harness-AccessToken-v")}, {"UserAttributeNames", []string{"harness-UserAttributeNames-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DeleteUserAttributes(ctx, &cognitoidentityprovider.DeleteUserAttributesInput{AccessToken: aws.String("harness-AccessToken-v"), UserAttributeNames: []string{"harness-UserAttributeNames-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DeleteUserPool.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DeleteUserPool(ctx, &cognitoidentityprovider.DeleteUserPoolInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DeleteUserPoolClient.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DeleteUserPoolClient(ctx, &cognitoidentityprovider.DeleteUserPoolClientInput{ClientId: aws.String("harness-ClientId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DeleteUserPoolClientSecret.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"ClientSecretId", aws.String("harness-ClientSecretId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DeleteUserPoolClientSecret(ctx, &cognitoidentityprovider.DeleteUserPoolClientSecretInput{ClientId: aws.String("harness-ClientId-v"), ClientSecretId: aws.String("harness-ClientSecretId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DeleteUserPoolDomain.go:1 aws_cognito": {[]Arg{{"Domain", aws.String("harness-Domain-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DeleteUserPoolDomain(ctx, &cognitoidentityprovider.DeleteUserPoolDomainInput{Domain: aws.String("harness-Domain-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DeleteUserPoolReplica.go:1 aws_cognito": {[]Arg{{"RegionName", aws.String("harness-RegionName-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DeleteUserPoolReplica(ctx, &cognitoidentityprovider.DeleteUserPoolReplicaInput{RegionName: aws.String("harness-RegionName-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DeleteWebAuthnCredential.go:1 aws_cognito": {[]Arg{{"AccessToken", aws.String("harness-AccessToken-v")}, {"CredentialId", aws.String("harness-CredentialId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DeleteWebAuthnCredential(ctx, &cognitoidentityprovider.DeleteWebAuthnCredentialInput{AccessToken: aws.String("harness-AccessToken-v"), CredentialId: aws.String("harness-CredentialId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DescribeIdentityProvider.go:1 aws_cognito": {[]Arg{{"ProviderName", aws.String("harness-ProviderName-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DescribeIdentityProvider(ctx, &cognitoidentityprovider.DescribeIdentityProviderInput{ProviderName: aws.String("harness-ProviderName-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DescribeManagedLoginBranding.go:1 aws_cognito": {[]Arg{{"ManagedLoginBrandingId", aws.String("harness-ManagedLoginBrandingId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DescribeManagedLoginBranding(ctx, &cognitoidentityprovider.DescribeManagedLoginBrandingInput{ManagedLoginBrandingId: aws.String("harness-ManagedLoginBrandingId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DescribeManagedLoginBrandingByClient.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DescribeManagedLoginBrandingByClient(ctx, &cognitoidentityprovider.DescribeManagedLoginBrandingByClientInput{ClientId: aws.String("harness-ClientId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DescribeResourceServer.go:1 aws_cognito": {[]Arg{{"Identifier", aws.String("harness-Identifier-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DescribeResourceServer(ctx, &cognitoidentityprovider.DescribeResourceServerInput{Identifier: aws.String("harness-Identifier-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DescribeRiskConfiguration.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DescribeRiskConfiguration(ctx, &cognitoidentityprovider.DescribeRiskConfigurationInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DescribeTerms.go:1 aws_cognito": {[]Arg{{"TermsId", aws.String("harness-TermsId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DescribeTerms(ctx, &cognitoidentityprovider.DescribeTermsInput{TermsId: aws.String("harness-TermsId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DescribeTermsByClient.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"TermsName", aws.String("harness-TermsName-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DescribeTermsByClient(ctx, &cognitoidentityprovider.DescribeTermsByClientInput{ClientId: aws.String("harness-ClientId-v"), TermsName: aws.String("harness-TermsName-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DescribeUserImportJob.go:1 aws_cognito": {[]Arg{{"JobId", aws.String("harness-JobId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DescribeUserImportJob(ctx, &cognitoidentityprovider.DescribeUserImportJobInput{JobId: aws.String("harness-JobId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DescribeUserPool.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DescribeUserPool(ctx, &cognitoidentityprovider.DescribeUserPoolInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DescribeUserPoolClient.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DescribeUserPoolClient(ctx, &cognitoidentityprovider.DescribeUserPoolClientInput{ClientId: aws.String("harness-ClientId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DescribeUserPoolDomain.go:1 aws_cognito": {[]Arg{{"Domain", aws.String("harness-Domain-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DescribeUserPoolDomain(ctx, &cognitoidentityprovider.DescribeUserPoolDomainInput{Domain: aws.String("harness-Domain-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ForgetDevice.go:1 aws_cognito": {[]Arg{{"DeviceKey", aws.String("harness-DeviceKey-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ForgetDevice(ctx, &cognitoidentityprovider.ForgetDeviceInput{DeviceKey: aws.String("harness-DeviceKey-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ForgotPassword.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ForgotPassword(ctx, &cognitoidentityprovider.ForgotPasswordInput{ClientId: aws.String("harness-ClientId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_GetCSVHeader.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).GetCSVHeader(ctx, &cognitoidentityprovider.GetCSVHeaderInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_GetClientToken.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"Secret", aws.String("harness-Secret-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).GetClientToken(ctx, &cognitoidentityprovider.GetClientTokenInput{ClientId: aws.String("harness-ClientId-v"), Secret: aws.String("harness-Secret-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_GetDevice.go:1 aws_cognito": {[]Arg{{"DeviceKey", aws.String("harness-DeviceKey-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).GetDevice(ctx, &cognitoidentityprovider.GetDeviceInput{DeviceKey: aws.String("harness-DeviceKey-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_GetGroup.go:1 aws_cognito": {[]Arg{{"GroupName", aws.String("harness-GroupName-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).GetGroup(ctx, &cognitoidentityprovider.GetGroupInput{GroupName: aws.String("harness-GroupName-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_GetIdentityProviderByIdentifier.go:1 aws_cognito": {[]Arg{{"IdpIdentifier", aws.String("harness-IdpIdentifier-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).GetIdentityProviderByIdentifier(ctx, &cognitoidentityprovider.GetIdentityProviderByIdentifierInput{IdpIdentifier: aws.String("harness-IdpIdentifier-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_GetLogDeliveryConfiguration.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).GetLogDeliveryConfiguration(ctx, &cognitoidentityprovider.GetLogDeliveryConfigurationInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_GetProvisionedLimit.go:1 aws_cognito": {[]Arg{{"LimitDefinition", &cognitoidentityprovidertypes.LimitDefinitionType{Attributes: map[string]string{"harness-Attributes-v": "harness-Attributes-v"}, LimitClass: cognitoidentityprovidertypes.LimitClassApiCategory}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).GetProvisionedLimit(ctx, &cognitoidentityprovider.GetProvisionedLimitInput{LimitDefinition: &cognitoidentityprovidertypes.LimitDefinitionType{Attributes: map[string]string{"harness-Attributes-v": "harness-Attributes-v"}, LimitClass: cognitoidentityprovidertypes.LimitClassApiCategory}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_GetSigningCertificate.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).GetSigningCertificate(ctx, &cognitoidentityprovider.GetSigningCertificateInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_GetTokensFromRefreshToken.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"RefreshToken", aws.String("harness-RefreshToken-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).GetTokensFromRefreshToken(ctx, &cognitoidentityprovider.GetTokensFromRefreshTokenInput{ClientId: aws.String("harness-ClientId-v"), RefreshToken: aws.String("harness-RefreshToken-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_GetUICustomization.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).GetUICustomization(ctx, &cognitoidentityprovider.GetUICustomizationInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_GetUser.go:1 aws_cognito": {[]Arg{{"AccessToken", aws.String("harness-AccessToken-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).GetUser(ctx, &cognitoidentityprovider.GetUserInput{AccessToken: aws.String("harness-AccessToken-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_GetUserAttributeVerificationCode.go:1 aws_cognito": {[]Arg{{"AccessToken", aws.String("harness-AccessToken-v")}, {"AttributeName", aws.String("harness-AttributeName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).GetUserAttributeVerificationCode(ctx, &cognitoidentityprovider.GetUserAttributeVerificationCodeInput{AccessToken: aws.String("harness-AccessToken-v"), AttributeName: aws.String("harness-AttributeName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_GetUserAuthFactors.go:1 aws_cognito": {[]Arg{{"AccessToken", aws.String("harness-AccessToken-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).GetUserAuthFactors(ctx, &cognitoidentityprovider.GetUserAuthFactorsInput{AccessToken: aws.String("harness-AccessToken-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_GetUserPoolMfaConfig.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).GetUserPoolMfaConfig(ctx, &cognitoidentityprovider.GetUserPoolMfaConfigInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_GlobalSignOut.go:1 aws_cognito": {[]Arg{{"AccessToken", aws.String("harness-AccessToken-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).GlobalSignOut(ctx, &cognitoidentityprovider.GlobalSignOutInput{AccessToken: aws.String("harness-AccessToken-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_InitiateAuth.go:1 aws_cognito": {[]Arg{{"AuthFlow", cognitoidentityprovidertypes.AuthFlowTypeUserSrpAuth}, {"ClientId", aws.String("harness-ClientId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).InitiateAuth(ctx, &cognitoidentityprovider.InitiateAuthInput{AuthFlow: cognitoidentityprovidertypes.AuthFlowTypeUserSrpAuth, ClientId: aws.String("harness-ClientId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ListDevices.go:1 aws_cognito": {[]Arg{{"AccessToken", aws.String("harness-AccessToken-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ListDevices(ctx, &cognitoidentityprovider.ListDevicesInput{AccessToken: aws.String("harness-AccessToken-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ListGroups.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ListGroups(ctx, &cognitoidentityprovider.ListGroupsInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ListIdentityProviders.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ListIdentityProviders(ctx, &cognitoidentityprovider.ListIdentityProvidersInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ListResourceServers.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ListResourceServers(ctx, &cognitoidentityprovider.ListResourceServersInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ListTagsForResource.go:1 aws_cognito": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ListTagsForResource(ctx, &cognitoidentityprovider.ListTagsForResourceInput{ResourceArn: aws.String("harness-ResourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ListTerms.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ListTerms(ctx, &cognitoidentityprovider.ListTermsInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ListUserImportJobs.go:1 aws_cognito": {[]Arg{{"MaxResults", aws.Int32(1)}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ListUserImportJobs(ctx, &cognitoidentityprovider.ListUserImportJobsInput{MaxResults: aws.Int32(1), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ListUserPoolClientSecrets.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ListUserPoolClientSecrets(ctx, &cognitoidentityprovider.ListUserPoolClientSecretsInput{ClientId: aws.String("harness-ClientId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ListUserPoolClients.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ListUserPoolClients(ctx, &cognitoidentityprovider.ListUserPoolClientsInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ListUserPoolReplicas.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ListUserPoolReplicas(ctx, &cognitoidentityprovider.ListUserPoolReplicasInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ListUserPools.go:1 aws_cognito": {[]Arg{{"MaxResults", aws.Int32(1)}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ListUserPools(ctx, &cognitoidentityprovider.ListUserPoolsInput{MaxResults: aws.Int32(1)})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ListUsers.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ListUsers(ctx, &cognitoidentityprovider.ListUsersInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ListUsersInGroup.go:1 aws_cognito": {[]Arg{{"GroupName", aws.String("harness-GroupName-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ListUsersInGroup(ctx, &cognitoidentityprovider.ListUsersInGroupInput{GroupName: aws.String("harness-GroupName-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ListWebAuthnCredentials.go:1 aws_cognito": {[]Arg{{"AccessToken", aws.String("harness-AccessToken-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ListWebAuthnCredentials(ctx, &cognitoidentityprovider.ListWebAuthnCredentialsInput{AccessToken: aws.String("harness-AccessToken-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ResendConfirmationCode.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ResendConfirmationCode(ctx, &cognitoidentityprovider.ResendConfirmationCodeInput{ClientId: aws.String("harness-ClientId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_RespondToAuthChallenge.go:1 aws_cognito": {[]Arg{{"ChallengeName", cognitoidentityprovidertypes.ChallengeNameTypeSmsMfa}, {"ClientId", aws.String("harness-ClientId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).RespondToAuthChallenge(ctx, &cognitoidentityprovider.RespondToAuthChallengeInput{ChallengeName: cognitoidentityprovidertypes.ChallengeNameTypeSmsMfa, ClientId: aws.String("harness-ClientId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_RevokeToken.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"Token", aws.String("harness-Token-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).RevokeToken(ctx, &cognitoidentityprovider.RevokeTokenInput{ClientId: aws.String("harness-ClientId-v"), Token: aws.String("harness-Token-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_SetLogDeliveryConfiguration.go:1 aws_cognito": {[]Arg{{"LogConfigurations", []cognitoidentityprovidertypes.LogConfigurationType{cognitoidentityprovidertypes.LogConfigurationType{EventSource: cognitoidentityprovidertypes.EventSourceNameUserNotification, LogLevel: cognitoidentityprovidertypes.LogLevelError}}}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).SetLogDeliveryConfiguration(ctx, &cognitoidentityprovider.SetLogDeliveryConfigurationInput{LogConfigurations: []cognitoidentityprovidertypes.LogConfigurationType{cognitoidentityprovidertypes.LogConfigurationType{EventSource: cognitoidentityprovidertypes.EventSourceNameUserNotification, LogLevel: cognitoidentityprovidertypes.LogLevelError}}, UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_SetRiskConfiguration.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).SetRiskConfiguration(ctx, &cognitoidentityprovider.SetRiskConfigurationInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_SetUICustomization.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).SetUICustomization(ctx, &cognitoidentityprovider.SetUICustomizationInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_SetUserMFAPreference.go:1 aws_cognito": {[]Arg{{"AccessToken", aws.String("harness-AccessToken-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).SetUserMFAPreference(ctx, &cognitoidentityprovider.SetUserMFAPreferenceInput{AccessToken: aws.String("harness-AccessToken-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_SetUserPoolMfaConfig.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).SetUserPoolMfaConfig(ctx, &cognitoidentityprovider.SetUserPoolMfaConfigInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_SetUserSettings.go:1 aws_cognito": {[]Arg{{"AccessToken", aws.String("harness-AccessToken-v")}, {"MFAOptions", []cognitoidentityprovidertypes.MFAOptionType{cognitoidentityprovidertypes.MFAOptionType{AttributeName: aws.String("harness-AttributeName-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).SetUserSettings(ctx, &cognitoidentityprovider.SetUserSettingsInput{AccessToken: aws.String("harness-AccessToken-v"), MFAOptions: []cognitoidentityprovidertypes.MFAOptionType{cognitoidentityprovidertypes.MFAOptionType{AttributeName: aws.String("harness-AttributeName-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_SignUp.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).SignUp(ctx, &cognitoidentityprovider.SignUpInput{ClientId: aws.String("harness-ClientId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_StartUserImportJob.go:1 aws_cognito": {[]Arg{{"JobId", aws.String("harness-JobId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).StartUserImportJob(ctx, &cognitoidentityprovider.StartUserImportJobInput{JobId: aws.String("harness-JobId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_StartWebAuthnRegistration.go:1 aws_cognito": {[]Arg{{"AccessToken", aws.String("harness-AccessToken-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).StartWebAuthnRegistration(ctx, &cognitoidentityprovider.StartWebAuthnRegistrationInput{AccessToken: aws.String("harness-AccessToken-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_StopUserImportJob.go:1 aws_cognito": {[]Arg{{"JobId", aws.String("harness-JobId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).StopUserImportJob(ctx, &cognitoidentityprovider.StopUserImportJobInput{JobId: aws.String("harness-JobId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_TagResource.go:1 aws_cognito": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}, {"Tags", map[string]string{"harness-Tags-v": "harness-Tags-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).TagResource(ctx, &cognitoidentityprovider.TagResourceInput{ResourceArn: aws.String("harness-ResourceArn-v"), Tags: map[string]string{"harness-Tags-v": "harness-Tags-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_UntagResource.go:1 aws_cognito": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}, {"TagKeys", []string{"harness-TagKeys-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).UntagResource(ctx, &cognitoidentityprovider.UntagResourceInput{ResourceArn: aws.String("harness-ResourceArn-v"), TagKeys: []string{"harness-TagKeys-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_UpdateAuthEventFeedback.go:1 aws_cognito": {[]Arg{{"EventId", aws.String("harness-EventId-v")}, {"FeedbackToken", aws.String("harness-FeedbackToken-v")}, {"FeedbackValue", cognitoidentityprovidertypes.FeedbackValueTypeValid}, {"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).UpdateAuthEventFeedback(ctx, &cognitoidentityprovider.UpdateAuthEventFeedbackInput{EventId: aws.String("harness-EventId-v"), FeedbackToken: aws.String("harness-FeedbackToken-v"), FeedbackValue: cognitoidentityprovidertypes.FeedbackValueTypeValid, UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_UpdateDeviceStatus.go:1 aws_cognito": {[]Arg{{"AccessToken", aws.String("harness-AccessToken-v")}, {"DeviceKey", aws.String("harness-DeviceKey-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).UpdateDeviceStatus(ctx, &cognitoidentityprovider.UpdateDeviceStatusInput{AccessToken: aws.String("harness-AccessToken-v"), DeviceKey: aws.String("harness-DeviceKey-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_UpdateGroup.go:1 aws_cognito": {[]Arg{{"GroupName", aws.String("harness-GroupName-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).UpdateGroup(ctx, &cognitoidentityprovider.UpdateGroupInput{GroupName: aws.String("harness-GroupName-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_UpdateIdentityProvider.go:1 aws_cognito": {[]Arg{{"ProviderName", aws.String("harness-ProviderName-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).UpdateIdentityProvider(ctx, &cognitoidentityprovider.UpdateIdentityProviderInput{ProviderName: aws.String("harness-ProviderName-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_UpdateManagedLoginBranding.go:1 aws_cognito": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).UpdateManagedLoginBranding(ctx, &cognitoidentityprovider.UpdateManagedLoginBrandingInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_UpdateProvisionedLimit.go:1 aws_cognito": {[]Arg{{"LimitDefinition", &cognitoidentityprovidertypes.LimitDefinitionType{Attributes: map[string]string{"harness-Attributes-v": "harness-Attributes-v"}, LimitClass: cognitoidentityprovidertypes.LimitClassApiCategory}}, {"RequestedLimitValue", 1}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).UpdateProvisionedLimit(ctx, &cognitoidentityprovider.UpdateProvisionedLimitInput{LimitDefinition: &cognitoidentityprovidertypes.LimitDefinitionType{Attributes: map[string]string{"harness-Attributes-v": "harness-Attributes-v"}, LimitClass: cognitoidentityprovidertypes.LimitClassApiCategory}, RequestedLimitValue: 1})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_UpdateResourceServer.go:1 aws_cognito": {[]Arg{{"Identifier", aws.String("harness-Identifier-v")}, {"Name", aws.String("harness-Name-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).UpdateResourceServer(ctx, &cognitoidentityprovider.UpdateResourceServerInput{Identifier: aws.String("harness-Identifier-v"), Name: aws.String("harness-Name-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_UpdateTerms.go:1 aws_cognito": {[]Arg{{"TermsId", aws.String("harness-TermsId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).UpdateTerms(ctx, &cognitoidentityprovider.UpdateTermsInput{TermsId: aws.String("harness-TermsId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_UpdateUserAttributes.go:1 aws_cognito": {[]Arg{{"AccessToken", aws.String("harness-AccessToken-v")}, {"UserAttributes", []cognitoidentityprovidertypes.AttributeType{cognitoidentityprovidertypes.AttributeType{Name: aws.String("harness-Name-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).UpdateUserAttributes(ctx, &cognitoidentityprovider.UpdateUserAttributesInput{AccessToken: aws.String("harness-AccessToken-v"), UserAttributes: []cognitoidentityprovidertypes.AttributeType{cognitoidentityprovidertypes.AttributeType{Name: aws.String("harness-Name-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_UpdateUserPool.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).UpdateUserPool(ctx, &cognitoidentityprovider.UpdateUserPoolInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_UpdateUserPoolClient.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).UpdateUserPoolClient(ctx, &cognitoidentityprovider.UpdateUserPoolClientInput{ClientId: aws.String("harness-ClientId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_UpdateUserPoolDomain.go:1 aws_cognito": {[]Arg{{"Domain", aws.String("harness-Domain-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).UpdateUserPoolDomain(ctx, &cognitoidentityprovider.UpdateUserPoolDomainInput{Domain: aws.String("harness-Domain-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_UpdateUserPoolReplica.go:1 aws_cognito": {[]Arg{{"RegionName", aws.String("harness-RegionName-v")}, {"Status", cognitoidentityprovidertypes.UpdateReplicaStatusTypeActive}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).UpdateUserPoolReplica(ctx, &cognitoidentityprovider.UpdateUserPoolReplicaInput{RegionName: aws.String("harness-RegionName-v"), Status: cognitoidentityprovidertypes.UpdateReplicaStatusTypeActive, UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_VerifySoftwareToken.go:1 aws_cognito": {[]Arg{{"UserCode", aws.String("harness-UserCode-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).VerifySoftwareToken(ctx, &cognitoidentityprovider.VerifySoftwareTokenInput{UserCode: aws.String("harness-UserCode-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_VerifyUserAttribute.go:1 aws_cognito": {[]Arg{{"AccessToken", aws.String("harness-AccessToken-v")}, {"AttributeName", aws.String("harness-AttributeName-v")}, {"Code", aws.String("harness-Code-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).VerifyUserAttribute(ctx, &cognitoidentityprovider.VerifyUserAttributeInput{AccessToken: aws.String("harness-AccessToken-v"), AttributeName: aws.String("harness-AttributeName-v"), Code: aws.String("harness-Code-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminListUserSessions.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminListUserSessions(ctx, &cognitoidentityprovider.AdminListUserSessionsInput{UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_AdminRevokeUserSession.go:1 aws_cognito": {[]Arg{{"SessionId", aws.String("harness-SessionId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}, {"Username", aws.String("harness-Username-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).AdminRevokeUserSession(ctx, &cognitoidentityprovider.AdminRevokeUserSessionInput{SessionId: aws.String("harness-SessionId-v"), UserPoolId: aws.String("harness-UserPoolId-v"), Username: aws.String("harness-Username-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_CancelPointInTimeRecovery.go:1 aws_cognito": {[]Arg{{"RestoreId", aws.String("harness-RestoreId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).CancelPointInTimeRecovery(ctx, &cognitoidentityprovider.CancelPointInTimeRecoveryInput{RestoreId: aws.String("harness-RestoreId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_CreateCIMDPolicy.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"PolicyName", aws.String("harness-PolicyName-v")}, {"URLPatterns", []string{"harness-URLPatterns-v"}}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).CreateCIMDPolicy(ctx, &cognitoidentityprovider.CreateCIMDPolicyInput{ClientId: aws.String("harness-ClientId-v"), PolicyName: aws.String("harness-PolicyName-v"), URLPatterns: []string{"harness-URLPatterns-v"}, UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DeleteCIMDPolicy.go:1 aws_cognito": {[]Arg{{"CIMDPolicyId", aws.String("harness-CIMDPolicyId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DeleteCIMDPolicy(ctx, &cognitoidentityprovider.DeleteCIMDPolicyInput{CIMDPolicyId: aws.String("harness-CIMDPolicyId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DescribeCIMDPolicy.go:1 aws_cognito": {[]Arg{{"CIMDPolicyId", aws.String("harness-CIMDPolicyId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DescribeCIMDPolicy(ctx, &cognitoidentityprovider.DescribeCIMDPolicyInput{CIMDPolicyId: aws.String("harness-CIMDPolicyId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_DescribePointInTimeRecovery.go:1 aws_cognito": {[]Arg{{"RestoreId", aws.String("harness-RestoreId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).DescribePointInTimeRecovery(ctx, &cognitoidentityprovider.DescribePointInTimeRecoveryInput{RestoreId: aws.String("harness-RestoreId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_GetDerivedToken.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"SubjectToken", aws.String("harness-SubjectToken-v")}, {"SubjectTokenType", cognitoidentityprovidertypes.TokenTypeIdentifierTypeAccessToken}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).GetDerivedToken(ctx, &cognitoidentityprovider.GetDerivedTokenInput{ClientId: aws.String("harness-ClientId-v"), SubjectToken: aws.String("harness-SubjectToken-v"), SubjectTokenType: cognitoidentityprovidertypes.TokenTypeIdentifierTypeAccessToken})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_GetUserPoolClientSessionConfiguration.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).GetUserPoolClientSessionConfiguration(ctx, &cognitoidentityprovider.GetUserPoolClientSessionConfigurationInput{ClientId: aws.String("harness-ClientId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_GetUserPoolSessionConfiguration.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).GetUserPoolSessionConfiguration(ctx, &cognitoidentityprovider.GetUserPoolSessionConfigurationInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_InitiatePointInTimeRecovery.go:1 aws_cognito": {[]Arg{{"RestoreTimestamp", aws.Time(time.Unix(1700000000, 0))}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).InitiatePointInTimeRecovery(ctx, &cognitoidentityprovider.InitiatePointInTimeRecoveryInput{RestoreTimestamp: aws.Time(time.Unix(1700000000, 0)), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ListCIMDPolicies.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ListCIMDPolicies(ctx, &cognitoidentityprovider.ListCIMDPoliciesInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ListClientMetadataURLs.go:1 aws_cognito": {[]Arg{{"CIMDPolicyId", aws.String("harness-CIMDPolicyId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ListClientMetadataURLs(ctx, &cognitoidentityprovider.ListClientMetadataURLsInput{CIMDPolicyId: aws.String("harness-CIMDPolicyId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ListPointInTimeRecoveries.go:1 aws_cognito": {[]Arg{{"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ListPointInTimeRecoveries(ctx, &cognitoidentityprovider.ListPointInTimeRecoveriesInput{UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_ListUserSessions.go:1 aws_cognito": {[]Arg{{"AccessToken", aws.String("harness-AccessToken-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).ListUserSessions(ctx, &cognitoidentityprovider.ListUserSessionsInput{AccessToken: aws.String("harness-AccessToken-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_RevokeUserSession.go:1 aws_cognito": {[]Arg{{"AccessToken", aws.String("harness-AccessToken-v")}, {"SessionId", aws.String("harness-SessionId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).RevokeUserSession(ctx, &cognitoidentityprovider.RevokeUserSessionInput{AccessToken: aws.String("harness-AccessToken-v"), SessionId: aws.String("harness-SessionId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_SetUserPoolClientSessionConfiguration.go:1 aws_cognito": {[]Arg{{"ClientId", aws.String("harness-ClientId-v")}, {"SSOSession", &cognitoidentityprovidertypes.ClientSSOSessionConfigType{MaxValidityMinutes: aws.Int32(1)}}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).SetUserPoolClientSessionConfiguration(ctx, &cognitoidentityprovider.SetUserPoolClientSessionConfigurationInput{ClientId: aws.String("harness-ClientId-v"), SSOSession: &cognitoidentityprovidertypes.ClientSSOSessionConfigType{MaxValidityMinutes: aws.Int32(1)}, UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_SetUserPoolSessionConfiguration.go:1 aws_cognito": {[]Arg{{"TokenSession", &cognitoidentityprovidertypes.UserPoolTokenSessionConfigType{MaxPerUser: aws.Int32(1)}}, {"UserPoolId", aws.String("harness-UserPoolId-v")}, {"UserSessionTracking", cognitoidentityprovidertypes.UserSessionTrackingTypeEnabled}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).SetUserPoolSessionConfiguration(ctx, &cognitoidentityprovider.SetUserPoolSessionConfigurationInput{TokenSession: &cognitoidentityprovidertypes.UserPoolTokenSessionConfigType{MaxPerUser: aws.Int32(1)}, UserPoolId: aws.String("harness-UserPoolId-v"), UserSessionTracking: cognitoidentityprovidertypes.UserSessionTrackingTypeEnabled})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_StartPointInTimeRecovery.go:1 aws_cognito": {[]Arg{{"RestoreId", aws.String("harness-RestoreId-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).StartPointInTimeRecovery(ctx, &cognitoidentityprovider.StartPointInTimeRecoveryInput{RestoreId: aws.String("harness-RestoreId-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_UpdateCIMDPolicy.go:1 aws_cognito": {[]Arg{{"CIMDPolicyId", aws.String("harness-CIMDPolicyId-v")}, {"ClientId", aws.String("harness-ClientId-v")}, {"URLPatterns", []string{"harness-URLPatterns-v"}}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).UpdateCIMDPolicy(ctx, &cognitoidentityprovider.UpdateCIMDPolicyInput{CIMDPolicyId: aws.String("harness-CIMDPolicyId-v"), ClientId: aws.String("harness-ClientId-v"), URLPatterns: []string{"harness-URLPatterns-v"}, UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/cognitoidentityprovider api_op_UpdateClientMetadataURLState.go:1 aws_cognito": {[]Arg{{"Action", cognitoidentityprovidertypes.CIMDCacheActionTypeRefresh}, {"CIMDPolicyId", aws.String("harness-CIMDPolicyId-v")}, {"URL", aws.String("harness-URL-v")}, {"UserPoolId", aws.String("harness-UserPoolId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := cognitoidentityprovider.NewFromConfig(cfg).UpdateClientMetadataURLState(ctx, &cognitoidentityprovider.UpdateClientMetadataURLStateInput{Action: cognitoidentityprovidertypes.CIMDCacheActionTypeRefresh, CIMDPolicyId: aws.String("harness-CIMDPolicyId-v"), URL: aws.String("harness-URL-v"), UserPoolId: aws.String("harness-UserPoolId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_BatchDetectDominantLanguage.go:1 aws_comprehend": {[]Arg{{"TextList", []string{"harness-TextList-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).BatchDetectDominantLanguage(ctx, &comprehend.BatchDetectDominantLanguageInput{TextList: []string{"harness-TextList-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_BatchDetectEntities.go:1 aws_comprehend": {[]Arg{{"LanguageCode", comprehendtypes.LanguageCodeEn}, {"TextList", []string{"harness-TextList-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).BatchDetectEntities(ctx, &comprehend.BatchDetectEntitiesInput{LanguageCode: comprehendtypes.LanguageCodeEn, TextList: []string{"harness-TextList-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_BatchDetectKeyPhrases.go:1 aws_comprehend": {[]Arg{{"LanguageCode", comprehendtypes.LanguageCodeEn}, {"TextList", []string{"harness-TextList-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).BatchDetectKeyPhrases(ctx, &comprehend.BatchDetectKeyPhrasesInput{LanguageCode: comprehendtypes.LanguageCodeEn, TextList: []string{"harness-TextList-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_BatchDetectSentiment.go:1 aws_comprehend": {[]Arg{{"LanguageCode", comprehendtypes.LanguageCodeEn}, {"TextList", []string{"harness-TextList-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).BatchDetectSentiment(ctx, &comprehend.BatchDetectSentimentInput{LanguageCode: comprehendtypes.LanguageCodeEn, TextList: []string{"harness-TextList-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_BatchDetectSyntax.go:1 aws_comprehend": {[]Arg{{"LanguageCode", comprehendtypes.SyntaxLanguageCodeEn}, {"TextList", []string{"harness-TextList-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).BatchDetectSyntax(ctx, &comprehend.BatchDetectSyntaxInput{LanguageCode: comprehendtypes.SyntaxLanguageCodeEn, TextList: []string{"harness-TextList-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_BatchDetectTargetedSentiment.go:1 aws_comprehend": {[]Arg{{"LanguageCode", comprehendtypes.LanguageCodeEn}, {"TextList", []string{"harness-TextList-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).BatchDetectTargetedSentiment(ctx, &comprehend.BatchDetectTargetedSentimentInput{LanguageCode: comprehendtypes.LanguageCodeEn, TextList: []string{"harness-TextList-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_ClassifyDocument.go:1 aws_comprehend": {[]Arg{{"EndpointArn", aws.String("harness-EndpointArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).ClassifyDocument(ctx, &comprehend.ClassifyDocumentInput{EndpointArn: aws.String("harness-EndpointArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_ContainsPiiEntities.go:1 aws_comprehend": {[]Arg{{"LanguageCode", comprehendtypes.LanguageCodeEn}, {"Text", aws.String("harness-Text-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).ContainsPiiEntities(ctx, &comprehend.ContainsPiiEntitiesInput{LanguageCode: comprehendtypes.LanguageCodeEn, Text: aws.String("harness-Text-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_CreateDataset.go:1 aws_comprehend": {[]Arg{{"DatasetName", aws.String("harness-DatasetName-v")}, {"FlywheelArn", aws.String("harness-FlywheelArn-v")}, {"InputDataConfig", &comprehendtypes.DatasetInputDataConfig{AugmentedManifests: []comprehendtypes.DatasetAugmentedManifestsListItem{comprehendtypes.DatasetAugmentedManifestsListItem{AttributeNames: []string{"harness-AttributeNames-v"}, S3Uri: aws.String("harness-S3Uri-v")}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).CreateDataset(ctx, &comprehend.CreateDatasetInput{DatasetName: aws.String("harness-DatasetName-v"), FlywheelArn: aws.String("harness-FlywheelArn-v"), InputDataConfig: &comprehendtypes.DatasetInputDataConfig{AugmentedManifests: []comprehendtypes.DatasetAugmentedManifestsListItem{comprehendtypes.DatasetAugmentedManifestsListItem{AttributeNames: []string{"harness-AttributeNames-v"}, S3Uri: aws.String("harness-S3Uri-v")}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_CreateDocumentClassifier.go:1 aws_comprehend": {[]Arg{{"DataAccessRoleArn", aws.String("harness-DataAccessRoleArn-v")}, {"DocumentClassifierName", aws.String("harness-DocumentClassifierName-v")}, {"InputDataConfig", &comprehendtypes.DocumentClassifierInputDataConfig{AugmentedManifests: []comprehendtypes.AugmentedManifestsListItem{comprehendtypes.AugmentedManifestsListItem{AttributeNames: []string{"harness-AttributeNames-v"}, S3Uri: aws.String("harness-S3Uri-v")}}}}, {"LanguageCode", comprehendtypes.LanguageCodeEn}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).CreateDocumentClassifier(ctx, &comprehend.CreateDocumentClassifierInput{DataAccessRoleArn: aws.String("harness-DataAccessRoleArn-v"), DocumentClassifierName: aws.String("harness-DocumentClassifierName-v"), InputDataConfig: &comprehendtypes.DocumentClassifierInputDataConfig{AugmentedManifests: []comprehendtypes.AugmentedManifestsListItem{comprehendtypes.AugmentedManifestsListItem{AttributeNames: []string{"harness-AttributeNames-v"}, S3Uri: aws.String("harness-S3Uri-v")}}}, LanguageCode: comprehendtypes.LanguageCodeEn})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_CreateEndpoint.go:1 aws_comprehend": {[]Arg{{"DesiredInferenceUnits", aws.Int32(1)}, {"EndpointName", aws.String("harness-EndpointName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).CreateEndpoint(ctx, &comprehend.CreateEndpointInput{DesiredInferenceUnits: aws.Int32(1), EndpointName: aws.String("harness-EndpointName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_CreateEntityRecognizer.go:1 aws_comprehend": {[]Arg{{"DataAccessRoleArn", aws.String("harness-DataAccessRoleArn-v")}, {"InputDataConfig", &comprehendtypes.EntityRecognizerInputDataConfig{EntityTypes: []comprehendtypes.EntityTypesListItem{comprehendtypes.EntityTypesListItem{Type: aws.String("harness-Type-v")}}}}, {"LanguageCode", comprehendtypes.LanguageCodeEn}, {"RecognizerName", aws.String("harness-RecognizerName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).CreateEntityRecognizer(ctx, &comprehend.CreateEntityRecognizerInput{DataAccessRoleArn: aws.String("harness-DataAccessRoleArn-v"), InputDataConfig: &comprehendtypes.EntityRecognizerInputDataConfig{EntityTypes: []comprehendtypes.EntityTypesListItem{comprehendtypes.EntityTypesListItem{Type: aws.String("harness-Type-v")}}}, LanguageCode: comprehendtypes.LanguageCodeEn, RecognizerName: aws.String("harness-RecognizerName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_CreateFlywheel.go:1 aws_comprehend": {[]Arg{{"DataAccessRoleArn", aws.String("harness-DataAccessRoleArn-v")}, {"DataLakeS3Uri", aws.String("harness-DataLakeS3Uri-v")}, {"FlywheelName", aws.String("harness-FlywheelName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).CreateFlywheel(ctx, &comprehend.CreateFlywheelInput{DataAccessRoleArn: aws.String("harness-DataAccessRoleArn-v"), DataLakeS3Uri: aws.String("harness-DataLakeS3Uri-v"), FlywheelName: aws.String("harness-FlywheelName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DeleteDocumentClassifier.go:1 aws_comprehend": {[]Arg{{"DocumentClassifierArn", aws.String("harness-DocumentClassifierArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DeleteDocumentClassifier(ctx, &comprehend.DeleteDocumentClassifierInput{DocumentClassifierArn: aws.String("harness-DocumentClassifierArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DeleteEndpoint.go:1 aws_comprehend": {[]Arg{{"EndpointArn", aws.String("harness-EndpointArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DeleteEndpoint(ctx, &comprehend.DeleteEndpointInput{EndpointArn: aws.String("harness-EndpointArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DeleteEntityRecognizer.go:1 aws_comprehend": {[]Arg{{"EntityRecognizerArn", aws.String("harness-EntityRecognizerArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DeleteEntityRecognizer(ctx, &comprehend.DeleteEntityRecognizerInput{EntityRecognizerArn: aws.String("harness-EntityRecognizerArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DeleteFlywheel.go:1 aws_comprehend": {[]Arg{{"FlywheelArn", aws.String("harness-FlywheelArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DeleteFlywheel(ctx, &comprehend.DeleteFlywheelInput{FlywheelArn: aws.String("harness-FlywheelArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DeleteResourcePolicy.go:1 aws_comprehend": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DeleteResourcePolicy(ctx, &comprehend.DeleteResourcePolicyInput{ResourceArn: aws.String("harness-ResourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DescribeDataset.go:1 aws_comprehend": {[]Arg{{"DatasetArn", aws.String("harness-DatasetArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DescribeDataset(ctx, &comprehend.DescribeDatasetInput{DatasetArn: aws.String("harness-DatasetArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DescribeDocumentClassificationJob.go:1 aws_comprehend": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DescribeDocumentClassificationJob(ctx, &comprehend.DescribeDocumentClassificationJobInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DescribeDocumentClassifier.go:1 aws_comprehend": {[]Arg{{"DocumentClassifierArn", aws.String("harness-DocumentClassifierArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DescribeDocumentClassifier(ctx, &comprehend.DescribeDocumentClassifierInput{DocumentClassifierArn: aws.String("harness-DocumentClassifierArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DescribeDominantLanguageDetectionJob.go:1 aws_comprehend": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DescribeDominantLanguageDetectionJob(ctx, &comprehend.DescribeDominantLanguageDetectionJobInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DescribeEndpoint.go:1 aws_comprehend": {[]Arg{{"EndpointArn", aws.String("harness-EndpointArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DescribeEndpoint(ctx, &comprehend.DescribeEndpointInput{EndpointArn: aws.String("harness-EndpointArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DescribeEntitiesDetectionJob.go:1 aws_comprehend": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DescribeEntitiesDetectionJob(ctx, &comprehend.DescribeEntitiesDetectionJobInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DescribeEntityRecognizer.go:1 aws_comprehend": {[]Arg{{"EntityRecognizerArn", aws.String("harness-EntityRecognizerArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DescribeEntityRecognizer(ctx, &comprehend.DescribeEntityRecognizerInput{EntityRecognizerArn: aws.String("harness-EntityRecognizerArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DescribeEventsDetectionJob.go:1 aws_comprehend": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DescribeEventsDetectionJob(ctx, &comprehend.DescribeEventsDetectionJobInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DescribeFlywheel.go:1 aws_comprehend": {[]Arg{{"FlywheelArn", aws.String("harness-FlywheelArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DescribeFlywheel(ctx, &comprehend.DescribeFlywheelInput{FlywheelArn: aws.String("harness-FlywheelArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DescribeFlywheelIteration.go:1 aws_comprehend": {[]Arg{{"FlywheelArn", aws.String("harness-FlywheelArn-v")}, {"FlywheelIterationId", aws.String("harness-FlywheelIterationId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DescribeFlywheelIteration(ctx, &comprehend.DescribeFlywheelIterationInput{FlywheelArn: aws.String("harness-FlywheelArn-v"), FlywheelIterationId: aws.String("harness-FlywheelIterationId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DescribeKeyPhrasesDetectionJob.go:1 aws_comprehend": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DescribeKeyPhrasesDetectionJob(ctx, &comprehend.DescribeKeyPhrasesDetectionJobInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DescribePiiEntitiesDetectionJob.go:1 aws_comprehend": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DescribePiiEntitiesDetectionJob(ctx, &comprehend.DescribePiiEntitiesDetectionJobInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DescribeResourcePolicy.go:1 aws_comprehend": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DescribeResourcePolicy(ctx, &comprehend.DescribeResourcePolicyInput{ResourceArn: aws.String("harness-ResourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DescribeSentimentDetectionJob.go:1 aws_comprehend": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DescribeSentimentDetectionJob(ctx, &comprehend.DescribeSentimentDetectionJobInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DescribeTargetedSentimentDetectionJob.go:1 aws_comprehend": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DescribeTargetedSentimentDetectionJob(ctx, &comprehend.DescribeTargetedSentimentDetectionJobInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DescribeTopicsDetectionJob.go:1 aws_comprehend": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DescribeTopicsDetectionJob(ctx, &comprehend.DescribeTopicsDetectionJobInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DetectDominantLanguage.go:1 aws_comprehend": {[]Arg{{"Text", aws.String("harness-Text-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DetectDominantLanguage(ctx, &comprehend.DetectDominantLanguageInput{Text: aws.String("harness-Text-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DetectEntities.go:1 aws_comprehend": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DetectEntities(ctx, &comprehend.DetectEntitiesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DetectKeyPhrases.go:1 aws_comprehend": {[]Arg{{"LanguageCode", comprehendtypes.LanguageCodeEn}, {"Text", aws.String("harness-Text-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DetectKeyPhrases(ctx, &comprehend.DetectKeyPhrasesInput{LanguageCode: comprehendtypes.LanguageCodeEn, Text: aws.String("harness-Text-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DetectPiiEntities.go:1 aws_comprehend": {[]Arg{{"LanguageCode", comprehendtypes.LanguageCodeEn}, {"Text", aws.String("harness-Text-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DetectPiiEntities(ctx, &comprehend.DetectPiiEntitiesInput{LanguageCode: comprehendtypes.LanguageCodeEn, Text: aws.String("harness-Text-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DetectSentiment.go:1 aws_comprehend": {[]Arg{{"LanguageCode", comprehendtypes.LanguageCodeEn}, {"Text", aws.String("harness-Text-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DetectSentiment(ctx, &comprehend.DetectSentimentInput{LanguageCode: comprehendtypes.LanguageCodeEn, Text: aws.String("harness-Text-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DetectSyntax.go:1 aws_comprehend": {[]Arg{{"LanguageCode", comprehendtypes.SyntaxLanguageCodeEn}, {"Text", aws.String("harness-Text-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DetectSyntax(ctx, &comprehend.DetectSyntaxInput{LanguageCode: comprehendtypes.SyntaxLanguageCodeEn, Text: aws.String("harness-Text-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DetectTargetedSentiment.go:1 aws_comprehend": {[]Arg{{"LanguageCode", comprehendtypes.LanguageCodeEn}, {"Text", aws.String("harness-Text-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DetectTargetedSentiment(ctx, &comprehend.DetectTargetedSentimentInput{LanguageCode: comprehendtypes.LanguageCodeEn, Text: aws.String("harness-Text-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_DetectToxicContent.go:1 aws_comprehend": {[]Arg{{"LanguageCode", comprehendtypes.LanguageCodeEn}, {"TextSegments", []comprehendtypes.TextSegment{comprehendtypes.TextSegment{Text: aws.String("harness-Text-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).DetectToxicContent(ctx, &comprehend.DetectToxicContentInput{LanguageCode: comprehendtypes.LanguageCodeEn, TextSegments: []comprehendtypes.TextSegment{comprehendtypes.TextSegment{Text: aws.String("harness-Text-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_ImportModel.go:1 aws_comprehend": {[]Arg{{"SourceModelArn", aws.String("harness-SourceModelArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).ImportModel(ctx, &comprehend.ImportModelInput{SourceModelArn: aws.String("harness-SourceModelArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_ListDatasets.go:1 aws_comprehend": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).ListDatasets(ctx, &comprehend.ListDatasetsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_ListDocumentClassificationJobs.go:1 aws_comprehend": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).ListDocumentClassificationJobs(ctx, &comprehend.ListDocumentClassificationJobsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_ListDocumentClassifierSummaries.go:1 aws_comprehend": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).ListDocumentClassifierSummaries(ctx, &comprehend.ListDocumentClassifierSummariesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_ListDocumentClassifiers.go:1 aws_comprehend": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).ListDocumentClassifiers(ctx, &comprehend.ListDocumentClassifiersInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_ListDominantLanguageDetectionJobs.go:1 aws_comprehend": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).ListDominantLanguageDetectionJobs(ctx, &comprehend.ListDominantLanguageDetectionJobsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_ListEndpoints.go:1 aws_comprehend": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).ListEndpoints(ctx, &comprehend.ListEndpointsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_ListEntitiesDetectionJobs.go:1 aws_comprehend": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).ListEntitiesDetectionJobs(ctx, &comprehend.ListEntitiesDetectionJobsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_ListEntityRecognizerSummaries.go:1 aws_comprehend": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).ListEntityRecognizerSummaries(ctx, &comprehend.ListEntityRecognizerSummariesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_ListEntityRecognizers.go:1 aws_comprehend": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).ListEntityRecognizers(ctx, &comprehend.ListEntityRecognizersInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_ListEventsDetectionJobs.go:1 aws_comprehend": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).ListEventsDetectionJobs(ctx, &comprehend.ListEventsDetectionJobsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_ListFlywheelIterationHistory.go:1 aws_comprehend": {[]Arg{{"FlywheelArn", aws.String("harness-FlywheelArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).ListFlywheelIterationHistory(ctx, &comprehend.ListFlywheelIterationHistoryInput{FlywheelArn: aws.String("harness-FlywheelArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_ListFlywheels.go:1 aws_comprehend": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).ListFlywheels(ctx, &comprehend.ListFlywheelsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_ListKeyPhrasesDetectionJobs.go:1 aws_comprehend": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).ListKeyPhrasesDetectionJobs(ctx, &comprehend.ListKeyPhrasesDetectionJobsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_ListPiiEntitiesDetectionJobs.go:1 aws_comprehend": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).ListPiiEntitiesDetectionJobs(ctx, &comprehend.ListPiiEntitiesDetectionJobsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_ListSentimentDetectionJobs.go:1 aws_comprehend": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).ListSentimentDetectionJobs(ctx, &comprehend.ListSentimentDetectionJobsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_ListTagsForResource.go:1 aws_comprehend": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).ListTagsForResource(ctx, &comprehend.ListTagsForResourceInput{ResourceArn: aws.String("harness-ResourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_ListTargetedSentimentDetectionJobs.go:1 aws_comprehend": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).ListTargetedSentimentDetectionJobs(ctx, &comprehend.ListTargetedSentimentDetectionJobsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_ListTopicsDetectionJobs.go:1 aws_comprehend": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).ListTopicsDetectionJobs(ctx, &comprehend.ListTopicsDetectionJobsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_PutResourcePolicy.go:1 aws_comprehend": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}, {"ResourcePolicy", aws.String("harness-ResourcePolicy-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).PutResourcePolicy(ctx, &comprehend.PutResourcePolicyInput{ResourceArn: aws.String("harness-ResourceArn-v"), ResourcePolicy: aws.String("harness-ResourcePolicy-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_StartDocumentClassificationJob.go:1 aws_comprehend": {[]Arg{{"DataAccessRoleArn", aws.String("harness-DataAccessRoleArn-v")}, {"InputDataConfig", &comprehendtypes.InputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}}, {"OutputDataConfig", &comprehendtypes.OutputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).StartDocumentClassificationJob(ctx, &comprehend.StartDocumentClassificationJobInput{DataAccessRoleArn: aws.String("harness-DataAccessRoleArn-v"), InputDataConfig: &comprehendtypes.InputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}, OutputDataConfig: &comprehendtypes.OutputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_StartDominantLanguageDetectionJob.go:1 aws_comprehend": {[]Arg{{"DataAccessRoleArn", aws.String("harness-DataAccessRoleArn-v")}, {"InputDataConfig", &comprehendtypes.InputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}}, {"OutputDataConfig", &comprehendtypes.OutputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).StartDominantLanguageDetectionJob(ctx, &comprehend.StartDominantLanguageDetectionJobInput{DataAccessRoleArn: aws.String("harness-DataAccessRoleArn-v"), InputDataConfig: &comprehendtypes.InputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}, OutputDataConfig: &comprehendtypes.OutputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_StartEntitiesDetectionJob.go:1 aws_comprehend": {[]Arg{{"DataAccessRoleArn", aws.String("harness-DataAccessRoleArn-v")}, {"InputDataConfig", &comprehendtypes.InputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}}, {"LanguageCode", comprehendtypes.LanguageCodeEn}, {"OutputDataConfig", &comprehendtypes.OutputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).StartEntitiesDetectionJob(ctx, &comprehend.StartEntitiesDetectionJobInput{DataAccessRoleArn: aws.String("harness-DataAccessRoleArn-v"), InputDataConfig: &comprehendtypes.InputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}, LanguageCode: comprehendtypes.LanguageCodeEn, OutputDataConfig: &comprehendtypes.OutputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_StartEventsDetectionJob.go:1 aws_comprehend": {[]Arg{{"DataAccessRoleArn", aws.String("harness-DataAccessRoleArn-v")}, {"InputDataConfig", &comprehendtypes.InputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}}, {"LanguageCode", comprehendtypes.LanguageCodeEn}, {"OutputDataConfig", &comprehendtypes.OutputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}}, {"TargetEventTypes", []string{"harness-TargetEventTypes-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).StartEventsDetectionJob(ctx, &comprehend.StartEventsDetectionJobInput{DataAccessRoleArn: aws.String("harness-DataAccessRoleArn-v"), InputDataConfig: &comprehendtypes.InputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}, LanguageCode: comprehendtypes.LanguageCodeEn, OutputDataConfig: &comprehendtypes.OutputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}, TargetEventTypes: []string{"harness-TargetEventTypes-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_StartFlywheelIteration.go:1 aws_comprehend": {[]Arg{{"FlywheelArn", aws.String("harness-FlywheelArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).StartFlywheelIteration(ctx, &comprehend.StartFlywheelIterationInput{FlywheelArn: aws.String("harness-FlywheelArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_StartKeyPhrasesDetectionJob.go:1 aws_comprehend": {[]Arg{{"DataAccessRoleArn", aws.String("harness-DataAccessRoleArn-v")}, {"InputDataConfig", &comprehendtypes.InputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}}, {"LanguageCode", comprehendtypes.LanguageCodeEn}, {"OutputDataConfig", &comprehendtypes.OutputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).StartKeyPhrasesDetectionJob(ctx, &comprehend.StartKeyPhrasesDetectionJobInput{DataAccessRoleArn: aws.String("harness-DataAccessRoleArn-v"), InputDataConfig: &comprehendtypes.InputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}, LanguageCode: comprehendtypes.LanguageCodeEn, OutputDataConfig: &comprehendtypes.OutputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_StartPiiEntitiesDetectionJob.go:1 aws_comprehend": {[]Arg{{"DataAccessRoleArn", aws.String("harness-DataAccessRoleArn-v")}, {"InputDataConfig", &comprehendtypes.InputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}}, {"LanguageCode", comprehendtypes.LanguageCodeEn}, {"Mode", comprehendtypes.PiiEntitiesDetectionModeOnlyRedaction}, {"OutputDataConfig", &comprehendtypes.OutputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).StartPiiEntitiesDetectionJob(ctx, &comprehend.StartPiiEntitiesDetectionJobInput{DataAccessRoleArn: aws.String("harness-DataAccessRoleArn-v"), InputDataConfig: &comprehendtypes.InputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}, LanguageCode: comprehendtypes.LanguageCodeEn, Mode: comprehendtypes.PiiEntitiesDetectionModeOnlyRedaction, OutputDataConfig: &comprehendtypes.OutputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_StartSentimentDetectionJob.go:1 aws_comprehend": {[]Arg{{"DataAccessRoleArn", aws.String("harness-DataAccessRoleArn-v")}, {"InputDataConfig", &comprehendtypes.InputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}}, {"LanguageCode", comprehendtypes.LanguageCodeEn}, {"OutputDataConfig", &comprehendtypes.OutputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).StartSentimentDetectionJob(ctx, &comprehend.StartSentimentDetectionJobInput{DataAccessRoleArn: aws.String("harness-DataAccessRoleArn-v"), InputDataConfig: &comprehendtypes.InputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}, LanguageCode: comprehendtypes.LanguageCodeEn, OutputDataConfig: &comprehendtypes.OutputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_StartTargetedSentimentDetectionJob.go:1 aws_comprehend": {[]Arg{{"DataAccessRoleArn", aws.String("harness-DataAccessRoleArn-v")}, {"InputDataConfig", &comprehendtypes.InputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}}, {"LanguageCode", comprehendtypes.LanguageCodeEn}, {"OutputDataConfig", &comprehendtypes.OutputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).StartTargetedSentimentDetectionJob(ctx, &comprehend.StartTargetedSentimentDetectionJobInput{DataAccessRoleArn: aws.String("harness-DataAccessRoleArn-v"), InputDataConfig: &comprehendtypes.InputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}, LanguageCode: comprehendtypes.LanguageCodeEn, OutputDataConfig: &comprehendtypes.OutputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_StartTopicsDetectionJob.go:1 aws_comprehend": {[]Arg{{"DataAccessRoleArn", aws.String("harness-DataAccessRoleArn-v")}, {"InputDataConfig", &comprehendtypes.InputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}}, {"OutputDataConfig", &comprehendtypes.OutputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).StartTopicsDetectionJob(ctx, &comprehend.StartTopicsDetectionJobInput{DataAccessRoleArn: aws.String("harness-DataAccessRoleArn-v"), InputDataConfig: &comprehendtypes.InputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}, OutputDataConfig: &comprehendtypes.OutputDataConfig{S3Uri: aws.String("harness-S3Uri-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_StopDominantLanguageDetectionJob.go:1 aws_comprehend": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).StopDominantLanguageDetectionJob(ctx, &comprehend.StopDominantLanguageDetectionJobInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_StopEntitiesDetectionJob.go:1 aws_comprehend": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).StopEntitiesDetectionJob(ctx, &comprehend.StopEntitiesDetectionJobInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_StopEventsDetectionJob.go:1 aws_comprehend": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).StopEventsDetectionJob(ctx, &comprehend.StopEventsDetectionJobInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_StopKeyPhrasesDetectionJob.go:1 aws_comprehend": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).StopKeyPhrasesDetectionJob(ctx, &comprehend.StopKeyPhrasesDetectionJobInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_StopPiiEntitiesDetectionJob.go:1 aws_comprehend": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).StopPiiEntitiesDetectionJob(ctx, &comprehend.StopPiiEntitiesDetectionJobInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_StopSentimentDetectionJob.go:1 aws_comprehend": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).StopSentimentDetectionJob(ctx, &comprehend.StopSentimentDetectionJobInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_StopTargetedSentimentDetectionJob.go:1 aws_comprehend": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).StopTargetedSentimentDetectionJob(ctx, &comprehend.StopTargetedSentimentDetectionJobInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_StopTrainingDocumentClassifier.go:1 aws_comprehend": {[]Arg{{"DocumentClassifierArn", aws.String("harness-DocumentClassifierArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).StopTrainingDocumentClassifier(ctx, &comprehend.StopTrainingDocumentClassifierInput{DocumentClassifierArn: aws.String("harness-DocumentClassifierArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_StopTrainingEntityRecognizer.go:1 aws_comprehend": {[]Arg{{"EntityRecognizerArn", aws.String("harness-EntityRecognizerArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).StopTrainingEntityRecognizer(ctx, &comprehend.StopTrainingEntityRecognizerInput{EntityRecognizerArn: aws.String("harness-EntityRecognizerArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_TagResource.go:1 aws_comprehend": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}, {"Tags", []comprehendtypes.Tag{comprehendtypes.Tag{Key: aws.String("harness-Key-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).TagResource(ctx, &comprehend.TagResourceInput{ResourceArn: aws.String("harness-ResourceArn-v"), Tags: []comprehendtypes.Tag{comprehendtypes.Tag{Key: aws.String("harness-Key-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_UntagResource.go:1 aws_comprehend": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}, {"TagKeys", []string{"harness-TagKeys-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).UntagResource(ctx, &comprehend.UntagResourceInput{ResourceArn: aws.String("harness-ResourceArn-v"), TagKeys: []string{"harness-TagKeys-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_UpdateEndpoint.go:1 aws_comprehend": {[]Arg{{"EndpointArn", aws.String("harness-EndpointArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).UpdateEndpoint(ctx, &comprehend.UpdateEndpointInput{EndpointArn: aws.String("harness-EndpointArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/comprehend api_op_UpdateFlywheel.go:1 aws_comprehend": {[]Arg{{"FlywheelArn", aws.String("harness-FlywheelArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := comprehend.NewFromConfig(cfg).UpdateFlywheel(ctx, &comprehend.UpdateFlywheelInput{FlywheelArn: aws.String("harness-FlywheelArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_BatchExecuteStatement.go:1 aws_dynamo_db": {[]Arg{{"Statements", []dynamodbtypes.BatchStatementRequest{dynamodbtypes.BatchStatementRequest{Statement: aws.String("harness-Statement-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).BatchExecuteStatement(ctx, &dynamodb.BatchExecuteStatementInput{Statements: []dynamodbtypes.BatchStatementRequest{dynamodbtypes.BatchStatementRequest{Statement: aws.String("harness-Statement-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_BatchGetItem.go:1 aws_dynamo_db": {[]Arg{{"RequestItems", map[string]dynamodbtypes.KeysAndAttributes{"harness-RequestItems-v": dynamodbtypes.KeysAndAttributes{Keys: []map[string]dynamodbtypes.AttributeValue{map[string]dynamodbtypes.AttributeValue{"harness-Keys-v": &dynamodbtypes.AttributeValueMemberB{Value: []byte("harness")}}}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).BatchGetItem(ctx, &dynamodb.BatchGetItemInput{RequestItems: map[string]dynamodbtypes.KeysAndAttributes{"harness-RequestItems-v": dynamodbtypes.KeysAndAttributes{Keys: []map[string]dynamodbtypes.AttributeValue{map[string]dynamodbtypes.AttributeValue{"harness-Keys-v": &dynamodbtypes.AttributeValueMemberB{Value: []byte("harness")}}}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_BatchWriteItem.go:1 aws_dynamo_db": {[]Arg{{"RequestItems", map[string][]dynamodbtypes.WriteRequest{"harness-RequestItems-v": []dynamodbtypes.WriteRequest{dynamodbtypes.WriteRequest{DeleteRequest: &dynamodbtypes.DeleteRequest{Key: map[string]dynamodbtypes.AttributeValue{"harness-Key-v": &dynamodbtypes.AttributeValueMemberB{Value: []byte("harness")}}}}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).BatchWriteItem(ctx, &dynamodb.BatchWriteItemInput{RequestItems: map[string][]dynamodbtypes.WriteRequest{"harness-RequestItems-v": []dynamodbtypes.WriteRequest{dynamodbtypes.WriteRequest{DeleteRequest: &dynamodbtypes.DeleteRequest{Key: map[string]dynamodbtypes.AttributeValue{"harness-Key-v": &dynamodbtypes.AttributeValueMemberB{Value: []byte("harness")}}}}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_CreateBackup.go:1 aws_dynamo_db": {[]Arg{{"BackupName", aws.String("harness-BackupName-v")}, {"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).CreateBackup(ctx, &dynamodb.CreateBackupInput{BackupName: aws.String("harness-BackupName-v"), TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_CreateGlobalTable.go:1 aws_dynamo_db": {[]Arg{{"GlobalTableName", aws.String("harness-GlobalTableName-v")}, {"ReplicationGroup", []dynamodbtypes.Replica{dynamodbtypes.Replica{RegionName: aws.String("harness-RegionName-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).CreateGlobalTable(ctx, &dynamodb.CreateGlobalTableInput{GlobalTableName: aws.String("harness-GlobalTableName-v"), ReplicationGroup: []dynamodbtypes.Replica{dynamodbtypes.Replica{RegionName: aws.String("harness-RegionName-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_CreateTable.go:1 aws_dynamo_db": {[]Arg{{"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).CreateTable(ctx, &dynamodb.CreateTableInput{TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_DeleteBackup.go:1 aws_dynamo_db": {[]Arg{{"BackupArn", aws.String("harness-BackupArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).DeleteBackup(ctx, &dynamodb.DeleteBackupInput{BackupArn: aws.String("harness-BackupArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_DeleteItem.go:1 aws_dynamo_db": {[]Arg{{"Key", map[string]dynamodbtypes.AttributeValue{"harness-Key-v": &dynamodbtypes.AttributeValueMemberB{Value: []byte("harness")}}}, {"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).DeleteItem(ctx, &dynamodb.DeleteItemInput{Key: map[string]dynamodbtypes.AttributeValue{"harness-Key-v": &dynamodbtypes.AttributeValueMemberB{Value: []byte("harness")}}, TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_DeleteResourcePolicy.go:1 aws_dynamo_db": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).DeleteResourcePolicy(ctx, &dynamodb.DeleteResourcePolicyInput{ResourceArn: aws.String("harness-ResourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_DeleteTable.go:1 aws_dynamo_db": {[]Arg{{"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).DeleteTable(ctx, &dynamodb.DeleteTableInput{TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_DescribeBackup.go:1 aws_dynamo_db": {[]Arg{{"BackupArn", aws.String("harness-BackupArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).DescribeBackup(ctx, &dynamodb.DescribeBackupInput{BackupArn: aws.String("harness-BackupArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_DescribeContinuousBackups.go:1 aws_dynamo_db": {[]Arg{{"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).DescribeContinuousBackups(ctx, &dynamodb.DescribeContinuousBackupsInput{TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_DescribeContributorInsights.go:1 aws_dynamo_db": {[]Arg{{"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).DescribeContributorInsights(ctx, &dynamodb.DescribeContributorInsightsInput{TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_DescribeEndpoints.go:1 aws_dynamo_db": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).DescribeEndpoints(ctx, &dynamodb.DescribeEndpointsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_DescribeExport.go:1 aws_dynamo_db": {[]Arg{{"ExportArn", aws.String("harness-ExportArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).DescribeExport(ctx, &dynamodb.DescribeExportInput{ExportArn: aws.String("harness-ExportArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_DescribeGlobalTable.go:1 aws_dynamo_db": {[]Arg{{"GlobalTableName", aws.String("harness-GlobalTableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).DescribeGlobalTable(ctx, &dynamodb.DescribeGlobalTableInput{GlobalTableName: aws.String("harness-GlobalTableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_DescribeGlobalTableSettings.go:1 aws_dynamo_db": {[]Arg{{"GlobalTableName", aws.String("harness-GlobalTableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).DescribeGlobalTableSettings(ctx, &dynamodb.DescribeGlobalTableSettingsInput{GlobalTableName: aws.String("harness-GlobalTableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_DescribeImport.go:1 aws_dynamo_db": {[]Arg{{"ImportArn", aws.String("harness-ImportArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).DescribeImport(ctx, &dynamodb.DescribeImportInput{ImportArn: aws.String("harness-ImportArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_DescribeKinesisStreamingDestination.go:1 aws_dynamo_db": {[]Arg{{"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).DescribeKinesisStreamingDestination(ctx, &dynamodb.DescribeKinesisStreamingDestinationInput{TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_DescribeLimits.go:1 aws_dynamo_db": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).DescribeLimits(ctx, &dynamodb.DescribeLimitsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_DescribeTable.go:1 aws_dynamo_db": {[]Arg{{"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).DescribeTable(ctx, &dynamodb.DescribeTableInput{TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_DescribeTableReplicaAutoScaling.go:1 aws_dynamo_db": {[]Arg{{"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).DescribeTableReplicaAutoScaling(ctx, &dynamodb.DescribeTableReplicaAutoScalingInput{TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_DescribeTimeToLive.go:1 aws_dynamo_db": {[]Arg{{"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).DescribeTimeToLive(ctx, &dynamodb.DescribeTimeToLiveInput{TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_DisableKinesisStreamingDestination.go:1 aws_dynamo_db": {[]Arg{{"StreamArn", aws.String("harness-StreamArn-v")}, {"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).DisableKinesisStreamingDestination(ctx, &dynamodb.DisableKinesisStreamingDestinationInput{StreamArn: aws.String("harness-StreamArn-v"), TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_EnableKinesisStreamingDestination.go:1 aws_dynamo_db": {[]Arg{{"StreamArn", aws.String("harness-StreamArn-v")}, {"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).EnableKinesisStreamingDestination(ctx, &dynamodb.EnableKinesisStreamingDestinationInput{StreamArn: aws.String("harness-StreamArn-v"), TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_ExecuteStatement.go:1 aws_dynamo_db": {[]Arg{{"Statement", aws.String("harness-Statement-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).ExecuteStatement(ctx, &dynamodb.ExecuteStatementInput{Statement: aws.String("harness-Statement-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_ExecuteTransaction.go:1 aws_dynamo_db": {[]Arg{{"TransactStatements", []dynamodbtypes.ParameterizedStatement{dynamodbtypes.ParameterizedStatement{Statement: aws.String("harness-Statement-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).ExecuteTransaction(ctx, &dynamodb.ExecuteTransactionInput{TransactStatements: []dynamodbtypes.ParameterizedStatement{dynamodbtypes.ParameterizedStatement{Statement: aws.String("harness-Statement-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_ExportTableToPointInTime.go:1 aws_dynamo_db": {[]Arg{{"S3Bucket", aws.String("harness-S3Bucket-v")}, {"TableArn", aws.String("harness-TableArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).ExportTableToPointInTime(ctx, &dynamodb.ExportTableToPointInTimeInput{S3Bucket: aws.String("harness-S3Bucket-v"), TableArn: aws.String("harness-TableArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_GetItem.go:1 aws_dynamo_db": {[]Arg{{"Key", map[string]dynamodbtypes.AttributeValue{"harness-Key-v": &dynamodbtypes.AttributeValueMemberB{Value: []byte("harness")}}}, {"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).GetItem(ctx, &dynamodb.GetItemInput{Key: map[string]dynamodbtypes.AttributeValue{"harness-Key-v": &dynamodbtypes.AttributeValueMemberB{Value: []byte("harness")}}, TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_GetResourcePolicy.go:1 aws_dynamo_db": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).GetResourcePolicy(ctx, &dynamodb.GetResourcePolicyInput{ResourceArn: aws.String("harness-ResourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_ImportTable.go:1 aws_dynamo_db": {[]Arg{{"InputFormat", dynamodbtypes.InputFormatDynamodbJson}, {"S3BucketSource", &dynamodbtypes.S3BucketSource{S3Bucket: aws.String("harness-S3Bucket-v")}}, {"TableCreationParameters", &dynamodbtypes.TableCreationParameters{AttributeDefinitions: []dynamodbtypes.AttributeDefinition{dynamodbtypes.AttributeDefinition{AttributeName: aws.String("harness-AttributeName-v"), AttributeType: dynamodbtypes.ScalarAttributeTypeS}}, KeySchema: []dynamodbtypes.KeySchemaElement{dynamodbtypes.KeySchemaElement{AttributeName: aws.String("harness-AttributeName-v"), KeyType: dynamodbtypes.KeyTypeHash}}, TableName: aws.String("harness-TableName-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).ImportTable(ctx, &dynamodb.ImportTableInput{InputFormat: dynamodbtypes.InputFormatDynamodbJson, S3BucketSource: &dynamodbtypes.S3BucketSource{S3Bucket: aws.String("harness-S3Bucket-v")}, TableCreationParameters: &dynamodbtypes.TableCreationParameters{AttributeDefinitions: []dynamodbtypes.AttributeDefinition{dynamodbtypes.AttributeDefinition{AttributeName: aws.String("harness-AttributeName-v"), AttributeType: dynamodbtypes.ScalarAttributeTypeS}}, KeySchema: []dynamodbtypes.KeySchemaElement{dynamodbtypes.KeySchemaElement{AttributeName: aws.String("harness-AttributeName-v"), KeyType: dynamodbtypes.KeyTypeHash}}, TableName: aws.String("harness-TableName-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_ListBackups.go:1 aws_dynamo_db": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).ListBackups(ctx, &dynamodb.ListBackupsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_ListContributorInsights.go:1 aws_dynamo_db": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).ListContributorInsights(ctx, &dynamodb.ListContributorInsightsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_ListExports.go:1 aws_dynamo_db": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).ListExports(ctx, &dynamodb.ListExportsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_ListGlobalTables.go:1 aws_dynamo_db": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).ListGlobalTables(ctx, &dynamodb.ListGlobalTablesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_ListImports.go:1 aws_dynamo_db": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).ListImports(ctx, &dynamodb.ListImportsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_ListTables.go:1 aws_dynamo_db": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).ListTables(ctx, &dynamodb.ListTablesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_ListTagsOfResource.go:1 aws_dynamo_db": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).ListTagsOfResource(ctx, &dynamodb.ListTagsOfResourceInput{ResourceArn: aws.String("harness-ResourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_PutItem.go:1 aws_dynamo_db": {[]Arg{{"Item", map[string]dynamodbtypes.AttributeValue{"harness-Item-v": &dynamodbtypes.AttributeValueMemberB{Value: []byte("harness")}}}, {"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).PutItem(ctx, &dynamodb.PutItemInput{Item: map[string]dynamodbtypes.AttributeValue{"harness-Item-v": &dynamodbtypes.AttributeValueMemberB{Value: []byte("harness")}}, TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_PutResourcePolicy.go:1 aws_dynamo_db": {[]Arg{{"Policy", aws.String("harness-Policy-v")}, {"ResourceArn", aws.String("harness-ResourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).PutResourcePolicy(ctx, &dynamodb.PutResourcePolicyInput{Policy: aws.String("harness-Policy-v"), ResourceArn: aws.String("harness-ResourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_Query.go:1 aws_dynamo_db": {[]Arg{{"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).Query(ctx, &dynamodb.QueryInput{TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_RestoreTableFromBackup.go:1 aws_dynamo_db": {[]Arg{{"BackupArn", aws.String("harness-BackupArn-v")}, {"TargetTableName", aws.String("harness-TargetTableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).RestoreTableFromBackup(ctx, &dynamodb.RestoreTableFromBackupInput{BackupArn: aws.String("harness-BackupArn-v"), TargetTableName: aws.String("harness-TargetTableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_RestoreTableToPointInTime.go:1 aws_dynamo_db": {[]Arg{{"TargetTableName", aws.String("harness-TargetTableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).RestoreTableToPointInTime(ctx, &dynamodb.RestoreTableToPointInTimeInput{TargetTableName: aws.String("harness-TargetTableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_Scan.go:1 aws_dynamo_db": {[]Arg{{"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).Scan(ctx, &dynamodb.ScanInput{TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_SearchVectors.go:1 aws_dynamo_db": {[]Arg{{"IndexName", aws.String("harness-IndexName-v")}, {"SearchVector", []dynamodbtypes.AttributeValue{&dynamodbtypes.AttributeValueMemberB{Value: []byte("harness")}}}, {"TableName", aws.String("harness-TableName-v")}, {"TopK", aws.Int32(1)}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).SearchVectors(ctx, &dynamodb.SearchVectorsInput{IndexName: aws.String("harness-IndexName-v"), SearchVector: []dynamodbtypes.AttributeValue{&dynamodbtypes.AttributeValueMemberB{Value: []byte("harness")}}, TableName: aws.String("harness-TableName-v"), TopK: aws.Int32(1)})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_TagResource.go:1 aws_dynamo_db": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}, {"Tags", []dynamodbtypes.Tag{dynamodbtypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).TagResource(ctx, &dynamodb.TagResourceInput{ResourceArn: aws.String("harness-ResourceArn-v"), Tags: []dynamodbtypes.Tag{dynamodbtypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_TransactGetItems.go:1 aws_dynamo_db": {[]Arg{{"TransactItems", []dynamodbtypes.TransactGetItem{dynamodbtypes.TransactGetItem{Get: &dynamodbtypes.Get{Key: map[string]dynamodbtypes.AttributeValue{"harness-Key-v": &dynamodbtypes.AttributeValueMemberB{Value: []byte("harness")}}, TableName: aws.String("harness-TableName-v")}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).TransactGetItems(ctx, &dynamodb.TransactGetItemsInput{TransactItems: []dynamodbtypes.TransactGetItem{dynamodbtypes.TransactGetItem{Get: &dynamodbtypes.Get{Key: map[string]dynamodbtypes.AttributeValue{"harness-Key-v": &dynamodbtypes.AttributeValueMemberB{Value: []byte("harness")}}, TableName: aws.String("harness-TableName-v")}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_TransactWriteItems.go:1 aws_dynamo_db": {[]Arg{{"TransactItems", []dynamodbtypes.TransactWriteItem{dynamodbtypes.TransactWriteItem{ConditionCheck: &dynamodbtypes.ConditionCheck{ConditionExpression: aws.String("harness-ConditionExpression-v"), Key: map[string]dynamodbtypes.AttributeValue{"harness-Key-v": &dynamodbtypes.AttributeValueMemberB{Value: []byte("harness")}}, TableName: aws.String("harness-TableName-v")}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).TransactWriteItems(ctx, &dynamodb.TransactWriteItemsInput{TransactItems: []dynamodbtypes.TransactWriteItem{dynamodbtypes.TransactWriteItem{ConditionCheck: &dynamodbtypes.ConditionCheck{ConditionExpression: aws.String("harness-ConditionExpression-v"), Key: map[string]dynamodbtypes.AttributeValue{"harness-Key-v": &dynamodbtypes.AttributeValueMemberB{Value: []byte("harness")}}, TableName: aws.String("harness-TableName-v")}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_UntagResource.go:1 aws_dynamo_db": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}, {"TagKeys", []string{"harness-TagKeys-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).UntagResource(ctx, &dynamodb.UntagResourceInput{ResourceArn: aws.String("harness-ResourceArn-v"), TagKeys: []string{"harness-TagKeys-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_UpdateContinuousBackups.go:1 aws_dynamo_db": {[]Arg{{"PointInTimeRecoverySpecification", &dynamodbtypes.PointInTimeRecoverySpecification{PointInTimeRecoveryEnabled: aws.Bool(true)}}, {"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).UpdateContinuousBackups(ctx, &dynamodb.UpdateContinuousBackupsInput{PointInTimeRecoverySpecification: &dynamodbtypes.PointInTimeRecoverySpecification{PointInTimeRecoveryEnabled: aws.Bool(true)}, TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_UpdateContributorInsights.go:1 aws_dynamo_db": {[]Arg{{"ContributorInsightsAction", dynamodbtypes.ContributorInsightsActionEnable}, {"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).UpdateContributorInsights(ctx, &dynamodb.UpdateContributorInsightsInput{ContributorInsightsAction: dynamodbtypes.ContributorInsightsActionEnable, TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_UpdateGlobalTable.go:1 aws_dynamo_db": {[]Arg{{"GlobalTableName", aws.String("harness-GlobalTableName-v")}, {"ReplicaUpdates", []dynamodbtypes.ReplicaUpdate{dynamodbtypes.ReplicaUpdate{Create: &dynamodbtypes.CreateReplicaAction{RegionName: aws.String("harness-RegionName-v")}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).UpdateGlobalTable(ctx, &dynamodb.UpdateGlobalTableInput{GlobalTableName: aws.String("harness-GlobalTableName-v"), ReplicaUpdates: []dynamodbtypes.ReplicaUpdate{dynamodbtypes.ReplicaUpdate{Create: &dynamodbtypes.CreateReplicaAction{RegionName: aws.String("harness-RegionName-v")}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_UpdateGlobalTableSettings.go:1 aws_dynamo_db": {[]Arg{{"GlobalTableName", aws.String("harness-GlobalTableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).UpdateGlobalTableSettings(ctx, &dynamodb.UpdateGlobalTableSettingsInput{GlobalTableName: aws.String("harness-GlobalTableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_UpdateItem.go:1 aws_dynamo_db": {[]Arg{{"Key", map[string]dynamodbtypes.AttributeValue{"harness-Key-v": &dynamodbtypes.AttributeValueMemberB{Value: []byte("harness")}}}, {"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).UpdateItem(ctx, &dynamodb.UpdateItemInput{Key: map[string]dynamodbtypes.AttributeValue{"harness-Key-v": &dynamodbtypes.AttributeValueMemberB{Value: []byte("harness")}}, TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_UpdateKinesisStreamingDestination.go:1 aws_dynamo_db": {[]Arg{{"StreamArn", aws.String("harness-StreamArn-v")}, {"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).UpdateKinesisStreamingDestination(ctx, &dynamodb.UpdateKinesisStreamingDestinationInput{StreamArn: aws.String("harness-StreamArn-v"), TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_UpdateTable.go:1 aws_dynamo_db": {[]Arg{{"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).UpdateTable(ctx, &dynamodb.UpdateTableInput{TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_UpdateTableReplicaAutoScaling.go:1 aws_dynamo_db": {[]Arg{{"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).UpdateTableReplicaAutoScaling(ctx, &dynamodb.UpdateTableReplicaAutoScalingInput{TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_UpdateTimeToLive.go:1 aws_dynamo_db": {[]Arg{{"TableName", aws.String("harness-TableName-v")}, {"TimeToLiveSpecification", &dynamodbtypes.TimeToLiveSpecification{AttributeName: aws.String("harness-AttributeName-v"), Enabled: aws.Bool(true)}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).UpdateTimeToLive(ctx, &dynamodb.UpdateTimeToLiveInput{TableName: aws.String("harness-TableName-v"), TimeToLiveSpecification: &dynamodbtypes.TimeToLiveSpecification{AttributeName: aws.String("harness-AttributeName-v"), Enabled: aws.Bool(true)}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_CancelBulkOperation.go:1 aws_dynamo_db": {[]Arg{{"BulkOperationArn", aws.String("harness-BulkOperationArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).CancelBulkOperation(ctx, &dynamodb.CancelBulkOperationInput{BulkOperationArn: aws.String("harness-BulkOperationArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_DescribeBulkOperation.go:1 aws_dynamo_db": {[]Arg{{"BulkOperationArn", aws.String("harness-BulkOperationArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).DescribeBulkOperation(ctx, &dynamodb.DescribeBulkOperationInput{BulkOperationArn: aws.String("harness-BulkOperationArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_ListBulkOperations.go:1 aws_dynamo_db": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).ListBulkOperations(ctx, &dynamodb.ListBulkOperationsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/dynamodb api_op_StartBulkPutItems.go:1 aws_dynamo_db": {[]Arg{{"InputS3Configuration", &dynamodbtypes.InputS3Configuration{InputFormat: dynamodbtypes.BulkOperationInputFormatDynamodbJson, S3Bucket: aws.String("harness-S3Bucket-v")}}, {"OutputS3Configuration", &dynamodbtypes.OutputS3Configuration{OutputType: []dynamodbtypes.OutputTypeEnum{dynamodbtypes.OutputTypeEnumError}}}, {"TableName", aws.String("harness-TableName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := dynamodb.NewFromConfig(cfg).StartBulkPutItems(ctx, &dynamodb.StartBulkPutItemsInput{InputS3Configuration: &dynamodbtypes.InputS3Configuration{InputFormat: dynamodbtypes.BulkOperationInputFormatDynamodbJson, S3Bucket: aws.String("harness-S3Bucket-v")}, OutputS3Configuration: &dynamodbtypes.OutputS3Configuration{OutputType: []dynamodbtypes.OutputTypeEnum{dynamodbtypes.OutputTypeEnumError}}, TableName: aws.String("harness-TableName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_AddListenerCertificates.go:1 aws_elb": {[]Arg{{"Certificates", []elasticloadbalancingv2types.Certificate{elasticloadbalancingv2types.Certificate{CertificateArn: aws.String("harness-CertificateArn-v")}}}, {"ListenerArn", aws.String("harness-ListenerArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).AddListenerCertificates(ctx, &elasticloadbalancingv2.AddListenerCertificatesInput{Certificates: []elasticloadbalancingv2types.Certificate{elasticloadbalancingv2types.Certificate{CertificateArn: aws.String("harness-CertificateArn-v")}}, ListenerArn: aws.String("harness-ListenerArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_AddTags.go:1 aws_elb": {[]Arg{{"ResourceArns", []string{"harness-ResourceArns-v"}}, {"Tags", []elasticloadbalancingv2types.Tag{elasticloadbalancingv2types.Tag{Key: aws.String("harness-Key-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).AddTags(ctx, &elasticloadbalancingv2.AddTagsInput{ResourceArns: []string{"harness-ResourceArns-v"}, Tags: []elasticloadbalancingv2types.Tag{elasticloadbalancingv2types.Tag{Key: aws.String("harness-Key-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_AddTrustStoreRevocations.go:1 aws_elb": {[]Arg{{"TrustStoreArn", aws.String("harness-TrustStoreArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).AddTrustStoreRevocations(ctx, &elasticloadbalancingv2.AddTrustStoreRevocationsInput{TrustStoreArn: aws.String("harness-TrustStoreArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_CreateListener.go:1 aws_elb": {[]Arg{{"DefaultActions", []elasticloadbalancingv2types.Action{elasticloadbalancingv2types.Action{Type: elasticloadbalancingv2types.ActionTypeEnumForward}}}, {"LoadBalancerArn", aws.String("harness-LoadBalancerArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).CreateListener(ctx, &elasticloadbalancingv2.CreateListenerInput{DefaultActions: []elasticloadbalancingv2types.Action{elasticloadbalancingv2types.Action{Type: elasticloadbalancingv2types.ActionTypeEnumForward}}, LoadBalancerArn: aws.String("harness-LoadBalancerArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_CreateLoadBalancer.go:1 aws_elb": {[]Arg{{"Name", aws.String("harness-Name-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).CreateLoadBalancer(ctx, &elasticloadbalancingv2.CreateLoadBalancerInput{Name: aws.String("harness-Name-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_CreateRule.go:1 aws_elb": {[]Arg{{"Actions", []elasticloadbalancingv2types.Action{elasticloadbalancingv2types.Action{Type: elasticloadbalancingv2types.ActionTypeEnumForward}}}, {"Conditions", []elasticloadbalancingv2types.RuleCondition{elasticloadbalancingv2types.RuleCondition{Field: aws.String("harness-Field-v")}}}, {"ListenerArn", aws.String("harness-ListenerArn-v")}, {"Priority", aws.Int32(1)}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).CreateRule(ctx, &elasticloadbalancingv2.CreateRuleInput{Actions: []elasticloadbalancingv2types.Action{elasticloadbalancingv2types.Action{Type: elasticloadbalancingv2types.ActionTypeEnumForward}}, Conditions: []elasticloadbalancingv2types.RuleCondition{elasticloadbalancingv2types.RuleCondition{Field: aws.String("harness-Field-v")}}, ListenerArn: aws.String("harness-ListenerArn-v"), Priority: aws.Int32(1)})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_CreateTargetGroup.go:1 aws_elb": {[]Arg{{"Name", aws.String("harness-Name-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).CreateTargetGroup(ctx, &elasticloadbalancingv2.CreateTargetGroupInput{Name: aws.String("harness-Name-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_CreateTrustStore.go:1 aws_elb": {[]Arg{{"CaCertificatesBundleS3Bucket", aws.String("harness-CaCertificatesBundleS3Bucket-v")}, {"CaCertificatesBundleS3Key", aws.String("harness-CaCertificatesBundleS3Key-v")}, {"Name", aws.String("harness-Name-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).CreateTrustStore(ctx, &elasticloadbalancingv2.CreateTrustStoreInput{CaCertificatesBundleS3Bucket: aws.String("harness-CaCertificatesBundleS3Bucket-v"), CaCertificatesBundleS3Key: aws.String("harness-CaCertificatesBundleS3Key-v"), Name: aws.String("harness-Name-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DeleteListener.go:1 aws_elb": {[]Arg{{"ListenerArn", aws.String("harness-ListenerArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DeleteListener(ctx, &elasticloadbalancingv2.DeleteListenerInput{ListenerArn: aws.String("harness-ListenerArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DeleteLoadBalancer.go:1 aws_elb": {[]Arg{{"LoadBalancerArn", aws.String("harness-LoadBalancerArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DeleteLoadBalancer(ctx, &elasticloadbalancingv2.DeleteLoadBalancerInput{LoadBalancerArn: aws.String("harness-LoadBalancerArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DeleteRule.go:1 aws_elb": {[]Arg{{"RuleArn", aws.String("harness-RuleArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DeleteRule(ctx, &elasticloadbalancingv2.DeleteRuleInput{RuleArn: aws.String("harness-RuleArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DeleteSharedTrustStoreAssociation.go:1 aws_elb": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}, {"TrustStoreArn", aws.String("harness-TrustStoreArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DeleteSharedTrustStoreAssociation(ctx, &elasticloadbalancingv2.DeleteSharedTrustStoreAssociationInput{ResourceArn: aws.String("harness-ResourceArn-v"), TrustStoreArn: aws.String("harness-TrustStoreArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DeleteTargetGroup.go:1 aws_elb": {[]Arg{{"TargetGroupArn", aws.String("harness-TargetGroupArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DeleteTargetGroup(ctx, &elasticloadbalancingv2.DeleteTargetGroupInput{TargetGroupArn: aws.String("harness-TargetGroupArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DeleteTrustStore.go:1 aws_elb": {[]Arg{{"TrustStoreArn", aws.String("harness-TrustStoreArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DeleteTrustStore(ctx, &elasticloadbalancingv2.DeleteTrustStoreInput{TrustStoreArn: aws.String("harness-TrustStoreArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DeregisterTargets.go:1 aws_elb": {[]Arg{{"TargetGroupArn", aws.String("harness-TargetGroupArn-v")}, {"Targets", []elasticloadbalancingv2types.TargetDescription{elasticloadbalancingv2types.TargetDescription{Id: aws.String("harness-Id-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DeregisterTargets(ctx, &elasticloadbalancingv2.DeregisterTargetsInput{TargetGroupArn: aws.String("harness-TargetGroupArn-v"), Targets: []elasticloadbalancingv2types.TargetDescription{elasticloadbalancingv2types.TargetDescription{Id: aws.String("harness-Id-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DescribeAccountLimits.go:1 aws_elb": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DescribeAccountLimits(ctx, &elasticloadbalancingv2.DescribeAccountLimitsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DescribeCapacityReservation.go:1 aws_elb": {[]Arg{{"LoadBalancerArn", aws.String("harness-LoadBalancerArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DescribeCapacityReservation(ctx, &elasticloadbalancingv2.DescribeCapacityReservationInput{LoadBalancerArn: aws.String("harness-LoadBalancerArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DescribeListenerAttributes.go:1 aws_elb": {[]Arg{{"ListenerArn", aws.String("harness-ListenerArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DescribeListenerAttributes(ctx, &elasticloadbalancingv2.DescribeListenerAttributesInput{ListenerArn: aws.String("harness-ListenerArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DescribeListenerCertificates.go:1 aws_elb": {[]Arg{{"ListenerArn", aws.String("harness-ListenerArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DescribeListenerCertificates(ctx, &elasticloadbalancingv2.DescribeListenerCertificatesInput{ListenerArn: aws.String("harness-ListenerArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DescribeListeners.go:1 aws_elb": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DescribeListeners(ctx, &elasticloadbalancingv2.DescribeListenersInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DescribeLoadBalancerAttributes.go:1 aws_elb": {[]Arg{{"LoadBalancerArn", aws.String("harness-LoadBalancerArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DescribeLoadBalancerAttributes(ctx, &elasticloadbalancingv2.DescribeLoadBalancerAttributesInput{LoadBalancerArn: aws.String("harness-LoadBalancerArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DescribeLoadBalancers.go:1 aws_elb": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DescribeLoadBalancers(ctx, &elasticloadbalancingv2.DescribeLoadBalancersInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DescribeRules.go:1 aws_elb": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DescribeRules(ctx, &elasticloadbalancingv2.DescribeRulesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DescribeSSLPolicies.go:1 aws_elb": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DescribeSSLPolicies(ctx, &elasticloadbalancingv2.DescribeSSLPoliciesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DescribeTags.go:1 aws_elb": {[]Arg{{"ResourceArns", []string{"harness-ResourceArns-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DescribeTags(ctx, &elasticloadbalancingv2.DescribeTagsInput{ResourceArns: []string{"harness-ResourceArns-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DescribeTargetGroupAttributes.go:1 aws_elb": {[]Arg{{"TargetGroupArn", aws.String("harness-TargetGroupArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DescribeTargetGroupAttributes(ctx, &elasticloadbalancingv2.DescribeTargetGroupAttributesInput{TargetGroupArn: aws.String("harness-TargetGroupArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DescribeTargetGroups.go:1 aws_elb": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DescribeTargetGroups(ctx, &elasticloadbalancingv2.DescribeTargetGroupsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DescribeTargetHealth.go:1 aws_elb": {[]Arg{{"TargetGroupArn", aws.String("harness-TargetGroupArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DescribeTargetHealth(ctx, &elasticloadbalancingv2.DescribeTargetHealthInput{TargetGroupArn: aws.String("harness-TargetGroupArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DescribeTrustStoreAssociations.go:1 aws_elb": {[]Arg{{"TrustStoreArn", aws.String("harness-TrustStoreArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DescribeTrustStoreAssociations(ctx, &elasticloadbalancingv2.DescribeTrustStoreAssociationsInput{TrustStoreArn: aws.String("harness-TrustStoreArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DescribeTrustStoreRevocations.go:1 aws_elb": {[]Arg{{"TrustStoreArn", aws.String("harness-TrustStoreArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DescribeTrustStoreRevocations(ctx, &elasticloadbalancingv2.DescribeTrustStoreRevocationsInput{TrustStoreArn: aws.String("harness-TrustStoreArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_DescribeTrustStores.go:1 aws_elb": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).DescribeTrustStores(ctx, &elasticloadbalancingv2.DescribeTrustStoresInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_GetResourcePolicy.go:1 aws_elb": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).GetResourcePolicy(ctx, &elasticloadbalancingv2.GetResourcePolicyInput{ResourceArn: aws.String("harness-ResourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_GetTrustStoreCaCertificatesBundle.go:1 aws_elb": {[]Arg{{"TrustStoreArn", aws.String("harness-TrustStoreArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).GetTrustStoreCaCertificatesBundle(ctx, &elasticloadbalancingv2.GetTrustStoreCaCertificatesBundleInput{TrustStoreArn: aws.String("harness-TrustStoreArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_GetTrustStoreRevocationContent.go:1 aws_elb": {[]Arg{{"RevocationId", aws.Int64(1)}, {"TrustStoreArn", aws.String("harness-TrustStoreArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).GetTrustStoreRevocationContent(ctx, &elasticloadbalancingv2.GetTrustStoreRevocationContentInput{RevocationId: aws.Int64(1), TrustStoreArn: aws.String("harness-TrustStoreArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_ModifyCapacityReservation.go:1 aws_elb": {[]Arg{{"LoadBalancerArn", aws.String("harness-LoadBalancerArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).ModifyCapacityReservation(ctx, &elasticloadbalancingv2.ModifyCapacityReservationInput{LoadBalancerArn: aws.String("harness-LoadBalancerArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_ModifyIpPools.go:1 aws_elb": {[]Arg{{"LoadBalancerArn", aws.String("harness-LoadBalancerArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).ModifyIpPools(ctx, &elasticloadbalancingv2.ModifyIpPoolsInput{LoadBalancerArn: aws.String("harness-LoadBalancerArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_ModifyListener.go:1 aws_elb": {[]Arg{{"ListenerArn", aws.String("harness-ListenerArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).ModifyListener(ctx, &elasticloadbalancingv2.ModifyListenerInput{ListenerArn: aws.String("harness-ListenerArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_ModifyListenerAttributes.go:1 aws_elb": {[]Arg{{"Attributes", []elasticloadbalancingv2types.ListenerAttribute{elasticloadbalancingv2types.ListenerAttribute{Key: aws.String("harness-Key-v")}}}, {"ListenerArn", aws.String("harness-ListenerArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).ModifyListenerAttributes(ctx, &elasticloadbalancingv2.ModifyListenerAttributesInput{Attributes: []elasticloadbalancingv2types.ListenerAttribute{elasticloadbalancingv2types.ListenerAttribute{Key: aws.String("harness-Key-v")}}, ListenerArn: aws.String("harness-ListenerArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_ModifyLoadBalancerAttributes.go:1 aws_elb": {[]Arg{{"Attributes", []elasticloadbalancingv2types.LoadBalancerAttribute{elasticloadbalancingv2types.LoadBalancerAttribute{Key: aws.String("harness-Key-v")}}}, {"LoadBalancerArn", aws.String("harness-LoadBalancerArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).ModifyLoadBalancerAttributes(ctx, &elasticloadbalancingv2.ModifyLoadBalancerAttributesInput{Attributes: []elasticloadbalancingv2types.LoadBalancerAttribute{elasticloadbalancingv2types.LoadBalancerAttribute{Key: aws.String("harness-Key-v")}}, LoadBalancerArn: aws.String("harness-LoadBalancerArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_ModifyRule.go:1 aws_elb": {[]Arg{{"RuleArn", aws.String("harness-RuleArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).ModifyRule(ctx, &elasticloadbalancingv2.ModifyRuleInput{RuleArn: aws.String("harness-RuleArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_ModifyTargetGroup.go:1 aws_elb": {[]Arg{{"TargetGroupArn", aws.String("harness-TargetGroupArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).ModifyTargetGroup(ctx, &elasticloadbalancingv2.ModifyTargetGroupInput{TargetGroupArn: aws.String("harness-TargetGroupArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_ModifyTargetGroupAttributes.go:1 aws_elb": {[]Arg{{"Attributes", []elasticloadbalancingv2types.TargetGroupAttribute{elasticloadbalancingv2types.TargetGroupAttribute{Key: aws.String("harness-Key-v")}}}, {"TargetGroupArn", aws.String("harness-TargetGroupArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).ModifyTargetGroupAttributes(ctx, &elasticloadbalancingv2.ModifyTargetGroupAttributesInput{Attributes: []elasticloadbalancingv2types.TargetGroupAttribute{elasticloadbalancingv2types.TargetGroupAttribute{Key: aws.String("harness-Key-v")}}, TargetGroupArn: aws.String("harness-TargetGroupArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_ModifyTrustStore.go:1 aws_elb": {[]Arg{{"CaCertificatesBundleS3Bucket", aws.String("harness-CaCertificatesBundleS3Bucket-v")}, {"CaCertificatesBundleS3Key", aws.String("harness-CaCertificatesBundleS3Key-v")}, {"TrustStoreArn", aws.String("harness-TrustStoreArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).ModifyTrustStore(ctx, &elasticloadbalancingv2.ModifyTrustStoreInput{CaCertificatesBundleS3Bucket: aws.String("harness-CaCertificatesBundleS3Bucket-v"), CaCertificatesBundleS3Key: aws.String("harness-CaCertificatesBundleS3Key-v"), TrustStoreArn: aws.String("harness-TrustStoreArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_RegisterTargets.go:1 aws_elb": {[]Arg{{"TargetGroupArn", aws.String("harness-TargetGroupArn-v")}, {"Targets", []elasticloadbalancingv2types.TargetDescription{elasticloadbalancingv2types.TargetDescription{Id: aws.String("harness-Id-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).RegisterTargets(ctx, &elasticloadbalancingv2.RegisterTargetsInput{TargetGroupArn: aws.String("harness-TargetGroupArn-v"), Targets: []elasticloadbalancingv2types.TargetDescription{elasticloadbalancingv2types.TargetDescription{Id: aws.String("harness-Id-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_RemoveListenerCertificates.go:1 aws_elb": {[]Arg{{"Certificates", []elasticloadbalancingv2types.Certificate{elasticloadbalancingv2types.Certificate{CertificateArn: aws.String("harness-CertificateArn-v")}}}, {"ListenerArn", aws.String("harness-ListenerArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).RemoveListenerCertificates(ctx, &elasticloadbalancingv2.RemoveListenerCertificatesInput{Certificates: []elasticloadbalancingv2types.Certificate{elasticloadbalancingv2types.Certificate{CertificateArn: aws.String("harness-CertificateArn-v")}}, ListenerArn: aws.String("harness-ListenerArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_RemoveTags.go:1 aws_elb": {[]Arg{{"ResourceArns", []string{"harness-ResourceArns-v"}}, {"TagKeys", []string{"harness-TagKeys-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).RemoveTags(ctx, &elasticloadbalancingv2.RemoveTagsInput{ResourceArns: []string{"harness-ResourceArns-v"}, TagKeys: []string{"harness-TagKeys-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_RemoveTrustStoreRevocations.go:1 aws_elb": {[]Arg{{"RevocationIds", []int64{1}}, {"TrustStoreArn", aws.String("harness-TrustStoreArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).RemoveTrustStoreRevocations(ctx, &elasticloadbalancingv2.RemoveTrustStoreRevocationsInput{RevocationIds: []int64{1}, TrustStoreArn: aws.String("harness-TrustStoreArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_SetIpAddressType.go:1 aws_elb": {[]Arg{{"IpAddressType", elasticloadbalancingv2types.IpAddressTypeIpv4}, {"LoadBalancerArn", aws.String("harness-LoadBalancerArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).SetIpAddressType(ctx, &elasticloadbalancingv2.SetIpAddressTypeInput{IpAddressType: elasticloadbalancingv2types.IpAddressTypeIpv4, LoadBalancerArn: aws.String("harness-LoadBalancerArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_SetRulePriorities.go:1 aws_elb": {[]Arg{{"RulePriorities", []elasticloadbalancingv2types.RulePriorityPair{elasticloadbalancingv2types.RulePriorityPair{Priority: aws.Int32(1)}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).SetRulePriorities(ctx, &elasticloadbalancingv2.SetRulePrioritiesInput{RulePriorities: []elasticloadbalancingv2types.RulePriorityPair{elasticloadbalancingv2types.RulePriorityPair{Priority: aws.Int32(1)}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_SetSecurityGroups.go:1 aws_elb": {[]Arg{{"LoadBalancerArn", aws.String("harness-LoadBalancerArn-v")}, {"SecurityGroups", []string{"harness-SecurityGroups-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).SetSecurityGroups(ctx, &elasticloadbalancingv2.SetSecurityGroupsInput{LoadBalancerArn: aws.String("harness-LoadBalancerArn-v"), SecurityGroups: []string{"harness-SecurityGroups-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/elasticloadbalancingv2 api_op_SetSubnets.go:1 aws_elb": {[]Arg{{"LoadBalancerArn", aws.String("harness-LoadBalancerArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := elasticloadbalancingv2.NewFromConfig(cfg).SetSubnets(ctx, &elasticloadbalancingv2.SetSubnetsInput{LoadBalancerArn: aws.String("harness-LoadBalancerArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_AcceptDelegationRequest.go:1 aws_iam": {[]Arg{{"DelegationRequestId", aws.String("harness-DelegationRequestId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).AcceptDelegationRequest(ctx, &iam.AcceptDelegationRequestInput{DelegationRequestId: aws.String("harness-DelegationRequestId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_AcquireRole.go:1 aws_iam": {[]Arg{{"TemplateArn", aws.String("harness-TemplateArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).AcquireRole(ctx, &iam.AcquireRoleInput{TemplateArn: aws.String("harness-TemplateArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_AddClientIDToOpenIDConnectProvider.go:1 aws_iam": {[]Arg{{"ClientID", aws.String("harness-ClientID-v")}, {"OpenIDConnectProviderArn", aws.String("harness-OpenIDConnectProviderArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).AddClientIDToOpenIDConnectProvider(ctx, &iam.AddClientIDToOpenIDConnectProviderInput{ClientID: aws.String("harness-ClientID-v"), OpenIDConnectProviderArn: aws.String("harness-OpenIDConnectProviderArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_AddRoleToInstanceProfile.go:1 aws_iam": {[]Arg{{"InstanceProfileName", aws.String("harness-InstanceProfileName-v")}, {"RoleName", aws.String("harness-RoleName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).AddRoleToInstanceProfile(ctx, &iam.AddRoleToInstanceProfileInput{InstanceProfileName: aws.String("harness-InstanceProfileName-v"), RoleName: aws.String("harness-RoleName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_AddUserToGroup.go:1 aws_iam": {[]Arg{{"GroupName", aws.String("harness-GroupName-v")}, {"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).AddUserToGroup(ctx, &iam.AddUserToGroupInput{GroupName: aws.String("harness-GroupName-v"), UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_AssociateDelegationRequest.go:1 aws_iam": {[]Arg{{"DelegationRequestId", aws.String("harness-DelegationRequestId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).AssociateDelegationRequest(ctx, &iam.AssociateDelegationRequestInput{DelegationRequestId: aws.String("harness-DelegationRequestId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_AttachGroupPolicy.go:1 aws_iam": {[]Arg{{"GroupName", aws.String("harness-GroupName-v")}, {"PolicyArn", aws.String("harness-PolicyArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).AttachGroupPolicy(ctx, &iam.AttachGroupPolicyInput{GroupName: aws.String("harness-GroupName-v"), PolicyArn: aws.String("harness-PolicyArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_AttachRolePolicy.go:1 aws_iam": {[]Arg{{"PolicyArn", aws.String("harness-PolicyArn-v")}, {"RoleName", aws.String("harness-RoleName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).AttachRolePolicy(ctx, &iam.AttachRolePolicyInput{PolicyArn: aws.String("harness-PolicyArn-v"), RoleName: aws.String("harness-RoleName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_AttachUserPolicy.go:1 aws_iam": {[]Arg{{"PolicyArn", aws.String("harness-PolicyArn-v")}, {"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).AttachUserPolicy(ctx, &iam.AttachUserPolicyInput{PolicyArn: aws.String("harness-PolicyArn-v"), UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ChangePassword.go:1 aws_iam": {[]Arg{{"NewPassword", aws.String("harness-NewPassword-v")}, {"OldPassword", aws.String("harness-OldPassword-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ChangePassword(ctx, &iam.ChangePasswordInput{NewPassword: aws.String("harness-NewPassword-v"), OldPassword: aws.String("harness-OldPassword-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_CreateAccessKey.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).CreateAccessKey(ctx, &iam.CreateAccessKeyInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_CreateAccountAlias.go:1 aws_iam": {[]Arg{{"AccountAlias", aws.String("harness-AccountAlias-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).CreateAccountAlias(ctx, &iam.CreateAccountAliasInput{AccountAlias: aws.String("harness-AccountAlias-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_CreateDelegationRequest.go:1 aws_iam": {[]Arg{{"Description", aws.String("harness-Description-v")}, {"NotificationChannel", aws.String("harness-NotificationChannel-v")}, {"Permissions", &iamtypes.DelegationPermission{Parameters: []iamtypes.PolicyParameter{iamtypes.PolicyParameter{Name: aws.String("harness-Name-v")}}}}, {"RequestorWorkflowId", aws.String("harness-RequestorWorkflowId-v")}, {"SessionDuration", aws.Int32(1)}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).CreateDelegationRequest(ctx, &iam.CreateDelegationRequestInput{Description: aws.String("harness-Description-v"), NotificationChannel: aws.String("harness-NotificationChannel-v"), Permissions: &iamtypes.DelegationPermission{Parameters: []iamtypes.PolicyParameter{iamtypes.PolicyParameter{Name: aws.String("harness-Name-v")}}}, RequestorWorkflowId: aws.String("harness-RequestorWorkflowId-v"), SessionDuration: aws.Int32(1)})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_CreateGroup.go:1 aws_iam": {[]Arg{{"GroupName", aws.String("harness-GroupName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).CreateGroup(ctx, &iam.CreateGroupInput{GroupName: aws.String("harness-GroupName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_CreateInstanceProfile.go:1 aws_iam": {[]Arg{{"InstanceProfileName", aws.String("harness-InstanceProfileName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).CreateInstanceProfile(ctx, &iam.CreateInstanceProfileInput{InstanceProfileName: aws.String("harness-InstanceProfileName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_CreateLoginProfile.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).CreateLoginProfile(ctx, &iam.CreateLoginProfileInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_CreateOpenIDConnectProvider.go:1 aws_iam": {[]Arg{{"Url", aws.String("harness-Url-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).CreateOpenIDConnectProvider(ctx, &iam.CreateOpenIDConnectProviderInput{Url: aws.String("harness-Url-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_CreatePolicy.go:1 aws_iam": {[]Arg{{"PolicyDocument", aws.String("harness-PolicyDocument-v")}, {"PolicyName", aws.String("harness-PolicyName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).CreatePolicy(ctx, &iam.CreatePolicyInput{PolicyDocument: aws.String("harness-PolicyDocument-v"), PolicyName: aws.String("harness-PolicyName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_CreatePolicyVersion.go:1 aws_iam": {[]Arg{{"PolicyArn", aws.String("harness-PolicyArn-v")}, {"PolicyDocument", aws.String("harness-PolicyDocument-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).CreatePolicyVersion(ctx, &iam.CreatePolicyVersionInput{PolicyArn: aws.String("harness-PolicyArn-v"), PolicyDocument: aws.String("harness-PolicyDocument-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_CreateRole.go:1 aws_iam": {[]Arg{{"AssumeRolePolicyDocument", aws.String("harness-AssumeRolePolicyDocument-v")}, {"RoleName", aws.String("harness-RoleName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).CreateRole(ctx, &iam.CreateRoleInput{AssumeRolePolicyDocument: aws.String("harness-AssumeRolePolicyDocument-v"), RoleName: aws.String("harness-RoleName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_CreateSAMLProvider.go:1 aws_iam": {[]Arg{{"Name", aws.String("harness-Name-v")}, {"SAMLMetadataDocument", aws.String("harness-SAMLMetadataDocument-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).CreateSAMLProvider(ctx, &iam.CreateSAMLProviderInput{Name: aws.String("harness-Name-v"), SAMLMetadataDocument: aws.String("harness-SAMLMetadataDocument-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_CreateServiceLinkedRole.go:1 aws_iam": {[]Arg{{"AWSServiceName", aws.String("harness-AWSServiceName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).CreateServiceLinkedRole(ctx, &iam.CreateServiceLinkedRoleInput{AWSServiceName: aws.String("harness-AWSServiceName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_CreateServiceSpecificCredential.go:1 aws_iam": {[]Arg{{"ServiceName", aws.String("harness-ServiceName-v")}, {"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).CreateServiceSpecificCredential(ctx, &iam.CreateServiceSpecificCredentialInput{ServiceName: aws.String("harness-ServiceName-v"), UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_CreateUser.go:1 aws_iam": {[]Arg{{"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).CreateUser(ctx, &iam.CreateUserInput{UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_CreateVirtualMFADevice.go:1 aws_iam": {[]Arg{{"VirtualMFADeviceName", aws.String("harness-VirtualMFADeviceName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).CreateVirtualMFADevice(ctx, &iam.CreateVirtualMFADeviceInput{VirtualMFADeviceName: aws.String("harness-VirtualMFADeviceName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeactivateMFADevice.go:1 aws_iam": {[]Arg{{"SerialNumber", aws.String("harness-SerialNumber-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeactivateMFADevice(ctx, &iam.DeactivateMFADeviceInput{SerialNumber: aws.String("harness-SerialNumber-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeleteAccessKey.go:1 aws_iam": {[]Arg{{"AccessKeyId", aws.String("harness-AccessKeyId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeleteAccessKey(ctx, &iam.DeleteAccessKeyInput{AccessKeyId: aws.String("harness-AccessKeyId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeleteAccountAlias.go:1 aws_iam": {[]Arg{{"AccountAlias", aws.String("harness-AccountAlias-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeleteAccountAlias(ctx, &iam.DeleteAccountAliasInput{AccountAlias: aws.String("harness-AccountAlias-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeleteAccountPasswordPolicy.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeleteAccountPasswordPolicy(ctx, &iam.DeleteAccountPasswordPolicyInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeleteGroup.go:1 aws_iam": {[]Arg{{"GroupName", aws.String("harness-GroupName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeleteGroup(ctx, &iam.DeleteGroupInput{GroupName: aws.String("harness-GroupName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeleteGroupPolicy.go:1 aws_iam": {[]Arg{{"GroupName", aws.String("harness-GroupName-v")}, {"PolicyName", aws.String("harness-PolicyName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeleteGroupPolicy(ctx, &iam.DeleteGroupPolicyInput{GroupName: aws.String("harness-GroupName-v"), PolicyName: aws.String("harness-PolicyName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeleteInstanceProfile.go:1 aws_iam": {[]Arg{{"InstanceProfileName", aws.String("harness-InstanceProfileName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeleteInstanceProfile(ctx, &iam.DeleteInstanceProfileInput{InstanceProfileName: aws.String("harness-InstanceProfileName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeleteLoginProfile.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeleteLoginProfile(ctx, &iam.DeleteLoginProfileInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeleteOpenIDConnectProvider.go:1 aws_iam": {[]Arg{{"OpenIDConnectProviderArn", aws.String("harness-OpenIDConnectProviderArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeleteOpenIDConnectProvider(ctx, &iam.DeleteOpenIDConnectProviderInput{OpenIDConnectProviderArn: aws.String("harness-OpenIDConnectProviderArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeletePolicy.go:1 aws_iam": {[]Arg{{"PolicyArn", aws.String("harness-PolicyArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeletePolicy(ctx, &iam.DeletePolicyInput{PolicyArn: aws.String("harness-PolicyArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeletePolicyVersion.go:1 aws_iam": {[]Arg{{"PolicyArn", aws.String("harness-PolicyArn-v")}, {"VersionId", aws.String("harness-VersionId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeletePolicyVersion(ctx, &iam.DeletePolicyVersionInput{PolicyArn: aws.String("harness-PolicyArn-v"), VersionId: aws.String("harness-VersionId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeleteRole.go:1 aws_iam": {[]Arg{{"RoleName", aws.String("harness-RoleName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeleteRole(ctx, &iam.DeleteRoleInput{RoleName: aws.String("harness-RoleName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeleteRolePermissionsBoundary.go:1 aws_iam": {[]Arg{{"RoleName", aws.String("harness-RoleName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeleteRolePermissionsBoundary(ctx, &iam.DeleteRolePermissionsBoundaryInput{RoleName: aws.String("harness-RoleName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeleteRolePolicy.go:1 aws_iam": {[]Arg{{"PolicyName", aws.String("harness-PolicyName-v")}, {"RoleName", aws.String("harness-RoleName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeleteRolePolicy(ctx, &iam.DeleteRolePolicyInput{PolicyName: aws.String("harness-PolicyName-v"), RoleName: aws.String("harness-RoleName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeleteSAMLProvider.go:1 aws_iam": {[]Arg{{"SAMLProviderArn", aws.String("harness-SAMLProviderArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeleteSAMLProvider(ctx, &iam.DeleteSAMLProviderInput{SAMLProviderArn: aws.String("harness-SAMLProviderArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeleteSSHPublicKey.go:1 aws_iam": {[]Arg{{"SSHPublicKeyId", aws.String("harness-SSHPublicKeyId-v")}, {"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeleteSSHPublicKey(ctx, &iam.DeleteSSHPublicKeyInput{SSHPublicKeyId: aws.String("harness-SSHPublicKeyId-v"), UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeleteServerCertificate.go:1 aws_iam": {[]Arg{{"ServerCertificateName", aws.String("harness-ServerCertificateName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeleteServerCertificate(ctx, &iam.DeleteServerCertificateInput{ServerCertificateName: aws.String("harness-ServerCertificateName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeleteServiceLinkedRole.go:1 aws_iam": {[]Arg{{"RoleName", aws.String("harness-RoleName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeleteServiceLinkedRole(ctx, &iam.DeleteServiceLinkedRoleInput{RoleName: aws.String("harness-RoleName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeleteServiceSpecificCredential.go:1 aws_iam": {[]Arg{{"ServiceSpecificCredentialId", aws.String("harness-ServiceSpecificCredentialId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeleteServiceSpecificCredential(ctx, &iam.DeleteServiceSpecificCredentialInput{ServiceSpecificCredentialId: aws.String("harness-ServiceSpecificCredentialId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeleteSigningCertificate.go:1 aws_iam": {[]Arg{{"CertificateId", aws.String("harness-CertificateId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeleteSigningCertificate(ctx, &iam.DeleteSigningCertificateInput{CertificateId: aws.String("harness-CertificateId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeleteUser.go:1 aws_iam": {[]Arg{{"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeleteUser(ctx, &iam.DeleteUserInput{UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeleteUserPermissionsBoundary.go:1 aws_iam": {[]Arg{{"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeleteUserPermissionsBoundary(ctx, &iam.DeleteUserPermissionsBoundaryInput{UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeleteUserPolicy.go:1 aws_iam": {[]Arg{{"PolicyName", aws.String("harness-PolicyName-v")}, {"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeleteUserPolicy(ctx, &iam.DeleteUserPolicyInput{PolicyName: aws.String("harness-PolicyName-v"), UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DeleteVirtualMFADevice.go:1 aws_iam": {[]Arg{{"SerialNumber", aws.String("harness-SerialNumber-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DeleteVirtualMFADevice(ctx, &iam.DeleteVirtualMFADeviceInput{SerialNumber: aws.String("harness-SerialNumber-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DetachGroupPolicy.go:1 aws_iam": {[]Arg{{"GroupName", aws.String("harness-GroupName-v")}, {"PolicyArn", aws.String("harness-PolicyArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DetachGroupPolicy(ctx, &iam.DetachGroupPolicyInput{GroupName: aws.String("harness-GroupName-v"), PolicyArn: aws.String("harness-PolicyArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DetachRolePolicy.go:1 aws_iam": {[]Arg{{"PolicyArn", aws.String("harness-PolicyArn-v")}, {"RoleName", aws.String("harness-RoleName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DetachRolePolicy(ctx, &iam.DetachRolePolicyInput{PolicyArn: aws.String("harness-PolicyArn-v"), RoleName: aws.String("harness-RoleName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DetachUserPolicy.go:1 aws_iam": {[]Arg{{"PolicyArn", aws.String("harness-PolicyArn-v")}, {"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DetachUserPolicy(ctx, &iam.DetachUserPolicyInput{PolicyArn: aws.String("harness-PolicyArn-v"), UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DisableOrganizationsRootCredentialsManagement.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DisableOrganizationsRootCredentialsManagement(ctx, &iam.DisableOrganizationsRootCredentialsManagementInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DisableOrganizationsRootSessions.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DisableOrganizationsRootSessions(ctx, &iam.DisableOrganizationsRootSessionsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_DisableOutboundWebIdentityFederation.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).DisableOutboundWebIdentityFederation(ctx, &iam.DisableOutboundWebIdentityFederationInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_EnableMFADevice.go:1 aws_iam": {[]Arg{{"AuthenticationCode1", aws.String("harness-AuthenticationCode1-v")}, {"AuthenticationCode2", aws.String("harness-AuthenticationCode2-v")}, {"SerialNumber", aws.String("harness-SerialNumber-v")}, {"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).EnableMFADevice(ctx, &iam.EnableMFADeviceInput{AuthenticationCode1: aws.String("harness-AuthenticationCode1-v"), AuthenticationCode2: aws.String("harness-AuthenticationCode2-v"), SerialNumber: aws.String("harness-SerialNumber-v"), UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_EnableOrganizationsRootCredentialsManagement.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).EnableOrganizationsRootCredentialsManagement(ctx, &iam.EnableOrganizationsRootCredentialsManagementInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_EnableOrganizationsRootSessions.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).EnableOrganizationsRootSessions(ctx, &iam.EnableOrganizationsRootSessionsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_EnableOutboundWebIdentityFederation.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).EnableOutboundWebIdentityFederation(ctx, &iam.EnableOutboundWebIdentityFederationInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GenerateCredentialReport.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GenerateCredentialReport(ctx, &iam.GenerateCredentialReportInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GenerateOrganizationsAccessReport.go:1 aws_iam": {[]Arg{{"EntityPath", aws.String("harness-EntityPath-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GenerateOrganizationsAccessReport(ctx, &iam.GenerateOrganizationsAccessReportInput{EntityPath: aws.String("harness-EntityPath-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GenerateServiceLastAccessedDetails.go:1 aws_iam": {[]Arg{{"Arn", aws.String("harness-Arn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GenerateServiceLastAccessedDetails(ctx, &iam.GenerateServiceLastAccessedDetailsInput{Arn: aws.String("harness-Arn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetAccessKeyLastUsed.go:1 aws_iam": {[]Arg{{"AccessKeyId", aws.String("harness-AccessKeyId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetAccessKeyLastUsed(ctx, &iam.GetAccessKeyLastUsedInput{AccessKeyId: aws.String("harness-AccessKeyId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetAccountAuthorizationDetails.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetAccountAuthorizationDetails(ctx, &iam.GetAccountAuthorizationDetailsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetAccountPasswordPolicy.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetAccountPasswordPolicy(ctx, &iam.GetAccountPasswordPolicyInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetAccountProperties.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetAccountProperties(ctx, &iam.GetAccountPropertiesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetAccountSummary.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetAccountSummary(ctx, &iam.GetAccountSummaryInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetContextKeysForCustomPolicy.go:1 aws_iam": {[]Arg{{"PolicyInputList", []string{"harness-PolicyInputList-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetContextKeysForCustomPolicy(ctx, &iam.GetContextKeysForCustomPolicyInput{PolicyInputList: []string{"harness-PolicyInputList-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetContextKeysForPrincipalPolicy.go:1 aws_iam": {[]Arg{{"PolicySourceArn", aws.String("harness-PolicySourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetContextKeysForPrincipalPolicy(ctx, &iam.GetContextKeysForPrincipalPolicyInput{PolicySourceArn: aws.String("harness-PolicySourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetCredentialReport.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetCredentialReport(ctx, &iam.GetCredentialReportInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetDelegationRequest.go:1 aws_iam": {[]Arg{{"DelegationRequestId", aws.String("harness-DelegationRequestId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetDelegationRequest(ctx, &iam.GetDelegationRequestInput{DelegationRequestId: aws.String("harness-DelegationRequestId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetGroup.go:1 aws_iam": {[]Arg{{"GroupName", aws.String("harness-GroupName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetGroup(ctx, &iam.GetGroupInput{GroupName: aws.String("harness-GroupName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetGroupPolicy.go:1 aws_iam": {[]Arg{{"GroupName", aws.String("harness-GroupName-v")}, {"PolicyName", aws.String("harness-PolicyName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetGroupPolicy(ctx, &iam.GetGroupPolicyInput{GroupName: aws.String("harness-GroupName-v"), PolicyName: aws.String("harness-PolicyName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetHumanReadableSummary.go:1 aws_iam": {[]Arg{{"EntityArn", aws.String("harness-EntityArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetHumanReadableSummary(ctx, &iam.GetHumanReadableSummaryInput{EntityArn: aws.String("harness-EntityArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetInstanceProfile.go:1 aws_iam": {[]Arg{{"InstanceProfileName", aws.String("harness-InstanceProfileName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetInstanceProfile(ctx, &iam.GetInstanceProfileInput{InstanceProfileName: aws.String("harness-InstanceProfileName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetLoginProfile.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetLoginProfile(ctx, &iam.GetLoginProfileInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetMFADevice.go:1 aws_iam": {[]Arg{{"SerialNumber", aws.String("harness-SerialNumber-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetMFADevice(ctx, &iam.GetMFADeviceInput{SerialNumber: aws.String("harness-SerialNumber-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetOpenIDConnectProvider.go:1 aws_iam": {[]Arg{{"OpenIDConnectProviderArn", aws.String("harness-OpenIDConnectProviderArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetOpenIDConnectProvider(ctx, &iam.GetOpenIDConnectProviderInput{OpenIDConnectProviderArn: aws.String("harness-OpenIDConnectProviderArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetOrganizationsAccessReport.go:1 aws_iam": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetOrganizationsAccessReport(ctx, &iam.GetOrganizationsAccessReportInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetOutboundWebIdentityFederationInfo.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetOutboundWebIdentityFederationInfo(ctx, &iam.GetOutboundWebIdentityFederationInfoInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetPolicy.go:1 aws_iam": {[]Arg{{"PolicyArn", aws.String("harness-PolicyArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetPolicy(ctx, &iam.GetPolicyInput{PolicyArn: aws.String("harness-PolicyArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetPolicyVersion.go:1 aws_iam": {[]Arg{{"PolicyArn", aws.String("harness-PolicyArn-v")}, {"VersionId", aws.String("harness-VersionId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetPolicyVersion(ctx, &iam.GetPolicyVersionInput{PolicyArn: aws.String("harness-PolicyArn-v"), VersionId: aws.String("harness-VersionId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetRole.go:1 aws_iam": {[]Arg{{"RoleName", aws.String("harness-RoleName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetRole(ctx, &iam.GetRoleInput{RoleName: aws.String("harness-RoleName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetRolePolicy.go:1 aws_iam": {[]Arg{{"PolicyName", aws.String("harness-PolicyName-v")}, {"RoleName", aws.String("harness-RoleName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetRolePolicy(ctx, &iam.GetRolePolicyInput{PolicyName: aws.String("harness-PolicyName-v"), RoleName: aws.String("harness-RoleName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetRoleTemplateVersion.go:1 aws_iam": {[]Arg{{"TemplateArn", aws.String("harness-TemplateArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetRoleTemplateVersion(ctx, &iam.GetRoleTemplateVersionInput{TemplateArn: aws.String("harness-TemplateArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetSAMLProvider.go:1 aws_iam": {[]Arg{{"SAMLProviderArn", aws.String("harness-SAMLProviderArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetSAMLProvider(ctx, &iam.GetSAMLProviderInput{SAMLProviderArn: aws.String("harness-SAMLProviderArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetSSHPublicKey.go:1 aws_iam": {[]Arg{{"Encoding", iamtypes.EncodingTypeSsh}, {"SSHPublicKeyId", aws.String("harness-SSHPublicKeyId-v")}, {"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetSSHPublicKey(ctx, &iam.GetSSHPublicKeyInput{Encoding: iamtypes.EncodingTypeSsh, SSHPublicKeyId: aws.String("harness-SSHPublicKeyId-v"), UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetServerCertificate.go:1 aws_iam": {[]Arg{{"ServerCertificateName", aws.String("harness-ServerCertificateName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetServerCertificate(ctx, &iam.GetServerCertificateInput{ServerCertificateName: aws.String("harness-ServerCertificateName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetServiceLastAccessedDetails.go:1 aws_iam": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetServiceLastAccessedDetails(ctx, &iam.GetServiceLastAccessedDetailsInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetServiceLastAccessedDetailsWithEntities.go:1 aws_iam": {[]Arg{{"JobId", aws.String("harness-JobId-v")}, {"ServiceNamespace", aws.String("harness-ServiceNamespace-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetServiceLastAccessedDetailsWithEntities(ctx, &iam.GetServiceLastAccessedDetailsWithEntitiesInput{JobId: aws.String("harness-JobId-v"), ServiceNamespace: aws.String("harness-ServiceNamespace-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetServiceLinkedRoleDeletionStatus.go:1 aws_iam": {[]Arg{{"DeletionTaskId", aws.String("harness-DeletionTaskId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetServiceLinkedRoleDeletionStatus(ctx, &iam.GetServiceLinkedRoleDeletionStatusInput{DeletionTaskId: aws.String("harness-DeletionTaskId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetUser.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetUser(ctx, &iam.GetUserInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_GetUserPolicy.go:1 aws_iam": {[]Arg{{"PolicyName", aws.String("harness-PolicyName-v")}, {"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).GetUserPolicy(ctx, &iam.GetUserPolicyInput{PolicyName: aws.String("harness-PolicyName-v"), UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListAccessKeys.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListAccessKeys(ctx, &iam.ListAccessKeysInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListAccountAliases.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListAccountAliases(ctx, &iam.ListAccountAliasesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListAttachedGroupPolicies.go:1 aws_iam": {[]Arg{{"GroupName", aws.String("harness-GroupName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListAttachedGroupPolicies(ctx, &iam.ListAttachedGroupPoliciesInput{GroupName: aws.String("harness-GroupName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListAttachedRolePolicies.go:1 aws_iam": {[]Arg{{"RoleName", aws.String("harness-RoleName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListAttachedRolePolicies(ctx, &iam.ListAttachedRolePoliciesInput{RoleName: aws.String("harness-RoleName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListAttachedUserPolicies.go:1 aws_iam": {[]Arg{{"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListAttachedUserPolicies(ctx, &iam.ListAttachedUserPoliciesInput{UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListDelegationRequests.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListDelegationRequests(ctx, &iam.ListDelegationRequestsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListEntitiesForPolicy.go:1 aws_iam": {[]Arg{{"PolicyArn", aws.String("harness-PolicyArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListEntitiesForPolicy(ctx, &iam.ListEntitiesForPolicyInput{PolicyArn: aws.String("harness-PolicyArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListGroupPolicies.go:1 aws_iam": {[]Arg{{"GroupName", aws.String("harness-GroupName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListGroupPolicies(ctx, &iam.ListGroupPoliciesInput{GroupName: aws.String("harness-GroupName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListGroups.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListGroups(ctx, &iam.ListGroupsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListGroupsForUser.go:1 aws_iam": {[]Arg{{"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListGroupsForUser(ctx, &iam.ListGroupsForUserInput{UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListInstanceProfileTags.go:1 aws_iam": {[]Arg{{"InstanceProfileName", aws.String("harness-InstanceProfileName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListInstanceProfileTags(ctx, &iam.ListInstanceProfileTagsInput{InstanceProfileName: aws.String("harness-InstanceProfileName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListInstanceProfiles.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListInstanceProfiles(ctx, &iam.ListInstanceProfilesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListInstanceProfilesForRole.go:1 aws_iam": {[]Arg{{"RoleName", aws.String("harness-RoleName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListInstanceProfilesForRole(ctx, &iam.ListInstanceProfilesForRoleInput{RoleName: aws.String("harness-RoleName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListMFADeviceTags.go:1 aws_iam": {[]Arg{{"SerialNumber", aws.String("harness-SerialNumber-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListMFADeviceTags(ctx, &iam.ListMFADeviceTagsInput{SerialNumber: aws.String("harness-SerialNumber-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListMFADevices.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListMFADevices(ctx, &iam.ListMFADevicesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListOpenIDConnectProviderTags.go:1 aws_iam": {[]Arg{{"OpenIDConnectProviderArn", aws.String("harness-OpenIDConnectProviderArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListOpenIDConnectProviderTags(ctx, &iam.ListOpenIDConnectProviderTagsInput{OpenIDConnectProviderArn: aws.String("harness-OpenIDConnectProviderArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListOpenIDConnectProviders.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListOpenIDConnectProviders(ctx, &iam.ListOpenIDConnectProvidersInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListOrganizationsFeatures.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListOrganizationsFeatures(ctx, &iam.ListOrganizationsFeaturesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListPolicies.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListPolicies(ctx, &iam.ListPoliciesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListPoliciesGrantingServiceAccess.go:1 aws_iam": {[]Arg{{"Arn", aws.String("harness-Arn-v")}, {"ServiceNamespaces", []string{"harness-ServiceNamespaces-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListPoliciesGrantingServiceAccess(ctx, &iam.ListPoliciesGrantingServiceAccessInput{Arn: aws.String("harness-Arn-v"), ServiceNamespaces: []string{"harness-ServiceNamespaces-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListPolicyTags.go:1 aws_iam": {[]Arg{{"PolicyArn", aws.String("harness-PolicyArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListPolicyTags(ctx, &iam.ListPolicyTagsInput{PolicyArn: aws.String("harness-PolicyArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListPolicyVersions.go:1 aws_iam": {[]Arg{{"PolicyArn", aws.String("harness-PolicyArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListPolicyVersions(ctx, &iam.ListPolicyVersionsInput{PolicyArn: aws.String("harness-PolicyArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListRolePolicies.go:1 aws_iam": {[]Arg{{"RoleName", aws.String("harness-RoleName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListRolePolicies(ctx, &iam.ListRolePoliciesInput{RoleName: aws.String("harness-RoleName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListRoleTags.go:1 aws_iam": {[]Arg{{"RoleName", aws.String("harness-RoleName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListRoleTags(ctx, &iam.ListRoleTagsInput{RoleName: aws.String("harness-RoleName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListRoles.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListRoles(ctx, &iam.ListRolesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListSAMLProviderTags.go:1 aws_iam": {[]Arg{{"SAMLProviderArn", aws.String("harness-SAMLProviderArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListSAMLProviderTags(ctx, &iam.ListSAMLProviderTagsInput{SAMLProviderArn: aws.String("harness-SAMLProviderArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListSAMLProviders.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListSAMLProviders(ctx, &iam.ListSAMLProvidersInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListSSHPublicKeys.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListSSHPublicKeys(ctx, &iam.ListSSHPublicKeysInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListServerCertificateTags.go:1 aws_iam": {[]Arg{{"ServerCertificateName", aws.String("harness-ServerCertificateName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListServerCertificateTags(ctx, &iam.ListServerCertificateTagsInput{ServerCertificateName: aws.String("harness-ServerCertificateName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListServerCertificates.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListServerCertificates(ctx, &iam.ListServerCertificatesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListServiceSpecificCredentials.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListServiceSpecificCredentials(ctx, &iam.ListServiceSpecificCredentialsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListSigningCertificates.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListSigningCertificates(ctx, &iam.ListSigningCertificatesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListUserPolicies.go:1 aws_iam": {[]Arg{{"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListUserPolicies(ctx, &iam.ListUserPoliciesInput{UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListUserTags.go:1 aws_iam": {[]Arg{{"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListUserTags(ctx, &iam.ListUserTagsInput{UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListUsers.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListUsers(ctx, &iam.ListUsersInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ListVirtualMFADevices.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ListVirtualMFADevices(ctx, &iam.ListVirtualMFADevicesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_PutAccountProperties.go:1 aws_iam": {[]Arg{{"Properties", map[string]string{"harness-Properties-v": "harness-Properties-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).PutAccountProperties(ctx, &iam.PutAccountPropertiesInput{Properties: map[string]string{"harness-Properties-v": "harness-Properties-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_PutGroupPolicy.go:1 aws_iam": {[]Arg{{"GroupName", aws.String("harness-GroupName-v")}, {"PolicyDocument", aws.String("harness-PolicyDocument-v")}, {"PolicyName", aws.String("harness-PolicyName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).PutGroupPolicy(ctx, &iam.PutGroupPolicyInput{GroupName: aws.String("harness-GroupName-v"), PolicyDocument: aws.String("harness-PolicyDocument-v"), PolicyName: aws.String("harness-PolicyName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_PutRolePermissionsBoundary.go:1 aws_iam": {[]Arg{{"PermissionsBoundary", aws.String("harness-PermissionsBoundary-v")}, {"RoleName", aws.String("harness-RoleName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).PutRolePermissionsBoundary(ctx, &iam.PutRolePermissionsBoundaryInput{PermissionsBoundary: aws.String("harness-PermissionsBoundary-v"), RoleName: aws.String("harness-RoleName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_PutRolePolicy.go:1 aws_iam": {[]Arg{{"PolicyDocument", aws.String("harness-PolicyDocument-v")}, {"PolicyName", aws.String("harness-PolicyName-v")}, {"RoleName", aws.String("harness-RoleName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).PutRolePolicy(ctx, &iam.PutRolePolicyInput{PolicyDocument: aws.String("harness-PolicyDocument-v"), PolicyName: aws.String("harness-PolicyName-v"), RoleName: aws.String("harness-RoleName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_PutUserPermissionsBoundary.go:1 aws_iam": {[]Arg{{"PermissionsBoundary", aws.String("harness-PermissionsBoundary-v")}, {"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).PutUserPermissionsBoundary(ctx, &iam.PutUserPermissionsBoundaryInput{PermissionsBoundary: aws.String("harness-PermissionsBoundary-v"), UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_PutUserPolicy.go:1 aws_iam": {[]Arg{{"PolicyDocument", aws.String("harness-PolicyDocument-v")}, {"PolicyName", aws.String("harness-PolicyName-v")}, {"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).PutUserPolicy(ctx, &iam.PutUserPolicyInput{PolicyDocument: aws.String("harness-PolicyDocument-v"), PolicyName: aws.String("harness-PolicyName-v"), UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_RejectDelegationRequest.go:1 aws_iam": {[]Arg{{"DelegationRequestId", aws.String("harness-DelegationRequestId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).RejectDelegationRequest(ctx, &iam.RejectDelegationRequestInput{DelegationRequestId: aws.String("harness-DelegationRequestId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_RemoveClientIDFromOpenIDConnectProvider.go:1 aws_iam": {[]Arg{{"ClientID", aws.String("harness-ClientID-v")}, {"OpenIDConnectProviderArn", aws.String("harness-OpenIDConnectProviderArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).RemoveClientIDFromOpenIDConnectProvider(ctx, &iam.RemoveClientIDFromOpenIDConnectProviderInput{ClientID: aws.String("harness-ClientID-v"), OpenIDConnectProviderArn: aws.String("harness-OpenIDConnectProviderArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_RemoveRoleFromInstanceProfile.go:1 aws_iam": {[]Arg{{"InstanceProfileName", aws.String("harness-InstanceProfileName-v")}, {"RoleName", aws.String("harness-RoleName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).RemoveRoleFromInstanceProfile(ctx, &iam.RemoveRoleFromInstanceProfileInput{InstanceProfileName: aws.String("harness-InstanceProfileName-v"), RoleName: aws.String("harness-RoleName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_RemoveUserFromGroup.go:1 aws_iam": {[]Arg{{"GroupName", aws.String("harness-GroupName-v")}, {"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).RemoveUserFromGroup(ctx, &iam.RemoveUserFromGroupInput{GroupName: aws.String("harness-GroupName-v"), UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ResetServiceSpecificCredential.go:1 aws_iam": {[]Arg{{"ServiceSpecificCredentialId", aws.String("harness-ServiceSpecificCredentialId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ResetServiceSpecificCredential(ctx, &iam.ResetServiceSpecificCredentialInput{ServiceSpecificCredentialId: aws.String("harness-ServiceSpecificCredentialId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_ResyncMFADevice.go:1 aws_iam": {[]Arg{{"AuthenticationCode1", aws.String("harness-AuthenticationCode1-v")}, {"AuthenticationCode2", aws.String("harness-AuthenticationCode2-v")}, {"SerialNumber", aws.String("harness-SerialNumber-v")}, {"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).ResyncMFADevice(ctx, &iam.ResyncMFADeviceInput{AuthenticationCode1: aws.String("harness-AuthenticationCode1-v"), AuthenticationCode2: aws.String("harness-AuthenticationCode2-v"), SerialNumber: aws.String("harness-SerialNumber-v"), UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_SendDelegationToken.go:1 aws_iam": {[]Arg{{"DelegationRequestId", aws.String("harness-DelegationRequestId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).SendDelegationToken(ctx, &iam.SendDelegationTokenInput{DelegationRequestId: aws.String("harness-DelegationRequestId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_SetDefaultPolicyVersion.go:1 aws_iam": {[]Arg{{"PolicyArn", aws.String("harness-PolicyArn-v")}, {"VersionId", aws.String("harness-VersionId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).SetDefaultPolicyVersion(ctx, &iam.SetDefaultPolicyVersionInput{PolicyArn: aws.String("harness-PolicyArn-v"), VersionId: aws.String("harness-VersionId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_SetSecurityTokenServicePreferences.go:1 aws_iam": {[]Arg{{"GlobalEndpointTokenVersion", iamtypes.GlobalEndpointTokenVersionV1Token}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).SetSecurityTokenServicePreferences(ctx, &iam.SetSecurityTokenServicePreferencesInput{GlobalEndpointTokenVersion: iamtypes.GlobalEndpointTokenVersionV1Token})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_SimulateCustomPolicy.go:1 aws_iam": {[]Arg{{"ActionNames", []string{"harness-ActionNames-v"}}, {"PolicyInputList", []string{"harness-PolicyInputList-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).SimulateCustomPolicy(ctx, &iam.SimulateCustomPolicyInput{ActionNames: []string{"harness-ActionNames-v"}, PolicyInputList: []string{"harness-PolicyInputList-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_SimulatePrincipalPolicy.go:1 aws_iam": {[]Arg{{"ActionNames", []string{"harness-ActionNames-v"}}, {"PolicySourceArn", aws.String("harness-PolicySourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).SimulatePrincipalPolicy(ctx, &iam.SimulatePrincipalPolicyInput{ActionNames: []string{"harness-ActionNames-v"}, PolicySourceArn: aws.String("harness-PolicySourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_TagInstanceProfile.go:1 aws_iam": {[]Arg{{"InstanceProfileName", aws.String("harness-InstanceProfileName-v")}, {"Tags", []iamtypes.Tag{iamtypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).TagInstanceProfile(ctx, &iam.TagInstanceProfileInput{InstanceProfileName: aws.String("harness-InstanceProfileName-v"), Tags: []iamtypes.Tag{iamtypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_TagMFADevice.go:1 aws_iam": {[]Arg{{"SerialNumber", aws.String("harness-SerialNumber-v")}, {"Tags", []iamtypes.Tag{iamtypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).TagMFADevice(ctx, &iam.TagMFADeviceInput{SerialNumber: aws.String("harness-SerialNumber-v"), Tags: []iamtypes.Tag{iamtypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_TagOpenIDConnectProvider.go:1 aws_iam": {[]Arg{{"OpenIDConnectProviderArn", aws.String("harness-OpenIDConnectProviderArn-v")}, {"Tags", []iamtypes.Tag{iamtypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).TagOpenIDConnectProvider(ctx, &iam.TagOpenIDConnectProviderInput{OpenIDConnectProviderArn: aws.String("harness-OpenIDConnectProviderArn-v"), Tags: []iamtypes.Tag{iamtypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_TagPolicy.go:1 aws_iam": {[]Arg{{"PolicyArn", aws.String("harness-PolicyArn-v")}, {"Tags", []iamtypes.Tag{iamtypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).TagPolicy(ctx, &iam.TagPolicyInput{PolicyArn: aws.String("harness-PolicyArn-v"), Tags: []iamtypes.Tag{iamtypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_TagRole.go:1 aws_iam": {[]Arg{{"RoleName", aws.String("harness-RoleName-v")}, {"Tags", []iamtypes.Tag{iamtypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).TagRole(ctx, &iam.TagRoleInput{RoleName: aws.String("harness-RoleName-v"), Tags: []iamtypes.Tag{iamtypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_TagSAMLProvider.go:1 aws_iam": {[]Arg{{"SAMLProviderArn", aws.String("harness-SAMLProviderArn-v")}, {"Tags", []iamtypes.Tag{iamtypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).TagSAMLProvider(ctx, &iam.TagSAMLProviderInput{SAMLProviderArn: aws.String("harness-SAMLProviderArn-v"), Tags: []iamtypes.Tag{iamtypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_TagServerCertificate.go:1 aws_iam": {[]Arg{{"ServerCertificateName", aws.String("harness-ServerCertificateName-v")}, {"Tags", []iamtypes.Tag{iamtypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).TagServerCertificate(ctx, &iam.TagServerCertificateInput{ServerCertificateName: aws.String("harness-ServerCertificateName-v"), Tags: []iamtypes.Tag{iamtypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_TagUser.go:1 aws_iam": {[]Arg{{"Tags", []iamtypes.Tag{iamtypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}}, {"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).TagUser(ctx, &iam.TagUserInput{Tags: []iamtypes.Tag{iamtypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}, UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UntagInstanceProfile.go:1 aws_iam": {[]Arg{{"InstanceProfileName", aws.String("harness-InstanceProfileName-v")}, {"TagKeys", []string{"harness-TagKeys-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UntagInstanceProfile(ctx, &iam.UntagInstanceProfileInput{InstanceProfileName: aws.String("harness-InstanceProfileName-v"), TagKeys: []string{"harness-TagKeys-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UntagMFADevice.go:1 aws_iam": {[]Arg{{"SerialNumber", aws.String("harness-SerialNumber-v")}, {"TagKeys", []string{"harness-TagKeys-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UntagMFADevice(ctx, &iam.UntagMFADeviceInput{SerialNumber: aws.String("harness-SerialNumber-v"), TagKeys: []string{"harness-TagKeys-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UntagOpenIDConnectProvider.go:1 aws_iam": {[]Arg{{"OpenIDConnectProviderArn", aws.String("harness-OpenIDConnectProviderArn-v")}, {"TagKeys", []string{"harness-TagKeys-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UntagOpenIDConnectProvider(ctx, &iam.UntagOpenIDConnectProviderInput{OpenIDConnectProviderArn: aws.String("harness-OpenIDConnectProviderArn-v"), TagKeys: []string{"harness-TagKeys-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UntagPolicy.go:1 aws_iam": {[]Arg{{"PolicyArn", aws.String("harness-PolicyArn-v")}, {"TagKeys", []string{"harness-TagKeys-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UntagPolicy(ctx, &iam.UntagPolicyInput{PolicyArn: aws.String("harness-PolicyArn-v"), TagKeys: []string{"harness-TagKeys-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UntagRole.go:1 aws_iam": {[]Arg{{"RoleName", aws.String("harness-RoleName-v")}, {"TagKeys", []string{"harness-TagKeys-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UntagRole(ctx, &iam.UntagRoleInput{RoleName: aws.String("harness-RoleName-v"), TagKeys: []string{"harness-TagKeys-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UntagSAMLProvider.go:1 aws_iam": {[]Arg{{"SAMLProviderArn", aws.String("harness-SAMLProviderArn-v")}, {"TagKeys", []string{"harness-TagKeys-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UntagSAMLProvider(ctx, &iam.UntagSAMLProviderInput{SAMLProviderArn: aws.String("harness-SAMLProviderArn-v"), TagKeys: []string{"harness-TagKeys-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UntagServerCertificate.go:1 aws_iam": {[]Arg{{"ServerCertificateName", aws.String("harness-ServerCertificateName-v")}, {"TagKeys", []string{"harness-TagKeys-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UntagServerCertificate(ctx, &iam.UntagServerCertificateInput{ServerCertificateName: aws.String("harness-ServerCertificateName-v"), TagKeys: []string{"harness-TagKeys-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UntagUser.go:1 aws_iam": {[]Arg{{"TagKeys", []string{"harness-TagKeys-v"}}, {"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UntagUser(ctx, &iam.UntagUserInput{TagKeys: []string{"harness-TagKeys-v"}, UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UpdateAccessKey.go:1 aws_iam": {[]Arg{{"AccessKeyId", aws.String("harness-AccessKeyId-v")}, {"Status", iamtypes.StatusTypeActive}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UpdateAccessKey(ctx, &iam.UpdateAccessKeyInput{AccessKeyId: aws.String("harness-AccessKeyId-v"), Status: iamtypes.StatusTypeActive})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UpdateAccountPasswordPolicy.go:1 aws_iam": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UpdateAccountPasswordPolicy(ctx, &iam.UpdateAccountPasswordPolicyInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UpdateAssumeRolePolicy.go:1 aws_iam": {[]Arg{{"PolicyDocument", aws.String("harness-PolicyDocument-v")}, {"RoleName", aws.String("harness-RoleName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UpdateAssumeRolePolicy(ctx, &iam.UpdateAssumeRolePolicyInput{PolicyDocument: aws.String("harness-PolicyDocument-v"), RoleName: aws.String("harness-RoleName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UpdateDelegationRequest.go:1 aws_iam": {[]Arg{{"DelegationRequestId", aws.String("harness-DelegationRequestId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UpdateDelegationRequest(ctx, &iam.UpdateDelegationRequestInput{DelegationRequestId: aws.String("harness-DelegationRequestId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UpdateGroup.go:1 aws_iam": {[]Arg{{"GroupName", aws.String("harness-GroupName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UpdateGroup(ctx, &iam.UpdateGroupInput{GroupName: aws.String("harness-GroupName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UpdateLoginProfile.go:1 aws_iam": {[]Arg{{"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UpdateLoginProfile(ctx, &iam.UpdateLoginProfileInput{UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UpdateOpenIDConnectProviderThumbprint.go:1 aws_iam": {[]Arg{{"OpenIDConnectProviderArn", aws.String("harness-OpenIDConnectProviderArn-v")}, {"ThumbprintList", []string{"harness-ThumbprintList-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UpdateOpenIDConnectProviderThumbprint(ctx, &iam.UpdateOpenIDConnectProviderThumbprintInput{OpenIDConnectProviderArn: aws.String("harness-OpenIDConnectProviderArn-v"), ThumbprintList: []string{"harness-ThumbprintList-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UpdateRole.go:1 aws_iam": {[]Arg{{"RoleName", aws.String("harness-RoleName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UpdateRole(ctx, &iam.UpdateRoleInput{RoleName: aws.String("harness-RoleName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UpdateRoleDescription.go:1 aws_iam": {[]Arg{{"Description", aws.String("harness-Description-v")}, {"RoleName", aws.String("harness-RoleName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UpdateRoleDescription(ctx, &iam.UpdateRoleDescriptionInput{Description: aws.String("harness-Description-v"), RoleName: aws.String("harness-RoleName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UpdateSAMLProvider.go:1 aws_iam": {[]Arg{{"SAMLProviderArn", aws.String("harness-SAMLProviderArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UpdateSAMLProvider(ctx, &iam.UpdateSAMLProviderInput{SAMLProviderArn: aws.String("harness-SAMLProviderArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UpdateSSHPublicKey.go:1 aws_iam": {[]Arg{{"SSHPublicKeyId", aws.String("harness-SSHPublicKeyId-v")}, {"Status", iamtypes.StatusTypeActive}, {"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UpdateSSHPublicKey(ctx, &iam.UpdateSSHPublicKeyInput{SSHPublicKeyId: aws.String("harness-SSHPublicKeyId-v"), Status: iamtypes.StatusTypeActive, UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UpdateServerCertificate.go:1 aws_iam": {[]Arg{{"ServerCertificateName", aws.String("harness-ServerCertificateName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UpdateServerCertificate(ctx, &iam.UpdateServerCertificateInput{ServerCertificateName: aws.String("harness-ServerCertificateName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UpdateServiceSpecificCredential.go:1 aws_iam": {[]Arg{{"ServiceSpecificCredentialId", aws.String("harness-ServiceSpecificCredentialId-v")}, {"Status", iamtypes.StatusTypeActive}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UpdateServiceSpecificCredential(ctx, &iam.UpdateServiceSpecificCredentialInput{ServiceSpecificCredentialId: aws.String("harness-ServiceSpecificCredentialId-v"), Status: iamtypes.StatusTypeActive})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UpdateSigningCertificate.go:1 aws_iam": {[]Arg{{"CertificateId", aws.String("harness-CertificateId-v")}, {"Status", iamtypes.StatusTypeActive}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UpdateSigningCertificate(ctx, &iam.UpdateSigningCertificateInput{CertificateId: aws.String("harness-CertificateId-v"), Status: iamtypes.StatusTypeActive})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UpdateUser.go:1 aws_iam": {[]Arg{{"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UpdateUser(ctx, &iam.UpdateUserInput{UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UploadSSHPublicKey.go:1 aws_iam": {[]Arg{{"SSHPublicKeyBody", aws.String("harness-SSHPublicKeyBody-v")}, {"UserName", aws.String("harness-UserName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UploadSSHPublicKey(ctx, &iam.UploadSSHPublicKeyInput{SSHPublicKeyBody: aws.String("harness-SSHPublicKeyBody-v"), UserName: aws.String("harness-UserName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UploadServerCertificate.go:1 aws_iam": {[]Arg{{"CertificateBody", aws.String("harness-CertificateBody-v")}, {"PrivateKey", aws.String("harness-PrivateKey-v")}, {"ServerCertificateName", aws.String("harness-ServerCertificateName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UploadServerCertificate(ctx, &iam.UploadServerCertificateInput{CertificateBody: aws.String("harness-CertificateBody-v"), PrivateKey: aws.String("harness-PrivateKey-v"), ServerCertificateName: aws.String("harness-ServerCertificateName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UploadSigningCertificate.go:1 aws_iam": {[]Arg{{"CertificateBody", aws.String("harness-CertificateBody-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UploadSigningCertificate(ctx, &iam.UploadSigningCertificateInput{CertificateBody: aws.String("harness-CertificateBody-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/iam api_op_UpdateOpenIDConnectProvider.go:1 aws_iam": {[]Arg{{"OpenIDConnectProviderArn", aws.String("harness-OpenIDConnectProviderArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := iam.NewFromConfig(cfg).UpdateOpenIDConnectProvider(ctx, &iam.UpdateOpenIDConnectProviderInput{OpenIDConnectProviderArn: aws.String("harness-OpenIDConnectProviderArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_AddLayerVersionPermission.go:1 aws_lambda": {[]Arg{{"Action", aws.String("harness-Action-v")}, {"LayerName", aws.String("harness-LayerName-v")}, {"Principal", aws.String("harness-Principal-v")}, {"StatementId", aws.String("harness-StatementId-v")}, {"VersionNumber", aws.Int64(1)}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).AddLayerVersionPermission(ctx, &lambda.AddLayerVersionPermissionInput{Action: aws.String("harness-Action-v"), LayerName: aws.String("harness-LayerName-v"), Principal: aws.String("harness-Principal-v"), StatementId: aws.String("harness-StatementId-v"), VersionNumber: aws.Int64(1)})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_AddPermission.go:1 aws_lambda": {[]Arg{{"Action", aws.String("harness-Action-v")}, {"FunctionName", aws.String("harness-FunctionName-v")}, {"Principal", aws.String("harness-Principal-v")}, {"StatementId", aws.String("harness-StatementId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).AddPermission(ctx, &lambda.AddPermissionInput{Action: aws.String("harness-Action-v"), FunctionName: aws.String("harness-FunctionName-v"), Principal: aws.String("harness-Principal-v"), StatementId: aws.String("harness-StatementId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_CheckpointDurableExecution.go:1 aws_lambda": {[]Arg{{"CheckpointToken", aws.String("harness-CheckpointToken-v")}, {"DurableExecutionArn", aws.String("harness-DurableExecutionArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).CheckpointDurableExecution(ctx, &lambda.CheckpointDurableExecutionInput{CheckpointToken: aws.String("harness-CheckpointToken-v"), DurableExecutionArn: aws.String("harness-DurableExecutionArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_CreateAlias.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}, {"FunctionVersion", aws.String("harness-FunctionVersion-v")}, {"Name", aws.String("harness-Name-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).CreateAlias(ctx, &lambda.CreateAliasInput{FunctionName: aws.String("harness-FunctionName-v"), FunctionVersion: aws.String("harness-FunctionVersion-v"), Name: aws.String("harness-Name-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_CreateCapacityProvider.go:1 aws_lambda": {[]Arg{{"CapacityProviderName", aws.String("harness-CapacityProviderName-v")}, {"PermissionsConfig", &lambdatypes.CapacityProviderPermissionsConfig{CapacityProviderOperatorRoleArn: aws.String("harness-CapacityProviderOperatorRoleArn-v")}}, {"VpcConfig", &lambdatypes.CapacityProviderVpcConfig{SecurityGroupIds: []string{"harness-SecurityGroupIds-v"}, SubnetIds: []string{"harness-SubnetIds-v"}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).CreateCapacityProvider(ctx, &lambda.CreateCapacityProviderInput{CapacityProviderName: aws.String("harness-CapacityProviderName-v"), PermissionsConfig: &lambdatypes.CapacityProviderPermissionsConfig{CapacityProviderOperatorRoleArn: aws.String("harness-CapacityProviderOperatorRoleArn-v")}, VpcConfig: &lambdatypes.CapacityProviderVpcConfig{SecurityGroupIds: []string{"harness-SecurityGroupIds-v"}, SubnetIds: []string{"harness-SubnetIds-v"}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_CreateCodeSigningConfig.go:1 aws_lambda": {[]Arg{{"AllowedPublishers", &lambdatypes.AllowedPublishers{SigningProfileVersionArns: []string{"harness-SigningProfileVersionArns-v"}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).CreateCodeSigningConfig(ctx, &lambda.CreateCodeSigningConfigInput{AllowedPublishers: &lambdatypes.AllowedPublishers{SigningProfileVersionArns: []string{"harness-SigningProfileVersionArns-v"}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_CreateEventSourceMapping.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).CreateEventSourceMapping(ctx, &lambda.CreateEventSourceMappingInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_CreateFunction.go:1 aws_lambda": {[]Arg{{"Code", &lambdatypes.FunctionCode{ImageUri: aws.String("harness-ImageUri-v")}}, {"FunctionName", aws.String("harness-FunctionName-v")}, {"Role", aws.String("harness-Role-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).CreateFunction(ctx, &lambda.CreateFunctionInput{Code: &lambdatypes.FunctionCode{ImageUri: aws.String("harness-ImageUri-v")}, FunctionName: aws.String("harness-FunctionName-v"), Role: aws.String("harness-Role-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_CreateFunctionUrlConfig.go:1 aws_lambda": {[]Arg{{"AuthType", lambdatypes.FunctionUrlAuthTypeNone}, {"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).CreateFunctionUrlConfig(ctx, &lambda.CreateFunctionUrlConfigInput{AuthType: lambdatypes.FunctionUrlAuthTypeNone, FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_DeleteAlias.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}, {"Name", aws.String("harness-Name-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).DeleteAlias(ctx, &lambda.DeleteAliasInput{FunctionName: aws.String("harness-FunctionName-v"), Name: aws.String("harness-Name-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_DeleteCapacityProvider.go:1 aws_lambda": {[]Arg{{"CapacityProviderName", aws.String("harness-CapacityProviderName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).DeleteCapacityProvider(ctx, &lambda.DeleteCapacityProviderInput{CapacityProviderName: aws.String("harness-CapacityProviderName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_DeleteCodeSigningConfig.go:1 aws_lambda": {[]Arg{{"CodeSigningConfigArn", aws.String("harness-CodeSigningConfigArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).DeleteCodeSigningConfig(ctx, &lambda.DeleteCodeSigningConfigInput{CodeSigningConfigArn: aws.String("harness-CodeSigningConfigArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_DeleteEventSourceMapping.go:1 aws_lambda": {[]Arg{{"UUID", aws.String("harness-UUID-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).DeleteEventSourceMapping(ctx, &lambda.DeleteEventSourceMappingInput{UUID: aws.String("harness-UUID-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_DeleteFunction.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).DeleteFunction(ctx, &lambda.DeleteFunctionInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_DeleteFunctionCodeSigningConfig.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).DeleteFunctionCodeSigningConfig(ctx, &lambda.DeleteFunctionCodeSigningConfigInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_DeleteFunctionConcurrency.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).DeleteFunctionConcurrency(ctx, &lambda.DeleteFunctionConcurrencyInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_DeleteFunctionEventInvokeConfig.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).DeleteFunctionEventInvokeConfig(ctx, &lambda.DeleteFunctionEventInvokeConfigInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_DeleteFunctionUrlConfig.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).DeleteFunctionUrlConfig(ctx, &lambda.DeleteFunctionUrlConfigInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_DeleteLayerVersion.go:1 aws_lambda": {[]Arg{{"LayerName", aws.String("harness-LayerName-v")}, {"VersionNumber", aws.Int64(1)}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).DeleteLayerVersion(ctx, &lambda.DeleteLayerVersionInput{LayerName: aws.String("harness-LayerName-v"), VersionNumber: aws.Int64(1)})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_DeleteProvisionedConcurrencyConfig.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}, {"Qualifier", aws.String("harness-Qualifier-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).DeleteProvisionedConcurrencyConfig(ctx, &lambda.DeleteProvisionedConcurrencyConfigInput{FunctionName: aws.String("harness-FunctionName-v"), Qualifier: aws.String("harness-Qualifier-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_DeleteResourcePolicy.go:1 aws_lambda": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).DeleteResourcePolicy(ctx, &lambda.DeleteResourcePolicyInput{ResourceArn: aws.String("harness-ResourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetAccountSettings.go:1 aws_lambda": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetAccountSettings(ctx, &lambda.GetAccountSettingsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetAlias.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}, {"Name", aws.String("harness-Name-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetAlias(ctx, &lambda.GetAliasInput{FunctionName: aws.String("harness-FunctionName-v"), Name: aws.String("harness-Name-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetCapacityProvider.go:1 aws_lambda": {[]Arg{{"CapacityProviderName", aws.String("harness-CapacityProviderName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetCapacityProvider(ctx, &lambda.GetCapacityProviderInput{CapacityProviderName: aws.String("harness-CapacityProviderName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetCodeSigningConfig.go:1 aws_lambda": {[]Arg{{"CodeSigningConfigArn", aws.String("harness-CodeSigningConfigArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetCodeSigningConfig(ctx, &lambda.GetCodeSigningConfigInput{CodeSigningConfigArn: aws.String("harness-CodeSigningConfigArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetDurableExecution.go:1 aws_lambda": {[]Arg{{"DurableExecutionArn", aws.String("harness-DurableExecutionArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetDurableExecution(ctx, &lambda.GetDurableExecutionInput{DurableExecutionArn: aws.String("harness-DurableExecutionArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetDurableExecutionHistory.go:1 aws_lambda": {[]Arg{{"DurableExecutionArn", aws.String("harness-DurableExecutionArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetDurableExecutionHistory(ctx, &lambda.GetDurableExecutionHistoryInput{DurableExecutionArn: aws.String("harness-DurableExecutionArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetDurableExecutionState.go:1 aws_lambda": {[]Arg{{"CheckpointToken", aws.String("harness-CheckpointToken-v")}, {"DurableExecutionArn", aws.String("harness-DurableExecutionArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetDurableExecutionState(ctx, &lambda.GetDurableExecutionStateInput{CheckpointToken: aws.String("harness-CheckpointToken-v"), DurableExecutionArn: aws.String("harness-DurableExecutionArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetEventSourceMapping.go:1 aws_lambda": {[]Arg{{"UUID", aws.String("harness-UUID-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetEventSourceMapping(ctx, &lambda.GetEventSourceMappingInput{UUID: aws.String("harness-UUID-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetFunction.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetFunction(ctx, &lambda.GetFunctionInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetFunctionCodeSigningConfig.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetFunctionCodeSigningConfig(ctx, &lambda.GetFunctionCodeSigningConfigInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetFunctionConcurrency.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetFunctionConcurrency(ctx, &lambda.GetFunctionConcurrencyInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetFunctionConfiguration.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetFunctionConfiguration(ctx, &lambda.GetFunctionConfigurationInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetFunctionEventInvokeConfig.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetFunctionEventInvokeConfig(ctx, &lambda.GetFunctionEventInvokeConfigInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetFunctionRecursionConfig.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetFunctionRecursionConfig(ctx, &lambda.GetFunctionRecursionConfigInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetFunctionScalingConfig.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}, {"Qualifier", aws.String("harness-Qualifier-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetFunctionScalingConfig(ctx, &lambda.GetFunctionScalingConfigInput{FunctionName: aws.String("harness-FunctionName-v"), Qualifier: aws.String("harness-Qualifier-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetFunctionUrlConfig.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetFunctionUrlConfig(ctx, &lambda.GetFunctionUrlConfigInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetLayerVersion.go:1 aws_lambda": {[]Arg{{"LayerName", aws.String("harness-LayerName-v")}, {"VersionNumber", aws.Int64(1)}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetLayerVersion(ctx, &lambda.GetLayerVersionInput{LayerName: aws.String("harness-LayerName-v"), VersionNumber: aws.Int64(1)})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetLayerVersionByArn.go:1 aws_lambda": {[]Arg{{"Arn", aws.String("harness-Arn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetLayerVersionByArn(ctx, &lambda.GetLayerVersionByArnInput{Arn: aws.String("harness-Arn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetLayerVersionPolicy.go:1 aws_lambda": {[]Arg{{"LayerName", aws.String("harness-LayerName-v")}, {"VersionNumber", aws.Int64(1)}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetLayerVersionPolicy(ctx, &lambda.GetLayerVersionPolicyInput{LayerName: aws.String("harness-LayerName-v"), VersionNumber: aws.Int64(1)})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetPolicy.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetPolicy(ctx, &lambda.GetPolicyInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetProvisionedConcurrencyConfig.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}, {"Qualifier", aws.String("harness-Qualifier-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetProvisionedConcurrencyConfig(ctx, &lambda.GetProvisionedConcurrencyConfigInput{FunctionName: aws.String("harness-FunctionName-v"), Qualifier: aws.String("harness-Qualifier-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetResourcePolicy.go:1 aws_lambda": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetResourcePolicy(ctx, &lambda.GetResourcePolicyInput{ResourceArn: aws.String("harness-ResourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_GetRuntimeManagementConfig.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).GetRuntimeManagementConfig(ctx, &lambda.GetRuntimeManagementConfigInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_Invoke.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).Invoke(ctx, &lambda.InvokeInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_InvokeAsync.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}, {"InvokeArgs", strings.NewReader("harness-InvokeArgs-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).InvokeAsync(ctx, &lambda.InvokeAsyncInput{FunctionName: aws.String("harness-FunctionName-v"), InvokeArgs: strings.NewReader("harness-InvokeArgs-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_InvokeWithResponseStream.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).InvokeWithResponseStream(ctx, &lambda.InvokeWithResponseStreamInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_ListAliases.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).ListAliases(ctx, &lambda.ListAliasesInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_ListCapacityProviders.go:1 aws_lambda": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).ListCapacityProviders(ctx, &lambda.ListCapacityProvidersInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_ListCodeSigningConfigs.go:1 aws_lambda": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).ListCodeSigningConfigs(ctx, &lambda.ListCodeSigningConfigsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_ListDurableExecutionsByFunction.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).ListDurableExecutionsByFunction(ctx, &lambda.ListDurableExecutionsByFunctionInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_ListEventSourceMappings.go:1 aws_lambda": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).ListEventSourceMappings(ctx, &lambda.ListEventSourceMappingsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_ListFunctionEventInvokeConfigs.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).ListFunctionEventInvokeConfigs(ctx, &lambda.ListFunctionEventInvokeConfigsInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_ListFunctionUrlConfigs.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).ListFunctionUrlConfigs(ctx, &lambda.ListFunctionUrlConfigsInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_ListFunctionVersionsByCapacityProvider.go:1 aws_lambda": {[]Arg{{"CapacityProviderName", aws.String("harness-CapacityProviderName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).ListFunctionVersionsByCapacityProvider(ctx, &lambda.ListFunctionVersionsByCapacityProviderInput{CapacityProviderName: aws.String("harness-CapacityProviderName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_ListFunctions.go:1 aws_lambda": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).ListFunctions(ctx, &lambda.ListFunctionsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_ListFunctionsByCodeSigningConfig.go:1 aws_lambda": {[]Arg{{"CodeSigningConfigArn", aws.String("harness-CodeSigningConfigArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).ListFunctionsByCodeSigningConfig(ctx, &lambda.ListFunctionsByCodeSigningConfigInput{CodeSigningConfigArn: aws.String("harness-CodeSigningConfigArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_ListLayerVersions.go:1 aws_lambda": {[]Arg{{"LayerName", aws.String("harness-LayerName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).ListLayerVersions(ctx, &lambda.ListLayerVersionsInput{LayerName: aws.String("harness-LayerName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_ListLayers.go:1 aws_lambda": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).ListLayers(ctx, &lambda.ListLayersInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_ListProvisionedConcurrencyConfigs.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).ListProvisionedConcurrencyConfigs(ctx, &lambda.ListProvisionedConcurrencyConfigsInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_ListTags.go:1 aws_lambda": {[]Arg{{"Resource", aws.String("harness-Resource-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).ListTags(ctx, &lambda.ListTagsInput{Resource: aws.String("harness-Resource-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_ListVersionsByFunction.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).ListVersionsByFunction(ctx, &lambda.ListVersionsByFunctionInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_PublishLayerVersion.go:1 aws_lambda": {[]Arg{{"Content", &lambdatypes.LayerVersionContentInput{S3Bucket: aws.String("harness-S3Bucket-v")}}, {"LayerName", aws.String("harness-LayerName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).PublishLayerVersion(ctx, &lambda.PublishLayerVersionInput{Content: &lambdatypes.LayerVersionContentInput{S3Bucket: aws.String("harness-S3Bucket-v")}, LayerName: aws.String("harness-LayerName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_PublishVersion.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).PublishVersion(ctx, &lambda.PublishVersionInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_PutFunctionCodeSigningConfig.go:1 aws_lambda": {[]Arg{{"CodeSigningConfigArn", aws.String("harness-CodeSigningConfigArn-v")}, {"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).PutFunctionCodeSigningConfig(ctx, &lambda.PutFunctionCodeSigningConfigInput{CodeSigningConfigArn: aws.String("harness-CodeSigningConfigArn-v"), FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_PutFunctionConcurrency.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}, {"ReservedConcurrentExecutions", aws.Int32(1)}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).PutFunctionConcurrency(ctx, &lambda.PutFunctionConcurrencyInput{FunctionName: aws.String("harness-FunctionName-v"), ReservedConcurrentExecutions: aws.Int32(1)})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_PutFunctionEventInvokeConfig.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).PutFunctionEventInvokeConfig(ctx, &lambda.PutFunctionEventInvokeConfigInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_PutFunctionRecursionConfig.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}, {"RecursiveLoop", lambdatypes.RecursiveLoopAllow}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).PutFunctionRecursionConfig(ctx, &lambda.PutFunctionRecursionConfigInput{FunctionName: aws.String("harness-FunctionName-v"), RecursiveLoop: lambdatypes.RecursiveLoopAllow})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_PutFunctionScalingConfig.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}, {"Qualifier", aws.String("harness-Qualifier-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).PutFunctionScalingConfig(ctx, &lambda.PutFunctionScalingConfigInput{FunctionName: aws.String("harness-FunctionName-v"), Qualifier: aws.String("harness-Qualifier-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_PutProvisionedConcurrencyConfig.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}, {"ProvisionedConcurrentExecutions", aws.Int32(1)}, {"Qualifier", aws.String("harness-Qualifier-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).PutProvisionedConcurrencyConfig(ctx, &lambda.PutProvisionedConcurrencyConfigInput{FunctionName: aws.String("harness-FunctionName-v"), ProvisionedConcurrentExecutions: aws.Int32(1), Qualifier: aws.String("harness-Qualifier-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_PutResourcePolicy.go:1 aws_lambda": {[]Arg{{"Policy", aws.String("harness-Policy-v")}, {"ResourceArn", aws.String("harness-ResourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).PutResourcePolicy(ctx, &lambda.PutResourcePolicyInput{Policy: aws.String("harness-Policy-v"), ResourceArn: aws.String("harness-ResourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_PutRuntimeManagementConfig.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}, {"UpdateRuntimeOn", lambdatypes.UpdateRuntimeOnAuto}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).PutRuntimeManagementConfig(ctx, &lambda.PutRuntimeManagementConfigInput{FunctionName: aws.String("harness-FunctionName-v"), UpdateRuntimeOn: lambdatypes.UpdateRuntimeOnAuto})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_RemoveLayerVersionPermission.go:1 aws_lambda": {[]Arg{{"LayerName", aws.String("harness-LayerName-v")}, {"StatementId", aws.String("harness-StatementId-v")}, {"VersionNumber", aws.Int64(1)}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).RemoveLayerVersionPermission(ctx, &lambda.RemoveLayerVersionPermissionInput{LayerName: aws.String("harness-LayerName-v"), StatementId: aws.String("harness-StatementId-v"), VersionNumber: aws.Int64(1)})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_RemovePermission.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}, {"StatementId", aws.String("harness-StatementId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).RemovePermission(ctx, &lambda.RemovePermissionInput{FunctionName: aws.String("harness-FunctionName-v"), StatementId: aws.String("harness-StatementId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_SendDurableExecutionCallbackFailure.go:1 aws_lambda": {[]Arg{{"CallbackId", aws.String("harness-CallbackId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).SendDurableExecutionCallbackFailure(ctx, &lambda.SendDurableExecutionCallbackFailureInput{CallbackId: aws.String("harness-CallbackId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_SendDurableExecutionCallbackHeartbeat.go:1 aws_lambda": {[]Arg{{"CallbackId", aws.String("harness-CallbackId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).SendDurableExecutionCallbackHeartbeat(ctx, &lambda.SendDurableExecutionCallbackHeartbeatInput{CallbackId: aws.String("harness-CallbackId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_SendDurableExecutionCallbackSuccess.go:1 aws_lambda": {[]Arg{{"CallbackId", aws.String("harness-CallbackId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).SendDurableExecutionCallbackSuccess(ctx, &lambda.SendDurableExecutionCallbackSuccessInput{CallbackId: aws.String("harness-CallbackId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_StopDurableExecution.go:1 aws_lambda": {[]Arg{{"DurableExecutionArn", aws.String("harness-DurableExecutionArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).StopDurableExecution(ctx, &lambda.StopDurableExecutionInput{DurableExecutionArn: aws.String("harness-DurableExecutionArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_TagResource.go:1 aws_lambda": {[]Arg{{"Resource", aws.String("harness-Resource-v")}, {"Tags", map[string]string{"harness-Tags-v": "harness-Tags-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).TagResource(ctx, &lambda.TagResourceInput{Resource: aws.String("harness-Resource-v"), Tags: map[string]string{"harness-Tags-v": "harness-Tags-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_UntagResource.go:1 aws_lambda": {[]Arg{{"Resource", aws.String("harness-Resource-v")}, {"TagKeys", []string{"harness-TagKeys-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).UntagResource(ctx, &lambda.UntagResourceInput{Resource: aws.String("harness-Resource-v"), TagKeys: []string{"harness-TagKeys-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_UpdateAlias.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}, {"Name", aws.String("harness-Name-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).UpdateAlias(ctx, &lambda.UpdateAliasInput{FunctionName: aws.String("harness-FunctionName-v"), Name: aws.String("harness-Name-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_UpdateCapacityProvider.go:1 aws_lambda": {[]Arg{{"CapacityProviderName", aws.String("harness-CapacityProviderName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).UpdateCapacityProvider(ctx, &lambda.UpdateCapacityProviderInput{CapacityProviderName: aws.String("harness-CapacityProviderName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_UpdateCodeSigningConfig.go:1 aws_lambda": {[]Arg{{"CodeSigningConfigArn", aws.String("harness-CodeSigningConfigArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).UpdateCodeSigningConfig(ctx, &lambda.UpdateCodeSigningConfigInput{CodeSigningConfigArn: aws.String("harness-CodeSigningConfigArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_UpdateEventSourceMapping.go:1 aws_lambda": {[]Arg{{"UUID", aws.String("harness-UUID-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).UpdateEventSourceMapping(ctx, &lambda.UpdateEventSourceMappingInput{UUID: aws.String("harness-UUID-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_UpdateFunctionCode.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).UpdateFunctionCode(ctx, &lambda.UpdateFunctionCodeInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_UpdateFunctionConfiguration.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).UpdateFunctionConfiguration(ctx, &lambda.UpdateFunctionConfigurationInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_UpdateFunctionEventInvokeConfig.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).UpdateFunctionEventInvokeConfig(ctx, &lambda.UpdateFunctionEventInvokeConfigInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_UpdateFunctionUrlConfig.go:1 aws_lambda": {[]Arg{{"FunctionName", aws.String("harness-FunctionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).UpdateFunctionUrlConfig(ctx, &lambda.UpdateFunctionUrlConfigInput{FunctionName: aws.String("harness-FunctionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_DeleteDurableExecution.go:1 aws_lambda": {[]Arg{{"DurableExecutionArn", aws.String("harness-DurableExecutionArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).DeleteDurableExecution(ctx, &lambda.DeleteDurableExecutionInput{DurableExecutionArn: aws.String("harness-DurableExecutionArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_PauseDurableExecution.go:1 aws_lambda": {[]Arg{{"DurableExecutionArn", aws.String("harness-DurableExecutionArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).PauseDurableExecution(ctx, &lambda.PauseDurableExecutionInput{DurableExecutionArn: aws.String("harness-DurableExecutionArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/lambda api_op_ResumeDurableExecution.go:1 aws_lambda": {[]Arg{{"DurableExecutionArn", aws.String("harness-DurableExecutionArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := lambda.NewFromConfig(cfg).ResumeDurableExecution(ctx, &lambda.ResumeDurableExecutionInput{DurableExecutionArn: aws.String("harness-DurableExecutionArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_AssociateFaces.go:1 aws_rekognition": {[]Arg{{"CollectionId", aws.String("harness-CollectionId-v")}, {"FaceIds", []string{"harness-FaceIds-v"}}, {"UserId", aws.String("harness-UserId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).AssociateFaces(ctx, &rekognition.AssociateFacesInput{CollectionId: aws.String("harness-CollectionId-v"), FaceIds: []string{"harness-FaceIds-v"}, UserId: aws.String("harness-UserId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_CompareFaces.go:1 aws_rekognition": {[]Arg{{"SourceImage", &rekognitiontypes.Image{Bytes: []byte("harness")}}, {"TargetImage", &rekognitiontypes.Image{Bytes: []byte("harness")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).CompareFaces(ctx, &rekognition.CompareFacesInput{SourceImage: &rekognitiontypes.Image{Bytes: []byte("harness")}, TargetImage: &rekognitiontypes.Image{Bytes: []byte("harness")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_CopyProjectVersion.go:1 aws_rekognition": {[]Arg{{"DestinationProjectArn", aws.String("harness-DestinationProjectArn-v")}, {"OutputConfig", &rekognitiontypes.OutputConfig{S3Bucket: aws.String("harness-S3Bucket-v")}}, {"SourceProjectArn", aws.String("harness-SourceProjectArn-v")}, {"SourceProjectVersionArn", aws.String("harness-SourceProjectVersionArn-v")}, {"VersionName", aws.String("harness-VersionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).CopyProjectVersion(ctx, &rekognition.CopyProjectVersionInput{DestinationProjectArn: aws.String("harness-DestinationProjectArn-v"), OutputConfig: &rekognitiontypes.OutputConfig{S3Bucket: aws.String("harness-S3Bucket-v")}, SourceProjectArn: aws.String("harness-SourceProjectArn-v"), SourceProjectVersionArn: aws.String("harness-SourceProjectVersionArn-v"), VersionName: aws.String("harness-VersionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_CreateCollection.go:1 aws_rekognition": {[]Arg{{"CollectionId", aws.String("harness-CollectionId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).CreateCollection(ctx, &rekognition.CreateCollectionInput{CollectionId: aws.String("harness-CollectionId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_CreateDataset.go:1 aws_rekognition": {[]Arg{{"DatasetType", rekognitiontypes.DatasetTypeTrain}, {"ProjectArn", aws.String("harness-ProjectArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).CreateDataset(ctx, &rekognition.CreateDatasetInput{DatasetType: rekognitiontypes.DatasetTypeTrain, ProjectArn: aws.String("harness-ProjectArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_CreateFaceLivenessSession.go:1 aws_rekognition": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).CreateFaceLivenessSession(ctx, &rekognition.CreateFaceLivenessSessionInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_CreateProject.go:1 aws_rekognition": {[]Arg{{"ProjectName", aws.String("harness-ProjectName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).CreateProject(ctx, &rekognition.CreateProjectInput{ProjectName: aws.String("harness-ProjectName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_CreateProjectVersion.go:1 aws_rekognition": {[]Arg{{"OutputConfig", &rekognitiontypes.OutputConfig{S3Bucket: aws.String("harness-S3Bucket-v")}}, {"ProjectArn", aws.String("harness-ProjectArn-v")}, {"VersionName", aws.String("harness-VersionName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).CreateProjectVersion(ctx, &rekognition.CreateProjectVersionInput{OutputConfig: &rekognitiontypes.OutputConfig{S3Bucket: aws.String("harness-S3Bucket-v")}, ProjectArn: aws.String("harness-ProjectArn-v"), VersionName: aws.String("harness-VersionName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_CreateStreamProcessor.go:1 aws_rekognition": {[]Arg{{"Input", &rekognitiontypes.StreamProcessorInput{KinesisVideoStream: &rekognitiontypes.KinesisVideoStream{Arn: aws.String("harness-Arn-v")}}}, {"Name", aws.String("harness-Name-v")}, {"Output", &rekognitiontypes.StreamProcessorOutput{KinesisDataStream: &rekognitiontypes.KinesisDataStream{Arn: aws.String("harness-Arn-v")}}}, {"RoleArn", aws.String("harness-RoleArn-v")}, {"Settings", &rekognitiontypes.StreamProcessorSettings{ConnectedHome: &rekognitiontypes.ConnectedHomeSettings{Labels: []string{"harness-Labels-v"}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).CreateStreamProcessor(ctx, &rekognition.CreateStreamProcessorInput{Input: &rekognitiontypes.StreamProcessorInput{KinesisVideoStream: &rekognitiontypes.KinesisVideoStream{Arn: aws.String("harness-Arn-v")}}, Name: aws.String("harness-Name-v"), Output: &rekognitiontypes.StreamProcessorOutput{KinesisDataStream: &rekognitiontypes.KinesisDataStream{Arn: aws.String("harness-Arn-v")}}, RoleArn: aws.String("harness-RoleArn-v"), Settings: &rekognitiontypes.StreamProcessorSettings{ConnectedHome: &rekognitiontypes.ConnectedHomeSettings{Labels: []string{"harness-Labels-v"}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_CreateUser.go:1 aws_rekognition": {[]Arg{{"CollectionId", aws.String("harness-CollectionId-v")}, {"UserId", aws.String("harness-UserId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).CreateUser(ctx, &rekognition.CreateUserInput{CollectionId: aws.String("harness-CollectionId-v"), UserId: aws.String("harness-UserId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_DeleteCollection.go:1 aws_rekognition": {[]Arg{{"CollectionId", aws.String("harness-CollectionId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).DeleteCollection(ctx, &rekognition.DeleteCollectionInput{CollectionId: aws.String("harness-CollectionId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_DeleteDataset.go:1 aws_rekognition": {[]Arg{{"DatasetArn", aws.String("harness-DatasetArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).DeleteDataset(ctx, &rekognition.DeleteDatasetInput{DatasetArn: aws.String("harness-DatasetArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_DeleteFaces.go:1 aws_rekognition": {[]Arg{{"CollectionId", aws.String("harness-CollectionId-v")}, {"FaceIds", []string{"harness-FaceIds-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).DeleteFaces(ctx, &rekognition.DeleteFacesInput{CollectionId: aws.String("harness-CollectionId-v"), FaceIds: []string{"harness-FaceIds-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_DeleteProject.go:1 aws_rekognition": {[]Arg{{"ProjectArn", aws.String("harness-ProjectArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).DeleteProject(ctx, &rekognition.DeleteProjectInput{ProjectArn: aws.String("harness-ProjectArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_DeleteProjectPolicy.go:1 aws_rekognition": {[]Arg{{"PolicyName", aws.String("harness-PolicyName-v")}, {"ProjectArn", aws.String("harness-ProjectArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).DeleteProjectPolicy(ctx, &rekognition.DeleteProjectPolicyInput{PolicyName: aws.String("harness-PolicyName-v"), ProjectArn: aws.String("harness-ProjectArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_DeleteProjectVersion.go:1 aws_rekognition": {[]Arg{{"ProjectVersionArn", aws.String("harness-ProjectVersionArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).DeleteProjectVersion(ctx, &rekognition.DeleteProjectVersionInput{ProjectVersionArn: aws.String("harness-ProjectVersionArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_DeleteStreamProcessor.go:1 aws_rekognition": {[]Arg{{"Name", aws.String("harness-Name-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).DeleteStreamProcessor(ctx, &rekognition.DeleteStreamProcessorInput{Name: aws.String("harness-Name-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_DeleteUser.go:1 aws_rekognition": {[]Arg{{"CollectionId", aws.String("harness-CollectionId-v")}, {"UserId", aws.String("harness-UserId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).DeleteUser(ctx, &rekognition.DeleteUserInput{CollectionId: aws.String("harness-CollectionId-v"), UserId: aws.String("harness-UserId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_DescribeCollection.go:1 aws_rekognition": {[]Arg{{"CollectionId", aws.String("harness-CollectionId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).DescribeCollection(ctx, &rekognition.DescribeCollectionInput{CollectionId: aws.String("harness-CollectionId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_DescribeDataset.go:1 aws_rekognition": {[]Arg{{"DatasetArn", aws.String("harness-DatasetArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).DescribeDataset(ctx, &rekognition.DescribeDatasetInput{DatasetArn: aws.String("harness-DatasetArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_DescribeProjectVersions.go:1 aws_rekognition": {[]Arg{{"ProjectArn", aws.String("harness-ProjectArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).DescribeProjectVersions(ctx, &rekognition.DescribeProjectVersionsInput{ProjectArn: aws.String("harness-ProjectArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_DescribeProjects.go:1 aws_rekognition": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).DescribeProjects(ctx, &rekognition.DescribeProjectsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_DescribeStreamProcessor.go:1 aws_rekognition": {[]Arg{{"Name", aws.String("harness-Name-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).DescribeStreamProcessor(ctx, &rekognition.DescribeStreamProcessorInput{Name: aws.String("harness-Name-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_DetectCustomLabels.go:1 aws_rekognition": {[]Arg{{"Image", &rekognitiontypes.Image{Bytes: []byte("harness")}}, {"ProjectVersionArn", aws.String("harness-ProjectVersionArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).DetectCustomLabels(ctx, &rekognition.DetectCustomLabelsInput{Image: &rekognitiontypes.Image{Bytes: []byte("harness")}, ProjectVersionArn: aws.String("harness-ProjectVersionArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_DetectFaces.go:1 aws_rekognition": {[]Arg{{"Image", &rekognitiontypes.Image{Bytes: []byte("harness")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).DetectFaces(ctx, &rekognition.DetectFacesInput{Image: &rekognitiontypes.Image{Bytes: []byte("harness")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_DetectLabels.go:1 aws_rekognition": {[]Arg{{"Image", &rekognitiontypes.Image{Bytes: []byte("harness")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).DetectLabels(ctx, &rekognition.DetectLabelsInput{Image: &rekognitiontypes.Image{Bytes: []byte("harness")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_DetectModerationLabels.go:1 aws_rekognition": {[]Arg{{"Image", &rekognitiontypes.Image{Bytes: []byte("harness")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).DetectModerationLabels(ctx, &rekognition.DetectModerationLabelsInput{Image: &rekognitiontypes.Image{Bytes: []byte("harness")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_DetectProtectiveEquipment.go:1 aws_rekognition": {[]Arg{{"Image", &rekognitiontypes.Image{Bytes: []byte("harness")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).DetectProtectiveEquipment(ctx, &rekognition.DetectProtectiveEquipmentInput{Image: &rekognitiontypes.Image{Bytes: []byte("harness")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_DetectText.go:1 aws_rekognition": {[]Arg{{"Image", &rekognitiontypes.Image{Bytes: []byte("harness")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).DetectText(ctx, &rekognition.DetectTextInput{Image: &rekognitiontypes.Image{Bytes: []byte("harness")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_DisassociateFaces.go:1 aws_rekognition": {[]Arg{{"CollectionId", aws.String("harness-CollectionId-v")}, {"FaceIds", []string{"harness-FaceIds-v"}}, {"UserId", aws.String("harness-UserId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).DisassociateFaces(ctx, &rekognition.DisassociateFacesInput{CollectionId: aws.String("harness-CollectionId-v"), FaceIds: []string{"harness-FaceIds-v"}, UserId: aws.String("harness-UserId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_DistributeDatasetEntries.go:1 aws_rekognition": {[]Arg{{"Datasets", []rekognitiontypes.DistributeDataset{rekognitiontypes.DistributeDataset{Arn: aws.String("harness-Arn-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).DistributeDatasetEntries(ctx, &rekognition.DistributeDatasetEntriesInput{Datasets: []rekognitiontypes.DistributeDataset{rekognitiontypes.DistributeDataset{Arn: aws.String("harness-Arn-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_GetCelebrityInfo.go:1 aws_rekognition": {[]Arg{{"Id", aws.String("harness-Id-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).GetCelebrityInfo(ctx, &rekognition.GetCelebrityInfoInput{Id: aws.String("harness-Id-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_GetCelebrityRecognition.go:1 aws_rekognition": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).GetCelebrityRecognition(ctx, &rekognition.GetCelebrityRecognitionInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_GetContentModeration.go:1 aws_rekognition": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).GetContentModeration(ctx, &rekognition.GetContentModerationInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_GetFaceDetection.go:1 aws_rekognition": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).GetFaceDetection(ctx, &rekognition.GetFaceDetectionInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_GetFaceLivenessSessionResults.go:1 aws_rekognition": {[]Arg{{"SessionId", aws.String("harness-SessionId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).GetFaceLivenessSessionResults(ctx, &rekognition.GetFaceLivenessSessionResultsInput{SessionId: aws.String("harness-SessionId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_GetFaceSearch.go:1 aws_rekognition": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).GetFaceSearch(ctx, &rekognition.GetFaceSearchInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_GetLabelDetection.go:1 aws_rekognition": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).GetLabelDetection(ctx, &rekognition.GetLabelDetectionInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_GetMediaAnalysisJob.go:1 aws_rekognition": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).GetMediaAnalysisJob(ctx, &rekognition.GetMediaAnalysisJobInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_GetPersonTracking.go:1 aws_rekognition": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).GetPersonTracking(ctx, &rekognition.GetPersonTrackingInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_GetSegmentDetection.go:1 aws_rekognition": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).GetSegmentDetection(ctx, &rekognition.GetSegmentDetectionInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_GetTextDetection.go:1 aws_rekognition": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).GetTextDetection(ctx, &rekognition.GetTextDetectionInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_IndexFaces.go:1 aws_rekognition": {[]Arg{{"CollectionId", aws.String("harness-CollectionId-v")}, {"Image", &rekognitiontypes.Image{Bytes: []byte("harness")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).IndexFaces(ctx, &rekognition.IndexFacesInput{CollectionId: aws.String("harness-CollectionId-v"), Image: &rekognitiontypes.Image{Bytes: []byte("harness")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_ListCollections.go:1 aws_rekognition": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).ListCollections(ctx, &rekognition.ListCollectionsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_ListDatasetEntries.go:1 aws_rekognition": {[]Arg{{"DatasetArn", aws.String("harness-DatasetArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).ListDatasetEntries(ctx, &rekognition.ListDatasetEntriesInput{DatasetArn: aws.String("harness-DatasetArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_ListDatasetLabels.go:1 aws_rekognition": {[]Arg{{"DatasetArn", aws.String("harness-DatasetArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).ListDatasetLabels(ctx, &rekognition.ListDatasetLabelsInput{DatasetArn: aws.String("harness-DatasetArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_ListFaces.go:1 aws_rekognition": {[]Arg{{"CollectionId", aws.String("harness-CollectionId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).ListFaces(ctx, &rekognition.ListFacesInput{CollectionId: aws.String("harness-CollectionId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_ListMediaAnalysisJobs.go:1 aws_rekognition": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).ListMediaAnalysisJobs(ctx, &rekognition.ListMediaAnalysisJobsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_ListProjectPolicies.go:1 aws_rekognition": {[]Arg{{"ProjectArn", aws.String("harness-ProjectArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).ListProjectPolicies(ctx, &rekognition.ListProjectPoliciesInput{ProjectArn: aws.String("harness-ProjectArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_ListStreamProcessors.go:1 aws_rekognition": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).ListStreamProcessors(ctx, &rekognition.ListStreamProcessorsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_ListTagsForResource.go:1 aws_rekognition": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).ListTagsForResource(ctx, &rekognition.ListTagsForResourceInput{ResourceArn: aws.String("harness-ResourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_ListUsers.go:1 aws_rekognition": {[]Arg{{"CollectionId", aws.String("harness-CollectionId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).ListUsers(ctx, &rekognition.ListUsersInput{CollectionId: aws.String("harness-CollectionId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_PutProjectPolicy.go:1 aws_rekognition": {[]Arg{{"PolicyDocument", aws.String("harness-PolicyDocument-v")}, {"PolicyName", aws.String("harness-PolicyName-v")}, {"ProjectArn", aws.String("harness-ProjectArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).PutProjectPolicy(ctx, &rekognition.PutProjectPolicyInput{PolicyDocument: aws.String("harness-PolicyDocument-v"), PolicyName: aws.String("harness-PolicyName-v"), ProjectArn: aws.String("harness-ProjectArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_RecognizeCelebrities.go:1 aws_rekognition": {[]Arg{{"Image", &rekognitiontypes.Image{Bytes: []byte("harness")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).RecognizeCelebrities(ctx, &rekognition.RecognizeCelebritiesInput{Image: &rekognitiontypes.Image{Bytes: []byte("harness")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_SearchFaces.go:1 aws_rekognition": {[]Arg{{"CollectionId", aws.String("harness-CollectionId-v")}, {"FaceId", aws.String("harness-FaceId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).SearchFaces(ctx, &rekognition.SearchFacesInput{CollectionId: aws.String("harness-CollectionId-v"), FaceId: aws.String("harness-FaceId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_SearchFacesByImage.go:1 aws_rekognition": {[]Arg{{"CollectionId", aws.String("harness-CollectionId-v")}, {"Image", &rekognitiontypes.Image{Bytes: []byte("harness")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).SearchFacesByImage(ctx, &rekognition.SearchFacesByImageInput{CollectionId: aws.String("harness-CollectionId-v"), Image: &rekognitiontypes.Image{Bytes: []byte("harness")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_SearchUsers.go:1 aws_rekognition": {[]Arg{{"CollectionId", aws.String("harness-CollectionId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).SearchUsers(ctx, &rekognition.SearchUsersInput{CollectionId: aws.String("harness-CollectionId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_SearchUsersByImage.go:1 aws_rekognition": {[]Arg{{"CollectionId", aws.String("harness-CollectionId-v")}, {"Image", &rekognitiontypes.Image{Bytes: []byte("harness")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).SearchUsersByImage(ctx, &rekognition.SearchUsersByImageInput{CollectionId: aws.String("harness-CollectionId-v"), Image: &rekognitiontypes.Image{Bytes: []byte("harness")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_StartCelebrityRecognition.go:1 aws_rekognition": {[]Arg{{"Video", &rekognitiontypes.Video{S3Object: &rekognitiontypes.S3Object{Bucket: aws.String("example-bucket")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).StartCelebrityRecognition(ctx, &rekognition.StartCelebrityRecognitionInput{Video: &rekognitiontypes.Video{S3Object: &rekognitiontypes.S3Object{Bucket: aws.String("example-bucket")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_StartContentModeration.go:1 aws_rekognition": {[]Arg{{"Video", &rekognitiontypes.Video{S3Object: &rekognitiontypes.S3Object{Bucket: aws.String("example-bucket")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).StartContentModeration(ctx, &rekognition.StartContentModerationInput{Video: &rekognitiontypes.Video{S3Object: &rekognitiontypes.S3Object{Bucket: aws.String("example-bucket")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_StartFaceDetection.go:1 aws_rekognition": {[]Arg{{"Video", &rekognitiontypes.Video{S3Object: &rekognitiontypes.S3Object{Bucket: aws.String("example-bucket")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).StartFaceDetection(ctx, &rekognition.StartFaceDetectionInput{Video: &rekognitiontypes.Video{S3Object: &rekognitiontypes.S3Object{Bucket: aws.String("example-bucket")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_StartFaceSearch.go:1 aws_rekognition": {[]Arg{{"CollectionId", aws.String("harness-CollectionId-v")}, {"Video", &rekognitiontypes.Video{S3Object: &rekognitiontypes.S3Object{Bucket: aws.String("example-bucket")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).StartFaceSearch(ctx, &rekognition.StartFaceSearchInput{CollectionId: aws.String("harness-CollectionId-v"), Video: &rekognitiontypes.Video{S3Object: &rekognitiontypes.S3Object{Bucket: aws.String("example-bucket")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_StartLabelDetection.go:1 aws_rekognition": {[]Arg{{"Video", &rekognitiontypes.Video{S3Object: &rekognitiontypes.S3Object{Bucket: aws.String("example-bucket")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).StartLabelDetection(ctx, &rekognition.StartLabelDetectionInput{Video: &rekognitiontypes.Video{S3Object: &rekognitiontypes.S3Object{Bucket: aws.String("example-bucket")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_StartMediaAnalysisJob.go:1 aws_rekognition": {[]Arg{{"Input", &rekognitiontypes.MediaAnalysisInput{S3Object: &rekognitiontypes.S3Object{Bucket: aws.String("example-bucket")}}}, {"OperationsConfig", &rekognitiontypes.MediaAnalysisOperationsConfig{DetectModerationLabels: &rekognitiontypes.MediaAnalysisDetectModerationLabelsConfig{MinConfidence: aws.Float32(1)}}}, {"OutputConfig", &rekognitiontypes.MediaAnalysisOutputConfig{S3Bucket: aws.String("harness-S3Bucket-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).StartMediaAnalysisJob(ctx, &rekognition.StartMediaAnalysisJobInput{Input: &rekognitiontypes.MediaAnalysisInput{S3Object: &rekognitiontypes.S3Object{Bucket: aws.String("example-bucket")}}, OperationsConfig: &rekognitiontypes.MediaAnalysisOperationsConfig{DetectModerationLabels: &rekognitiontypes.MediaAnalysisDetectModerationLabelsConfig{MinConfidence: aws.Float32(1)}}, OutputConfig: &rekognitiontypes.MediaAnalysisOutputConfig{S3Bucket: aws.String("harness-S3Bucket-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_StartPersonTracking.go:1 aws_rekognition": {[]Arg{{"Video", &rekognitiontypes.Video{S3Object: &rekognitiontypes.S3Object{Bucket: aws.String("example-bucket")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).StartPersonTracking(ctx, &rekognition.StartPersonTrackingInput{Video: &rekognitiontypes.Video{S3Object: &rekognitiontypes.S3Object{Bucket: aws.String("example-bucket")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_StartProjectVersion.go:1 aws_rekognition": {[]Arg{{"MinInferenceUnits", aws.Int32(1)}, {"ProjectVersionArn", aws.String("harness-ProjectVersionArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).StartProjectVersion(ctx, &rekognition.StartProjectVersionInput{MinInferenceUnits: aws.Int32(1), ProjectVersionArn: aws.String("harness-ProjectVersionArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_StartSegmentDetection.go:1 aws_rekognition": {[]Arg{{"SegmentTypes", []rekognitiontypes.SegmentType{rekognitiontypes.SegmentTypeTechnicalCue}}, {"Video", &rekognitiontypes.Video{S3Object: &rekognitiontypes.S3Object{Bucket: aws.String("example-bucket")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).StartSegmentDetection(ctx, &rekognition.StartSegmentDetectionInput{SegmentTypes: []rekognitiontypes.SegmentType{rekognitiontypes.SegmentTypeTechnicalCue}, Video: &rekognitiontypes.Video{S3Object: &rekognitiontypes.S3Object{Bucket: aws.String("example-bucket")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_StartStreamProcessor.go:1 aws_rekognition": {[]Arg{{"Name", aws.String("harness-Name-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).StartStreamProcessor(ctx, &rekognition.StartStreamProcessorInput{Name: aws.String("harness-Name-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_StartTextDetection.go:1 aws_rekognition": {[]Arg{{"Video", &rekognitiontypes.Video{S3Object: &rekognitiontypes.S3Object{Bucket: aws.String("example-bucket")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).StartTextDetection(ctx, &rekognition.StartTextDetectionInput{Video: &rekognitiontypes.Video{S3Object: &rekognitiontypes.S3Object{Bucket: aws.String("example-bucket")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_StopProjectVersion.go:1 aws_rekognition": {[]Arg{{"ProjectVersionArn", aws.String("harness-ProjectVersionArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).StopProjectVersion(ctx, &rekognition.StopProjectVersionInput{ProjectVersionArn: aws.String("harness-ProjectVersionArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_StopStreamProcessor.go:1 aws_rekognition": {[]Arg{{"Name", aws.String("harness-Name-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).StopStreamProcessor(ctx, &rekognition.StopStreamProcessorInput{Name: aws.String("harness-Name-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_TagResource.go:1 aws_rekognition": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}, {"Tags", map[string]string{"harness-Tags-v": "harness-Tags-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).TagResource(ctx, &rekognition.TagResourceInput{ResourceArn: aws.String("harness-ResourceArn-v"), Tags: map[string]string{"harness-Tags-v": "harness-Tags-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_UntagResource.go:1 aws_rekognition": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}, {"TagKeys", []string{"harness-TagKeys-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).UntagResource(ctx, &rekognition.UntagResourceInput{ResourceArn: aws.String("harness-ResourceArn-v"), TagKeys: []string{"harness-TagKeys-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_UpdateDatasetEntries.go:1 aws_rekognition": {[]Arg{{"Changes", &rekognitiontypes.DatasetChanges{GroundTruth: []byte("harness")}}, {"DatasetArn", aws.String("harness-DatasetArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).UpdateDatasetEntries(ctx, &rekognition.UpdateDatasetEntriesInput{Changes: &rekognitiontypes.DatasetChanges{GroundTruth: []byte("harness")}, DatasetArn: aws.String("harness-DatasetArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/rekognition api_op_UpdateStreamProcessor.go:1 aws_rekognition": {[]Arg{{"Name", aws.String("harness-Name-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := rekognition.NewFromConfig(cfg).UpdateStreamProcessor(ctx, &rekognition.UpdateStreamProcessorInput{Name: aws.String("harness-Name-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_AbortMultipartUpload.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}, {"UploadId", aws.String("harness-UploadId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).AbortMultipartUpload(ctx, &s3.AbortMultipartUploadInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v"), UploadId: aws.String("harness-UploadId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_CompleteMultipartUpload.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}, {"UploadId", aws.String("harness-UploadId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).CompleteMultipartUpload(ctx, &s3.CompleteMultipartUploadInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v"), UploadId: aws.String("harness-UploadId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_CopyObject.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"CopySource", aws.String("harness-CopySource-v")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).CopyObject(ctx, &s3.CopyObjectInput{Bucket: aws.String("example-bucket"), CopySource: aws.String("harness-CopySource-v"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_CreateBucket.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).CreateBucket(ctx, &s3.CreateBucketInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_CreateBucketMetadataConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"MetadataConfiguration", &s3types.MetadataConfiguration{JournalTableConfiguration: &s3types.JournalTableConfiguration{RecordExpiration: &s3types.RecordExpiration{Expiration: s3types.ExpirationStateEnabled}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).CreateBucketMetadataConfiguration(ctx, &s3.CreateBucketMetadataConfigurationInput{Bucket: aws.String("example-bucket"), MetadataConfiguration: &s3types.MetadataConfiguration{JournalTableConfiguration: &s3types.JournalTableConfiguration{RecordExpiration: &s3types.RecordExpiration{Expiration: s3types.ExpirationStateEnabled}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_CreateBucketMetadataTableConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"MetadataTableConfiguration", &s3types.MetadataTableConfiguration{S3TablesDestination: &s3types.S3TablesDestination{TableBucketArn: aws.String("harness-TableBucketArn-v"), TableName: aws.String("harness-TableName-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).CreateBucketMetadataTableConfiguration(ctx, &s3.CreateBucketMetadataTableConfigurationInput{Bucket: aws.String("example-bucket"), MetadataTableConfiguration: &s3types.MetadataTableConfiguration{S3TablesDestination: &s3types.S3TablesDestination{TableBucketArn: aws.String("harness-TableBucketArn-v"), TableName: aws.String("harness-TableName-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_CreateMultipartUpload.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).CreateMultipartUpload(ctx, &s3.CreateMultipartUploadInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_CreateSession.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).CreateSession(ctx, &s3.CreateSessionInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucket.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).DeleteBucket(ctx, &s3.DeleteBucketInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketAnalyticsConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).DeleteBucketAnalyticsConfiguration(ctx, &s3.DeleteBucketAnalyticsConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketCors.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).DeleteBucketCors(ctx, &s3.DeleteBucketCorsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketEncryption.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).DeleteBucketEncryption(ctx, &s3.DeleteBucketEncryptionInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketIntelligentTieringConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).DeleteBucketIntelligentTieringConfiguration(ctx, &s3.DeleteBucketIntelligentTieringConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketInventoryConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).DeleteBucketInventoryConfiguration(ctx, &s3.DeleteBucketInventoryConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketLifecycle.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).DeleteBucketLifecycle(ctx, &s3.DeleteBucketLifecycleInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketMetadataConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).DeleteBucketMetadataConfiguration(ctx, &s3.DeleteBucketMetadataConfigurationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketMetadataTableConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).DeleteBucketMetadataTableConfiguration(ctx, &s3.DeleteBucketMetadataTableConfigurationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketMetricsConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).DeleteBucketMetricsConfiguration(ctx, &s3.DeleteBucketMetricsConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketOwnershipControls.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).DeleteBucketOwnershipControls(ctx, &s3.DeleteBucketOwnershipControlsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketPolicy.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).DeleteBucketPolicy(ctx, &s3.DeleteBucketPolicyInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketReplication.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).DeleteBucketReplication(ctx, &s3.DeleteBucketReplicationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketTagging.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).DeleteBucketTagging(ctx, &s3.DeleteBucketTaggingInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteBucketWebsite.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).DeleteBucketWebsite(ctx, &s3.DeleteBucketWebsiteInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteObject.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteObjectAnnotation.go:1 aws_s3": {[]Arg{{"AnnotationName", aws.String("harness-AnnotationName-v")}, {"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).DeleteObjectAnnotation(ctx, &s3.DeleteObjectAnnotationInput{AnnotationName: aws.String("harness-AnnotationName-v"), Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteObjectTagging.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).DeleteObjectTagging(ctx, &s3.DeleteObjectTaggingInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeleteObjects.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Delete", &s3types.Delete{Objects: []s3types.ObjectIdentifier{s3types.ObjectIdentifier{Key: aws.String("harness-Key-v")}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).DeleteObjects(ctx, &s3.DeleteObjectsInput{Bucket: aws.String("example-bucket"), Delete: &s3types.Delete{Objects: []s3types.ObjectIdentifier{s3types.ObjectIdentifier{Key: aws.String("harness-Key-v")}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_DeletePublicAccessBlock.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).DeletePublicAccessBlock(ctx, &s3.DeletePublicAccessBlockInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketAbac.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketAbac(ctx, &s3.GetBucketAbacInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketAccelerateConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketAccelerateConfiguration(ctx, &s3.GetBucketAccelerateConfigurationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketAcl.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketAcl(ctx, &s3.GetBucketAclInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketAnalyticsConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketAnalyticsConfiguration(ctx, &s3.GetBucketAnalyticsConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketCors.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketCors(ctx, &s3.GetBucketCorsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketEncryption.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketEncryption(ctx, &s3.GetBucketEncryptionInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketIntelligentTieringConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketIntelligentTieringConfiguration(ctx, &s3.GetBucketIntelligentTieringConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketInventoryConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketInventoryConfiguration(ctx, &s3.GetBucketInventoryConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketLocation.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketLocation(ctx, &s3.GetBucketLocationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketLogging.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketLogging(ctx, &s3.GetBucketLoggingInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketMetadataConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketMetadataConfiguration(ctx, &s3.GetBucketMetadataConfigurationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketMetadataTableConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketMetadataTableConfiguration(ctx, &s3.GetBucketMetadataTableConfigurationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketMetricsConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketMetricsConfiguration(ctx, &s3.GetBucketMetricsConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketOwnershipControls.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketOwnershipControls(ctx, &s3.GetBucketOwnershipControlsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketPolicy.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketPolicy(ctx, &s3.GetBucketPolicyInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketPolicyStatus.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketPolicyStatus(ctx, &s3.GetBucketPolicyStatusInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketReplication.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketReplication(ctx, &s3.GetBucketReplicationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketRequestPayment.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketRequestPayment(ctx, &s3.GetBucketRequestPaymentInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketTagging.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketTagging(ctx, &s3.GetBucketTaggingInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketVersioning.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketVersioning(ctx, &s3.GetBucketVersioningInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketWebsite.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketWebsite(ctx, &s3.GetBucketWebsiteInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetObject.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetObject(ctx, &s3.GetObjectInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetObjectAcl.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetObjectAcl(ctx, &s3.GetObjectAclInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetObjectAnnotation.go:1 aws_s3": {[]Arg{{"AnnotationName", aws.String("harness-AnnotationName-v")}, {"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetObjectAnnotation(ctx, &s3.GetObjectAnnotationInput{AnnotationName: aws.String("harness-AnnotationName-v"), Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetObjectAttributes.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}, {"ObjectAttributes", []s3types.ObjectAttributes{s3types.ObjectAttributesEtag}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetObjectAttributes(ctx, &s3.GetObjectAttributesInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v"), ObjectAttributes: []s3types.ObjectAttributes{s3types.ObjectAttributesEtag}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetObjectLegalHold.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetObjectLegalHold(ctx, &s3.GetObjectLegalHoldInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetObjectLockConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetObjectLockConfiguration(ctx, &s3.GetObjectLockConfigurationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetObjectRetention.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetObjectRetention(ctx, &s3.GetObjectRetentionInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetObjectTagging.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetObjectTagging(ctx, &s3.GetObjectTaggingInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetObjectTorrent.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetObjectTorrent(ctx, &s3.GetObjectTorrentInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetPublicAccessBlock.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetPublicAccessBlock(ctx, &s3.GetPublicAccessBlockInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_HeadBucket.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_HeadObject.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListBucketAnalyticsConfigurations.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).ListBucketAnalyticsConfigurations(ctx, &s3.ListBucketAnalyticsConfigurationsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListBucketIntelligentTieringConfigurations.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).ListBucketIntelligentTieringConfigurations(ctx, &s3.ListBucketIntelligentTieringConfigurationsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListBucketInventoryConfigurations.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).ListBucketInventoryConfigurations(ctx, &s3.ListBucketInventoryConfigurationsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListBucketMetricsConfigurations.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).ListBucketMetricsConfigurations(ctx, &s3.ListBucketMetricsConfigurationsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListBuckets.go:1 aws_s3": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).ListBuckets(ctx, &s3.ListBucketsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListMultipartUploads.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).ListMultipartUploads(ctx, &s3.ListMultipartUploadsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListObjectAnnotations.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).ListObjectAnnotations(ctx, &s3.ListObjectAnnotationsInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListObjectVersions.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).ListObjectVersions(ctx, &s3.ListObjectVersionsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListObjects.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).ListObjects(ctx, &s3.ListObjectsInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListObjectsV2.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).ListObjectsV2(ctx, &s3.ListObjectsV2Input{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListParts.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}, {"UploadId", aws.String("harness-UploadId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).ListParts(ctx, &s3.ListPartsInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v"), UploadId: aws.String("harness-UploadId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketAbac.go:1 aws_s3": {[]Arg{{"AbacStatus", &s3types.AbacStatus{Status: s3types.BucketAbacStatusEnabled}}, {"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutBucketAbac(ctx, &s3.PutBucketAbacInput{AbacStatus: &s3types.AbacStatus{Status: s3types.BucketAbacStatusEnabled}, Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketAccelerateConfiguration.go:1 aws_s3": {[]Arg{{"AccelerateConfiguration", &s3types.AccelerateConfiguration{Status: s3types.BucketAccelerateStatusEnabled}}, {"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutBucketAccelerateConfiguration(ctx, &s3.PutBucketAccelerateConfigurationInput{AccelerateConfiguration: &s3types.AccelerateConfiguration{Status: s3types.BucketAccelerateStatusEnabled}, Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketAcl.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutBucketAcl(ctx, &s3.PutBucketAclInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketAnalyticsConfiguration.go:1 aws_s3": {[]Arg{{"AnalyticsConfiguration", &s3types.AnalyticsConfiguration{Id: aws.String("harness-Id-v"), StorageClassAnalysis: &s3types.StorageClassAnalysis{DataExport: &s3types.StorageClassAnalysisDataExport{Destination: &s3types.AnalyticsExportDestination{S3BucketDestination: &s3types.AnalyticsS3BucketDestination{Bucket: aws.String("example-bucket"), Format: s3types.AnalyticsS3ExportFileFormatCsv}}, OutputSchemaVersion: s3types.StorageClassAnalysisSchemaVersionV1}}}}, {"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutBucketAnalyticsConfiguration(ctx, &s3.PutBucketAnalyticsConfigurationInput{AnalyticsConfiguration: &s3types.AnalyticsConfiguration{Id: aws.String("harness-Id-v"), StorageClassAnalysis: &s3types.StorageClassAnalysis{DataExport: &s3types.StorageClassAnalysisDataExport{Destination: &s3types.AnalyticsExportDestination{S3BucketDestination: &s3types.AnalyticsS3BucketDestination{Bucket: aws.String("example-bucket"), Format: s3types.AnalyticsS3ExportFileFormatCsv}}, OutputSchemaVersion: s3types.StorageClassAnalysisSchemaVersionV1}}}, Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketCors.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"CORSConfiguration", &s3types.CORSConfiguration{CORSRules: []s3types.CORSRule{s3types.CORSRule{AllowedMethods: []string{"harness-AllowedMethods-v"}, AllowedOrigins: []string{"harness-AllowedOrigins-v"}}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutBucketCors(ctx, &s3.PutBucketCorsInput{Bucket: aws.String("example-bucket"), CORSConfiguration: &s3types.CORSConfiguration{CORSRules: []s3types.CORSRule{s3types.CORSRule{AllowedMethods: []string{"harness-AllowedMethods-v"}, AllowedOrigins: []string{"harness-AllowedOrigins-v"}}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketEncryption.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"ServerSideEncryptionConfiguration", &s3types.ServerSideEncryptionConfiguration{Rules: []s3types.ServerSideEncryptionRule{s3types.ServerSideEncryptionRule{ApplyServerSideEncryptionByDefault: &s3types.ServerSideEncryptionByDefault{SSEAlgorithm: s3types.ServerSideEncryptionAes256}}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutBucketEncryption(ctx, &s3.PutBucketEncryptionInput{Bucket: aws.String("example-bucket"), ServerSideEncryptionConfiguration: &s3types.ServerSideEncryptionConfiguration{Rules: []s3types.ServerSideEncryptionRule{s3types.ServerSideEncryptionRule{ApplyServerSideEncryptionByDefault: &s3types.ServerSideEncryptionByDefault{SSEAlgorithm: s3types.ServerSideEncryptionAes256}}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketIntelligentTieringConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}, {"IntelligentTieringConfiguration", &s3types.IntelligentTieringConfiguration{Id: aws.String("harness-Id-v"), Status: s3types.IntelligentTieringStatusEnabled, Tierings: []s3types.Tiering{s3types.Tiering{AccessTier: s3types.IntelligentTieringAccessTierArchiveAccess, Days: aws.Int32(1)}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutBucketIntelligentTieringConfiguration(ctx, &s3.PutBucketIntelligentTieringConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v"), IntelligentTieringConfiguration: &s3types.IntelligentTieringConfiguration{Id: aws.String("harness-Id-v"), Status: s3types.IntelligentTieringStatusEnabled, Tierings: []s3types.Tiering{s3types.Tiering{AccessTier: s3types.IntelligentTieringAccessTierArchiveAccess, Days: aws.Int32(1)}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketInventoryConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}, {"InventoryConfiguration", &s3types.InventoryConfiguration{Destination: &s3types.InventoryDestination{S3BucketDestination: &s3types.InventoryS3BucketDestination{Bucket: aws.String("example-bucket"), Format: s3types.InventoryFormatCsv}}, Id: aws.String("harness-Id-v"), IncludedObjectVersions: s3types.InventoryIncludedObjectVersionsAll, IsEnabled: aws.Bool(true), Schedule: &s3types.InventorySchedule{Frequency: s3types.InventoryFrequencyDaily}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutBucketInventoryConfiguration(ctx, &s3.PutBucketInventoryConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v"), InventoryConfiguration: &s3types.InventoryConfiguration{Destination: &s3types.InventoryDestination{S3BucketDestination: &s3types.InventoryS3BucketDestination{Bucket: aws.String("example-bucket"), Format: s3types.InventoryFormatCsv}}, Id: aws.String("harness-Id-v"), IncludedObjectVersions: s3types.InventoryIncludedObjectVersionsAll, IsEnabled: aws.Bool(true), Schedule: &s3types.InventorySchedule{Frequency: s3types.InventoryFrequencyDaily}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketLifecycleConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutBucketLifecycleConfiguration(ctx, &s3.PutBucketLifecycleConfigurationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketLogging.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"BucketLoggingStatus", &s3types.BucketLoggingStatus{LoggingEnabled: &s3types.LoggingEnabled{TargetBucket: aws.String("harness-TargetBucket-v"), TargetPrefix: aws.String("harness-TargetPrefix-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutBucketLogging(ctx, &s3.PutBucketLoggingInput{Bucket: aws.String("example-bucket"), BucketLoggingStatus: &s3types.BucketLoggingStatus{LoggingEnabled: &s3types.LoggingEnabled{TargetBucket: aws.String("harness-TargetBucket-v"), TargetPrefix: aws.String("harness-TargetPrefix-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketMetricsConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Id", aws.String("harness-Id-v")}, {"MetricsConfiguration", &s3types.MetricsConfiguration{Id: aws.String("harness-Id-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutBucketMetricsConfiguration(ctx, &s3.PutBucketMetricsConfigurationInput{Bucket: aws.String("example-bucket"), Id: aws.String("harness-Id-v"), MetricsConfiguration: &s3types.MetricsConfiguration{Id: aws.String("harness-Id-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketNotificationConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"NotificationConfiguration", &s3types.NotificationConfiguration{EventBridgeConfiguration: &s3types.EventBridgeConfiguration{}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutBucketNotificationConfiguration(ctx, &s3.PutBucketNotificationConfigurationInput{Bucket: aws.String("example-bucket"), NotificationConfiguration: &s3types.NotificationConfiguration{EventBridgeConfiguration: &s3types.EventBridgeConfiguration{}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketOwnershipControls.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"OwnershipControls", &s3types.OwnershipControls{Rules: []s3types.OwnershipControlsRule{s3types.OwnershipControlsRule{ObjectOwnership: s3types.ObjectOwnershipBucketOwnerPreferred}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutBucketOwnershipControls(ctx, &s3.PutBucketOwnershipControlsInput{Bucket: aws.String("example-bucket"), OwnershipControls: &s3types.OwnershipControls{Rules: []s3types.OwnershipControlsRule{s3types.OwnershipControlsRule{ObjectOwnership: s3types.ObjectOwnershipBucketOwnerPreferred}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketPolicy.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Policy", aws.String("harness-Policy-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutBucketPolicy(ctx, &s3.PutBucketPolicyInput{Bucket: aws.String("example-bucket"), Policy: aws.String("harness-Policy-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketReplication.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"ReplicationConfiguration", &s3types.ReplicationConfiguration{Role: aws.String("harness-Role-v"), Rules: []s3types.ReplicationRule{s3types.ReplicationRule{Destination: &s3types.Destination{Bucket: aws.String("example-bucket")}, Status: s3types.ReplicationRuleStatusEnabled}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutBucketReplication(ctx, &s3.PutBucketReplicationInput{Bucket: aws.String("example-bucket"), ReplicationConfiguration: &s3types.ReplicationConfiguration{Role: aws.String("harness-Role-v"), Rules: []s3types.ReplicationRule{s3types.ReplicationRule{Destination: &s3types.Destination{Bucket: aws.String("example-bucket")}, Status: s3types.ReplicationRuleStatusEnabled}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketRequestPayment.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"RequestPaymentConfiguration", &s3types.RequestPaymentConfiguration{Payer: s3types.PayerRequester}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutBucketRequestPayment(ctx, &s3.PutBucketRequestPaymentInput{Bucket: aws.String("example-bucket"), RequestPaymentConfiguration: &s3types.RequestPaymentConfiguration{Payer: s3types.PayerRequester}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketTagging.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Tagging", &s3types.Tagging{TagSet: []s3types.Tag{s3types.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutBucketTagging(ctx, &s3.PutBucketTaggingInput{Bucket: aws.String("example-bucket"), Tagging: &s3types.Tagging{TagSet: []s3types.Tag{s3types.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketVersioning.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"VersioningConfiguration", &s3types.VersioningConfiguration{MFADelete: s3types.MFADeleteEnabled}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutBucketVersioning(ctx, &s3.PutBucketVersioningInput{Bucket: aws.String("example-bucket"), VersioningConfiguration: &s3types.VersioningConfiguration{MFADelete: s3types.MFADeleteEnabled}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutBucketWebsite.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"WebsiteConfiguration", &s3types.WebsiteConfiguration{ErrorDocument: &s3types.ErrorDocument{Key: aws.String("harness-Key-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutBucketWebsite(ctx, &s3.PutBucketWebsiteInput{Bucket: aws.String("example-bucket"), WebsiteConfiguration: &s3types.WebsiteConfiguration{ErrorDocument: &s3types.ErrorDocument{Key: aws.String("harness-Key-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutObject.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutObject(ctx, &s3.PutObjectInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutObjectAcl.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutObjectAcl(ctx, &s3.PutObjectAclInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutObjectAnnotation.go:1 aws_s3": {[]Arg{{"AnnotationName", aws.String("harness-AnnotationName-v")}, {"AnnotationPayload", strings.NewReader("harness-AnnotationPayload-v")}, {"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutObjectAnnotation(ctx, &s3.PutObjectAnnotationInput{AnnotationName: aws.String("harness-AnnotationName-v"), AnnotationPayload: strings.NewReader("harness-AnnotationPayload-v"), Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutObjectLegalHold.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutObjectLegalHold(ctx, &s3.PutObjectLegalHoldInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutObjectLockConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutObjectLockConfiguration(ctx, &s3.PutObjectLockConfigurationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutObjectRetention.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutObjectRetention(ctx, &s3.PutObjectRetentionInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutObjectTagging.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}, {"Tagging", &s3types.Tagging{TagSet: []s3types.Tag{s3types.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutObjectTagging(ctx, &s3.PutObjectTaggingInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v"), Tagging: &s3types.Tagging{TagSet: []s3types.Tag{s3types.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_PutPublicAccessBlock.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"PublicAccessBlockConfiguration", &s3types.PublicAccessBlockConfiguration{BlockPublicAcls: aws.Bool(true)}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).PutPublicAccessBlock(ctx, &s3.PutPublicAccessBlockInput{Bucket: aws.String("example-bucket"), PublicAccessBlockConfiguration: &s3types.PublicAccessBlockConfiguration{BlockPublicAcls: aws.Bool(true)}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_RenameObject.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}, {"RenameSource", aws.String("harness-RenameSource-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).RenameObject(ctx, &s3.RenameObjectInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v"), RenameSource: aws.String("harness-RenameSource-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_RestoreObject.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).RestoreObject(ctx, &s3.RestoreObjectInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_SelectObjectContent.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Expression", aws.String("harness-Expression-v")}, {"ExpressionType", s3types.ExpressionTypeSql}, {"InputSerialization", &s3types.InputSerialization{CSV: &s3types.CSVInput{AllowQuotedRecordDelimiter: aws.Bool(true)}}}, {"Key", aws.String("harness-Key-v")}, {"OutputSerialization", &s3types.OutputSerialization{CSV: &s3types.CSVOutput{FieldDelimiter: aws.String("harness-FieldDelimiter-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).SelectObjectContent(ctx, &s3.SelectObjectContentInput{Bucket: aws.String("example-bucket"), Expression: aws.String("harness-Expression-v"), ExpressionType: s3types.ExpressionTypeSql, InputSerialization: &s3types.InputSerialization{CSV: &s3types.CSVInput{AllowQuotedRecordDelimiter: aws.Bool(true)}}, Key: aws.String("harness-Key-v"), OutputSerialization: &s3types.OutputSerialization{CSV: &s3types.CSVOutput{FieldDelimiter: aws.String("harness-FieldDelimiter-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_UpdateBucketMetadataAnnotationTableConfiguration.go:1 aws_s3": {[]Arg{{"AnnotationTableConfiguration", &s3types.AnnotationTableConfigurationUpdates{ConfigurationState: s3types.AnnotationConfigurationStateEnabled}}, {"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).UpdateBucketMetadataAnnotationTableConfiguration(ctx, &s3.UpdateBucketMetadataAnnotationTableConfigurationInput{AnnotationTableConfiguration: &s3types.AnnotationTableConfigurationUpdates{ConfigurationState: s3types.AnnotationConfigurationStateEnabled}, Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_UpdateBucketMetadataInventoryTableConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"InventoryTableConfiguration", &s3types.InventoryTableConfigurationUpdates{ConfigurationState: s3types.InventoryConfigurationStateEnabled}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).UpdateBucketMetadataInventoryTableConfiguration(ctx, &s3.UpdateBucketMetadataInventoryTableConfigurationInput{Bucket: aws.String("example-bucket"), InventoryTableConfiguration: &s3types.InventoryTableConfigurationUpdates{ConfigurationState: s3types.InventoryConfigurationStateEnabled}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_UpdateBucketMetadataJournalTableConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"JournalTableConfiguration", &s3types.JournalTableConfigurationUpdates{RecordExpiration: &s3types.RecordExpiration{Expiration: s3types.ExpirationStateEnabled}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).UpdateBucketMetadataJournalTableConfiguration(ctx, &s3.UpdateBucketMetadataJournalTableConfigurationInput{Bucket: aws.String("example-bucket"), JournalTableConfiguration: &s3types.JournalTableConfigurationUpdates{RecordExpiration: &s3types.RecordExpiration{Expiration: s3types.ExpirationStateEnabled}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_UpdateObjectEncryption.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}, {"ObjectEncryption", &s3types.ObjectEncryptionMemberSSEKMS{Value: s3types.SSEKMSEncryption{KMSKeyArn: aws.String("harness-KMSKeyArn-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).UpdateObjectEncryption(ctx, &s3.UpdateObjectEncryptionInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v"), ObjectEncryption: &s3types.ObjectEncryptionMemberSSEKMS{Value: s3types.SSEKMSEncryption{KMSKeyArn: aws.String("harness-KMSKeyArn-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_UploadPart.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"Key", aws.String("harness-Key-v")}, {"PartNumber", aws.Int32(1)}, {"UploadId", aws.String("harness-UploadId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).UploadPart(ctx, &s3.UploadPartInput{Bucket: aws.String("example-bucket"), Key: aws.String("harness-Key-v"), PartNumber: aws.Int32(1), UploadId: aws.String("harness-UploadId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_UploadPartCopy.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}, {"CopySource", aws.String("harness-CopySource-v")}, {"Key", aws.String("harness-Key-v")}, {"PartNumber", aws.Int32(1)}, {"UploadId", aws.String("harness-UploadId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).UploadPartCopy(ctx, &s3.UploadPartCopyInput{Bucket: aws.String("example-bucket"), CopySource: aws.String("harness-CopySource-v"), Key: aws.String("harness-Key-v"), PartNumber: aws.Int32(1), UploadId: aws.String("harness-UploadId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketLifecycleConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketLifecycleConfiguration(ctx, &s3.GetBucketLifecycleConfigurationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_GetBucketNotificationConfiguration.go:1 aws_s3": {[]Arg{{"Bucket", aws.String("example-bucket")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).GetBucketNotificationConfiguration(ctx, &s3.GetBucketNotificationConfigurationInput{Bucket: aws.String("example-bucket")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_ListDirectoryBuckets.go:1 aws_s3": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).ListDirectoryBuckets(ctx, &s3.ListDirectoryBucketsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/s3 api_op_WriteGetObjectResponse.go:1 aws_s3": {[]Arg{{"RequestRoute", aws.String("harness-RequestRoute-v")}, {"RequestToken", aws.String("harness-RequestToken-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := s3.NewFromConfig(cfg).WriteGetObjectResponse(ctx, &s3.WriteGetObjectResponseInput{RequestRoute: aws.String("harness-RequestRoute-v"), RequestToken: aws.String("harness-RequestToken-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_CloneReceiptRuleSet.go:1 aws_ses": {[]Arg{{"OriginalRuleSetName", aws.String("harness-OriginalRuleSetName-v")}, {"RuleSetName", aws.String("harness-RuleSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).CloneReceiptRuleSet(ctx, &ses.CloneReceiptRuleSetInput{OriginalRuleSetName: aws.String("harness-OriginalRuleSetName-v"), RuleSetName: aws.String("harness-RuleSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_CreateConfigurationSet.go:1 aws_ses": {[]Arg{{"ConfigurationSet", &sestypes.ConfigurationSet{Name: aws.String("harness-Name-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).CreateConfigurationSet(ctx, &ses.CreateConfigurationSetInput{ConfigurationSet: &sestypes.ConfigurationSet{Name: aws.String("harness-Name-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_CreateConfigurationSetEventDestination.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}, {"EventDestination", &sestypes.EventDestination{MatchingEventTypes: []sestypes.EventType{sestypes.EventTypeSend}, Name: aws.String("harness-Name-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).CreateConfigurationSetEventDestination(ctx, &ses.CreateConfigurationSetEventDestinationInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v"), EventDestination: &sestypes.EventDestination{MatchingEventTypes: []sestypes.EventType{sestypes.EventTypeSend}, Name: aws.String("harness-Name-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_CreateConfigurationSetTrackingOptions.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}, {"TrackingOptions", &sestypes.TrackingOptions{CustomRedirectDomain: aws.String("harness-CustomRedirectDomain-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).CreateConfigurationSetTrackingOptions(ctx, &ses.CreateConfigurationSetTrackingOptionsInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v"), TrackingOptions: &sestypes.TrackingOptions{CustomRedirectDomain: aws.String("harness-CustomRedirectDomain-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_CreateCustomVerificationEmailTemplate.go:1 aws_ses": {[]Arg{{"FailureRedirectionURL", aws.String("harness-FailureRedirectionURL-v")}, {"FromEmailAddress", aws.String("harness-FromEmailAddress-v")}, {"SuccessRedirectionURL", aws.String("harness-SuccessRedirectionURL-v")}, {"TemplateContent", aws.String("harness-TemplateContent-v")}, {"TemplateName", aws.String("harness-TemplateName-v")}, {"TemplateSubject", aws.String("harness-TemplateSubject-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).CreateCustomVerificationEmailTemplate(ctx, &ses.CreateCustomVerificationEmailTemplateInput{FailureRedirectionURL: aws.String("harness-FailureRedirectionURL-v"), FromEmailAddress: aws.String("harness-FromEmailAddress-v"), SuccessRedirectionURL: aws.String("harness-SuccessRedirectionURL-v"), TemplateContent: aws.String("harness-TemplateContent-v"), TemplateName: aws.String("harness-TemplateName-v"), TemplateSubject: aws.String("harness-TemplateSubject-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_CreateReceiptFilter.go:1 aws_ses": {[]Arg{{"Filter", &sestypes.ReceiptFilter{IpFilter: &sestypes.ReceiptIpFilter{Cidr: aws.String("harness-Cidr-v"), Policy: sestypes.ReceiptFilterPolicyBlock}, Name: aws.String("harness-Name-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).CreateReceiptFilter(ctx, &ses.CreateReceiptFilterInput{Filter: &sestypes.ReceiptFilter{IpFilter: &sestypes.ReceiptIpFilter{Cidr: aws.String("harness-Cidr-v"), Policy: sestypes.ReceiptFilterPolicyBlock}, Name: aws.String("harness-Name-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_CreateReceiptRule.go:1 aws_ses": {[]Arg{{"Rule", &sestypes.ReceiptRule{Name: aws.String("harness-Name-v")}}, {"RuleSetName", aws.String("harness-RuleSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).CreateReceiptRule(ctx, &ses.CreateReceiptRuleInput{Rule: &sestypes.ReceiptRule{Name: aws.String("harness-Name-v")}, RuleSetName: aws.String("harness-RuleSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_CreateReceiptRuleSet.go:1 aws_ses": {[]Arg{{"RuleSetName", aws.String("harness-RuleSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).CreateReceiptRuleSet(ctx, &ses.CreateReceiptRuleSetInput{RuleSetName: aws.String("harness-RuleSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_CreateTemplate.go:1 aws_ses": {[]Arg{{"Template", &sestypes.Template{TemplateName: aws.String("harness-TemplateName-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).CreateTemplate(ctx, &ses.CreateTemplateInput{Template: &sestypes.Template{TemplateName: aws.String("harness-TemplateName-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_DeleteConfigurationSet.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).DeleteConfigurationSet(ctx, &ses.DeleteConfigurationSetInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_DeleteConfigurationSetEventDestination.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}, {"EventDestinationName", aws.String("harness-EventDestinationName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).DeleteConfigurationSetEventDestination(ctx, &ses.DeleteConfigurationSetEventDestinationInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v"), EventDestinationName: aws.String("harness-EventDestinationName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_DeleteConfigurationSetTrackingOptions.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).DeleteConfigurationSetTrackingOptions(ctx, &ses.DeleteConfigurationSetTrackingOptionsInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_DeleteCustomVerificationEmailTemplate.go:1 aws_ses": {[]Arg{{"TemplateName", aws.String("harness-TemplateName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).DeleteCustomVerificationEmailTemplate(ctx, &ses.DeleteCustomVerificationEmailTemplateInput{TemplateName: aws.String("harness-TemplateName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_DeleteIdentity.go:1 aws_ses": {[]Arg{{"Identity", aws.String("harness-Identity-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).DeleteIdentity(ctx, &ses.DeleteIdentityInput{Identity: aws.String("harness-Identity-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_DeleteIdentityPolicy.go:1 aws_ses": {[]Arg{{"Identity", aws.String("harness-Identity-v")}, {"PolicyName", aws.String("harness-PolicyName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).DeleteIdentityPolicy(ctx, &ses.DeleteIdentityPolicyInput{Identity: aws.String("harness-Identity-v"), PolicyName: aws.String("harness-PolicyName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_DeleteReceiptFilter.go:1 aws_ses": {[]Arg{{"FilterName", aws.String("harness-FilterName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).DeleteReceiptFilter(ctx, &ses.DeleteReceiptFilterInput{FilterName: aws.String("harness-FilterName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_DeleteReceiptRule.go:1 aws_ses": {[]Arg{{"RuleName", aws.String("harness-RuleName-v")}, {"RuleSetName", aws.String("harness-RuleSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).DeleteReceiptRule(ctx, &ses.DeleteReceiptRuleInput{RuleName: aws.String("harness-RuleName-v"), RuleSetName: aws.String("harness-RuleSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_DeleteReceiptRuleSet.go:1 aws_ses": {[]Arg{{"RuleSetName", aws.String("harness-RuleSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).DeleteReceiptRuleSet(ctx, &ses.DeleteReceiptRuleSetInput{RuleSetName: aws.String("harness-RuleSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_DeleteTemplate.go:1 aws_ses": {[]Arg{{"TemplateName", aws.String("harness-TemplateName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).DeleteTemplate(ctx, &ses.DeleteTemplateInput{TemplateName: aws.String("harness-TemplateName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_DeleteVerifiedEmailAddress.go:1 aws_ses": {[]Arg{{"EmailAddress", aws.String("harness-EmailAddress-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).DeleteVerifiedEmailAddress(ctx, &ses.DeleteVerifiedEmailAddressInput{EmailAddress: aws.String("harness-EmailAddress-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_DescribeActiveReceiptRuleSet.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).DescribeActiveReceiptRuleSet(ctx, &ses.DescribeActiveReceiptRuleSetInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_DescribeConfigurationSet.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).DescribeConfigurationSet(ctx, &ses.DescribeConfigurationSetInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_DescribeReceiptRule.go:1 aws_ses": {[]Arg{{"RuleName", aws.String("harness-RuleName-v")}, {"RuleSetName", aws.String("harness-RuleSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).DescribeReceiptRule(ctx, &ses.DescribeReceiptRuleInput{RuleName: aws.String("harness-RuleName-v"), RuleSetName: aws.String("harness-RuleSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_DescribeReceiptRuleSet.go:1 aws_ses": {[]Arg{{"RuleSetName", aws.String("harness-RuleSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).DescribeReceiptRuleSet(ctx, &ses.DescribeReceiptRuleSetInput{RuleSetName: aws.String("harness-RuleSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_GetAccountSendingEnabled.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).GetAccountSendingEnabled(ctx, &ses.GetAccountSendingEnabledInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_GetCustomVerificationEmailTemplate.go:1 aws_ses": {[]Arg{{"TemplateName", aws.String("harness-TemplateName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).GetCustomVerificationEmailTemplate(ctx, &ses.GetCustomVerificationEmailTemplateInput{TemplateName: aws.String("harness-TemplateName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_GetIdentityDkimAttributes.go:1 aws_ses": {[]Arg{{"Identities", []string{"harness-Identities-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).GetIdentityDkimAttributes(ctx, &ses.GetIdentityDkimAttributesInput{Identities: []string{"harness-Identities-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_GetIdentityMailFromDomainAttributes.go:1 aws_ses": {[]Arg{{"Identities", []string{"harness-Identities-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).GetIdentityMailFromDomainAttributes(ctx, &ses.GetIdentityMailFromDomainAttributesInput{Identities: []string{"harness-Identities-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_GetIdentityNotificationAttributes.go:1 aws_ses": {[]Arg{{"Identities", []string{"harness-Identities-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).GetIdentityNotificationAttributes(ctx, &ses.GetIdentityNotificationAttributesInput{Identities: []string{"harness-Identities-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_GetIdentityPolicies.go:1 aws_ses": {[]Arg{{"Identity", aws.String("harness-Identity-v")}, {"PolicyNames", []string{"harness-PolicyNames-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).GetIdentityPolicies(ctx, &ses.GetIdentityPoliciesInput{Identity: aws.String("harness-Identity-v"), PolicyNames: []string{"harness-PolicyNames-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_GetIdentityVerificationAttributes.go:1 aws_ses": {[]Arg{{"Identities", []string{"harness-Identities-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).GetIdentityVerificationAttributes(ctx, &ses.GetIdentityVerificationAttributesInput{Identities: []string{"harness-Identities-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_GetSendQuota.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).GetSendQuota(ctx, &ses.GetSendQuotaInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_GetSendStatistics.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).GetSendStatistics(ctx, &ses.GetSendStatisticsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_GetTemplate.go:1 aws_ses": {[]Arg{{"TemplateName", aws.String("harness-TemplateName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).GetTemplate(ctx, &ses.GetTemplateInput{TemplateName: aws.String("harness-TemplateName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_ListConfigurationSets.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).ListConfigurationSets(ctx, &ses.ListConfigurationSetsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_ListCustomVerificationEmailTemplates.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).ListCustomVerificationEmailTemplates(ctx, &ses.ListCustomVerificationEmailTemplatesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_ListIdentities.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).ListIdentities(ctx, &ses.ListIdentitiesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_ListIdentityPolicies.go:1 aws_ses": {[]Arg{{"Identity", aws.String("harness-Identity-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).ListIdentityPolicies(ctx, &ses.ListIdentityPoliciesInput{Identity: aws.String("harness-Identity-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_ListReceiptFilters.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).ListReceiptFilters(ctx, &ses.ListReceiptFiltersInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_ListReceiptRuleSets.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).ListReceiptRuleSets(ctx, &ses.ListReceiptRuleSetsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_ListTemplates.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).ListTemplates(ctx, &ses.ListTemplatesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_ListVerifiedEmailAddresses.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).ListVerifiedEmailAddresses(ctx, &ses.ListVerifiedEmailAddressesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_PutConfigurationSetDeliveryOptions.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).PutConfigurationSetDeliveryOptions(ctx, &ses.PutConfigurationSetDeliveryOptionsInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_PutIdentityPolicy.go:1 aws_ses": {[]Arg{{"Identity", aws.String("harness-Identity-v")}, {"Policy", aws.String("harness-Policy-v")}, {"PolicyName", aws.String("harness-PolicyName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).PutIdentityPolicy(ctx, &ses.PutIdentityPolicyInput{Identity: aws.String("harness-Identity-v"), Policy: aws.String("harness-Policy-v"), PolicyName: aws.String("harness-PolicyName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_ReorderReceiptRuleSet.go:1 aws_ses": {[]Arg{{"RuleNames", []string{"harness-RuleNames-v"}}, {"RuleSetName", aws.String("harness-RuleSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).ReorderReceiptRuleSet(ctx, &ses.ReorderReceiptRuleSetInput{RuleNames: []string{"harness-RuleNames-v"}, RuleSetName: aws.String("harness-RuleSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_SendBounce.go:1 aws_ses": {[]Arg{{"BounceSender", aws.String("harness-BounceSender-v")}, {"BouncedRecipientInfoList", []sestypes.BouncedRecipientInfo{sestypes.BouncedRecipientInfo{Recipient: aws.String("harness-Recipient-v")}}}, {"OriginalMessageId", aws.String("harness-OriginalMessageId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).SendBounce(ctx, &ses.SendBounceInput{BounceSender: aws.String("harness-BounceSender-v"), BouncedRecipientInfoList: []sestypes.BouncedRecipientInfo{sestypes.BouncedRecipientInfo{Recipient: aws.String("harness-Recipient-v")}}, OriginalMessageId: aws.String("harness-OriginalMessageId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_SendBulkTemplatedEmail.go:1 aws_ses": {[]Arg{{"DefaultTemplateData", aws.String("harness-DefaultTemplateData-v")}, {"Destinations", []sestypes.BulkEmailDestination{sestypes.BulkEmailDestination{Destination: &sestypes.Destination{BccAddresses: []string{"harness-BccAddresses-v"}}}}}, {"Source", aws.String("harness-Source-v")}, {"Template", aws.String("harness-Template-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).SendBulkTemplatedEmail(ctx, &ses.SendBulkTemplatedEmailInput{DefaultTemplateData: aws.String("harness-DefaultTemplateData-v"), Destinations: []sestypes.BulkEmailDestination{sestypes.BulkEmailDestination{Destination: &sestypes.Destination{BccAddresses: []string{"harness-BccAddresses-v"}}}}, Source: aws.String("harness-Source-v"), Template: aws.String("harness-Template-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_SendCustomVerificationEmail.go:1 aws_ses": {[]Arg{{"EmailAddress", aws.String("harness-EmailAddress-v")}, {"TemplateName", aws.String("harness-TemplateName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).SendCustomVerificationEmail(ctx, &ses.SendCustomVerificationEmailInput{EmailAddress: aws.String("harness-EmailAddress-v"), TemplateName: aws.String("harness-TemplateName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_SendEmail.go:1 aws_ses": {[]Arg{{"Destination", &sestypes.Destination{BccAddresses: []string{"harness-BccAddresses-v"}}}, {"Message", &sestypes.Message{Body: &sestypes.Body{Html: &sestypes.Content{Data: aws.String("harness-Data-v")}}, Subject: &sestypes.Content{Data: aws.String("harness-Data-v")}}}, {"Source", aws.String("harness-Source-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).SendEmail(ctx, &ses.SendEmailInput{Destination: &sestypes.Destination{BccAddresses: []string{"harness-BccAddresses-v"}}, Message: &sestypes.Message{Body: &sestypes.Body{Html: &sestypes.Content{Data: aws.String("harness-Data-v")}}, Subject: &sestypes.Content{Data: aws.String("harness-Data-v")}}, Source: aws.String("harness-Source-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_SendRawEmail.go:1 aws_ses": {[]Arg{{"RawMessage", &sestypes.RawMessage{Data: []byte("harness")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).SendRawEmail(ctx, &ses.SendRawEmailInput{RawMessage: &sestypes.RawMessage{Data: []byte("harness")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_SendTemplatedEmail.go:1 aws_ses": {[]Arg{{"Destination", &sestypes.Destination{BccAddresses: []string{"harness-BccAddresses-v"}}}, {"Source", aws.String("harness-Source-v")}, {"Template", aws.String("harness-Template-v")}, {"TemplateData", aws.String("harness-TemplateData-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).SendTemplatedEmail(ctx, &ses.SendTemplatedEmailInput{Destination: &sestypes.Destination{BccAddresses: []string{"harness-BccAddresses-v"}}, Source: aws.String("harness-Source-v"), Template: aws.String("harness-Template-v"), TemplateData: aws.String("harness-TemplateData-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_SetActiveReceiptRuleSet.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).SetActiveReceiptRuleSet(ctx, &ses.SetActiveReceiptRuleSetInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_SetIdentityDkimEnabled.go:1 aws_ses": {[]Arg{{"DkimEnabled", true}, {"Identity", aws.String("harness-Identity-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).SetIdentityDkimEnabled(ctx, &ses.SetIdentityDkimEnabledInput{DkimEnabled: true, Identity: aws.String("harness-Identity-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_SetIdentityFeedbackForwardingEnabled.go:1 aws_ses": {[]Arg{{"ForwardingEnabled", true}, {"Identity", aws.String("harness-Identity-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).SetIdentityFeedbackForwardingEnabled(ctx, &ses.SetIdentityFeedbackForwardingEnabledInput{ForwardingEnabled: true, Identity: aws.String("harness-Identity-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_SetIdentityHeadersInNotificationsEnabled.go:1 aws_ses": {[]Arg{{"Enabled", true}, {"Identity", aws.String("harness-Identity-v")}, {"NotificationType", sestypes.NotificationTypeBounce}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).SetIdentityHeadersInNotificationsEnabled(ctx, &ses.SetIdentityHeadersInNotificationsEnabledInput{Enabled: true, Identity: aws.String("harness-Identity-v"), NotificationType: sestypes.NotificationTypeBounce})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_SetIdentityMailFromDomain.go:1 aws_ses": {[]Arg{{"Identity", aws.String("harness-Identity-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).SetIdentityMailFromDomain(ctx, &ses.SetIdentityMailFromDomainInput{Identity: aws.String("harness-Identity-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_SetIdentityNotificationTopic.go:1 aws_ses": {[]Arg{{"Identity", aws.String("harness-Identity-v")}, {"NotificationType", sestypes.NotificationTypeBounce}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).SetIdentityNotificationTopic(ctx, &ses.SetIdentityNotificationTopicInput{Identity: aws.String("harness-Identity-v"), NotificationType: sestypes.NotificationTypeBounce})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_SetReceiptRulePosition.go:1 aws_ses": {[]Arg{{"RuleName", aws.String("harness-RuleName-v")}, {"RuleSetName", aws.String("harness-RuleSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).SetReceiptRulePosition(ctx, &ses.SetReceiptRulePositionInput{RuleName: aws.String("harness-RuleName-v"), RuleSetName: aws.String("harness-RuleSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_TestRenderTemplate.go:1 aws_ses": {[]Arg{{"TemplateData", aws.String("harness-TemplateData-v")}, {"TemplateName", aws.String("harness-TemplateName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).TestRenderTemplate(ctx, &ses.TestRenderTemplateInput{TemplateData: aws.String("harness-TemplateData-v"), TemplateName: aws.String("harness-TemplateName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_UpdateAccountSendingEnabled.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).UpdateAccountSendingEnabled(ctx, &ses.UpdateAccountSendingEnabledInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_UpdateConfigurationSetEventDestination.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}, {"EventDestination", &sestypes.EventDestination{MatchingEventTypes: []sestypes.EventType{sestypes.EventTypeSend}, Name: aws.String("harness-Name-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).UpdateConfigurationSetEventDestination(ctx, &ses.UpdateConfigurationSetEventDestinationInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v"), EventDestination: &sestypes.EventDestination{MatchingEventTypes: []sestypes.EventType{sestypes.EventTypeSend}, Name: aws.String("harness-Name-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_UpdateConfigurationSetReputationMetricsEnabled.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}, {"Enabled", true}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).UpdateConfigurationSetReputationMetricsEnabled(ctx, &ses.UpdateConfigurationSetReputationMetricsEnabledInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v"), Enabled: true})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_UpdateConfigurationSetSendingEnabled.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}, {"Enabled", true}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).UpdateConfigurationSetSendingEnabled(ctx, &ses.UpdateConfigurationSetSendingEnabledInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v"), Enabled: true})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_UpdateConfigurationSetTrackingOptions.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}, {"TrackingOptions", &sestypes.TrackingOptions{CustomRedirectDomain: aws.String("harness-CustomRedirectDomain-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).UpdateConfigurationSetTrackingOptions(ctx, &ses.UpdateConfigurationSetTrackingOptionsInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v"), TrackingOptions: &sestypes.TrackingOptions{CustomRedirectDomain: aws.String("harness-CustomRedirectDomain-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_UpdateCustomVerificationEmailTemplate.go:1 aws_ses": {[]Arg{{"TemplateName", aws.String("harness-TemplateName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).UpdateCustomVerificationEmailTemplate(ctx, &ses.UpdateCustomVerificationEmailTemplateInput{TemplateName: aws.String("harness-TemplateName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_UpdateReceiptRule.go:1 aws_ses": {[]Arg{{"Rule", &sestypes.ReceiptRule{Name: aws.String("harness-Name-v")}}, {"RuleSetName", aws.String("harness-RuleSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).UpdateReceiptRule(ctx, &ses.UpdateReceiptRuleInput{Rule: &sestypes.ReceiptRule{Name: aws.String("harness-Name-v")}, RuleSetName: aws.String("harness-RuleSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_UpdateTemplate.go:1 aws_ses": {[]Arg{{"Template", &sestypes.Template{TemplateName: aws.String("harness-TemplateName-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).UpdateTemplate(ctx, &ses.UpdateTemplateInput{Template: &sestypes.Template{TemplateName: aws.String("harness-TemplateName-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_VerifyDomainDkim.go:1 aws_ses": {[]Arg{{"Domain", aws.String("harness-Domain-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).VerifyDomainDkim(ctx, &ses.VerifyDomainDkimInput{Domain: aws.String("harness-Domain-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_VerifyDomainIdentity.go:1 aws_ses": {[]Arg{{"Domain", aws.String("harness-Domain-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).VerifyDomainIdentity(ctx, &ses.VerifyDomainIdentityInput{Domain: aws.String("harness-Domain-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_VerifyEmailAddress.go:1 aws_ses": {[]Arg{{"EmailAddress", aws.String("harness-EmailAddress-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).VerifyEmailAddress(ctx, &ses.VerifyEmailAddressInput{EmailAddress: aws.String("harness-EmailAddress-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/ses api_op_VerifyEmailIdentity.go:1 aws_ses": {[]Arg{{"EmailAddress", aws.String("harness-EmailAddress-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := ses.NewFromConfig(cfg).VerifyEmailIdentity(ctx, &ses.VerifyEmailIdentityInput{EmailAddress: aws.String("harness-EmailAddress-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_AssociateEmailIdentityCertificate.go:1 aws_ses": {[]Arg{{"CertificateArn", aws.String("harness-CertificateArn-v")}, {"EmailIdentity", aws.String("harness-EmailIdentity-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).AssociateEmailIdentityCertificate(ctx, &sesv2.AssociateEmailIdentityCertificateInput{CertificateArn: aws.String("harness-CertificateArn-v"), EmailIdentity: aws.String("harness-EmailIdentity-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_BatchGetMetricData.go:1 aws_ses": {[]Arg{{"Queries", []sesv2types.BatchGetMetricDataQuery{sesv2types.BatchGetMetricDataQuery{EndDate: aws.Time(time.Unix(1700000000, 0)), Id: aws.String("harness-Id-v"), Metric: sesv2types.MetricSend, Namespace: sesv2types.MetricNamespaceVdm, StartDate: aws.Time(time.Unix(1700000000, 0))}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).BatchGetMetricData(ctx, &sesv2.BatchGetMetricDataInput{Queries: []sesv2types.BatchGetMetricDataQuery{sesv2types.BatchGetMetricDataQuery{EndDate: aws.Time(time.Unix(1700000000, 0)), Id: aws.String("harness-Id-v"), Metric: sesv2types.MetricSend, Namespace: sesv2types.MetricNamespaceVdm, StartDate: aws.Time(time.Unix(1700000000, 0))}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_CancelExportJob.go:1 aws_ses": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).CancelExportJob(ctx, &sesv2.CancelExportJobInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_CreateConfigurationSet.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).CreateConfigurationSet(ctx, &sesv2.CreateConfigurationSetInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_CreateConfigurationSetEventDestination.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}, {"EventDestination", &sesv2types.EventDestinationDefinition{CloudWatchDestination: &sesv2types.CloudWatchDestination{DimensionConfigurations: []sesv2types.CloudWatchDimensionConfiguration{sesv2types.CloudWatchDimensionConfiguration{DefaultDimensionValue: aws.String("harness-DefaultDimensionValue-v"), DimensionName: aws.String("harness-DimensionName-v"), DimensionValueSource: sesv2types.DimensionValueSourceMessageTag}}}}}, {"EventDestinationName", aws.String("harness-EventDestinationName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).CreateConfigurationSetEventDestination(ctx, &sesv2.CreateConfigurationSetEventDestinationInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v"), EventDestination: &sesv2types.EventDestinationDefinition{CloudWatchDestination: &sesv2types.CloudWatchDestination{DimensionConfigurations: []sesv2types.CloudWatchDimensionConfiguration{sesv2types.CloudWatchDimensionConfiguration{DefaultDimensionValue: aws.String("harness-DefaultDimensionValue-v"), DimensionName: aws.String("harness-DimensionName-v"), DimensionValueSource: sesv2types.DimensionValueSourceMessageTag}}}}, EventDestinationName: aws.String("harness-EventDestinationName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_CreateContact.go:1 aws_ses": {[]Arg{{"ContactListName", aws.String("harness-ContactListName-v")}, {"EmailAddress", aws.String("harness-EmailAddress-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).CreateContact(ctx, &sesv2.CreateContactInput{ContactListName: aws.String("harness-ContactListName-v"), EmailAddress: aws.String("harness-EmailAddress-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_CreateContactList.go:1 aws_ses": {[]Arg{{"ContactListName", aws.String("harness-ContactListName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).CreateContactList(ctx, &sesv2.CreateContactListInput{ContactListName: aws.String("harness-ContactListName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_CreateCustomVerificationEmailTemplate.go:1 aws_ses": {[]Arg{{"FailureRedirectionURL", aws.String("harness-FailureRedirectionURL-v")}, {"FromEmailAddress", aws.String("harness-FromEmailAddress-v")}, {"SuccessRedirectionURL", aws.String("harness-SuccessRedirectionURL-v")}, {"TemplateContent", aws.String("harness-TemplateContent-v")}, {"TemplateName", aws.String("harness-TemplateName-v")}, {"TemplateSubject", aws.String("harness-TemplateSubject-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).CreateCustomVerificationEmailTemplate(ctx, &sesv2.CreateCustomVerificationEmailTemplateInput{FailureRedirectionURL: aws.String("harness-FailureRedirectionURL-v"), FromEmailAddress: aws.String("harness-FromEmailAddress-v"), SuccessRedirectionURL: aws.String("harness-SuccessRedirectionURL-v"), TemplateContent: aws.String("harness-TemplateContent-v"), TemplateName: aws.String("harness-TemplateName-v"), TemplateSubject: aws.String("harness-TemplateSubject-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_CreateDedicatedIpPool.go:1 aws_ses": {[]Arg{{"PoolName", aws.String("harness-PoolName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).CreateDedicatedIpPool(ctx, &sesv2.CreateDedicatedIpPoolInput{PoolName: aws.String("harness-PoolName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_CreateDeliverabilityTestReport.go:1 aws_ses": {[]Arg{{"Content", &sesv2types.EmailContent{Raw: &sesv2types.RawMessage{Data: []byte("harness")}}}, {"FromEmailAddress", aws.String("harness-FromEmailAddress-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).CreateDeliverabilityTestReport(ctx, &sesv2.CreateDeliverabilityTestReportInput{Content: &sesv2types.EmailContent{Raw: &sesv2types.RawMessage{Data: []byte("harness")}}, FromEmailAddress: aws.String("harness-FromEmailAddress-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_CreateEmailIdentity.go:1 aws_ses": {[]Arg{{"EmailIdentity", aws.String("harness-EmailIdentity-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).CreateEmailIdentity(ctx, &sesv2.CreateEmailIdentityInput{EmailIdentity: aws.String("harness-EmailIdentity-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_CreateEmailIdentityPolicy.go:1 aws_ses": {[]Arg{{"EmailIdentity", aws.String("harness-EmailIdentity-v")}, {"Policy", aws.String("harness-Policy-v")}, {"PolicyName", aws.String("harness-PolicyName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).CreateEmailIdentityPolicy(ctx, &sesv2.CreateEmailIdentityPolicyInput{EmailIdentity: aws.String("harness-EmailIdentity-v"), Policy: aws.String("harness-Policy-v"), PolicyName: aws.String("harness-PolicyName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_CreateEmailTemplate.go:1 aws_ses": {[]Arg{{"TemplateContent", &sesv2types.EmailTemplateContent{Html: aws.String("harness-Html-v")}}, {"TemplateName", aws.String("harness-TemplateName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).CreateEmailTemplate(ctx, &sesv2.CreateEmailTemplateInput{TemplateContent: &sesv2types.EmailTemplateContent{Html: aws.String("harness-Html-v")}, TemplateName: aws.String("harness-TemplateName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_CreateExportJob.go:1 aws_ses": {[]Arg{{"ExportDataSource", &sesv2types.ExportDataSource{MessageInsightsDataSource: &sesv2types.MessageInsightsDataSource{EndDate: aws.Time(time.Unix(1700000000, 0)), StartDate: aws.Time(time.Unix(1700000000, 0))}}}, {"ExportDestination", &sesv2types.ExportDestination{DataFormat: sesv2types.DataFormatCsv}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).CreateExportJob(ctx, &sesv2.CreateExportJobInput{ExportDataSource: &sesv2types.ExportDataSource{MessageInsightsDataSource: &sesv2types.MessageInsightsDataSource{EndDate: aws.Time(time.Unix(1700000000, 0)), StartDate: aws.Time(time.Unix(1700000000, 0))}}, ExportDestination: &sesv2types.ExportDestination{DataFormat: sesv2types.DataFormatCsv}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_CreateImportJob.go:1 aws_ses": {[]Arg{{"ImportDataSource", &sesv2types.ImportDataSource{DataFormat: sesv2types.DataFormatCsv, S3Url: aws.String("harness-S3Url-v")}}, {"ImportDestination", &sesv2types.ImportDestination{ContactListDestination: &sesv2types.ContactListDestination{ContactListImportAction: sesv2types.ContactListImportActionDelete, ContactListName: aws.String("harness-ContactListName-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).CreateImportJob(ctx, &sesv2.CreateImportJobInput{ImportDataSource: &sesv2types.ImportDataSource{DataFormat: sesv2types.DataFormatCsv, S3Url: aws.String("harness-S3Url-v")}, ImportDestination: &sesv2types.ImportDestination{ContactListDestination: &sesv2types.ContactListDestination{ContactListImportAction: sesv2types.ContactListImportActionDelete, ContactListName: aws.String("harness-ContactListName-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_CreateMultiRegionEndpoint.go:1 aws_ses": {[]Arg{{"Details", &sesv2types.Details{RoutesDetails: []sesv2types.RouteDetails{sesv2types.RouteDetails{Region: aws.String("harness-Region-v")}}}}, {"EndpointName", aws.String("harness-EndpointName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).CreateMultiRegionEndpoint(ctx, &sesv2.CreateMultiRegionEndpointInput{Details: &sesv2types.Details{RoutesDetails: []sesv2types.RouteDetails{sesv2types.RouteDetails{Region: aws.String("harness-Region-v")}}}, EndpointName: aws.String("harness-EndpointName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_CreateTenant.go:1 aws_ses": {[]Arg{{"TenantName", aws.String("harness-TenantName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).CreateTenant(ctx, &sesv2.CreateTenantInput{TenantName: aws.String("harness-TenantName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_CreateTenantResourceAssociation.go:1 aws_ses": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}, {"TenantName", aws.String("harness-TenantName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).CreateTenantResourceAssociation(ctx, &sesv2.CreateTenantResourceAssociationInput{ResourceArn: aws.String("harness-ResourceArn-v"), TenantName: aws.String("harness-TenantName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_DeleteConfigurationSet.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).DeleteConfigurationSet(ctx, &sesv2.DeleteConfigurationSetInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_DeleteConfigurationSetEventDestination.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}, {"EventDestinationName", aws.String("harness-EventDestinationName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).DeleteConfigurationSetEventDestination(ctx, &sesv2.DeleteConfigurationSetEventDestinationInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v"), EventDestinationName: aws.String("harness-EventDestinationName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_DeleteContact.go:1 aws_ses": {[]Arg{{"ContactListName", aws.String("harness-ContactListName-v")}, {"EmailAddress", aws.String("harness-EmailAddress-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).DeleteContact(ctx, &sesv2.DeleteContactInput{ContactListName: aws.String("harness-ContactListName-v"), EmailAddress: aws.String("harness-EmailAddress-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_DeleteContactList.go:1 aws_ses": {[]Arg{{"ContactListName", aws.String("harness-ContactListName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).DeleteContactList(ctx, &sesv2.DeleteContactListInput{ContactListName: aws.String("harness-ContactListName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_DeleteCustomVerificationEmailTemplate.go:1 aws_ses": {[]Arg{{"TemplateName", aws.String("harness-TemplateName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).DeleteCustomVerificationEmailTemplate(ctx, &sesv2.DeleteCustomVerificationEmailTemplateInput{TemplateName: aws.String("harness-TemplateName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_DeleteDedicatedIpPool.go:1 aws_ses": {[]Arg{{"PoolName", aws.String("harness-PoolName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).DeleteDedicatedIpPool(ctx, &sesv2.DeleteDedicatedIpPoolInput{PoolName: aws.String("harness-PoolName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_DeleteEmailIdentity.go:1 aws_ses": {[]Arg{{"EmailIdentity", aws.String("harness-EmailIdentity-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).DeleteEmailIdentity(ctx, &sesv2.DeleteEmailIdentityInput{EmailIdentity: aws.String("harness-EmailIdentity-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_DeleteEmailIdentityPolicy.go:1 aws_ses": {[]Arg{{"EmailIdentity", aws.String("harness-EmailIdentity-v")}, {"PolicyName", aws.String("harness-PolicyName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).DeleteEmailIdentityPolicy(ctx, &sesv2.DeleteEmailIdentityPolicyInput{EmailIdentity: aws.String("harness-EmailIdentity-v"), PolicyName: aws.String("harness-PolicyName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_DeleteEmailTemplate.go:1 aws_ses": {[]Arg{{"TemplateName", aws.String("harness-TemplateName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).DeleteEmailTemplate(ctx, &sesv2.DeleteEmailTemplateInput{TemplateName: aws.String("harness-TemplateName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_DeleteMultiRegionEndpoint.go:1 aws_ses": {[]Arg{{"EndpointName", aws.String("harness-EndpointName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).DeleteMultiRegionEndpoint(ctx, &sesv2.DeleteMultiRegionEndpointInput{EndpointName: aws.String("harness-EndpointName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_DeleteSuppressedDestination.go:1 aws_ses": {[]Arg{{"EmailAddress", aws.String("harness-EmailAddress-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).DeleteSuppressedDestination(ctx, &sesv2.DeleteSuppressedDestinationInput{EmailAddress: aws.String("harness-EmailAddress-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_DeleteTenant.go:1 aws_ses": {[]Arg{{"TenantName", aws.String("harness-TenantName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).DeleteTenant(ctx, &sesv2.DeleteTenantInput{TenantName: aws.String("harness-TenantName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_DeleteTenantResourceAssociation.go:1 aws_ses": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}, {"TenantName", aws.String("harness-TenantName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).DeleteTenantResourceAssociation(ctx, &sesv2.DeleteTenantResourceAssociationInput{ResourceArn: aws.String("harness-ResourceArn-v"), TenantName: aws.String("harness-TenantName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_DisassociateEmailIdentityCertificate.go:1 aws_ses": {[]Arg{{"EmailIdentity", aws.String("harness-EmailIdentity-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).DisassociateEmailIdentityCertificate(ctx, &sesv2.DisassociateEmailIdentityCertificateInput{EmailIdentity: aws.String("harness-EmailIdentity-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetAccount.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetAccount(ctx, &sesv2.GetAccountInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetBlacklistReports.go:1 aws_ses": {[]Arg{{"BlacklistItemNames", []string{"harness-BlacklistItemNames-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetBlacklistReports(ctx, &sesv2.GetBlacklistReportsInput{BlacklistItemNames: []string{"harness-BlacklistItemNames-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetConfigurationSet.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetConfigurationSet(ctx, &sesv2.GetConfigurationSetInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetConfigurationSetEventDestinations.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetConfigurationSetEventDestinations(ctx, &sesv2.GetConfigurationSetEventDestinationsInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetContact.go:1 aws_ses": {[]Arg{{"ContactListName", aws.String("harness-ContactListName-v")}, {"EmailAddress", aws.String("harness-EmailAddress-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetContact(ctx, &sesv2.GetContactInput{ContactListName: aws.String("harness-ContactListName-v"), EmailAddress: aws.String("harness-EmailAddress-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetContactList.go:1 aws_ses": {[]Arg{{"ContactListName", aws.String("harness-ContactListName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetContactList(ctx, &sesv2.GetContactListInput{ContactListName: aws.String("harness-ContactListName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetCustomVerificationEmailTemplate.go:1 aws_ses": {[]Arg{{"TemplateName", aws.String("harness-TemplateName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetCustomVerificationEmailTemplate(ctx, &sesv2.GetCustomVerificationEmailTemplateInput{TemplateName: aws.String("harness-TemplateName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetDedicatedIp.go:1 aws_ses": {[]Arg{{"Ip", aws.String("harness-Ip-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetDedicatedIp(ctx, &sesv2.GetDedicatedIpInput{Ip: aws.String("harness-Ip-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetDedicatedIpPool.go:1 aws_ses": {[]Arg{{"PoolName", aws.String("harness-PoolName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetDedicatedIpPool(ctx, &sesv2.GetDedicatedIpPoolInput{PoolName: aws.String("harness-PoolName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetDedicatedIps.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetDedicatedIps(ctx, &sesv2.GetDedicatedIpsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetDeliverabilityDashboardOptions.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetDeliverabilityDashboardOptions(ctx, &sesv2.GetDeliverabilityDashboardOptionsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetDeliverabilityTestReport.go:1 aws_ses": {[]Arg{{"ReportId", aws.String("harness-ReportId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetDeliverabilityTestReport(ctx, &sesv2.GetDeliverabilityTestReportInput{ReportId: aws.String("harness-ReportId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetDomainDeliverabilityCampaign.go:1 aws_ses": {[]Arg{{"CampaignId", aws.String("harness-CampaignId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetDomainDeliverabilityCampaign(ctx, &sesv2.GetDomainDeliverabilityCampaignInput{CampaignId: aws.String("harness-CampaignId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetDomainStatisticsReport.go:1 aws_ses": {[]Arg{{"Domain", aws.String("harness-Domain-v")}, {"EndDate", aws.Time(time.Unix(1700000000, 0))}, {"StartDate", aws.Time(time.Unix(1700000000, 0))}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetDomainStatisticsReport(ctx, &sesv2.GetDomainStatisticsReportInput{Domain: aws.String("harness-Domain-v"), EndDate: aws.Time(time.Unix(1700000000, 0)), StartDate: aws.Time(time.Unix(1700000000, 0))})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetEmailAddressInsights.go:1 aws_ses": {[]Arg{{"EmailAddress", aws.String("harness-EmailAddress-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetEmailAddressInsights(ctx, &sesv2.GetEmailAddressInsightsInput{EmailAddress: aws.String("harness-EmailAddress-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetEmailIdentity.go:1 aws_ses": {[]Arg{{"EmailIdentity", aws.String("harness-EmailIdentity-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetEmailIdentity(ctx, &sesv2.GetEmailIdentityInput{EmailIdentity: aws.String("harness-EmailIdentity-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetEmailIdentityPolicies.go:1 aws_ses": {[]Arg{{"EmailIdentity", aws.String("harness-EmailIdentity-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetEmailIdentityPolicies(ctx, &sesv2.GetEmailIdentityPoliciesInput{EmailIdentity: aws.String("harness-EmailIdentity-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetEmailTemplate.go:1 aws_ses": {[]Arg{{"TemplateName", aws.String("harness-TemplateName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetEmailTemplate(ctx, &sesv2.GetEmailTemplateInput{TemplateName: aws.String("harness-TemplateName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetExportJob.go:1 aws_ses": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetExportJob(ctx, &sesv2.GetExportJobInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetImportJob.go:1 aws_ses": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetImportJob(ctx, &sesv2.GetImportJobInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetMessageInsights.go:1 aws_ses": {[]Arg{{"MessageId", aws.String("harness-MessageId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetMessageInsights(ctx, &sesv2.GetMessageInsightsInput{MessageId: aws.String("harness-MessageId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetMultiRegionEndpoint.go:1 aws_ses": {[]Arg{{"EndpointName", aws.String("harness-EndpointName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetMultiRegionEndpoint(ctx, &sesv2.GetMultiRegionEndpointInput{EndpointName: aws.String("harness-EndpointName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetReputationEntity.go:1 aws_ses": {[]Arg{{"ReputationEntityReference", aws.String("harness-ReputationEntityReference-v")}, {"ReputationEntityType", sesv2types.ReputationEntityTypeResource}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetReputationEntity(ctx, &sesv2.GetReputationEntityInput{ReputationEntityReference: aws.String("harness-ReputationEntityReference-v"), ReputationEntityType: sesv2types.ReputationEntityTypeResource})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetSuppressedDestination.go:1 aws_ses": {[]Arg{{"EmailAddress", aws.String("harness-EmailAddress-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetSuppressedDestination(ctx, &sesv2.GetSuppressedDestinationInput{EmailAddress: aws.String("harness-EmailAddress-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_GetTenant.go:1 aws_ses": {[]Arg{{"TenantName", aws.String("harness-TenantName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).GetTenant(ctx, &sesv2.GetTenantInput{TenantName: aws.String("harness-TenantName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_ListConfigurationSets.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).ListConfigurationSets(ctx, &sesv2.ListConfigurationSetsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_ListContactLists.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).ListContactLists(ctx, &sesv2.ListContactListsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_ListContacts.go:1 aws_ses": {[]Arg{{"ContactListName", aws.String("harness-ContactListName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).ListContacts(ctx, &sesv2.ListContactsInput{ContactListName: aws.String("harness-ContactListName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_ListCustomVerificationEmailTemplates.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).ListCustomVerificationEmailTemplates(ctx, &sesv2.ListCustomVerificationEmailTemplatesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_ListDedicatedIpPools.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).ListDedicatedIpPools(ctx, &sesv2.ListDedicatedIpPoolsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_ListDeliverabilityTestReports.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).ListDeliverabilityTestReports(ctx, &sesv2.ListDeliverabilityTestReportsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_ListDomainDeliverabilityCampaigns.go:1 aws_ses": {[]Arg{{"EndDate", aws.Time(time.Unix(1700000000, 0))}, {"StartDate", aws.Time(time.Unix(1700000000, 0))}, {"SubscribedDomain", aws.String("harness-SubscribedDomain-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).ListDomainDeliverabilityCampaigns(ctx, &sesv2.ListDomainDeliverabilityCampaignsInput{EndDate: aws.Time(time.Unix(1700000000, 0)), StartDate: aws.Time(time.Unix(1700000000, 0)), SubscribedDomain: aws.String("harness-SubscribedDomain-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_ListEmailIdentities.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).ListEmailIdentities(ctx, &sesv2.ListEmailIdentitiesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_ListEmailIdentityCertificates.go:1 aws_ses": {[]Arg{{"EmailIdentity", aws.String("harness-EmailIdentity-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).ListEmailIdentityCertificates(ctx, &sesv2.ListEmailIdentityCertificatesInput{EmailIdentity: aws.String("harness-EmailIdentity-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_ListEmailTemplates.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).ListEmailTemplates(ctx, &sesv2.ListEmailTemplatesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_ListExportJobs.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).ListExportJobs(ctx, &sesv2.ListExportJobsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_ListImportJobs.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).ListImportJobs(ctx, &sesv2.ListImportJobsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_ListMultiRegionEndpoints.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).ListMultiRegionEndpoints(ctx, &sesv2.ListMultiRegionEndpointsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_ListRecommendations.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).ListRecommendations(ctx, &sesv2.ListRecommendationsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_ListReputationEntities.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).ListReputationEntities(ctx, &sesv2.ListReputationEntitiesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_ListResourceTenants.go:1 aws_ses": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).ListResourceTenants(ctx, &sesv2.ListResourceTenantsInput{ResourceArn: aws.String("harness-ResourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_ListSuppressedDestinations.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).ListSuppressedDestinations(ctx, &sesv2.ListSuppressedDestinationsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_ListTagsForResource.go:1 aws_ses": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).ListTagsForResource(ctx, &sesv2.ListTagsForResourceInput{ResourceArn: aws.String("harness-ResourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_ListTenantResources.go:1 aws_ses": {[]Arg{{"TenantName", aws.String("harness-TenantName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).ListTenantResources(ctx, &sesv2.ListTenantResourcesInput{TenantName: aws.String("harness-TenantName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_ListTenants.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).ListTenants(ctx, &sesv2.ListTenantsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutAccountDedicatedIpWarmupAttributes.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutAccountDedicatedIpWarmupAttributes(ctx, &sesv2.PutAccountDedicatedIpWarmupAttributesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutAccountDeliveryAttributes.go:1 aws_ses": {[]Arg{{"SharedPoolDeliveryMode", sesv2types.AccountSharedPoolDeliveryModeGlobal}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutAccountDeliveryAttributes(ctx, &sesv2.PutAccountDeliveryAttributesInput{SharedPoolDeliveryMode: sesv2types.AccountSharedPoolDeliveryModeGlobal})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutAccountDetails.go:1 aws_ses": {[]Arg{{"MailType", sesv2types.MailTypeMarketing}, {"WebsiteURL", aws.String("harness-WebsiteURL-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutAccountDetails(ctx, &sesv2.PutAccountDetailsInput{MailType: sesv2types.MailTypeMarketing, WebsiteURL: aws.String("harness-WebsiteURL-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutAccountPricingAttributes.go:1 aws_ses": {[]Arg{{"Plan", sesv2types.PricingPlanNone}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutAccountPricingAttributes(ctx, &sesv2.PutAccountPricingAttributesInput{Plan: sesv2types.PricingPlanNone})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutAccountSendingAttributes.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutAccountSendingAttributes(ctx, &sesv2.PutAccountSendingAttributesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutAccountSuppressionAttributes.go:1 aws_ses": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutAccountSuppressionAttributes(ctx, &sesv2.PutAccountSuppressionAttributesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutAccountVdmAttributes.go:1 aws_ses": {[]Arg{{"VdmAttributes", &sesv2types.VdmAttributes{VdmEnabled: sesv2types.FeatureStatusEnabled}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutAccountVdmAttributes(ctx, &sesv2.PutAccountVdmAttributesInput{VdmAttributes: &sesv2types.VdmAttributes{VdmEnabled: sesv2types.FeatureStatusEnabled}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutConfigurationSetArchivingOptions.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutConfigurationSetArchivingOptions(ctx, &sesv2.PutConfigurationSetArchivingOptionsInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutConfigurationSetDeliveryOptions.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutConfigurationSetDeliveryOptions(ctx, &sesv2.PutConfigurationSetDeliveryOptionsInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutConfigurationSetReputationOptions.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutConfigurationSetReputationOptions(ctx, &sesv2.PutConfigurationSetReputationOptionsInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutConfigurationSetSendingOptions.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutConfigurationSetSendingOptions(ctx, &sesv2.PutConfigurationSetSendingOptionsInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutConfigurationSetSuppressionOptions.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutConfigurationSetSuppressionOptions(ctx, &sesv2.PutConfigurationSetSuppressionOptionsInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutConfigurationSetTrackingOptions.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutConfigurationSetTrackingOptions(ctx, &sesv2.PutConfigurationSetTrackingOptionsInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutConfigurationSetVdmOptions.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutConfigurationSetVdmOptions(ctx, &sesv2.PutConfigurationSetVdmOptionsInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutDedicatedIpInPool.go:1 aws_ses": {[]Arg{{"DestinationPoolName", aws.String("harness-DestinationPoolName-v")}, {"Ip", aws.String("harness-Ip-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutDedicatedIpInPool(ctx, &sesv2.PutDedicatedIpInPoolInput{DestinationPoolName: aws.String("harness-DestinationPoolName-v"), Ip: aws.String("harness-Ip-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutDedicatedIpPoolScalingAttributes.go:1 aws_ses": {[]Arg{{"PoolName", aws.String("harness-PoolName-v")}, {"ScalingMode", sesv2types.ScalingModeStandard}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutDedicatedIpPoolScalingAttributes(ctx, &sesv2.PutDedicatedIpPoolScalingAttributesInput{PoolName: aws.String("harness-PoolName-v"), ScalingMode: sesv2types.ScalingModeStandard})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutDedicatedIpWarmupAttributes.go:1 aws_ses": {[]Arg{{"Ip", aws.String("harness-Ip-v")}, {"WarmupPercentage", aws.Int32(1)}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutDedicatedIpWarmupAttributes(ctx, &sesv2.PutDedicatedIpWarmupAttributesInput{Ip: aws.String("harness-Ip-v"), WarmupPercentage: aws.Int32(1)})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutDeliverabilityDashboardOption.go:1 aws_ses": {[]Arg{{"DashboardEnabled", true}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutDeliverabilityDashboardOption(ctx, &sesv2.PutDeliverabilityDashboardOptionInput{DashboardEnabled: true})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutEmailIdentityConfigurationSetAttributes.go:1 aws_ses": {[]Arg{{"EmailIdentity", aws.String("harness-EmailIdentity-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutEmailIdentityConfigurationSetAttributes(ctx, &sesv2.PutEmailIdentityConfigurationSetAttributesInput{EmailIdentity: aws.String("harness-EmailIdentity-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutEmailIdentityDkimAttributes.go:1 aws_ses": {[]Arg{{"EmailIdentity", aws.String("harness-EmailIdentity-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutEmailIdentityDkimAttributes(ctx, &sesv2.PutEmailIdentityDkimAttributesInput{EmailIdentity: aws.String("harness-EmailIdentity-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutEmailIdentityDkimSigningAttributes.go:1 aws_ses": {[]Arg{{"EmailIdentity", aws.String("harness-EmailIdentity-v")}, {"SigningAttributesOrigin", sesv2types.DkimSigningAttributesOriginAwsSes}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutEmailIdentityDkimSigningAttributes(ctx, &sesv2.PutEmailIdentityDkimSigningAttributesInput{EmailIdentity: aws.String("harness-EmailIdentity-v"), SigningAttributesOrigin: sesv2types.DkimSigningAttributesOriginAwsSes})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutEmailIdentityFeedbackAttributes.go:1 aws_ses": {[]Arg{{"EmailIdentity", aws.String("harness-EmailIdentity-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutEmailIdentityFeedbackAttributes(ctx, &sesv2.PutEmailIdentityFeedbackAttributesInput{EmailIdentity: aws.String("harness-EmailIdentity-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutEmailIdentityMailFromAttributes.go:1 aws_ses": {[]Arg{{"EmailIdentity", aws.String("harness-EmailIdentity-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutEmailIdentityMailFromAttributes(ctx, &sesv2.PutEmailIdentityMailFromAttributesInput{EmailIdentity: aws.String("harness-EmailIdentity-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutSuppressedDestination.go:1 aws_ses": {[]Arg{{"EmailAddress", aws.String("harness-EmailAddress-v")}, {"Reason", sesv2types.SuppressionListReasonBounce}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutSuppressedDestination(ctx, &sesv2.PutSuppressedDestinationInput{EmailAddress: aws.String("harness-EmailAddress-v"), Reason: sesv2types.SuppressionListReasonBounce})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_PutTenantSuppressionAttributes.go:1 aws_ses": {[]Arg{{"TenantName", aws.String("harness-TenantName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).PutTenantSuppressionAttributes(ctx, &sesv2.PutTenantSuppressionAttributesInput{TenantName: aws.String("harness-TenantName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_SendBulkEmail.go:1 aws_ses": {[]Arg{{"BulkEmailEntries", []sesv2types.BulkEmailEntry{sesv2types.BulkEmailEntry{Destination: &sesv2types.Destination{BccAddresses: []string{"harness-BccAddresses-v"}}}}}, {"DefaultContent", &sesv2types.BulkEmailContent{Template: &sesv2types.Template{Attachments: []sesv2types.Attachment{sesv2types.Attachment{FileName: aws.String("harness-FileName-v"), RawContent: []byte("harness")}}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).SendBulkEmail(ctx, &sesv2.SendBulkEmailInput{BulkEmailEntries: []sesv2types.BulkEmailEntry{sesv2types.BulkEmailEntry{Destination: &sesv2types.Destination{BccAddresses: []string{"harness-BccAddresses-v"}}}}, DefaultContent: &sesv2types.BulkEmailContent{Template: &sesv2types.Template{Attachments: []sesv2types.Attachment{sesv2types.Attachment{FileName: aws.String("harness-FileName-v"), RawContent: []byte("harness")}}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_SendCustomVerificationEmail.go:1 aws_ses": {[]Arg{{"EmailAddress", aws.String("harness-EmailAddress-v")}, {"TemplateName", aws.String("harness-TemplateName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).SendCustomVerificationEmail(ctx, &sesv2.SendCustomVerificationEmailInput{EmailAddress: aws.String("harness-EmailAddress-v"), TemplateName: aws.String("harness-TemplateName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_SendEmail.go:1 aws_ses": {[]Arg{{"Content", &sesv2types.EmailContent{Raw: &sesv2types.RawMessage{Data: []byte("harness")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).SendEmail(ctx, &sesv2.SendEmailInput{Content: &sesv2types.EmailContent{Raw: &sesv2types.RawMessage{Data: []byte("harness")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_TagResource.go:1 aws_ses": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}, {"Tags", []sesv2types.Tag{sesv2types.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).TagResource(ctx, &sesv2.TagResourceInput{ResourceArn: aws.String("harness-ResourceArn-v"), Tags: []sesv2types.Tag{sesv2types.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_TestRenderEmailTemplate.go:1 aws_ses": {[]Arg{{"TemplateData", aws.String("harness-TemplateData-v")}, {"TemplateName", aws.String("harness-TemplateName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).TestRenderEmailTemplate(ctx, &sesv2.TestRenderEmailTemplateInput{TemplateData: aws.String("harness-TemplateData-v"), TemplateName: aws.String("harness-TemplateName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_UntagResource.go:1 aws_ses": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}, {"TagKeys", []string{"harness-TagKeys-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).UntagResource(ctx, &sesv2.UntagResourceInput{ResourceArn: aws.String("harness-ResourceArn-v"), TagKeys: []string{"harness-TagKeys-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_UpdateConfigurationSet.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).UpdateConfigurationSet(ctx, &sesv2.UpdateConfigurationSetInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_UpdateConfigurationSetEventDestination.go:1 aws_ses": {[]Arg{{"ConfigurationSetName", aws.String("harness-ConfigurationSetName-v")}, {"EventDestination", &sesv2types.EventDestinationDefinition{CloudWatchDestination: &sesv2types.CloudWatchDestination{DimensionConfigurations: []sesv2types.CloudWatchDimensionConfiguration{sesv2types.CloudWatchDimensionConfiguration{DefaultDimensionValue: aws.String("harness-DefaultDimensionValue-v"), DimensionName: aws.String("harness-DimensionName-v"), DimensionValueSource: sesv2types.DimensionValueSourceMessageTag}}}}}, {"EventDestinationName", aws.String("harness-EventDestinationName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).UpdateConfigurationSetEventDestination(ctx, &sesv2.UpdateConfigurationSetEventDestinationInput{ConfigurationSetName: aws.String("harness-ConfigurationSetName-v"), EventDestination: &sesv2types.EventDestinationDefinition{CloudWatchDestination: &sesv2types.CloudWatchDestination{DimensionConfigurations: []sesv2types.CloudWatchDimensionConfiguration{sesv2types.CloudWatchDimensionConfiguration{DefaultDimensionValue: aws.String("harness-DefaultDimensionValue-v"), DimensionName: aws.String("harness-DimensionName-v"), DimensionValueSource: sesv2types.DimensionValueSourceMessageTag}}}}, EventDestinationName: aws.String("harness-EventDestinationName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_UpdateContact.go:1 aws_ses": {[]Arg{{"ContactListName", aws.String("harness-ContactListName-v")}, {"EmailAddress", aws.String("harness-EmailAddress-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).UpdateContact(ctx, &sesv2.UpdateContactInput{ContactListName: aws.String("harness-ContactListName-v"), EmailAddress: aws.String("harness-EmailAddress-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_UpdateContactList.go:1 aws_ses": {[]Arg{{"ContactListName", aws.String("harness-ContactListName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).UpdateContactList(ctx, &sesv2.UpdateContactListInput{ContactListName: aws.String("harness-ContactListName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_UpdateCustomVerificationEmailTemplate.go:1 aws_ses": {[]Arg{{"FailureRedirectionURL", aws.String("harness-FailureRedirectionURL-v")}, {"FromEmailAddress", aws.String("harness-FromEmailAddress-v")}, {"SuccessRedirectionURL", aws.String("harness-SuccessRedirectionURL-v")}, {"TemplateContent", aws.String("harness-TemplateContent-v")}, {"TemplateName", aws.String("harness-TemplateName-v")}, {"TemplateSubject", aws.String("harness-TemplateSubject-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).UpdateCustomVerificationEmailTemplate(ctx, &sesv2.UpdateCustomVerificationEmailTemplateInput{FailureRedirectionURL: aws.String("harness-FailureRedirectionURL-v"), FromEmailAddress: aws.String("harness-FromEmailAddress-v"), SuccessRedirectionURL: aws.String("harness-SuccessRedirectionURL-v"), TemplateContent: aws.String("harness-TemplateContent-v"), TemplateName: aws.String("harness-TemplateName-v"), TemplateSubject: aws.String("harness-TemplateSubject-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_UpdateEmailIdentityPolicy.go:1 aws_ses": {[]Arg{{"EmailIdentity", aws.String("harness-EmailIdentity-v")}, {"Policy", aws.String("harness-Policy-v")}, {"PolicyName", aws.String("harness-PolicyName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).UpdateEmailIdentityPolicy(ctx, &sesv2.UpdateEmailIdentityPolicyInput{EmailIdentity: aws.String("harness-EmailIdentity-v"), Policy: aws.String("harness-Policy-v"), PolicyName: aws.String("harness-PolicyName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_UpdateEmailTemplate.go:1 aws_ses": {[]Arg{{"TemplateContent", &sesv2types.EmailTemplateContent{Html: aws.String("harness-Html-v")}}, {"TemplateName", aws.String("harness-TemplateName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).UpdateEmailTemplate(ctx, &sesv2.UpdateEmailTemplateInput{TemplateContent: &sesv2types.EmailTemplateContent{Html: aws.String("harness-Html-v")}, TemplateName: aws.String("harness-TemplateName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_UpdateReputationEntityCustomerManagedStatus.go:1 aws_ses": {[]Arg{{"ReputationEntityReference", aws.String("harness-ReputationEntityReference-v")}, {"ReputationEntityType", sesv2types.ReputationEntityTypeResource}, {"SendingStatus", sesv2types.SendingStatusEnabled}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).UpdateReputationEntityCustomerManagedStatus(ctx, &sesv2.UpdateReputationEntityCustomerManagedStatusInput{ReputationEntityReference: aws.String("harness-ReputationEntityReference-v"), ReputationEntityType: sesv2types.ReputationEntityTypeResource, SendingStatus: sesv2types.SendingStatusEnabled})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sesv2 api_op_UpdateReputationEntityPolicy.go:1 aws_ses": {[]Arg{{"ReputationEntityPolicy", aws.String("harness-ReputationEntityPolicy-v")}, {"ReputationEntityReference", aws.String("harness-ReputationEntityReference-v")}, {"ReputationEntityType", sesv2types.ReputationEntityTypeResource}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sesv2.NewFromConfig(cfg).UpdateReputationEntityPolicy(ctx, &sesv2.UpdateReputationEntityPolicyInput{ReputationEntityPolicy: aws.String("harness-ReputationEntityPolicy-v"), ReputationEntityReference: aws.String("harness-ReputationEntityReference-v"), ReputationEntityType: sesv2types.ReputationEntityTypeResource})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_AddPermission.go:1 aws_sns": {[]Arg{{"AWSAccountId", []string{"harness-AWSAccountId-v"}}, {"ActionName", []string{"harness-ActionName-v"}}, {"Label", aws.String("harness-Label-v")}, {"TopicArn", aws.String("harness-TopicArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).AddPermission(ctx, &sns.AddPermissionInput{AWSAccountId: []string{"harness-AWSAccountId-v"}, ActionName: []string{"harness-ActionName-v"}, Label: aws.String("harness-Label-v"), TopicArn: aws.String("harness-TopicArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_CheckIfPhoneNumberIsOptedOut.go:1 aws_sns": {[]Arg{{"PhoneNumber", aws.String("harness-PhoneNumber-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).CheckIfPhoneNumberIsOptedOut(ctx, &sns.CheckIfPhoneNumberIsOptedOutInput{PhoneNumber: aws.String("harness-PhoneNumber-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_ConfirmSubscription.go:1 aws_sns": {[]Arg{{"Token", aws.String("harness-Token-v")}, {"TopicArn", aws.String("harness-TopicArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).ConfirmSubscription(ctx, &sns.ConfirmSubscriptionInput{Token: aws.String("harness-Token-v"), TopicArn: aws.String("harness-TopicArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_CreatePlatformApplication.go:1 aws_sns": {[]Arg{{"Attributes", map[string]string{"harness-Attributes-v": "harness-Attributes-v"}}, {"Name", aws.String("harness-Name-v")}, {"Platform", aws.String("harness-Platform-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).CreatePlatformApplication(ctx, &sns.CreatePlatformApplicationInput{Attributes: map[string]string{"harness-Attributes-v": "harness-Attributes-v"}, Name: aws.String("harness-Name-v"), Platform: aws.String("harness-Platform-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_CreatePlatformEndpoint.go:1 aws_sns": {[]Arg{{"PlatformApplicationArn", aws.String("harness-PlatformApplicationArn-v")}, {"Token", aws.String("harness-Token-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).CreatePlatformEndpoint(ctx, &sns.CreatePlatformEndpointInput{PlatformApplicationArn: aws.String("harness-PlatformApplicationArn-v"), Token: aws.String("harness-Token-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_CreateSMSSandboxPhoneNumber.go:1 aws_sns": {[]Arg{{"PhoneNumber", aws.String("harness-PhoneNumber-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).CreateSMSSandboxPhoneNumber(ctx, &sns.CreateSMSSandboxPhoneNumberInput{PhoneNumber: aws.String("harness-PhoneNumber-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_CreateTopic.go:1 aws_sns": {[]Arg{{"Name", aws.String("harness-Name-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).CreateTopic(ctx, &sns.CreateTopicInput{Name: aws.String("harness-Name-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_DeleteEndpoint.go:1 aws_sns": {[]Arg{{"EndpointArn", aws.String("harness-EndpointArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).DeleteEndpoint(ctx, &sns.DeleteEndpointInput{EndpointArn: aws.String("harness-EndpointArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_DeletePlatformApplication.go:1 aws_sns": {[]Arg{{"PlatformApplicationArn", aws.String("harness-PlatformApplicationArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).DeletePlatformApplication(ctx, &sns.DeletePlatformApplicationInput{PlatformApplicationArn: aws.String("harness-PlatformApplicationArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_DeleteSMSSandboxPhoneNumber.go:1 aws_sns": {[]Arg{{"PhoneNumber", aws.String("harness-PhoneNumber-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).DeleteSMSSandboxPhoneNumber(ctx, &sns.DeleteSMSSandboxPhoneNumberInput{PhoneNumber: aws.String("harness-PhoneNumber-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_DeleteTopic.go:1 aws_sns": {[]Arg{{"TopicArn", aws.String("harness-TopicArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).DeleteTopic(ctx, &sns.DeleteTopicInput{TopicArn: aws.String("harness-TopicArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_GetDataProtectionPolicy.go:1 aws_sns": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).GetDataProtectionPolicy(ctx, &sns.GetDataProtectionPolicyInput{ResourceArn: aws.String("harness-ResourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_GetEndpointAttributes.go:1 aws_sns": {[]Arg{{"EndpointArn", aws.String("harness-EndpointArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).GetEndpointAttributes(ctx, &sns.GetEndpointAttributesInput{EndpointArn: aws.String("harness-EndpointArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_GetPlatformApplicationAttributes.go:1 aws_sns": {[]Arg{{"PlatformApplicationArn", aws.String("harness-PlatformApplicationArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).GetPlatformApplicationAttributes(ctx, &sns.GetPlatformApplicationAttributesInput{PlatformApplicationArn: aws.String("harness-PlatformApplicationArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_GetSMSAttributes.go:1 aws_sns": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).GetSMSAttributes(ctx, &sns.GetSMSAttributesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_GetSMSSandboxAccountStatus.go:1 aws_sns": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).GetSMSSandboxAccountStatus(ctx, &sns.GetSMSSandboxAccountStatusInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_GetSubscriptionAttributes.go:1 aws_sns": {[]Arg{{"SubscriptionArn", aws.String("harness-SubscriptionArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).GetSubscriptionAttributes(ctx, &sns.GetSubscriptionAttributesInput{SubscriptionArn: aws.String("harness-SubscriptionArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_GetTopicAttributes.go:1 aws_sns": {[]Arg{{"TopicArn", aws.String("harness-TopicArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).GetTopicAttributes(ctx, &sns.GetTopicAttributesInput{TopicArn: aws.String("harness-TopicArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_ListEndpointsByPlatformApplication.go:1 aws_sns": {[]Arg{{"PlatformApplicationArn", aws.String("harness-PlatformApplicationArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).ListEndpointsByPlatformApplication(ctx, &sns.ListEndpointsByPlatformApplicationInput{PlatformApplicationArn: aws.String("harness-PlatformApplicationArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_ListOriginationNumbers.go:1 aws_sns": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).ListOriginationNumbers(ctx, &sns.ListOriginationNumbersInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_ListPhoneNumbersOptedOut.go:1 aws_sns": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).ListPhoneNumbersOptedOut(ctx, &sns.ListPhoneNumbersOptedOutInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_ListPlatformApplications.go:1 aws_sns": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).ListPlatformApplications(ctx, &sns.ListPlatformApplicationsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_ListSMSSandboxPhoneNumbers.go:1 aws_sns": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).ListSMSSandboxPhoneNumbers(ctx, &sns.ListSMSSandboxPhoneNumbersInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_ListSubscriptions.go:1 aws_sns": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).ListSubscriptions(ctx, &sns.ListSubscriptionsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_ListSubscriptionsByTopic.go:1 aws_sns": {[]Arg{{"TopicArn", aws.String("harness-TopicArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).ListSubscriptionsByTopic(ctx, &sns.ListSubscriptionsByTopicInput{TopicArn: aws.String("harness-TopicArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_ListTagsForResource.go:1 aws_sns": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).ListTagsForResource(ctx, &sns.ListTagsForResourceInput{ResourceArn: aws.String("harness-ResourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_ListTopics.go:1 aws_sns": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).ListTopics(ctx, &sns.ListTopicsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_OptInPhoneNumber.go:1 aws_sns": {[]Arg{{"PhoneNumber", aws.String("harness-PhoneNumber-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).OptInPhoneNumber(ctx, &sns.OptInPhoneNumberInput{PhoneNumber: aws.String("harness-PhoneNumber-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_Publish.go:1 aws_sns": {[]Arg{{"Message", aws.String("harness-Message-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).Publish(ctx, &sns.PublishInput{Message: aws.String("harness-Message-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_PublishBatch.go:1 aws_sns": {[]Arg{{"PublishBatchRequestEntries", []snstypes.PublishBatchRequestEntry{snstypes.PublishBatchRequestEntry{Id: aws.String("harness-Id-v"), Message: aws.String("harness-Message-v")}}}, {"TopicArn", aws.String("harness-TopicArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).PublishBatch(ctx, &sns.PublishBatchInput{PublishBatchRequestEntries: []snstypes.PublishBatchRequestEntry{snstypes.PublishBatchRequestEntry{Id: aws.String("harness-Id-v"), Message: aws.String("harness-Message-v")}}, TopicArn: aws.String("harness-TopicArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_PutDataProtectionPolicy.go:1 aws_sns": {[]Arg{{"DataProtectionPolicy", aws.String("harness-DataProtectionPolicy-v")}, {"ResourceArn", aws.String("harness-ResourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).PutDataProtectionPolicy(ctx, &sns.PutDataProtectionPolicyInput{DataProtectionPolicy: aws.String("harness-DataProtectionPolicy-v"), ResourceArn: aws.String("harness-ResourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_RemovePermission.go:1 aws_sns": {[]Arg{{"Label", aws.String("harness-Label-v")}, {"TopicArn", aws.String("harness-TopicArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).RemovePermission(ctx, &sns.RemovePermissionInput{Label: aws.String("harness-Label-v"), TopicArn: aws.String("harness-TopicArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_SetEndpointAttributes.go:1 aws_sns": {[]Arg{{"Attributes", map[string]string{"harness-Attributes-v": "harness-Attributes-v"}}, {"EndpointArn", aws.String("harness-EndpointArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).SetEndpointAttributes(ctx, &sns.SetEndpointAttributesInput{Attributes: map[string]string{"harness-Attributes-v": "harness-Attributes-v"}, EndpointArn: aws.String("harness-EndpointArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_SetPlatformApplicationAttributes.go:1 aws_sns": {[]Arg{{"Attributes", map[string]string{"harness-Attributes-v": "harness-Attributes-v"}}, {"PlatformApplicationArn", aws.String("harness-PlatformApplicationArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).SetPlatformApplicationAttributes(ctx, &sns.SetPlatformApplicationAttributesInput{Attributes: map[string]string{"harness-Attributes-v": "harness-Attributes-v"}, PlatformApplicationArn: aws.String("harness-PlatformApplicationArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_SetSMSAttributes.go:1 aws_sns": {[]Arg{{"Attributes", map[string]string{"harness-Attributes-v": "harness-Attributes-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).SetSMSAttributes(ctx, &sns.SetSMSAttributesInput{Attributes: map[string]string{"harness-Attributes-v": "harness-Attributes-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_SetSubscriptionAttributes.go:1 aws_sns": {[]Arg{{"AttributeName", aws.String("harness-AttributeName-v")}, {"SubscriptionArn", aws.String("harness-SubscriptionArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).SetSubscriptionAttributes(ctx, &sns.SetSubscriptionAttributesInput{AttributeName: aws.String("harness-AttributeName-v"), SubscriptionArn: aws.String("harness-SubscriptionArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_SetTopicAttributes.go:1 aws_sns": {[]Arg{{"AttributeName", aws.String("harness-AttributeName-v")}, {"TopicArn", aws.String("harness-TopicArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).SetTopicAttributes(ctx, &sns.SetTopicAttributesInput{AttributeName: aws.String("harness-AttributeName-v"), TopicArn: aws.String("harness-TopicArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_Subscribe.go:1 aws_sns": {[]Arg{{"Protocol", aws.String("harness-Protocol-v")}, {"TopicArn", aws.String("harness-TopicArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).Subscribe(ctx, &sns.SubscribeInput{Protocol: aws.String("harness-Protocol-v"), TopicArn: aws.String("harness-TopicArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_TagResource.go:1 aws_sns": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}, {"Tags", []snstypes.Tag{snstypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).TagResource(ctx, &sns.TagResourceInput{ResourceArn: aws.String("harness-ResourceArn-v"), Tags: []snstypes.Tag{snstypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_Unsubscribe.go:1 aws_sns": {[]Arg{{"SubscriptionArn", aws.String("harness-SubscriptionArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).Unsubscribe(ctx, &sns.UnsubscribeInput{SubscriptionArn: aws.String("harness-SubscriptionArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_UntagResource.go:1 aws_sns": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}, {"TagKeys", []string{"harness-TagKeys-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).UntagResource(ctx, &sns.UntagResourceInput{ResourceArn: aws.String("harness-ResourceArn-v"), TagKeys: []string{"harness-TagKeys-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sns api_op_VerifySMSSandboxPhoneNumber.go:1 aws_sns": {[]Arg{{"OneTimePassword", aws.String("harness-OneTimePassword-v")}, {"PhoneNumber", aws.String("harness-PhoneNumber-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sns.NewFromConfig(cfg).VerifySMSSandboxPhoneNumber(ctx, &sns.VerifySMSSandboxPhoneNumberInput{OneTimePassword: aws.String("harness-OneTimePassword-v"), PhoneNumber: aws.String("harness-PhoneNumber-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_AddPermission.go:1 aws_sqs": {[]Arg{{"AWSAccountIds", []string{"harness-AWSAccountIds-v"}}, {"Actions", []string{"harness-Actions-v"}}, {"Label", aws.String("harness-Label-v")}, {"QueueUrl", aws.String("harness-QueueUrl-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).AddPermission(ctx, &sqs.AddPermissionInput{AWSAccountIds: []string{"harness-AWSAccountIds-v"}, Actions: []string{"harness-Actions-v"}, Label: aws.String("harness-Label-v"), QueueUrl: aws.String("harness-QueueUrl-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_CancelMessageMoveTask.go:1 aws_sqs": {[]Arg{{"TaskHandle", aws.String("harness-TaskHandle-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).CancelMessageMoveTask(ctx, &sqs.CancelMessageMoveTaskInput{TaskHandle: aws.String("harness-TaskHandle-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_ChangeMessageVisibility.go:1 aws_sqs": {[]Arg{{"QueueUrl", aws.String("harness-QueueUrl-v")}, {"ReceiptHandle", aws.String("harness-ReceiptHandle-v")}, {"VisibilityTimeout", 1}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).ChangeMessageVisibility(ctx, &sqs.ChangeMessageVisibilityInput{QueueUrl: aws.String("harness-QueueUrl-v"), ReceiptHandle: aws.String("harness-ReceiptHandle-v"), VisibilityTimeout: 1})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_ChangeMessageVisibilityBatch.go:1 aws_sqs": {[]Arg{{"Entries", []sqstypes.ChangeMessageVisibilityBatchRequestEntry{sqstypes.ChangeMessageVisibilityBatchRequestEntry{Id: aws.String("harness-Id-v"), ReceiptHandle: aws.String("harness-ReceiptHandle-v"), VisibilityTimeout: 1}}}, {"QueueUrl", aws.String("harness-QueueUrl-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).ChangeMessageVisibilityBatch(ctx, &sqs.ChangeMessageVisibilityBatchInput{Entries: []sqstypes.ChangeMessageVisibilityBatchRequestEntry{sqstypes.ChangeMessageVisibilityBatchRequestEntry{Id: aws.String("harness-Id-v"), ReceiptHandle: aws.String("harness-ReceiptHandle-v"), VisibilityTimeout: 1}}, QueueUrl: aws.String("harness-QueueUrl-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_CreateQueue.go:1 aws_sqs": {[]Arg{{"QueueName", aws.String("harness-QueueName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).CreateQueue(ctx, &sqs.CreateQueueInput{QueueName: aws.String("harness-QueueName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_DeleteMessage.go:1 aws_sqs": {[]Arg{{"QueueUrl", aws.String("harness-QueueUrl-v")}, {"ReceiptHandle", aws.String("harness-ReceiptHandle-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).DeleteMessage(ctx, &sqs.DeleteMessageInput{QueueUrl: aws.String("harness-QueueUrl-v"), ReceiptHandle: aws.String("harness-ReceiptHandle-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_DeleteMessageBatch.go:1 aws_sqs": {[]Arg{{"Entries", []sqstypes.DeleteMessageBatchRequestEntry{sqstypes.DeleteMessageBatchRequestEntry{Id: aws.String("harness-Id-v"), ReceiptHandle: aws.String("harness-ReceiptHandle-v")}}}, {"QueueUrl", aws.String("harness-QueueUrl-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).DeleteMessageBatch(ctx, &sqs.DeleteMessageBatchInput{Entries: []sqstypes.DeleteMessageBatchRequestEntry{sqstypes.DeleteMessageBatchRequestEntry{Id: aws.String("harness-Id-v"), ReceiptHandle: aws.String("harness-ReceiptHandle-v")}}, QueueUrl: aws.String("harness-QueueUrl-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_DeleteQueue.go:1 aws_sqs": {[]Arg{{"QueueUrl", aws.String("harness-QueueUrl-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).DeleteQueue(ctx, &sqs.DeleteQueueInput{QueueUrl: aws.String("harness-QueueUrl-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_GetQueueAttributes.go:1 aws_sqs": {[]Arg{{"QueueUrl", aws.String("harness-QueueUrl-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).GetQueueAttributes(ctx, &sqs.GetQueueAttributesInput{QueueUrl: aws.String("harness-QueueUrl-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_GetQueueUrl.go:1 aws_sqs": {[]Arg{{"QueueName", aws.String("harness-QueueName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).GetQueueUrl(ctx, &sqs.GetQueueUrlInput{QueueName: aws.String("harness-QueueName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_ListDeadLetterSourceQueues.go:1 aws_sqs": {[]Arg{{"QueueUrl", aws.String("harness-QueueUrl-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).ListDeadLetterSourceQueues(ctx, &sqs.ListDeadLetterSourceQueuesInput{QueueUrl: aws.String("harness-QueueUrl-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_ListMessageMoveTasks.go:1 aws_sqs": {[]Arg{{"SourceArn", aws.String("harness-SourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).ListMessageMoveTasks(ctx, &sqs.ListMessageMoveTasksInput{SourceArn: aws.String("harness-SourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_ListQueueTags.go:1 aws_sqs": {[]Arg{{"QueueUrl", aws.String("harness-QueueUrl-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).ListQueueTags(ctx, &sqs.ListQueueTagsInput{QueueUrl: aws.String("harness-QueueUrl-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_ListQueues.go:1 aws_sqs": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).ListQueues(ctx, &sqs.ListQueuesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_PurgeQueue.go:1 aws_sqs": {[]Arg{{"QueueUrl", aws.String("harness-QueueUrl-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).PurgeQueue(ctx, &sqs.PurgeQueueInput{QueueUrl: aws.String("harness-QueueUrl-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_ReceiveMessage.go:1 aws_sqs": {[]Arg{{"QueueUrl", aws.String("harness-QueueUrl-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).ReceiveMessage(ctx, &sqs.ReceiveMessageInput{QueueUrl: aws.String("harness-QueueUrl-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_RemovePermission.go:1 aws_sqs": {[]Arg{{"Label", aws.String("harness-Label-v")}, {"QueueUrl", aws.String("harness-QueueUrl-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).RemovePermission(ctx, &sqs.RemovePermissionInput{Label: aws.String("harness-Label-v"), QueueUrl: aws.String("harness-QueueUrl-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_SendMessage.go:1 aws_sqs": {[]Arg{{"MessageBody", aws.String("harness-MessageBody-v")}, {"QueueUrl", aws.String("harness-QueueUrl-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).SendMessage(ctx, &sqs.SendMessageInput{MessageBody: aws.String("harness-MessageBody-v"), QueueUrl: aws.String("harness-QueueUrl-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_SendMessageBatch.go:1 aws_sqs": {[]Arg{{"Entries", []sqstypes.SendMessageBatchRequestEntry{sqstypes.SendMessageBatchRequestEntry{Id: aws.String("harness-Id-v"), MessageBody: aws.String("harness-MessageBody-v")}}}, {"QueueUrl", aws.String("harness-QueueUrl-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).SendMessageBatch(ctx, &sqs.SendMessageBatchInput{Entries: []sqstypes.SendMessageBatchRequestEntry{sqstypes.SendMessageBatchRequestEntry{Id: aws.String("harness-Id-v"), MessageBody: aws.String("harness-MessageBody-v")}}, QueueUrl: aws.String("harness-QueueUrl-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_SetQueueAttributes.go:1 aws_sqs": {[]Arg{{"Attributes", map[string]string{"harness-Attributes-v": "harness-Attributes-v"}}, {"QueueUrl", aws.String("harness-QueueUrl-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).SetQueueAttributes(ctx, &sqs.SetQueueAttributesInput{Attributes: map[string]string{"harness-Attributes-v": "harness-Attributes-v"}, QueueUrl: aws.String("harness-QueueUrl-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_StartMessageMoveTask.go:1 aws_sqs": {[]Arg{{"SourceArn", aws.String("harness-SourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).StartMessageMoveTask(ctx, &sqs.StartMessageMoveTaskInput{SourceArn: aws.String("harness-SourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_TagQueue.go:1 aws_sqs": {[]Arg{{"QueueUrl", aws.String("harness-QueueUrl-v")}, {"Tags", map[string]string{"harness-Tags-v": "harness-Tags-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).TagQueue(ctx, &sqs.TagQueueInput{QueueUrl: aws.String("harness-QueueUrl-v"), Tags: map[string]string{"harness-Tags-v": "harness-Tags-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/sqs api_op_UntagQueue.go:1 aws_sqs": {[]Arg{{"QueueUrl", aws.String("harness-QueueUrl-v")}, {"TagKeys", []string{"harness-TagKeys-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := sqs.NewFromConfig(cfg).UntagQueue(ctx, &sqs.UntagQueueInput{QueueUrl: aws.String("harness-QueueUrl-v"), TagKeys: []string{"harness-TagKeys-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_AnalyzeDocument.go:1 aws_textract": {[]Arg{{"Document", &textracttypes.Document{Bytes: []byte("harness")}}, {"FeatureTypes", []textracttypes.FeatureType{textracttypes.FeatureTypeTables}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).AnalyzeDocument(ctx, &textract.AnalyzeDocumentInput{Document: &textracttypes.Document{Bytes: []byte("harness")}, FeatureTypes: []textracttypes.FeatureType{textracttypes.FeatureTypeTables}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_AnalyzeExpense.go:1 aws_textract": {[]Arg{{"Document", &textracttypes.Document{Bytes: []byte("harness")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).AnalyzeExpense(ctx, &textract.AnalyzeExpenseInput{Document: &textracttypes.Document{Bytes: []byte("harness")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_AnalyzeID.go:1 aws_textract": {[]Arg{{"DocumentPages", []textracttypes.Document{textracttypes.Document{Bytes: []byte("harness")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).AnalyzeID(ctx, &textract.AnalyzeIDInput{DocumentPages: []textracttypes.Document{textracttypes.Document{Bytes: []byte("harness")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_CreateAdapter.go:1 aws_textract": {[]Arg{{"AdapterName", aws.String("harness-AdapterName-v")}, {"FeatureTypes", []textracttypes.FeatureType{textracttypes.FeatureTypeTables}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).CreateAdapter(ctx, &textract.CreateAdapterInput{AdapterName: aws.String("harness-AdapterName-v"), FeatureTypes: []textracttypes.FeatureType{textracttypes.FeatureTypeTables}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_CreateAdapterVersion.go:1 aws_textract": {[]Arg{{"AdapterId", aws.String("harness-AdapterId-v")}, {"DatasetConfig", &textracttypes.AdapterVersionDatasetConfig{ManifestS3Object: &textracttypes.S3Object{Bucket: aws.String("example-bucket")}}}, {"OutputConfig", &textracttypes.OutputConfig{S3Bucket: aws.String("harness-S3Bucket-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).CreateAdapterVersion(ctx, &textract.CreateAdapterVersionInput{AdapterId: aws.String("harness-AdapterId-v"), DatasetConfig: &textracttypes.AdapterVersionDatasetConfig{ManifestS3Object: &textracttypes.S3Object{Bucket: aws.String("example-bucket")}}, OutputConfig: &textracttypes.OutputConfig{S3Bucket: aws.String("harness-S3Bucket-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_DeleteAdapter.go:1 aws_textract": {[]Arg{{"AdapterId", aws.String("harness-AdapterId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).DeleteAdapter(ctx, &textract.DeleteAdapterInput{AdapterId: aws.String("harness-AdapterId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_DeleteAdapterVersion.go:1 aws_textract": {[]Arg{{"AdapterId", aws.String("harness-AdapterId-v")}, {"AdapterVersion", aws.String("harness-AdapterVersion-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).DeleteAdapterVersion(ctx, &textract.DeleteAdapterVersionInput{AdapterId: aws.String("harness-AdapterId-v"), AdapterVersion: aws.String("harness-AdapterVersion-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_DetectDocumentText.go:1 aws_textract": {[]Arg{{"Document", &textracttypes.Document{Bytes: []byte("harness")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).DetectDocumentText(ctx, &textract.DetectDocumentTextInput{Document: &textracttypes.Document{Bytes: []byte("harness")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_GetAdapter.go:1 aws_textract": {[]Arg{{"AdapterId", aws.String("harness-AdapterId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).GetAdapter(ctx, &textract.GetAdapterInput{AdapterId: aws.String("harness-AdapterId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_GetAdapterVersion.go:1 aws_textract": {[]Arg{{"AdapterId", aws.String("harness-AdapterId-v")}, {"AdapterVersion", aws.String("harness-AdapterVersion-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).GetAdapterVersion(ctx, &textract.GetAdapterVersionInput{AdapterId: aws.String("harness-AdapterId-v"), AdapterVersion: aws.String("harness-AdapterVersion-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_GetDocumentAnalysis.go:1 aws_textract": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).GetDocumentAnalysis(ctx, &textract.GetDocumentAnalysisInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_GetDocumentTextDetection.go:1 aws_textract": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).GetDocumentTextDetection(ctx, &textract.GetDocumentTextDetectionInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_GetExpenseAnalysis.go:1 aws_textract": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).GetExpenseAnalysis(ctx, &textract.GetExpenseAnalysisInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_GetLendingAnalysis.go:1 aws_textract": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).GetLendingAnalysis(ctx, &textract.GetLendingAnalysisInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_GetLendingAnalysisSummary.go:1 aws_textract": {[]Arg{{"JobId", aws.String("harness-JobId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).GetLendingAnalysisSummary(ctx, &textract.GetLendingAnalysisSummaryInput{JobId: aws.String("harness-JobId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_ListAdapterVersions.go:1 aws_textract": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).ListAdapterVersions(ctx, &textract.ListAdapterVersionsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_ListAdapters.go:1 aws_textract": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).ListAdapters(ctx, &textract.ListAdaptersInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_ListTagsForResource.go:1 aws_textract": {[]Arg{{"ResourceARN", aws.String("harness-ResourceARN-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).ListTagsForResource(ctx, &textract.ListTagsForResourceInput{ResourceARN: aws.String("harness-ResourceARN-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_StartDocumentAnalysis.go:1 aws_textract": {[]Arg{{"DocumentLocation", &textracttypes.DocumentLocation{S3Object: &textracttypes.S3Object{Bucket: aws.String("example-bucket")}}}, {"FeatureTypes", []textracttypes.FeatureType{textracttypes.FeatureTypeTables}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).StartDocumentAnalysis(ctx, &textract.StartDocumentAnalysisInput{DocumentLocation: &textracttypes.DocumentLocation{S3Object: &textracttypes.S3Object{Bucket: aws.String("example-bucket")}}, FeatureTypes: []textracttypes.FeatureType{textracttypes.FeatureTypeTables}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_StartDocumentTextDetection.go:1 aws_textract": {[]Arg{{"DocumentLocation", &textracttypes.DocumentLocation{S3Object: &textracttypes.S3Object{Bucket: aws.String("example-bucket")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).StartDocumentTextDetection(ctx, &textract.StartDocumentTextDetectionInput{DocumentLocation: &textracttypes.DocumentLocation{S3Object: &textracttypes.S3Object{Bucket: aws.String("example-bucket")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_StartExpenseAnalysis.go:1 aws_textract": {[]Arg{{"DocumentLocation", &textracttypes.DocumentLocation{S3Object: &textracttypes.S3Object{Bucket: aws.String("example-bucket")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).StartExpenseAnalysis(ctx, &textract.StartExpenseAnalysisInput{DocumentLocation: &textracttypes.DocumentLocation{S3Object: &textracttypes.S3Object{Bucket: aws.String("example-bucket")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_StartLendingAnalysis.go:1 aws_textract": {[]Arg{{"DocumentLocation", &textracttypes.DocumentLocation{S3Object: &textracttypes.S3Object{Bucket: aws.String("example-bucket")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).StartLendingAnalysis(ctx, &textract.StartLendingAnalysisInput{DocumentLocation: &textracttypes.DocumentLocation{S3Object: &textracttypes.S3Object{Bucket: aws.String("example-bucket")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_TagResource.go:1 aws_textract": {[]Arg{{"ResourceARN", aws.String("harness-ResourceARN-v")}, {"Tags", map[string]string{"harness-Tags-v": "harness-Tags-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).TagResource(ctx, &textract.TagResourceInput{ResourceARN: aws.String("harness-ResourceARN-v"), Tags: map[string]string{"harness-Tags-v": "harness-Tags-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_UntagResource.go:1 aws_textract": {[]Arg{{"ResourceARN", aws.String("harness-ResourceARN-v")}, {"TagKeys", []string{"harness-TagKeys-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).UntagResource(ctx, &textract.UntagResourceInput{ResourceARN: aws.String("harness-ResourceARN-v"), TagKeys: []string{"harness-TagKeys-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_UpdateAdapter.go:1 aws_textract": {[]Arg{{"AdapterId", aws.String("harness-AdapterId-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).UpdateAdapter(ctx, &textract.UpdateAdapterInput{AdapterId: aws.String("harness-AdapterId-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_CreateBlueprint.go:1 aws_textract": {[]Arg{{"BlueprintName", aws.String("harness-BlueprintName-v")}, {"Schema", aws.String("harness-Schema-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).CreateBlueprint(ctx, &textract.CreateBlueprintInput{BlueprintName: aws.String("harness-BlueprintName-v"), Schema: aws.String("harness-Schema-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_CreateBlueprintVersion.go:1 aws_textract": {[]Arg{{"BlueprintArn", aws.String("harness-BlueprintArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).CreateBlueprintVersion(ctx, &textract.CreateBlueprintVersionInput{BlueprintArn: aws.String("harness-BlueprintArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_CreateProject.go:1 aws_textract": {[]Arg{{"ExtractionConfiguration", &textracttypes.ExtractionConfiguration{BoundingBox: &textracttypes.BoundingBoxConfiguration{State: textracttypes.StateEnabled}, Granularity: &textracttypes.ExtractionGranularity{Types: []textracttypes.ExtractionGranularityType{textracttypes.ExtractionGranularityTypeDocument}}, OutputFormat: &textracttypes.OutputFormat{AdditionalFileFormat: &textracttypes.OutputAdditionalFileFormat{State: textracttypes.StateEnabled}, TextFormat: &textracttypes.OutputTextFormat{Types: []textracttypes.OutputTextFormatType{textracttypes.OutputTextFormatTypePlainText}}}}}, {"ProjectName", aws.String("harness-ProjectName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).CreateProject(ctx, &textract.CreateProjectInput{ExtractionConfiguration: &textracttypes.ExtractionConfiguration{BoundingBox: &textracttypes.BoundingBoxConfiguration{State: textracttypes.StateEnabled}, Granularity: &textracttypes.ExtractionGranularity{Types: []textracttypes.ExtractionGranularityType{textracttypes.ExtractionGranularityTypeDocument}}, OutputFormat: &textracttypes.OutputFormat{AdditionalFileFormat: &textracttypes.OutputAdditionalFileFormat{State: textracttypes.StateEnabled}, TextFormat: &textracttypes.OutputTextFormat{Types: []textracttypes.OutputTextFormatType{textracttypes.OutputTextFormatTypePlainText}}}}, ProjectName: aws.String("harness-ProjectName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_DeleteBlueprint.go:1 aws_textract": {[]Arg{{"BlueprintArn", aws.String("harness-BlueprintArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).DeleteBlueprint(ctx, &textract.DeleteBlueprintInput{BlueprintArn: aws.String("harness-BlueprintArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_DeleteProject.go:1 aws_textract": {[]Arg{{"ProjectArn", aws.String("harness-ProjectArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).DeleteProject(ctx, &textract.DeleteProjectInput{ProjectArn: aws.String("harness-ProjectArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_GetBlueprint.go:1 aws_textract": {[]Arg{{"BlueprintArn", aws.String("harness-BlueprintArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).GetBlueprint(ctx, &textract.GetBlueprintInput{BlueprintArn: aws.String("harness-BlueprintArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_GetDocumentInsights.go:1 aws_textract": {[]Arg{{"JobArn", aws.String("harness-JobArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).GetDocumentInsights(ctx, &textract.GetDocumentInsightsInput{JobArn: aws.String("harness-JobArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_GetProject.go:1 aws_textract": {[]Arg{{"ProjectArn", aws.String("harness-ProjectArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).GetProject(ctx, &textract.GetProjectInput{ProjectArn: aws.String("harness-ProjectArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_ListBlueprints.go:1 aws_textract": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).ListBlueprints(ctx, &textract.ListBlueprintsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_ListProjects.go:1 aws_textract": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).ListProjects(ctx, &textract.ListProjectsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_StartDocumentInsights.go:1 aws_textract": {[]Arg{{"InputConfiguration", &textracttypes.InputConfiguration{S3Uri: aws.String("harness-S3Uri-v")}}, {"OutputConfiguration", &textracttypes.OutputConfiguration{S3Uri: aws.String("harness-S3Uri-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).StartDocumentInsights(ctx, &textract.StartDocumentInsightsInput{InputConfiguration: &textracttypes.InputConfiguration{S3Uri: aws.String("harness-S3Uri-v")}, OutputConfiguration: &textracttypes.OutputConfiguration{S3Uri: aws.String("harness-S3Uri-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_UpdateBlueprint.go:1 aws_textract": {[]Arg{{"BlueprintArn", aws.String("harness-BlueprintArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).UpdateBlueprint(ctx, &textract.UpdateBlueprintInput{BlueprintArn: aws.String("harness-BlueprintArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/textract api_op_UpdateProject.go:1 aws_textract": {[]Arg{{"ProjectArn", aws.String("harness-ProjectArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := textract.NewFromConfig(cfg).UpdateProject(ctx, &textract.UpdateProjectInput{ProjectArn: aws.String("harness-ProjectArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_CreateCallAnalyticsCategory.go:1 aws_transcribe": {[]Arg{{"CategoryName", aws.String("harness-CategoryName-v")}, {"Rules", []transcribetypes.Rule{&transcribetypes.RuleMemberInterruptionFilter{Value: transcribetypes.InterruptionFilter{AbsoluteTimeRange: &transcribetypes.AbsoluteTimeRange{EndTime: aws.Int64(1)}}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).CreateCallAnalyticsCategory(ctx, &transcribe.CreateCallAnalyticsCategoryInput{CategoryName: aws.String("harness-CategoryName-v"), Rules: []transcribetypes.Rule{&transcribetypes.RuleMemberInterruptionFilter{Value: transcribetypes.InterruptionFilter{AbsoluteTimeRange: &transcribetypes.AbsoluteTimeRange{EndTime: aws.Int64(1)}}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_CreateLanguageModel.go:1 aws_transcribe": {[]Arg{{"BaseModelName", transcribetypes.BaseModelNameNarrowBand}, {"InputDataConfig", &transcribetypes.InputDataConfig{DataAccessRoleArn: aws.String("harness-DataAccessRoleArn-v"), S3Uri: aws.String("harness-S3Uri-v")}}, {"LanguageCode", transcribetypes.CLMLanguageCodeEnUs}, {"ModelName", aws.String("harness-ModelName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).CreateLanguageModel(ctx, &transcribe.CreateLanguageModelInput{BaseModelName: transcribetypes.BaseModelNameNarrowBand, InputDataConfig: &transcribetypes.InputDataConfig{DataAccessRoleArn: aws.String("harness-DataAccessRoleArn-v"), S3Uri: aws.String("harness-S3Uri-v")}, LanguageCode: transcribetypes.CLMLanguageCodeEnUs, ModelName: aws.String("harness-ModelName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_CreateMedicalVocabulary.go:1 aws_transcribe": {[]Arg{{"LanguageCode", transcribetypes.LanguageCodeAfZa}, {"VocabularyFileUri", aws.String("harness-VocabularyFileUri-v")}, {"VocabularyName", aws.String("harness-VocabularyName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).CreateMedicalVocabulary(ctx, &transcribe.CreateMedicalVocabularyInput{LanguageCode: transcribetypes.LanguageCodeAfZa, VocabularyFileUri: aws.String("harness-VocabularyFileUri-v"), VocabularyName: aws.String("harness-VocabularyName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_CreateVocabulary.go:1 aws_transcribe": {[]Arg{{"LanguageCode", transcribetypes.LanguageCodeAfZa}, {"VocabularyName", aws.String("harness-VocabularyName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).CreateVocabulary(ctx, &transcribe.CreateVocabularyInput{LanguageCode: transcribetypes.LanguageCodeAfZa, VocabularyName: aws.String("harness-VocabularyName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_CreateVocabularyFilter.go:1 aws_transcribe": {[]Arg{{"LanguageCode", transcribetypes.LanguageCodeAfZa}, {"VocabularyFilterName", aws.String("harness-VocabularyFilterName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).CreateVocabularyFilter(ctx, &transcribe.CreateVocabularyFilterInput{LanguageCode: transcribetypes.LanguageCodeAfZa, VocabularyFilterName: aws.String("harness-VocabularyFilterName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_DeleteCallAnalyticsCategory.go:1 aws_transcribe": {[]Arg{{"CategoryName", aws.String("harness-CategoryName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).DeleteCallAnalyticsCategory(ctx, &transcribe.DeleteCallAnalyticsCategoryInput{CategoryName: aws.String("harness-CategoryName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_DeleteCallAnalyticsJob.go:1 aws_transcribe": {[]Arg{{"CallAnalyticsJobName", aws.String("harness-CallAnalyticsJobName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).DeleteCallAnalyticsJob(ctx, &transcribe.DeleteCallAnalyticsJobInput{CallAnalyticsJobName: aws.String("harness-CallAnalyticsJobName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_DeleteLanguageModel.go:1 aws_transcribe": {[]Arg{{"ModelName", aws.String("harness-ModelName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).DeleteLanguageModel(ctx, &transcribe.DeleteLanguageModelInput{ModelName: aws.String("harness-ModelName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_DeleteMedicalScribeJob.go:1 aws_transcribe": {[]Arg{{"MedicalScribeJobName", aws.String("harness-MedicalScribeJobName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).DeleteMedicalScribeJob(ctx, &transcribe.DeleteMedicalScribeJobInput{MedicalScribeJobName: aws.String("harness-MedicalScribeJobName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_DeleteMedicalTranscriptionJob.go:1 aws_transcribe": {[]Arg{{"MedicalTranscriptionJobName", aws.String("harness-MedicalTranscriptionJobName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).DeleteMedicalTranscriptionJob(ctx, &transcribe.DeleteMedicalTranscriptionJobInput{MedicalTranscriptionJobName: aws.String("harness-MedicalTranscriptionJobName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_DeleteMedicalVocabulary.go:1 aws_transcribe": {[]Arg{{"VocabularyName", aws.String("harness-VocabularyName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).DeleteMedicalVocabulary(ctx, &transcribe.DeleteMedicalVocabularyInput{VocabularyName: aws.String("harness-VocabularyName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_DeleteTranscriptionJob.go:1 aws_transcribe": {[]Arg{{"TranscriptionJobName", aws.String("harness-TranscriptionJobName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).DeleteTranscriptionJob(ctx, &transcribe.DeleteTranscriptionJobInput{TranscriptionJobName: aws.String("harness-TranscriptionJobName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_DeleteVocabulary.go:1 aws_transcribe": {[]Arg{{"VocabularyName", aws.String("harness-VocabularyName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).DeleteVocabulary(ctx, &transcribe.DeleteVocabularyInput{VocabularyName: aws.String("harness-VocabularyName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_DeleteVocabularyFilter.go:1 aws_transcribe": {[]Arg{{"VocabularyFilterName", aws.String("harness-VocabularyFilterName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).DeleteVocabularyFilter(ctx, &transcribe.DeleteVocabularyFilterInput{VocabularyFilterName: aws.String("harness-VocabularyFilterName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_DescribeLanguageModel.go:1 aws_transcribe": {[]Arg{{"ModelName", aws.String("harness-ModelName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).DescribeLanguageModel(ctx, &transcribe.DescribeLanguageModelInput{ModelName: aws.String("harness-ModelName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_GetCallAnalyticsCategory.go:1 aws_transcribe": {[]Arg{{"CategoryName", aws.String("harness-CategoryName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).GetCallAnalyticsCategory(ctx, &transcribe.GetCallAnalyticsCategoryInput{CategoryName: aws.String("harness-CategoryName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_GetCallAnalyticsJob.go:1 aws_transcribe": {[]Arg{{"CallAnalyticsJobName", aws.String("harness-CallAnalyticsJobName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).GetCallAnalyticsJob(ctx, &transcribe.GetCallAnalyticsJobInput{CallAnalyticsJobName: aws.String("harness-CallAnalyticsJobName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_GetMedicalScribeJob.go:1 aws_transcribe": {[]Arg{{"MedicalScribeJobName", aws.String("harness-MedicalScribeJobName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).GetMedicalScribeJob(ctx, &transcribe.GetMedicalScribeJobInput{MedicalScribeJobName: aws.String("harness-MedicalScribeJobName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_GetMedicalTranscriptionJob.go:1 aws_transcribe": {[]Arg{{"MedicalTranscriptionJobName", aws.String("harness-MedicalTranscriptionJobName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).GetMedicalTranscriptionJob(ctx, &transcribe.GetMedicalTranscriptionJobInput{MedicalTranscriptionJobName: aws.String("harness-MedicalTranscriptionJobName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_GetMedicalVocabulary.go:1 aws_transcribe": {[]Arg{{"VocabularyName", aws.String("harness-VocabularyName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).GetMedicalVocabulary(ctx, &transcribe.GetMedicalVocabularyInput{VocabularyName: aws.String("harness-VocabularyName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_GetTranscriptionJob.go:1 aws_transcribe": {[]Arg{{"TranscriptionJobName", aws.String("harness-TranscriptionJobName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).GetTranscriptionJob(ctx, &transcribe.GetTranscriptionJobInput{TranscriptionJobName: aws.String("harness-TranscriptionJobName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_GetVocabulary.go:1 aws_transcribe": {[]Arg{{"VocabularyName", aws.String("harness-VocabularyName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).GetVocabulary(ctx, &transcribe.GetVocabularyInput{VocabularyName: aws.String("harness-VocabularyName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_GetVocabularyFilter.go:1 aws_transcribe": {[]Arg{{"VocabularyFilterName", aws.String("harness-VocabularyFilterName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).GetVocabularyFilter(ctx, &transcribe.GetVocabularyFilterInput{VocabularyFilterName: aws.String("harness-VocabularyFilterName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_ListCallAnalyticsCategories.go:1 aws_transcribe": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).ListCallAnalyticsCategories(ctx, &transcribe.ListCallAnalyticsCategoriesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_ListCallAnalyticsJobs.go:1 aws_transcribe": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).ListCallAnalyticsJobs(ctx, &transcribe.ListCallAnalyticsJobsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_ListLanguageModels.go:1 aws_transcribe": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).ListLanguageModels(ctx, &transcribe.ListLanguageModelsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_ListMedicalScribeJobs.go:1 aws_transcribe": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).ListMedicalScribeJobs(ctx, &transcribe.ListMedicalScribeJobsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_ListMedicalTranscriptionJobs.go:1 aws_transcribe": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).ListMedicalTranscriptionJobs(ctx, &transcribe.ListMedicalTranscriptionJobsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_ListMedicalVocabularies.go:1 aws_transcribe": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).ListMedicalVocabularies(ctx, &transcribe.ListMedicalVocabulariesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_ListTagsForResource.go:1 aws_transcribe": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).ListTagsForResource(ctx, &transcribe.ListTagsForResourceInput{ResourceArn: aws.String("harness-ResourceArn-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_ListTranscriptionJobs.go:1 aws_transcribe": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).ListTranscriptionJobs(ctx, &transcribe.ListTranscriptionJobsInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_ListVocabularies.go:1 aws_transcribe": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).ListVocabularies(ctx, &transcribe.ListVocabulariesInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_ListVocabularyFilters.go:1 aws_transcribe": {[]Arg{}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).ListVocabularyFilters(ctx, &transcribe.ListVocabularyFiltersInput{})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_StartCallAnalyticsJob.go:1 aws_transcribe": {[]Arg{{"CallAnalyticsJobName", aws.String("harness-CallAnalyticsJobName-v")}, {"Media", &transcribetypes.Media{MediaFileUri: aws.String("harness-MediaFileUri-v")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).StartCallAnalyticsJob(ctx, &transcribe.StartCallAnalyticsJobInput{CallAnalyticsJobName: aws.String("harness-CallAnalyticsJobName-v"), Media: &transcribetypes.Media{MediaFileUri: aws.String("harness-MediaFileUri-v")}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_StartMedicalScribeJob.go:1 aws_transcribe": {[]Arg{{"DataAccessRoleArn", aws.String("harness-DataAccessRoleArn-v")}, {"Media", &transcribetypes.Media{MediaFileUri: aws.String("harness-MediaFileUri-v")}}, {"MedicalScribeJobName", aws.String("harness-MedicalScribeJobName-v")}, {"OutputBucketName", aws.String("harness-OutputBucketName-v")}, {"Settings", &transcribetypes.MedicalScribeSettings{ChannelIdentification: aws.Bool(true)}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).StartMedicalScribeJob(ctx, &transcribe.StartMedicalScribeJobInput{DataAccessRoleArn: aws.String("harness-DataAccessRoleArn-v"), Media: &transcribetypes.Media{MediaFileUri: aws.String("harness-MediaFileUri-v")}, MedicalScribeJobName: aws.String("harness-MedicalScribeJobName-v"), OutputBucketName: aws.String("harness-OutputBucketName-v"), Settings: &transcribetypes.MedicalScribeSettings{ChannelIdentification: aws.Bool(true)}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_StartMedicalTranscriptionJob.go:1 aws_transcribe": {[]Arg{{"LanguageCode", transcribetypes.LanguageCodeAfZa}, {"Media", &transcribetypes.Media{MediaFileUri: aws.String("harness-MediaFileUri-v")}}, {"MedicalTranscriptionJobName", aws.String("harness-MedicalTranscriptionJobName-v")}, {"OutputBucketName", aws.String("harness-OutputBucketName-v")}, {"Specialty", transcribetypes.SpecialtyPrimarycare}, {"Type", transcribetypes.TypeConversation}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).StartMedicalTranscriptionJob(ctx, &transcribe.StartMedicalTranscriptionJobInput{LanguageCode: transcribetypes.LanguageCodeAfZa, Media: &transcribetypes.Media{MediaFileUri: aws.String("harness-MediaFileUri-v")}, MedicalTranscriptionJobName: aws.String("harness-MedicalTranscriptionJobName-v"), OutputBucketName: aws.String("harness-OutputBucketName-v"), Specialty: transcribetypes.SpecialtyPrimarycare, Type: transcribetypes.TypeConversation})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_StartTranscriptionJob.go:1 aws_transcribe": {[]Arg{{"Media", &transcribetypes.Media{MediaFileUri: aws.String("harness-MediaFileUri-v")}}, {"TranscriptionJobName", aws.String("harness-TranscriptionJobName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).StartTranscriptionJob(ctx, &transcribe.StartTranscriptionJobInput{Media: &transcribetypes.Media{MediaFileUri: aws.String("harness-MediaFileUri-v")}, TranscriptionJobName: aws.String("harness-TranscriptionJobName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_TagResource.go:1 aws_transcribe": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}, {"Tags", []transcribetypes.Tag{transcribetypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).TagResource(ctx, &transcribe.TagResourceInput{ResourceArn: aws.String("harness-ResourceArn-v"), Tags: []transcribetypes.Tag{transcribetypes.Tag{Key: aws.String("harness-Key-v"), Value: aws.String("harness-Value-v")}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_UntagResource.go:1 aws_transcribe": {[]Arg{{"ResourceArn", aws.String("harness-ResourceArn-v")}, {"TagKeys", []string{"harness-TagKeys-v"}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).UntagResource(ctx, &transcribe.UntagResourceInput{ResourceArn: aws.String("harness-ResourceArn-v"), TagKeys: []string{"harness-TagKeys-v"}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_UpdateCallAnalyticsCategory.go:1 aws_transcribe": {[]Arg{{"CategoryName", aws.String("harness-CategoryName-v")}, {"Rules", []transcribetypes.Rule{&transcribetypes.RuleMemberInterruptionFilter{Value: transcribetypes.InterruptionFilter{AbsoluteTimeRange: &transcribetypes.AbsoluteTimeRange{EndTime: aws.Int64(1)}}}}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).UpdateCallAnalyticsCategory(ctx, &transcribe.UpdateCallAnalyticsCategoryInput{CategoryName: aws.String("harness-CategoryName-v"), Rules: []transcribetypes.Rule{&transcribetypes.RuleMemberInterruptionFilter{Value: transcribetypes.InterruptionFilter{AbsoluteTimeRange: &transcribetypes.AbsoluteTimeRange{EndTime: aws.Int64(1)}}}}})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_UpdateLanguageModel.go:1 aws_transcribe": {[]Arg{{"ModelName", aws.String("harness-ModelName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).UpdateLanguageModel(ctx, &transcribe.UpdateLanguageModelInput{ModelName: aws.String("harness-ModelName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_UpdateMedicalVocabulary.go:1 aws_transcribe": {[]Arg{{"LanguageCode", transcribetypes.LanguageCodeAfZa}, {"VocabularyFileUri", aws.String("harness-VocabularyFileUri-v")}, {"VocabularyName", aws.String("harness-VocabularyName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).UpdateMedicalVocabulary(ctx, &transcribe.UpdateMedicalVocabularyInput{LanguageCode: transcribetypes.LanguageCodeAfZa, VocabularyFileUri: aws.String("harness-VocabularyFileUri-v"), VocabularyName: aws.String("harness-VocabularyName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_UpdateVocabulary.go:1 aws_transcribe": {[]Arg{{"LanguageCode", transcribetypes.LanguageCodeAfZa}, {"VocabularyName", aws.String("harness-VocabularyName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).UpdateVocabulary(ctx, &transcribe.UpdateVocabularyInput{LanguageCode: transcribetypes.LanguageCodeAfZa, VocabularyName: aws.String("harness-VocabularyName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_UpdateVocabularyFilter.go:1 aws_transcribe": {[]Arg{{"VocabularyFilterName", aws.String("harness-VocabularyFilterName-v")}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).UpdateVocabularyFilter(ctx, &transcribe.UpdateVocabularyFilterInput{VocabularyFilterName: aws.String("harness-VocabularyFilterName-v")})
		return err
	}},
	"github.com/aws/aws-sdk-go-v2/service/transcribe api_op_TranscribeAudio.go:1 aws_transcribe": {[]Arg{{"Media", &transcribetypes.SyncMediaMemberMediaBytes{Value: []byte("harness")}}}, func(ctx context.Context, cfg aws.Config) error {
		_, err := transcribe.NewFromConfig(cfg).TranscribeAudio(ctx, &transcribe.TranscribeAudioInput{Media: &transcribetypes.SyncMediaMemberMediaBytes{Value: []byte("harness")}})
		return err
	}},
}

// skipped lists the call-table rows the generator wrote no call for, with the cause (spec FR-021).
var skipped = map[string]string{}
