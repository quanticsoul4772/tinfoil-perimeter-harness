// Code written by scripts/gen-args.py from github.com/anthropics/anthropic-sdk-go and calltable.json (decisions.md D-IM-14); committed
// and read like hand-written code. Each entry fills every field the SDK marks api:"required" with a fixed placeholder
// value (research R-08; decisions.md D-IM-11).

package anthropiccalls

import (
	"context"
	"io"
	"strings"
	"time"

	anthropicsdkgo "github.com/anthropics/anthropic-sdk-go"
	"github.com/anthropics/anthropic-sdk-go/packages/param"
	"github.com/anthropics/anthropic-sdk-go/shared/constant"
)

// calls maps each call-table SDK method to its call.
var calls = map[string]entry{
	"BetaAgentService.New": with(func() anthropicsdkgo.BetaAgentNewParams {
		return anthropicsdkgo.BetaAgentNewParams{Model: anthropicsdkgo.BetaManagedAgentsModelConfigParams{ID: "harness"}, Name: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaAgentNewParams) error {
			_, err := c.Beta.Agents.New(ctx, p)
			return err
		}),
	"BetaAgentService.Get": with(func() anthropicsdkgo.BetaAgentGetParams { return anthropicsdkgo.BetaAgentGetParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaAgentGetParams) error {
			_, err := c.Beta.Agents.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaAgentService.Update": with(func() anthropicsdkgo.BetaAgentUpdateParams { return anthropicsdkgo.BetaAgentUpdateParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaAgentUpdateParams) error {
			_, err := c.Beta.Agents.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaAgentService.List": with(func() anthropicsdkgo.BetaAgentListParams { return anthropicsdkgo.BetaAgentListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaAgentListParams) error {
			_, err := c.Beta.Agents.List(ctx, p)
			return err
		}),
	"BetaAgentService.Archive": with(func() anthropicsdkgo.BetaAgentArchiveParams { return anthropicsdkgo.BetaAgentArchiveParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaAgentArchiveParams) error {
			_, err := c.Beta.Agents.Archive(ctx, "harness_id", p)
			return err
		}),
	"BetaAgentVersionService.List": with(func() anthropicsdkgo.BetaAgentVersionListParams { return anthropicsdkgo.BetaAgentVersionListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaAgentVersionListParams) error {
			_, err := c.Beta.Agents.Versions.List(ctx, "harness_id", p)
			return err
		}),
	"BetaDeploymentService.New": with(func() anthropicsdkgo.BetaDeploymentNewParams {
		return anthropicsdkgo.BetaDeploymentNewParams{Agent: anthropicsdkgo.BetaDeploymentNewParamsAgentUnion{OfString: param.NewOpt(string("harness"))}, EnvironmentID: "harness", InitialEvents: []anthropicsdkgo.BetaManagedAgentsDeploymentInitialEventParamsUnion{anthropicsdkgo.BetaManagedAgentsDeploymentInitialEventParamsUnion{OfUserMessage: &anthropicsdkgo.BetaManagedAgentsUserMessageEventParams{Content: []anthropicsdkgo.BetaManagedAgentsUserMessageEventParamsContentUnion{anthropicsdkgo.BetaManagedAgentsUserMessageEventParamsContentUnion{OfText: &anthropicsdkgo.BetaManagedAgentsTextBlockParam{Text: "harness", Type: anthropicsdkgo.BetaManagedAgentsTextBlockTypeText}}}, Type: anthropicsdkgo.BetaManagedAgentsUserMessageEventParamsTypeUserMessage}}}, Name: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaDeploymentNewParams) error {
			_, err := c.Beta.Deployments.New(ctx, p)
			return err
		}),
	"BetaDeploymentService.Get": with(func() anthropicsdkgo.BetaDeploymentGetParams { return anthropicsdkgo.BetaDeploymentGetParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaDeploymentGetParams) error {
			_, err := c.Beta.Deployments.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaDeploymentService.Update": with(func() anthropicsdkgo.BetaDeploymentUpdateParams { return anthropicsdkgo.BetaDeploymentUpdateParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaDeploymentUpdateParams) error {
			_, err := c.Beta.Deployments.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaDeploymentService.List": with(func() anthropicsdkgo.BetaDeploymentListParams { return anthropicsdkgo.BetaDeploymentListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaDeploymentListParams) error {
			_, err := c.Beta.Deployments.List(ctx, p)
			return err
		}),
	"BetaDeploymentService.Archive": with(func() anthropicsdkgo.BetaDeploymentArchiveParams { return anthropicsdkgo.BetaDeploymentArchiveParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaDeploymentArchiveParams) error {
			_, err := c.Beta.Deployments.Archive(ctx, "harness_id", p)
			return err
		}),
	"BetaDeploymentService.Pause": with(func() anthropicsdkgo.BetaDeploymentPauseParams { return anthropicsdkgo.BetaDeploymentPauseParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaDeploymentPauseParams) error {
			_, err := c.Beta.Deployments.Pause(ctx, "harness_id", p)
			return err
		}),
	"BetaDeploymentService.Run": with(func() anthropicsdkgo.BetaDeploymentRunParams { return anthropicsdkgo.BetaDeploymentRunParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaDeploymentRunParams) error {
			_, err := c.Beta.Deployments.Run(ctx, "harness_id", p)
			return err
		}),
	"BetaDeploymentService.Unpause": with(func() anthropicsdkgo.BetaDeploymentUnpauseParams { return anthropicsdkgo.BetaDeploymentUnpauseParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaDeploymentUnpauseParams) error {
			_, err := c.Beta.Deployments.Unpause(ctx, "harness_id", p)
			return err
		}),
	"BetaDeploymentRunService.Get": with(func() anthropicsdkgo.BetaDeploymentRunGetParams { return anthropicsdkgo.BetaDeploymentRunGetParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaDeploymentRunGetParams) error {
			_, err := c.Beta.DeploymentRuns.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaDeploymentRunService.List": with(func() anthropicsdkgo.BetaDeploymentRunListParams { return anthropicsdkgo.BetaDeploymentRunListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaDeploymentRunListParams) error {
			_, err := c.Beta.DeploymentRuns.List(ctx, p)
			return err
		}),
	"BetaDreamService.New": with(func() anthropicsdkgo.BetaDreamNewParams {
		return anthropicsdkgo.BetaDreamNewParams{Inputs: []anthropicsdkgo.BetaDreamInputUnionParam{anthropicsdkgo.BetaDreamInputUnionParam{OfMemoryStore: &anthropicsdkgo.BetaDreamMemoryStoreInputParam{MemoryStoreID: "harness", Type: anthropicsdkgo.BetaDreamMemoryStoreInputTypeMemoryStore}}}, Model: anthropicsdkgo.BetaDreamNewParamsModelUnion{OfString: param.NewOpt(string("harness"))}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaDreamNewParams) error {
			_, err := c.Beta.Dreams.New(ctx, p)
			return err
		}),
	"BetaDreamService.Get": with(func() anthropicsdkgo.BetaDreamGetParams { return anthropicsdkgo.BetaDreamGetParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaDreamGetParams) error {
			_, err := c.Beta.Dreams.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaDreamService.List": with(func() anthropicsdkgo.BetaDreamListParams { return anthropicsdkgo.BetaDreamListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaDreamListParams) error {
			_, err := c.Beta.Dreams.List(ctx, p)
			return err
		}),
	"BetaDreamService.Archive": with(func() anthropicsdkgo.BetaDreamArchiveParams { return anthropicsdkgo.BetaDreamArchiveParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaDreamArchiveParams) error {
			_, err := c.Beta.Dreams.Archive(ctx, "harness_id", p)
			return err
		}),
	"BetaDreamService.Cancel": with(func() anthropicsdkgo.BetaDreamCancelParams { return anthropicsdkgo.BetaDreamCancelParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaDreamCancelParams) error {
			_, err := c.Beta.Dreams.Cancel(ctx, "harness_id", p)
			return err
		}),
	"BetaEnvironmentService.New": with(func() anthropicsdkgo.BetaEnvironmentNewParams {
		return anthropicsdkgo.BetaEnvironmentNewParams{Name: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaEnvironmentNewParams) error {
			_, err := c.Beta.Environments.New(ctx, p)
			return err
		}),
	"BetaEnvironmentService.Get": with(func() anthropicsdkgo.BetaEnvironmentGetParams { return anthropicsdkgo.BetaEnvironmentGetParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaEnvironmentGetParams) error {
			_, err := c.Beta.Environments.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaEnvironmentService.Update": with(func() anthropicsdkgo.BetaEnvironmentUpdateParams { return anthropicsdkgo.BetaEnvironmentUpdateParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaEnvironmentUpdateParams) error {
			_, err := c.Beta.Environments.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaEnvironmentService.List": with(func() anthropicsdkgo.BetaEnvironmentListParams { return anthropicsdkgo.BetaEnvironmentListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaEnvironmentListParams) error {
			_, err := c.Beta.Environments.List(ctx, p)
			return err
		}),
	"BetaEnvironmentService.Delete": with(func() anthropicsdkgo.BetaEnvironmentDeleteParams { return anthropicsdkgo.BetaEnvironmentDeleteParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaEnvironmentDeleteParams) error {
			_, err := c.Beta.Environments.Delete(ctx, "harness_id", p)
			return err
		}),
	"BetaEnvironmentService.Archive": with(func() anthropicsdkgo.BetaEnvironmentArchiveParams {
		return anthropicsdkgo.BetaEnvironmentArchiveParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaEnvironmentArchiveParams) error {
			_, err := c.Beta.Environments.Archive(ctx, "harness_id", p)
			return err
		}),
	"BetaEnvironmentWorkService.Get": with(func() anthropicsdkgo.BetaEnvironmentWorkGetParams {
		return anthropicsdkgo.BetaEnvironmentWorkGetParams{EnvironmentID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaEnvironmentWorkGetParams) error {
			_, err := c.Beta.Environments.Work.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaEnvironmentWorkService.Update": with(func() anthropicsdkgo.BetaEnvironmentWorkUpdateParams {
		return anthropicsdkgo.BetaEnvironmentWorkUpdateParams{EnvironmentID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaEnvironmentWorkUpdateParams) error {
			_, err := c.Beta.Environments.Work.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaEnvironmentWorkService.List": with(func() anthropicsdkgo.BetaEnvironmentWorkListParams {
		return anthropicsdkgo.BetaEnvironmentWorkListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaEnvironmentWorkListParams) error {
			_, err := c.Beta.Environments.Work.List(ctx, "harness_id", p)
			return err
		}),
	"BetaEnvironmentWorkService.Ack": with(func() anthropicsdkgo.BetaEnvironmentWorkAckParams {
		return anthropicsdkgo.BetaEnvironmentWorkAckParams{EnvironmentID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaEnvironmentWorkAckParams) error {
			_, err := c.Beta.Environments.Work.Ack(ctx, "harness_id", p)
			return err
		}),
	"BetaEnvironmentWorkService.Heartbeat": with(func() anthropicsdkgo.BetaEnvironmentWorkHeartbeatParams {
		return anthropicsdkgo.BetaEnvironmentWorkHeartbeatParams{EnvironmentID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaEnvironmentWorkHeartbeatParams) error {
			_, err := c.Beta.Environments.Work.Heartbeat(ctx, "harness_id", p)
			return err
		}),
	"BetaEnvironmentWorkService.Poll": with(func() anthropicsdkgo.BetaEnvironmentWorkPollParams {
		return anthropicsdkgo.BetaEnvironmentWorkPollParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaEnvironmentWorkPollParams) error {
			_, err := c.Beta.Environments.Work.Poll(ctx, "harness_id", p)
			return err
		}),
	"BetaEnvironmentWorkService.Stats": with(func() anthropicsdkgo.BetaEnvironmentWorkStatsParams {
		return anthropicsdkgo.BetaEnvironmentWorkStatsParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaEnvironmentWorkStatsParams) error {
			_, err := c.Beta.Environments.Work.Stats(ctx, "harness_id", p)
			return err
		}),
	"BetaEnvironmentWorkService.Stop": with(func() anthropicsdkgo.BetaEnvironmentWorkStopParams {
		return anthropicsdkgo.BetaEnvironmentWorkStopParams{EnvironmentID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaEnvironmentWorkStopParams) error {
			_, err := c.Beta.Environments.Work.Stop(ctx, "harness_id", p)
			return err
		}),
	"BetaFileService.List": with(func() anthropicsdkgo.BetaFileListParams { return anthropicsdkgo.BetaFileListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaFileListParams) error {
			_, err := c.Beta.Files.List(ctx, p)
			return err
		}),
	"BetaFileService.Delete": with(func() anthropicsdkgo.BetaFileDeleteParams { return anthropicsdkgo.BetaFileDeleteParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaFileDeleteParams) error {
			_, err := c.Beta.Files.Delete(ctx, "harness_id", p)
			return err
		}),
	"BetaFileService.Download": with(func() anthropicsdkgo.BetaFileDownloadParams { return anthropicsdkgo.BetaFileDownloadParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaFileDownloadParams) error {
			res, err := c.Beta.Files.Download(ctx, "harness_id", p)
			if res != nil {
				res.Body.Close()
			}
			return err
		}),
	"BetaFileService.GetMetadata": with(func() anthropicsdkgo.BetaFileGetMetadataParams { return anthropicsdkgo.BetaFileGetMetadataParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaFileGetMetadataParams) error {
			_, err := c.Beta.Files.GetMetadata(ctx, "harness_id", p)
			return err
		}),
	"BetaFileService.Upload": with(func() anthropicsdkgo.BetaFileUploadParams {
		return anthropicsdkgo.BetaFileUploadParams{File: strings.NewReader("harness")}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaFileUploadParams) error {
			_, err := c.Beta.Files.Upload(ctx, p)
			return err
		}),
	"BetaMemoryStoreService.New": with(func() anthropicsdkgo.BetaMemoryStoreNewParams {
		return anthropicsdkgo.BetaMemoryStoreNewParams{Name: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMemoryStoreNewParams) error {
			_, err := c.Beta.MemoryStores.New(ctx, p)
			return err
		}),
	"BetaMemoryStoreService.Get": with(func() anthropicsdkgo.BetaMemoryStoreGetParams { return anthropicsdkgo.BetaMemoryStoreGetParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMemoryStoreGetParams) error {
			_, err := c.Beta.MemoryStores.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaMemoryStoreService.Update": with(func() anthropicsdkgo.BetaMemoryStoreUpdateParams { return anthropicsdkgo.BetaMemoryStoreUpdateParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMemoryStoreUpdateParams) error {
			_, err := c.Beta.MemoryStores.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaMemoryStoreService.List": with(func() anthropicsdkgo.BetaMemoryStoreListParams { return anthropicsdkgo.BetaMemoryStoreListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMemoryStoreListParams) error {
			_, err := c.Beta.MemoryStores.List(ctx, p)
			return err
		}),
	"BetaMemoryStoreService.Delete": with(func() anthropicsdkgo.BetaMemoryStoreDeleteParams { return anthropicsdkgo.BetaMemoryStoreDeleteParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMemoryStoreDeleteParams) error {
			_, err := c.Beta.MemoryStores.Delete(ctx, "harness_id", p)
			return err
		}),
	"BetaMemoryStoreService.Archive": with(func() anthropicsdkgo.BetaMemoryStoreArchiveParams {
		return anthropicsdkgo.BetaMemoryStoreArchiveParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMemoryStoreArchiveParams) error {
			_, err := c.Beta.MemoryStores.Archive(ctx, "harness_id", p)
			return err
		}),
	"BetaMemoryStoreMemoryService.New": with(func() anthropicsdkgo.BetaMemoryStoreMemoryNewParams {
		return anthropicsdkgo.BetaMemoryStoreMemoryNewParams{Content: param.NewOpt(string("harness")), Path: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMemoryStoreMemoryNewParams) error {
			_, err := c.Beta.MemoryStores.Memories.New(ctx, "harness_id", p)
			return err
		}),
	"BetaMemoryStoreMemoryService.Get": with(func() anthropicsdkgo.BetaMemoryStoreMemoryGetParams {
		return anthropicsdkgo.BetaMemoryStoreMemoryGetParams{MemoryStoreID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMemoryStoreMemoryGetParams) error {
			_, err := c.Beta.MemoryStores.Memories.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaMemoryStoreMemoryService.Update": with(func() anthropicsdkgo.BetaMemoryStoreMemoryUpdateParams {
		return anthropicsdkgo.BetaMemoryStoreMemoryUpdateParams{MemoryStoreID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMemoryStoreMemoryUpdateParams) error {
			_, err := c.Beta.MemoryStores.Memories.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaMemoryStoreMemoryService.List": with(func() anthropicsdkgo.BetaMemoryStoreMemoryListParams {
		return anthropicsdkgo.BetaMemoryStoreMemoryListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMemoryStoreMemoryListParams) error {
			_, err := c.Beta.MemoryStores.Memories.List(ctx, "harness_id", p)
			return err
		}),
	"BetaMemoryStoreMemoryService.Delete": with(func() anthropicsdkgo.BetaMemoryStoreMemoryDeleteParams {
		return anthropicsdkgo.BetaMemoryStoreMemoryDeleteParams{MemoryStoreID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMemoryStoreMemoryDeleteParams) error {
			_, err := c.Beta.MemoryStores.Memories.Delete(ctx, "harness_id", p)
			return err
		}),
	"BetaMemoryStoreMemoryVersionService.Get": with(func() anthropicsdkgo.BetaMemoryStoreMemoryVersionGetParams {
		return anthropicsdkgo.BetaMemoryStoreMemoryVersionGetParams{MemoryStoreID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMemoryStoreMemoryVersionGetParams) error {
			_, err := c.Beta.MemoryStores.MemoryVersions.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaMemoryStoreMemoryVersionService.List": with(func() anthropicsdkgo.BetaMemoryStoreMemoryVersionListParams {
		return anthropicsdkgo.BetaMemoryStoreMemoryVersionListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMemoryStoreMemoryVersionListParams) error {
			_, err := c.Beta.MemoryStores.MemoryVersions.List(ctx, "harness_id", p)
			return err
		}),
	"BetaMemoryStoreMemoryVersionService.Redact": with(func() anthropicsdkgo.BetaMemoryStoreMemoryVersionRedactParams {
		return anthropicsdkgo.BetaMemoryStoreMemoryVersionRedactParams{MemoryStoreID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMemoryStoreMemoryVersionRedactParams) error {
			_, err := c.Beta.MemoryStores.MemoryVersions.Redact(ctx, "harness_id", p)
			return err
		}),
	"BetaMessageService.New": with(func() anthropicsdkgo.BetaMessageNewParams {
		return anthropicsdkgo.BetaMessageNewParams{MaxTokens: 1, Messages: []anthropicsdkgo.BetaMessageParam{anthropicsdkgo.BetaMessageParam{Content: []anthropicsdkgo.BetaContentBlockParamUnion{anthropicsdkgo.BetaContentBlockParamUnion{OfText: &anthropicsdkgo.BetaTextBlockParam{Text: "harness"}}}, Role: anthropicsdkgo.BetaMessageParamRoleUser}}, Model: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMessageNewParams) error {
			_, err := c.Beta.Messages.New(ctx, p)
			return err
		}),
	"BetaMessageService.NewStreaming": with(func() anthropicsdkgo.BetaMessageNewParams {
		return anthropicsdkgo.BetaMessageNewParams{MaxTokens: 1, Messages: []anthropicsdkgo.BetaMessageParam{anthropicsdkgo.BetaMessageParam{Content: []anthropicsdkgo.BetaContentBlockParamUnion{anthropicsdkgo.BetaContentBlockParamUnion{OfText: &anthropicsdkgo.BetaTextBlockParam{Text: "harness"}}}, Role: anthropicsdkgo.BetaMessageParamRoleUser}}, Model: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMessageNewParams) error {
			return drain(c.Beta.Messages.NewStreaming(ctx, p))
		}),
	"BetaMessageService.CountTokens": with(func() anthropicsdkgo.BetaMessageCountTokensParams {
		return anthropicsdkgo.BetaMessageCountTokensParams{Messages: []anthropicsdkgo.BetaMessageParam{anthropicsdkgo.BetaMessageParam{Content: []anthropicsdkgo.BetaContentBlockParamUnion{anthropicsdkgo.BetaContentBlockParamUnion{OfText: &anthropicsdkgo.BetaTextBlockParam{Text: "harness"}}}, Role: anthropicsdkgo.BetaMessageParamRoleUser}}, Model: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMessageCountTokensParams) error {
			_, err := c.Beta.Messages.CountTokens(ctx, p)
			return err
		}),
	"BetaMessageBatchService.New": with(func() anthropicsdkgo.BetaMessageBatchNewParams {
		return anthropicsdkgo.BetaMessageBatchNewParams{Requests: []anthropicsdkgo.BetaMessageBatchNewParamsRequest{anthropicsdkgo.BetaMessageBatchNewParamsRequest{CustomID: "harness", Params: anthropicsdkgo.BetaMessageBatchNewParamsRequestParams{MaxTokens: 1, Messages: []anthropicsdkgo.BetaMessageParam{anthropicsdkgo.BetaMessageParam{Content: []anthropicsdkgo.BetaContentBlockParamUnion{anthropicsdkgo.BetaContentBlockParamUnion{OfText: &anthropicsdkgo.BetaTextBlockParam{Text: "harness"}}}, Role: anthropicsdkgo.BetaMessageParamRoleUser}}, Model: "harness"}}}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMessageBatchNewParams) error {
			_, err := c.Beta.Messages.Batches.New(ctx, p)
			return err
		}),
	"BetaMessageBatchService.Get": with(func() anthropicsdkgo.BetaMessageBatchGetParams { return anthropicsdkgo.BetaMessageBatchGetParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMessageBatchGetParams) error {
			_, err := c.Beta.Messages.Batches.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaMessageBatchService.List": with(func() anthropicsdkgo.BetaMessageBatchListParams { return anthropicsdkgo.BetaMessageBatchListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMessageBatchListParams) error {
			_, err := c.Beta.Messages.Batches.List(ctx, p)
			return err
		}),
	"BetaMessageBatchService.Delete": with(func() anthropicsdkgo.BetaMessageBatchDeleteParams {
		return anthropicsdkgo.BetaMessageBatchDeleteParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMessageBatchDeleteParams) error {
			_, err := c.Beta.Messages.Batches.Delete(ctx, "harness_id", p)
			return err
		}),
	"BetaMessageBatchService.Cancel": with(func() anthropicsdkgo.BetaMessageBatchCancelParams {
		return anthropicsdkgo.BetaMessageBatchCancelParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMessageBatchCancelParams) error {
			_, err := c.Beta.Messages.Batches.Cancel(ctx, "harness_id", p)
			return err
		}),
	"BetaMessageBatchService.ResultsStreaming": with(func() anthropicsdkgo.BetaMessageBatchResultsParams {
		return anthropicsdkgo.BetaMessageBatchResultsParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaMessageBatchResultsParams) error {
			return drain(c.Beta.Messages.Batches.ResultsStreaming(ctx, "harness_id", p))
		}),
	"BetaModelService.Get": with(func() anthropicsdkgo.BetaModelGetParams { return anthropicsdkgo.BetaModelGetParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaModelGetParams) error {
			_, err := c.Beta.Models.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaModelService.List": with(func() anthropicsdkgo.BetaModelListParams { return anthropicsdkgo.BetaModelListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaModelListParams) error {
			_, err := c.Beta.Models.List(ctx, p)
			return err
		}),
	"BetaOrganizationService.Get": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Beta.Organization.Get(ctx)
		return err
	}),
	"BetaOrganizationAnalyticsAppChatProjectService.List": with(func() anthropicsdkgo.BetaOrganizationAnalyticsAppChatProjectListParams {
		return anthropicsdkgo.BetaOrganizationAnalyticsAppChatProjectListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationAnalyticsAppChatProjectListParams) error {
			_, err := c.Beta.Organization.Analytics.Apps.Chat.Projects.List(ctx, p)
			return err
		}),
	"BetaOrganizationAnalyticsArtifactService.List": with(func() anthropicsdkgo.BetaOrganizationAnalyticsArtifactListParams {
		return anthropicsdkgo.BetaOrganizationAnalyticsArtifactListParams{Date: time.Unix(1700000000, 0)}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationAnalyticsArtifactListParams) error {
			_, err := c.Beta.Organization.Analytics.Artifacts.List(ctx, p)
			return err
		}),
	"BetaOrganizationAnalyticsConnectorService.List": with(func() anthropicsdkgo.BetaOrganizationAnalyticsConnectorListParams {
		return anthropicsdkgo.BetaOrganizationAnalyticsConnectorListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationAnalyticsConnectorListParams) error {
			_, err := c.Beta.Organization.Analytics.Connectors.List(ctx, p)
			return err
		}),
	"BetaOrganizationAnalyticsCostReportService.List": with(func() anthropicsdkgo.BetaOrganizationAnalyticsCostReportListParams {
		return anthropicsdkgo.BetaOrganizationAnalyticsCostReportListParams{StartingAt: time.Unix(1700000000, 0)}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationAnalyticsCostReportListParams) error {
			_, err := c.Beta.Organization.Analytics.CostReport.List(ctx, p)
			return err
		}),
	"BetaOrganizationAnalyticsPluginService.List": with(func() anthropicsdkgo.BetaOrganizationAnalyticsPluginListParams {
		return anthropicsdkgo.BetaOrganizationAnalyticsPluginListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationAnalyticsPluginListParams) error {
			_, err := c.Beta.Organization.Analytics.Plugins.List(ctx, p)
			return err
		}),
	"BetaOrganizationAnalyticsSkillService.List": with(func() anthropicsdkgo.BetaOrganizationAnalyticsSkillListParams {
		return anthropicsdkgo.BetaOrganizationAnalyticsSkillListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationAnalyticsSkillListParams) error {
			_, err := c.Beta.Organization.Analytics.Skills.List(ctx, p)
			return err
		}),
	"BetaOrganizationAnalyticsSummaryService.List": with(func() anthropicsdkgo.BetaOrganizationAnalyticsSummaryListParams {
		return anthropicsdkgo.BetaOrganizationAnalyticsSummaryListParams{StartingDate: time.Unix(1700000000, 0)}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationAnalyticsSummaryListParams) error {
			_, err := c.Beta.Organization.Analytics.Summaries.List(ctx, p)
			return err
		}),
	"BetaOrganizationAnalyticsUsageReportService.List": with(func() anthropicsdkgo.BetaOrganizationAnalyticsUsageReportListParams {
		return anthropicsdkgo.BetaOrganizationAnalyticsUsageReportListParams{StartingAt: time.Unix(1700000000, 0)}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationAnalyticsUsageReportListParams) error {
			_, err := c.Beta.Organization.Analytics.UsageReport.List(ctx, p)
			return err
		}),
	"BetaOrganizationAnalyticsUserService.List": with(func() anthropicsdkgo.BetaOrganizationAnalyticsUserListParams {
		return anthropicsdkgo.BetaOrganizationAnalyticsUserListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationAnalyticsUserListParams) error {
			_, err := c.Beta.Organization.Analytics.Users.List(ctx, p)
			return err
		}),
	"BetaOrganizationAnalyticsUserCostReportService.List": with(func() anthropicsdkgo.BetaOrganizationAnalyticsUserCostReportListParams {
		return anthropicsdkgo.BetaOrganizationAnalyticsUserCostReportListParams{StartingAt: time.Unix(1700000000, 0)}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationAnalyticsUserCostReportListParams) error {
			_, err := c.Beta.Organization.Analytics.UserCostReport.List(ctx, p)
			return err
		}),
	"BetaOrganizationAnalyticsUserUsageReportService.List": with(func() anthropicsdkgo.BetaOrganizationAnalyticsUserUsageReportListParams {
		return anthropicsdkgo.BetaOrganizationAnalyticsUserUsageReportListParams{StartingAt: time.Unix(1700000000, 0)}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationAnalyticsUserUsageReportListParams) error {
			_, err := c.Beta.Organization.Analytics.UserUsageReport.List(ctx, p)
			return err
		}),
	"BetaOrganizationAPIKeyService.Get": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Beta.Organization.APIKeys.Get(ctx, "harness_id")
		return err
	}),
	"BetaOrganizationAPIKeyService.Update": with(func() anthropicsdkgo.BetaOrganizationAPIKeyUpdateParams {
		return anthropicsdkgo.BetaOrganizationAPIKeyUpdateParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationAPIKeyUpdateParams) error {
			_, err := c.Beta.Organization.APIKeys.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationAPIKeyService.List": with(func() anthropicsdkgo.BetaOrganizationAPIKeyListParams {
		return anthropicsdkgo.BetaOrganizationAPIKeyListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationAPIKeyListParams) error {
			_, err := c.Beta.Organization.APIKeys.List(ctx, p)
			return err
		}),
	"BetaOrganizationComplianceSettingService.Get": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Beta.Organization.ComplianceSettings.Get(ctx)
		return err
	}),
	"BetaOrganizationComplianceSettingService.Update": with(func() anthropicsdkgo.BetaOrganizationComplianceSettingUpdateParams {
		return anthropicsdkgo.BetaOrganizationComplianceSettingUpdateParams{State: anthropicsdkgo.BetaComplianceSettingsStateParamUnion{OfEnabled: &anthropicsdkgo.BetaComplianceSettingsStateEnabledParam{Type: constant.Enabled("").Default()}}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationComplianceSettingUpdateParams) error {
			_, err := c.Beta.Organization.ComplianceSettings.Update(ctx, p)
			return err
		}),
	"BetaOrganizationExternalKeyService.New": with(func() anthropicsdkgo.BetaOrganizationExternalKeyNewParams {
		return anthropicsdkgo.BetaOrganizationExternalKeyNewParams{ProviderConfig: anthropicsdkgo.BetaOrganizationExternalKeyNewParamsProviderConfigUnion{OfAWS: &anthropicsdkgo.BetaAWSExternalKeyConfigParam{KMSARN: "harness"}}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationExternalKeyNewParams) error {
			_, err := c.Beta.Organization.ExternalKeys.New(ctx, p)
			return err
		}),
	"BetaOrganizationExternalKeyService.Get": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Beta.Organization.ExternalKeys.Get(ctx, "harness_id")
		return err
	}),
	"BetaOrganizationExternalKeyService.Update": with(func() anthropicsdkgo.BetaOrganizationExternalKeyUpdateParams {
		return anthropicsdkgo.BetaOrganizationExternalKeyUpdateParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationExternalKeyUpdateParams) error {
			_, err := c.Beta.Organization.ExternalKeys.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationExternalKeyService.List": with(func() anthropicsdkgo.BetaOrganizationExternalKeyListParams {
		return anthropicsdkgo.BetaOrganizationExternalKeyListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationExternalKeyListParams) error {
			_, err := c.Beta.Organization.ExternalKeys.List(ctx, p)
			return err
		}),
	"BetaOrganizationExternalKeyService.Delete": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Beta.Organization.ExternalKeys.Delete(ctx, "harness_id")
		return err
	}),
	"BetaOrganizationExternalKeyService.Validate": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Beta.Organization.ExternalKeys.Validate(ctx, "harness_id")
		return err
	}),
	"BetaOrganizationFederationIssuerService.New": with(func() anthropicsdkgo.BetaOrganizationFederationIssuerNewParams {
		return anthropicsdkgo.BetaOrganizationFederationIssuerNewParams{IssuerURL: "harness", Name: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationFederationIssuerNewParams) error {
			_, err := c.Beta.Organization.Federation.Issuers.New(ctx, p)
			return err
		}),
	"BetaOrganizationFederationIssuerService.Get": with(func() anthropicsdkgo.BetaOrganizationFederationIssuerGetParams {
		return anthropicsdkgo.BetaOrganizationFederationIssuerGetParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationFederationIssuerGetParams) error {
			_, err := c.Beta.Organization.Federation.Issuers.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationFederationIssuerService.Update": with(func() anthropicsdkgo.BetaOrganizationFederationIssuerUpdateParams {
		return anthropicsdkgo.BetaOrganizationFederationIssuerUpdateParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationFederationIssuerUpdateParams) error {
			_, err := c.Beta.Organization.Federation.Issuers.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationFederationIssuerService.List": with(func() anthropicsdkgo.BetaOrganizationFederationIssuerListParams {
		return anthropicsdkgo.BetaOrganizationFederationIssuerListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationFederationIssuerListParams) error {
			_, err := c.Beta.Organization.Federation.Issuers.List(ctx, p)
			return err
		}),
	"BetaOrganizationFederationIssuerService.Archive": with(func() anthropicsdkgo.BetaOrganizationFederationIssuerArchiveParams {
		return anthropicsdkgo.BetaOrganizationFederationIssuerArchiveParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationFederationIssuerArchiveParams) error {
			_, err := c.Beta.Organization.Federation.Issuers.Archive(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationFederationRuleService.New": with(func() anthropicsdkgo.BetaOrganizationFederationRuleNewParams {
		return anthropicsdkgo.BetaOrganizationFederationRuleNewParams{IssuerID: "harness", Match: anthropicsdkgo.BetaFederationRuleMatchParam{Audience: param.NewOpt(string("harness"))}, Name: "harness", OAuthScope: "harness", Target: anthropicsdkgo.BetaServiceAccountTargetParam{ServiceAccountID: "harness"}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationFederationRuleNewParams) error {
			_, err := c.Beta.Organization.Federation.Rules.New(ctx, p)
			return err
		}),
	"BetaOrganizationFederationRuleService.Get": with(func() anthropicsdkgo.BetaOrganizationFederationRuleGetParams {
		return anthropicsdkgo.BetaOrganizationFederationRuleGetParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationFederationRuleGetParams) error {
			_, err := c.Beta.Organization.Federation.Rules.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationFederationRuleService.Update": with(func() anthropicsdkgo.BetaOrganizationFederationRuleUpdateParams {
		return anthropicsdkgo.BetaOrganizationFederationRuleUpdateParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationFederationRuleUpdateParams) error {
			_, err := c.Beta.Organization.Federation.Rules.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationFederationRuleService.List": with(func() anthropicsdkgo.BetaOrganizationFederationRuleListParams {
		return anthropicsdkgo.BetaOrganizationFederationRuleListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationFederationRuleListParams) error {
			_, err := c.Beta.Organization.Federation.Rules.List(ctx, p)
			return err
		}),
	"BetaOrganizationFederationRuleService.Archive": with(func() anthropicsdkgo.BetaOrganizationFederationRuleArchiveParams {
		return anthropicsdkgo.BetaOrganizationFederationRuleArchiveParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationFederationRuleArchiveParams) error {
			_, err := c.Beta.Organization.Federation.Rules.Archive(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationFederationRuleWorkspaceService.List": with(func() anthropicsdkgo.BetaOrganizationFederationRuleWorkspaceListParams {
		return anthropicsdkgo.BetaOrganizationFederationRuleWorkspaceListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationFederationRuleWorkspaceListParams) error {
			_, err := c.Beta.Organization.Federation.Rules.Workspaces.List(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationFederationRuleWorkspaceService.Add": with(func() anthropicsdkgo.BetaOrganizationFederationRuleWorkspaceAddParams {
		return anthropicsdkgo.BetaOrganizationFederationRuleWorkspaceAddParams{WorkspaceID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationFederationRuleWorkspaceAddParams) error {
			_, err := c.Beta.Organization.Federation.Rules.Workspaces.Add(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationFederationRuleWorkspaceService.Remove": with(func() anthropicsdkgo.BetaOrganizationFederationRuleWorkspaceRemoveParams {
		return anthropicsdkgo.BetaOrganizationFederationRuleWorkspaceRemoveParams{FederationRuleID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationFederationRuleWorkspaceRemoveParams) error {
			_, err := c.Beta.Organization.Federation.Rules.Workspaces.Remove(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationInviteService.New": with(func() anthropicsdkgo.BetaOrganizationInviteNewParams {
		return anthropicsdkgo.BetaOrganizationInviteNewParams{Email: "harness", Role: anthropicsdkgo.BetaOrganizationInviteNewParamsRoleBilling}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationInviteNewParams) error {
			_, err := c.Beta.Organization.Invites.New(ctx, p)
			return err
		}),
	"BetaOrganizationInviteService.Get": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Beta.Organization.Invites.Get(ctx, "harness_id")
		return err
	}),
	"BetaOrganizationInviteService.List": with(func() anthropicsdkgo.BetaOrganizationInviteListParams {
		return anthropicsdkgo.BetaOrganizationInviteListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationInviteListParams) error {
			_, err := c.Beta.Organization.Invites.List(ctx, p)
			return err
		}),
	"BetaOrganizationInviteService.Delete": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Beta.Organization.Invites.Delete(ctx, "harness_id")
		return err
	}),
	"BetaOrganizationPluginService.Get": with(func() anthropicsdkgo.BetaOrganizationPluginGetParams {
		return anthropicsdkgo.BetaOrganizationPluginGetParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationPluginGetParams) error {
			_, err := c.Beta.Organization.Plugins.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationPluginService.Update": with(func() anthropicsdkgo.BetaOrganizationPluginUpdateParams {
		return anthropicsdkgo.BetaOrganizationPluginUpdateParams{ServedVersionID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationPluginUpdateParams) error {
			_, err := c.Beta.Organization.Plugins.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationPluginService.List": with(func() anthropicsdkgo.BetaOrganizationPluginListParams {
		return anthropicsdkgo.BetaOrganizationPluginListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationPluginListParams) error {
			_, err := c.Beta.Organization.Plugins.List(ctx, p)
			return err
		}),
	"BetaOrganizationPluginService.Delete": with(func() anthropicsdkgo.BetaOrganizationPluginDeleteParams {
		return anthropicsdkgo.BetaOrganizationPluginDeleteParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationPluginDeleteParams) error {
			_, err := c.Beta.Organization.Plugins.Delete(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationPluginInstallationSettingService.List": with(func() anthropicsdkgo.BetaOrganizationPluginInstallationSettingListParams {
		return anthropicsdkgo.BetaOrganizationPluginInstallationSettingListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationPluginInstallationSettingListParams) error {
			_, err := c.Beta.Organization.Plugins.InstallationSettings.List(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationPluginInstallationSettingService.Remove": with(func() anthropicsdkgo.BetaOrganizationPluginInstallationSettingRemoveParams {
		return anthropicsdkgo.BetaOrganizationPluginInstallationSettingRemoveParams{PluginID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationPluginInstallationSettingRemoveParams) error {
			_, err := c.Beta.Organization.Plugins.InstallationSettings.Remove(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationPluginInstallationSettingService.Set": with(func() anthropicsdkgo.BetaOrganizationPluginInstallationSettingSetParams {
		return anthropicsdkgo.BetaOrganizationPluginInstallationSettingSetParams{PluginID: "harness", InstallationPreference: anthropicsdkgo.BetaOrganizationPluginInstallationSettingSetParamsInstallationPreferenceAutoInstall}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationPluginInstallationSettingSetParams) error {
			_, err := c.Beta.Organization.Plugins.InstallationSettings.Set(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationPluginMarketplaceService.Get": with(func() anthropicsdkgo.BetaOrganizationPluginMarketplaceGetParams {
		return anthropicsdkgo.BetaOrganizationPluginMarketplaceGetParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationPluginMarketplaceGetParams) error {
			_, err := c.Beta.Organization.PluginMarketplaces.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationPluginMarketplaceService.Update": with(func() anthropicsdkgo.BetaOrganizationPluginMarketplaceUpdateParams {
		return anthropicsdkgo.BetaOrganizationPluginMarketplaceUpdateParams{DefaultInstallationPreference: anthropicsdkgo.BetaOrganizationPluginMarketplaceUpdateParamsDefaultInstallationPreferenceAutoInstall}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationPluginMarketplaceUpdateParams) error {
			_, err := c.Beta.Organization.PluginMarketplaces.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationPluginMarketplaceService.List": with(func() anthropicsdkgo.BetaOrganizationPluginMarketplaceListParams {
		return anthropicsdkgo.BetaOrganizationPluginMarketplaceListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationPluginMarketplaceListParams) error {
			_, err := c.Beta.Organization.PluginMarketplaces.List(ctx, p)
			return err
		}),
	"BetaOrganizationPluginMarketplaceService.ValidateRepository": with(func() anthropicsdkgo.BetaOrganizationPluginMarketplaceValidateRepositoryParams {
		return anthropicsdkgo.BetaOrganizationPluginMarketplaceValidateRepositoryParams{RepositoryURL: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationPluginMarketplaceValidateRepositoryParams) error {
			_, err := c.Beta.Organization.PluginMarketplaces.ValidateRepository(ctx, p)
			return err
		}),
	"BetaOrganizationPluginShareService.List": with(func() anthropicsdkgo.BetaOrganizationPluginShareListParams {
		return anthropicsdkgo.BetaOrganizationPluginShareListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationPluginShareListParams) error {
			_, err := c.Beta.Organization.Plugins.Shares.List(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationPluginVersionService.Get": with(func() anthropicsdkgo.BetaOrganizationPluginVersionGetParams {
		return anthropicsdkgo.BetaOrganizationPluginVersionGetParams{PluginID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationPluginVersionGetParams) error {
			_, err := c.Beta.Organization.Plugins.Versions.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationPluginVersionService.List": with(func() anthropicsdkgo.BetaOrganizationPluginVersionListParams {
		return anthropicsdkgo.BetaOrganizationPluginVersionListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationPluginVersionListParams) error {
			_, err := c.Beta.Organization.Plugins.Versions.List(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationPluginVersionService.Download": with(func() anthropicsdkgo.BetaOrganizationPluginVersionDownloadParams {
		return anthropicsdkgo.BetaOrganizationPluginVersionDownloadParams{PluginID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationPluginVersionDownloadParams) error {
			res, err := c.Beta.Organization.Plugins.Versions.Download(ctx, "harness_id", p)
			if res != nil {
				res.Body.Close()
			}
			return err
		}),
	"BetaOrganizationRateLimitService.List": with(func() anthropicsdkgo.BetaOrganizationRateLimitListParams {
		return anthropicsdkgo.BetaOrganizationRateLimitListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationRateLimitListParams) error {
			_, err := c.Beta.Organization.RateLimits.List(ctx, p)
			return err
		}),
	"BetaOrganizationRBACGroupService.New": with(func() anthropicsdkgo.BetaOrganizationRBACGroupNewParams {
		return anthropicsdkgo.BetaOrganizationRBACGroupNewParams{Name: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationRBACGroupNewParams) error {
			_, err := c.Beta.Organization.RBACGroups.New(ctx, p)
			return err
		}),
	"BetaOrganizationRBACGroupService.Get": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Beta.Organization.RBACGroups.Get(ctx, "harness_id")
		return err
	}),
	"BetaOrganizationRBACGroupService.Update": with(func() anthropicsdkgo.BetaOrganizationRBACGroupUpdateParams {
		return anthropicsdkgo.BetaOrganizationRBACGroupUpdateParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationRBACGroupUpdateParams) error {
			_, err := c.Beta.Organization.RBACGroups.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationRBACGroupService.List": with(func() anthropicsdkgo.BetaOrganizationRBACGroupListParams {
		return anthropicsdkgo.BetaOrganizationRBACGroupListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationRBACGroupListParams) error {
			_, err := c.Beta.Organization.RBACGroups.List(ctx, p)
			return err
		}),
	"BetaOrganizationRBACGroupService.Delete": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Beta.Organization.RBACGroups.Delete(ctx, "harness_id")
		return err
	}),
	"BetaOrganizationRBACGroupMemberService.List": with(func() anthropicsdkgo.BetaOrganizationRBACGroupMemberListParams {
		return anthropicsdkgo.BetaOrganizationRBACGroupMemberListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationRBACGroupMemberListParams) error {
			_, err := c.Beta.Organization.RBACGroups.Members.List(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationRBACGroupMemberService.Add": with(func() anthropicsdkgo.BetaOrganizationRBACGroupMemberAddParams {
		return anthropicsdkgo.BetaOrganizationRBACGroupMemberAddParams{UserID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationRBACGroupMemberAddParams) error {
			_, err := c.Beta.Organization.RBACGroups.Members.Add(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationRBACGroupMemberService.Remove": with(func() anthropicsdkgo.BetaOrganizationRBACGroupMemberRemoveParams {
		return anthropicsdkgo.BetaOrganizationRBACGroupMemberRemoveParams{RBACGroupID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationRBACGroupMemberRemoveParams) error {
			_, err := c.Beta.Organization.RBACGroups.Members.Remove(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationRBACRoleService.Get": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Beta.Organization.RBACRoles.Get(ctx, "harness_id")
		return err
	}),
	"BetaOrganizationRBACRoleService.List": with(func() anthropicsdkgo.BetaOrganizationRBACRoleListParams {
		return anthropicsdkgo.BetaOrganizationRBACRoleListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationRBACRoleListParams) error {
			_, err := c.Beta.Organization.RBACRoles.List(ctx, p)
			return err
		}),
	"BetaOrganizationRBACRolePermissionService.List": with(func() anthropicsdkgo.BetaOrganizationRBACRolePermissionListParams {
		return anthropicsdkgo.BetaOrganizationRBACRolePermissionListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationRBACRolePermissionListParams) error {
			_, err := c.Beta.Organization.RBACRoles.Permissions.List(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationServiceAccountService.New": with(func() anthropicsdkgo.BetaOrganizationServiceAccountNewParams {
		return anthropicsdkgo.BetaOrganizationServiceAccountNewParams{Name: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationServiceAccountNewParams) error {
			_, err := c.Beta.Organization.ServiceAccounts.New(ctx, p)
			return err
		}),
	"BetaOrganizationServiceAccountService.Get": with(func() anthropicsdkgo.BetaOrganizationServiceAccountGetParams {
		return anthropicsdkgo.BetaOrganizationServiceAccountGetParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationServiceAccountGetParams) error {
			_, err := c.Beta.Organization.ServiceAccounts.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationServiceAccountService.Update": with(func() anthropicsdkgo.BetaOrganizationServiceAccountUpdateParams {
		return anthropicsdkgo.BetaOrganizationServiceAccountUpdateParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationServiceAccountUpdateParams) error {
			_, err := c.Beta.Organization.ServiceAccounts.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationServiceAccountService.List": with(func() anthropicsdkgo.BetaOrganizationServiceAccountListParams {
		return anthropicsdkgo.BetaOrganizationServiceAccountListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationServiceAccountListParams) error {
			_, err := c.Beta.Organization.ServiceAccounts.List(ctx, p)
			return err
		}),
	"BetaOrganizationServiceAccountService.Archive": with(func() anthropicsdkgo.BetaOrganizationServiceAccountArchiveParams {
		return anthropicsdkgo.BetaOrganizationServiceAccountArchiveParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationServiceAccountArchiveParams) error {
			_, err := c.Beta.Organization.ServiceAccounts.Archive(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationServiceAccountWorkspaceService.List": with(func() anthropicsdkgo.BetaOrganizationServiceAccountWorkspaceListParams {
		return anthropicsdkgo.BetaOrganizationServiceAccountWorkspaceListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationServiceAccountWorkspaceListParams) error {
			_, err := c.Beta.Organization.ServiceAccounts.Workspaces.List(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationServiceAccountWorkspaceService.Add": with(func() anthropicsdkgo.BetaOrganizationServiceAccountWorkspaceAddParams {
		return anthropicsdkgo.BetaOrganizationServiceAccountWorkspaceAddParams{WorkspaceID: "harness", WorkspaceRole: anthropicsdkgo.BetaNoBillingWorkspaceRoleWorkspaceAdmin}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationServiceAccountWorkspaceAddParams) error {
			_, err := c.Beta.Organization.ServiceAccounts.Workspaces.Add(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationServiceAccountWorkspaceService.Remove": with(func() anthropicsdkgo.BetaOrganizationServiceAccountWorkspaceRemoveParams {
		return anthropicsdkgo.BetaOrganizationServiceAccountWorkspaceRemoveParams{ServiceAccountID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationServiceAccountWorkspaceRemoveParams) error {
			_, err := c.Beta.Organization.ServiceAccounts.Workspaces.Remove(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationSpendLimitService.Get": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Beta.Organization.SpendLimits.Get(ctx, "harness_id")
		return err
	}),
	"BetaOrganizationSpendLimitService.List": with(func() anthropicsdkgo.BetaOrganizationSpendLimitListParams {
		return anthropicsdkgo.BetaOrganizationSpendLimitListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationSpendLimitListParams) error {
			_, err := c.Beta.Organization.SpendLimits.List(ctx, p)
			return err
		}),
	"BetaOrganizationSpendLimitService.Delete": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Beta.Organization.SpendLimits.Delete(ctx, "harness_id")
		return err
	}),
	"BetaOrganizationSpendLimitService.Set": with(func() anthropicsdkgo.BetaOrganizationSpendLimitSetParams {
		return anthropicsdkgo.BetaOrganizationSpendLimitSetParams{Amount: param.NewOpt(string("harness")), Scope: anthropicsdkgo.BetaOrganizationSpendLimitSetParamsScopeUnion{OfUser: &anthropicsdkgo.BetaSpendLimitUserScopeParam{UserID: "harness"}}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationSpendLimitSetParams) error {
			_, err := c.Beta.Organization.SpendLimits.Set(ctx, p)
			return err
		}),
	"BetaOrganizationSpendLimitEffectiveService.List": with(func() anthropicsdkgo.BetaOrganizationSpendLimitEffectiveListParams {
		return anthropicsdkgo.BetaOrganizationSpendLimitEffectiveListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationSpendLimitEffectiveListParams) error {
			_, err := c.Beta.Organization.SpendLimits.Effective.List(ctx, p)
			return err
		}),
	"BetaOrganizationSpendLimitIncreaseRequestService.Get": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Beta.Organization.SpendLimits.IncreaseRequests.Get(ctx, "harness_id")
		return err
	}),
	"BetaOrganizationSpendLimitIncreaseRequestService.List": with(func() anthropicsdkgo.BetaOrganizationSpendLimitIncreaseRequestListParams {
		return anthropicsdkgo.BetaOrganizationSpendLimitIncreaseRequestListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationSpendLimitIncreaseRequestListParams) error {
			_, err := c.Beta.Organization.SpendLimits.IncreaseRequests.List(ctx, p)
			return err
		}),
	"BetaOrganizationSpendLimitIncreaseRequestService.Approve": with(func() anthropicsdkgo.BetaOrganizationSpendLimitIncreaseRequestApproveParams {
		return anthropicsdkgo.BetaOrganizationSpendLimitIncreaseRequestApproveParams{Amount: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationSpendLimitIncreaseRequestApproveParams) error {
			_, err := c.Beta.Organization.SpendLimits.IncreaseRequests.Approve(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationSpendLimitIncreaseRequestService.Deny": with(func() anthropicsdkgo.BetaOrganizationSpendLimitIncreaseRequestDenyParams {
		return anthropicsdkgo.BetaOrganizationSpendLimitIncreaseRequestDenyParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationSpendLimitIncreaseRequestDenyParams) error {
			_, err := c.Beta.Organization.SpendLimits.IncreaseRequests.Deny(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationTelemetryDestinationService.New": with(func() anthropicsdkgo.BetaOrganizationTelemetryDestinationNewParams {
		return anthropicsdkgo.BetaOrganizationTelemetryDestinationNewParams{EndpointURL: "harness", Workspaces: anthropicsdkgo.BetaTelemetryDestinationWorkspacesParamsUnion{OfAll: &anthropicsdkgo.BetaTelemetryDestinationWorkspacesAllParams{Type: constant.All("").Default()}}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationTelemetryDestinationNewParams) error {
			_, err := c.Beta.Organization.TelemetryDestinations.New(ctx, p)
			return err
		}),
	"BetaOrganizationTelemetryDestinationService.Get": with(func() anthropicsdkgo.BetaOrganizationTelemetryDestinationGetParams {
		return anthropicsdkgo.BetaOrganizationTelemetryDestinationGetParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationTelemetryDestinationGetParams) error {
			_, err := c.Beta.Organization.TelemetryDestinations.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationTelemetryDestinationService.Update": with(func() anthropicsdkgo.BetaOrganizationTelemetryDestinationUpdateParams {
		return anthropicsdkgo.BetaOrganizationTelemetryDestinationUpdateParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationTelemetryDestinationUpdateParams) error {
			_, err := c.Beta.Organization.TelemetryDestinations.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationTelemetryDestinationService.List": with(func() anthropicsdkgo.BetaOrganizationTelemetryDestinationListParams {
		return anthropicsdkgo.BetaOrganizationTelemetryDestinationListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationTelemetryDestinationListParams) error {
			_, err := c.Beta.Organization.TelemetryDestinations.List(ctx, p)
			return err
		}),
	"BetaOrganizationTelemetryDestinationService.Delete": with(func() anthropicsdkgo.BetaOrganizationTelemetryDestinationDeleteParams {
		return anthropicsdkgo.BetaOrganizationTelemetryDestinationDeleteParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationTelemetryDestinationDeleteParams) error {
			_, err := c.Beta.Organization.TelemetryDestinations.Delete(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationTelemetryDestinationService.Test": with(func() anthropicsdkgo.BetaOrganizationTelemetryDestinationTestParams {
		return anthropicsdkgo.BetaOrganizationTelemetryDestinationTestParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationTelemetryDestinationTestParams) error {
			_, err := c.Beta.Organization.TelemetryDestinations.Test(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationTelemetryDestinationWorkspaceService.List": with(func() anthropicsdkgo.BetaOrganizationTelemetryDestinationWorkspaceListParams {
		return anthropicsdkgo.BetaOrganizationTelemetryDestinationWorkspaceListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationTelemetryDestinationWorkspaceListParams) error {
			_, err := c.Beta.Organization.TelemetryDestinations.Workspaces.List(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationTelemetryDestinationWorkspaceService.Add": with(func() anthropicsdkgo.BetaOrganizationTelemetryDestinationWorkspaceAddParams {
		return anthropicsdkgo.BetaOrganizationTelemetryDestinationWorkspaceAddParams{DestinationID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationTelemetryDestinationWorkspaceAddParams) error {
			_, err := c.Beta.Organization.TelemetryDestinations.Workspaces.Add(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationTelemetryDestinationWorkspaceService.Remove": with(func() anthropicsdkgo.BetaOrganizationTelemetryDestinationWorkspaceRemoveParams {
		return anthropicsdkgo.BetaOrganizationTelemetryDestinationWorkspaceRemoveParams{DestinationID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationTelemetryDestinationWorkspaceRemoveParams) error {
			_, err := c.Beta.Organization.TelemetryDestinations.Workspaces.Remove(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationUserService.Get": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Beta.Organization.Users.Get(ctx, "harness_id")
		return err
	}),
	"BetaOrganizationUserService.Update": with(func() anthropicsdkgo.BetaOrganizationUserUpdateParams {
		return anthropicsdkgo.BetaOrganizationUserUpdateParams{Role: anthropicsdkgo.BetaOrganizationUserUpdateParamsRoleBilling}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationUserUpdateParams) error {
			_, err := c.Beta.Organization.Users.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationUserService.List": with(func() anthropicsdkgo.BetaOrganizationUserListParams {
		return anthropicsdkgo.BetaOrganizationUserListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationUserListParams) error {
			_, err := c.Beta.Organization.Users.List(ctx, p)
			return err
		}),
	"BetaOrganizationUserService.Remove": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Beta.Organization.Users.Remove(ctx, "harness_id")
		return err
	}),
	"BetaOrganizationWebhookService.New": with(func() anthropicsdkgo.BetaOrganizationWebhookNewParams {
		return anthropicsdkgo.BetaOrganizationWebhookNewParams{EnabledEvents: []string{"harness"}, URL: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationWebhookNewParams) error {
			_, err := c.Beta.Organization.Webhooks.New(ctx, p)
			return err
		}),
	"BetaOrganizationWebhookService.Get": with(func() anthropicsdkgo.BetaOrganizationWebhookGetParams {
		return anthropicsdkgo.BetaOrganizationWebhookGetParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationWebhookGetParams) error {
			_, err := c.Beta.Organization.Webhooks.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationWebhookService.Update": with(func() anthropicsdkgo.BetaOrganizationWebhookUpdateParams {
		return anthropicsdkgo.BetaOrganizationWebhookUpdateParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationWebhookUpdateParams) error {
			_, err := c.Beta.Organization.Webhooks.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationWebhookService.List": with(func() anthropicsdkgo.BetaOrganizationWebhookListParams {
		return anthropicsdkgo.BetaOrganizationWebhookListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationWebhookListParams) error {
			_, err := c.Beta.Organization.Webhooks.List(ctx, p)
			return err
		}),
	"BetaOrganizationWebhookService.Delete": with(func() anthropicsdkgo.BetaOrganizationWebhookDeleteParams {
		return anthropicsdkgo.BetaOrganizationWebhookDeleteParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationWebhookDeleteParams) error {
			_, err := c.Beta.Organization.Webhooks.Delete(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationWebhookService.RegenerateSigningSecret": with(func() anthropicsdkgo.BetaOrganizationWebhookRegenerateSigningSecretParams {
		return anthropicsdkgo.BetaOrganizationWebhookRegenerateSigningSecretParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationWebhookRegenerateSigningSecretParams) error {
			_, err := c.Beta.Organization.Webhooks.RegenerateSigningSecret(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationWorkspaceService.New": with(func() anthropicsdkgo.BetaOrganizationWorkspaceNewParams {
		return anthropicsdkgo.BetaOrganizationWorkspaceNewParams{Name: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationWorkspaceNewParams) error {
			_, err := c.Beta.Organization.Workspaces.New(ctx, p)
			return err
		}),
	"BetaOrganizationWorkspaceService.Get": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Beta.Organization.Workspaces.Get(ctx, "harness_id")
		return err
	}),
	"BetaOrganizationWorkspaceService.Update": with(func() anthropicsdkgo.BetaOrganizationWorkspaceUpdateParams {
		return anthropicsdkgo.BetaOrganizationWorkspaceUpdateParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationWorkspaceUpdateParams) error {
			_, err := c.Beta.Organization.Workspaces.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationWorkspaceService.List": with(func() anthropicsdkgo.BetaOrganizationWorkspaceListParams {
		return anthropicsdkgo.BetaOrganizationWorkspaceListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationWorkspaceListParams) error {
			_, err := c.Beta.Organization.Workspaces.List(ctx, p)
			return err
		}),
	"BetaOrganizationWorkspaceService.Archive": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Beta.Organization.Workspaces.Archive(ctx, "harness_id")
		return err
	}),
	"BetaOrganizationWorkspaceMemberService.Get": with(func() anthropicsdkgo.BetaOrganizationWorkspaceMemberGetParams {
		return anthropicsdkgo.BetaOrganizationWorkspaceMemberGetParams{WorkspaceID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationWorkspaceMemberGetParams) error {
			_, err := c.Beta.Organization.Workspaces.Members.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationWorkspaceMemberService.Update": with(func() anthropicsdkgo.BetaOrganizationWorkspaceMemberUpdateParams {
		return anthropicsdkgo.BetaOrganizationWorkspaceMemberUpdateParams{WorkspaceID: "harness", WorkspaceRole: anthropicsdkgo.BetaWorkspaceRoleWorkspaceAdmin}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationWorkspaceMemberUpdateParams) error {
			_, err := c.Beta.Organization.Workspaces.Members.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationWorkspaceMemberService.List": with(func() anthropicsdkgo.BetaOrganizationWorkspaceMemberListParams {
		return anthropicsdkgo.BetaOrganizationWorkspaceMemberListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationWorkspaceMemberListParams) error {
			_, err := c.Beta.Organization.Workspaces.Members.List(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationWorkspaceMemberService.Add": with(func() anthropicsdkgo.BetaOrganizationWorkspaceMemberAddParams {
		return anthropicsdkgo.BetaOrganizationWorkspaceMemberAddParams{UserID: "harness", WorkspaceRole: anthropicsdkgo.BetaNoBillingWorkspaceRoleWorkspaceAdmin}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationWorkspaceMemberAddParams) error {
			_, err := c.Beta.Organization.Workspaces.Members.Add(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationWorkspaceMemberService.Remove": with(func() anthropicsdkgo.BetaOrganizationWorkspaceMemberRemoveParams {
		return anthropicsdkgo.BetaOrganizationWorkspaceMemberRemoveParams{WorkspaceID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationWorkspaceMemberRemoveParams) error {
			_, err := c.Beta.Organization.Workspaces.Members.Remove(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationWorkspaceRateLimitService.Update": with(func() anthropicsdkgo.BetaOrganizationWorkspaceRateLimitUpdateParams {
		return anthropicsdkgo.BetaOrganizationWorkspaceRateLimitUpdateParams{WorkspaceID: "harness", Limits: []anthropicsdkgo.BetaWorkspaceRateLimitUpdateValueParam{anthropicsdkgo.BetaWorkspaceRateLimitUpdateValueParam{Value: param.NewOpt(int64(1)), Type: anthropicsdkgo.BetaWorkspaceRateLimitTypeFastItpmca}}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationWorkspaceRateLimitUpdateParams) error {
			_, err := c.Beta.Organization.Workspaces.RateLimits.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationWorkspaceRateLimitService.List": with(func() anthropicsdkgo.BetaOrganizationWorkspaceRateLimitListParams {
		return anthropicsdkgo.BetaOrganizationWorkspaceRateLimitListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationWorkspaceRateLimitListParams) error {
			_, err := c.Beta.Organization.Workspaces.RateLimits.List(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationWorkspaceServiceAccountService.Get": with(func() anthropicsdkgo.BetaOrganizationWorkspaceServiceAccountGetParams {
		return anthropicsdkgo.BetaOrganizationWorkspaceServiceAccountGetParams{WorkspaceID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationWorkspaceServiceAccountGetParams) error {
			_, err := c.Beta.Organization.Workspaces.ServiceAccounts.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationWorkspaceServiceAccountService.Update": with(func() anthropicsdkgo.BetaOrganizationWorkspaceServiceAccountUpdateParams {
		return anthropicsdkgo.BetaOrganizationWorkspaceServiceAccountUpdateParams{WorkspaceID: "harness", WorkspaceRole: anthropicsdkgo.BetaNoBillingWorkspaceRoleWorkspaceAdmin}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationWorkspaceServiceAccountUpdateParams) error {
			_, err := c.Beta.Organization.Workspaces.ServiceAccounts.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationWorkspaceServiceAccountService.List": with(func() anthropicsdkgo.BetaOrganizationWorkspaceServiceAccountListParams {
		return anthropicsdkgo.BetaOrganizationWorkspaceServiceAccountListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationWorkspaceServiceAccountListParams) error {
			_, err := c.Beta.Organization.Workspaces.ServiceAccounts.List(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationWorkspaceServiceAccountService.Add": with(func() anthropicsdkgo.BetaOrganizationWorkspaceServiceAccountAddParams {
		return anthropicsdkgo.BetaOrganizationWorkspaceServiceAccountAddParams{ServiceAccountID: "harness", WorkspaceRole: anthropicsdkgo.BetaNoBillingWorkspaceRoleWorkspaceAdmin}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationWorkspaceServiceAccountAddParams) error {
			_, err := c.Beta.Organization.Workspaces.ServiceAccounts.Add(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationWorkspaceServiceAccountService.Remove": with(func() anthropicsdkgo.BetaOrganizationWorkspaceServiceAccountRemoveParams {
		return anthropicsdkgo.BetaOrganizationWorkspaceServiceAccountRemoveParams{WorkspaceID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationWorkspaceServiceAccountRemoveParams) error {
			_, err := c.Beta.Organization.Workspaces.ServiceAccounts.Remove(ctx, "harness_id", p)
			return err
		}),
	"BetaSessionService.New": with(func() anthropicsdkgo.BetaSessionNewParams {
		return anthropicsdkgo.BetaSessionNewParams{Agent: anthropicsdkgo.BetaSessionNewParamsAgentUnion{OfString: param.NewOpt(string("harness"))}, EnvironmentID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSessionNewParams) error {
			_, err := c.Beta.Sessions.New(ctx, p)
			return err
		}),
	"BetaSessionService.Get": with(func() anthropicsdkgo.BetaSessionGetParams { return anthropicsdkgo.BetaSessionGetParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSessionGetParams) error {
			_, err := c.Beta.Sessions.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaSessionService.Update": with(func() anthropicsdkgo.BetaSessionUpdateParams { return anthropicsdkgo.BetaSessionUpdateParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSessionUpdateParams) error {
			_, err := c.Beta.Sessions.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaSessionService.List": with(func() anthropicsdkgo.BetaSessionListParams { return anthropicsdkgo.BetaSessionListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSessionListParams) error {
			_, err := c.Beta.Sessions.List(ctx, p)
			return err
		}),
	"BetaSessionService.Delete": with(func() anthropicsdkgo.BetaSessionDeleteParams { return anthropicsdkgo.BetaSessionDeleteParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSessionDeleteParams) error {
			_, err := c.Beta.Sessions.Delete(ctx, "harness_id", p)
			return err
		}),
	"BetaSessionService.Archive": with(func() anthropicsdkgo.BetaSessionArchiveParams { return anthropicsdkgo.BetaSessionArchiveParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSessionArchiveParams) error {
			_, err := c.Beta.Sessions.Archive(ctx, "harness_id", p)
			return err
		}),
	"BetaSessionEventService.List": with(func() anthropicsdkgo.BetaSessionEventListParams { return anthropicsdkgo.BetaSessionEventListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSessionEventListParams) error {
			_, err := c.Beta.Sessions.Events.List(ctx, "harness_id", p)
			return err
		}),
	"BetaSessionEventService.Send": with(func() anthropicsdkgo.BetaSessionEventSendParams {
		return anthropicsdkgo.BetaSessionEventSendParams{Events: []anthropicsdkgo.BetaManagedAgentsEventParamsUnion{anthropicsdkgo.BetaManagedAgentsEventParamsUnion{OfUserMessage: &anthropicsdkgo.BetaManagedAgentsUserMessageEventParams{Content: []anthropicsdkgo.BetaManagedAgentsUserMessageEventParamsContentUnion{anthropicsdkgo.BetaManagedAgentsUserMessageEventParamsContentUnion{OfText: &anthropicsdkgo.BetaManagedAgentsTextBlockParam{Text: "harness", Type: anthropicsdkgo.BetaManagedAgentsTextBlockTypeText}}}, Type: anthropicsdkgo.BetaManagedAgentsUserMessageEventParamsTypeUserMessage}}}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSessionEventSendParams) error {
			_, err := c.Beta.Sessions.Events.Send(ctx, "harness_id", p)
			return err
		}),
	"BetaSessionEventService.StreamEvents": with(func() anthropicsdkgo.BetaSessionEventStreamParams {
		return anthropicsdkgo.BetaSessionEventStreamParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSessionEventStreamParams) error {
			return drain(c.Beta.Sessions.Events.StreamEvents(ctx, "harness_id", p))
		}),
	"BetaSessionResourceService.Get": with(func() anthropicsdkgo.BetaSessionResourceGetParams {
		return anthropicsdkgo.BetaSessionResourceGetParams{SessionID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSessionResourceGetParams) error {
			_, err := c.Beta.Sessions.Resources.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaSessionResourceService.Update": with(func() anthropicsdkgo.BetaSessionResourceUpdateParams {
		return anthropicsdkgo.BetaSessionResourceUpdateParams{SessionID: "harness", AuthorizationToken: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSessionResourceUpdateParams) error {
			_, err := c.Beta.Sessions.Resources.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaSessionResourceService.List": with(func() anthropicsdkgo.BetaSessionResourceListParams {
		return anthropicsdkgo.BetaSessionResourceListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSessionResourceListParams) error {
			_, err := c.Beta.Sessions.Resources.List(ctx, "harness_id", p)
			return err
		}),
	"BetaSessionResourceService.Delete": with(func() anthropicsdkgo.BetaSessionResourceDeleteParams {
		return anthropicsdkgo.BetaSessionResourceDeleteParams{SessionID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSessionResourceDeleteParams) error {
			_, err := c.Beta.Sessions.Resources.Delete(ctx, "harness_id", p)
			return err
		}),
	"BetaSessionResourceService.Add": with(func() anthropicsdkgo.BetaSessionResourceAddParams {
		return anthropicsdkgo.BetaSessionResourceAddParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSessionResourceAddParams) error {
			_, err := c.Beta.Sessions.Resources.Add(ctx, "harness_id", p)
			return err
		}),
	"BetaSessionThreadService.Get": with(func() anthropicsdkgo.BetaSessionThreadGetParams {
		return anthropicsdkgo.BetaSessionThreadGetParams{SessionID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSessionThreadGetParams) error {
			_, err := c.Beta.Sessions.Threads.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaSessionThreadService.List": with(func() anthropicsdkgo.BetaSessionThreadListParams { return anthropicsdkgo.BetaSessionThreadListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSessionThreadListParams) error {
			_, err := c.Beta.Sessions.Threads.List(ctx, "harness_id", p)
			return err
		}),
	"BetaSessionThreadService.Archive": with(func() anthropicsdkgo.BetaSessionThreadArchiveParams {
		return anthropicsdkgo.BetaSessionThreadArchiveParams{SessionID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSessionThreadArchiveParams) error {
			_, err := c.Beta.Sessions.Threads.Archive(ctx, "harness_id", p)
			return err
		}),
	"BetaSessionThreadEventService.List": with(func() anthropicsdkgo.BetaSessionThreadEventListParams {
		return anthropicsdkgo.BetaSessionThreadEventListParams{SessionID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSessionThreadEventListParams) error {
			_, err := c.Beta.Sessions.Threads.Events.List(ctx, "harness_id", p)
			return err
		}),
	"BetaSessionThreadEventService.StreamEvents": with(func() anthropicsdkgo.BetaSessionThreadEventStreamParams {
		return anthropicsdkgo.BetaSessionThreadEventStreamParams{SessionID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSessionThreadEventStreamParams) error {
			return drain(c.Beta.Sessions.Threads.Events.StreamEvents(ctx, "harness_id", p))
		}),
	"BetaSkillService.New": with(func() anthropicsdkgo.BetaSkillNewParams {
		return anthropicsdkgo.BetaSkillNewParams{Files: []io.Reader{strings.NewReader("harness")}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSkillNewParams) error {
			_, err := c.Beta.Skills.New(ctx, p)
			return err
		}),
	"BetaSkillService.Get": with(func() anthropicsdkgo.BetaSkillGetParams { return anthropicsdkgo.BetaSkillGetParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSkillGetParams) error {
			_, err := c.Beta.Skills.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaSkillService.List": with(func() anthropicsdkgo.BetaSkillListParams { return anthropicsdkgo.BetaSkillListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSkillListParams) error {
			_, err := c.Beta.Skills.List(ctx, p)
			return err
		}),
	"BetaSkillService.Delete": with(func() anthropicsdkgo.BetaSkillDeleteParams { return anthropicsdkgo.BetaSkillDeleteParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSkillDeleteParams) error {
			_, err := c.Beta.Skills.Delete(ctx, "harness_id", p)
			return err
		}),
	"BetaSkillVersionService.New": with(func() anthropicsdkgo.BetaSkillVersionNewParams {
		return anthropicsdkgo.BetaSkillVersionNewParams{Files: []io.Reader{strings.NewReader("harness")}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSkillVersionNewParams) error {
			_, err := c.Beta.Skills.Versions.New(ctx, "harness_id", p)
			return err
		}),
	"BetaSkillVersionService.Get": with(func() anthropicsdkgo.BetaSkillVersionGetParams {
		return anthropicsdkgo.BetaSkillVersionGetParams{SkillID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSkillVersionGetParams) error {
			_, err := c.Beta.Skills.Versions.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaSkillVersionService.List": with(func() anthropicsdkgo.BetaSkillVersionListParams { return anthropicsdkgo.BetaSkillVersionListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSkillVersionListParams) error {
			_, err := c.Beta.Skills.Versions.List(ctx, "harness_id", p)
			return err
		}),
	"BetaSkillVersionService.Delete": with(func() anthropicsdkgo.BetaSkillVersionDeleteParams {
		return anthropicsdkgo.BetaSkillVersionDeleteParams{SkillID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSkillVersionDeleteParams) error {
			_, err := c.Beta.Skills.Versions.Delete(ctx, "harness_id", p)
			return err
		}),
	"BetaSkillVersionService.Download": with(func() anthropicsdkgo.BetaSkillVersionDownloadParams {
		return anthropicsdkgo.BetaSkillVersionDownloadParams{SkillID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaSkillVersionDownloadParams) error {
			res, err := c.Beta.Skills.Versions.Download(ctx, "harness_id", p)
			if res != nil {
				res.Body.Close()
			}
			return err
		}),
	"BetaTunnelService.New": with(func() anthropicsdkgo.BetaTunnelNewParams { return anthropicsdkgo.BetaTunnelNewParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaTunnelNewParams) error {
			_, err := c.Beta.Tunnels.New(ctx, p)
			return err
		}),
	"BetaTunnelService.Get": with(func() anthropicsdkgo.BetaTunnelGetParams { return anthropicsdkgo.BetaTunnelGetParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaTunnelGetParams) error {
			_, err := c.Beta.Tunnels.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaTunnelService.List": with(func() anthropicsdkgo.BetaTunnelListParams { return anthropicsdkgo.BetaTunnelListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaTunnelListParams) error {
			_, err := c.Beta.Tunnels.List(ctx, p)
			return err
		}),
	"BetaTunnelService.Archive": with(func() anthropicsdkgo.BetaTunnelArchiveParams { return anthropicsdkgo.BetaTunnelArchiveParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaTunnelArchiveParams) error {
			_, err := c.Beta.Tunnels.Archive(ctx, "harness_id", p)
			return err
		}),
	"BetaTunnelService.RevealToken": with(func() anthropicsdkgo.BetaTunnelRevealTokenParams { return anthropicsdkgo.BetaTunnelRevealTokenParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaTunnelRevealTokenParams) error {
			_, err := c.Beta.Tunnels.RevealToken(ctx, "harness_id", p)
			return err
		}),
	"BetaTunnelService.RotateToken": with(func() anthropicsdkgo.BetaTunnelRotateTokenParams { return anthropicsdkgo.BetaTunnelRotateTokenParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaTunnelRotateTokenParams) error {
			_, err := c.Beta.Tunnels.RotateToken(ctx, "harness_id", p)
			return err
		}),
	"BetaTunnelCertificateService.New": with(func() anthropicsdkgo.BetaTunnelCertificateNewParams {
		return anthropicsdkgo.BetaTunnelCertificateNewParams{CACertificatePEM: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaTunnelCertificateNewParams) error {
			_, err := c.Beta.Tunnels.Certificates.New(ctx, "harness_id", p)
			return err
		}),
	"BetaTunnelCertificateService.Get": with(func() anthropicsdkgo.BetaTunnelCertificateGetParams {
		return anthropicsdkgo.BetaTunnelCertificateGetParams{TunnelID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaTunnelCertificateGetParams) error {
			_, err := c.Beta.Tunnels.Certificates.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaTunnelCertificateService.List": with(func() anthropicsdkgo.BetaTunnelCertificateListParams {
		return anthropicsdkgo.BetaTunnelCertificateListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaTunnelCertificateListParams) error {
			_, err := c.Beta.Tunnels.Certificates.List(ctx, "harness_id", p)
			return err
		}),
	"BetaTunnelCertificateService.Archive": with(func() anthropicsdkgo.BetaTunnelCertificateArchiveParams {
		return anthropicsdkgo.BetaTunnelCertificateArchiveParams{TunnelID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaTunnelCertificateArchiveParams) error {
			_, err := c.Beta.Tunnels.Certificates.Archive(ctx, "harness_id", p)
			return err
		}),
	"BetaUserProfileService.New": with(func() anthropicsdkgo.BetaUserProfileNewParams { return anthropicsdkgo.BetaUserProfileNewParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaUserProfileNewParams) error {
			_, err := c.Beta.UserProfiles.New(ctx, p)
			return err
		}),
	"BetaUserProfileService.Get": with(func() anthropicsdkgo.BetaUserProfileGetParams { return anthropicsdkgo.BetaUserProfileGetParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaUserProfileGetParams) error {
			_, err := c.Beta.UserProfiles.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaUserProfileService.Update": with(func() anthropicsdkgo.BetaUserProfileUpdateParams { return anthropicsdkgo.BetaUserProfileUpdateParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaUserProfileUpdateParams) error {
			_, err := c.Beta.UserProfiles.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaUserProfileService.List": with(func() anthropicsdkgo.BetaUserProfileListParams { return anthropicsdkgo.BetaUserProfileListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaUserProfileListParams) error {
			_, err := c.Beta.UserProfiles.List(ctx, p)
			return err
		}),
	"BetaUserProfileService.Delete": with(func() anthropicsdkgo.BetaUserProfileDeleteParams { return anthropicsdkgo.BetaUserProfileDeleteParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaUserProfileDeleteParams) error {
			_, err := c.Beta.UserProfiles.Delete(ctx, "harness_id", p)
			return err
		}),
	"BetaUserProfileService.NewEnrollmentURL": with(func() anthropicsdkgo.BetaUserProfileNewEnrollmentURLParams {
		return anthropicsdkgo.BetaUserProfileNewEnrollmentURLParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaUserProfileNewEnrollmentURLParams) error {
			_, err := c.Beta.UserProfiles.NewEnrollmentURL(ctx, "harness_id", p)
			return err
		}),
	"BetaUserProfileActionURLService.New": with(func() anthropicsdkgo.BetaUserProfileActionURLNewParams {
		return anthropicsdkgo.BetaUserProfileActionURLNewParams{Action: anthropicsdkgo.BetaUserProfileActionUnionParam{OfEnrollEndUser: &anthropicsdkgo.BetaUserProfileEnrollEndUserActionParam{Type: constant.EnrollEndUser("").Default()}}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaUserProfileActionURLNewParams) error {
			_, err := c.Beta.UserProfiles.ActionURLs.New(ctx, "harness_id", p)
			return err
		}),
	"BetaVaultService.New": with(func() anthropicsdkgo.BetaVaultNewParams {
		return anthropicsdkgo.BetaVaultNewParams{DisplayName: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaVaultNewParams) error {
			_, err := c.Beta.Vaults.New(ctx, p)
			return err
		}),
	"BetaVaultService.Get": with(func() anthropicsdkgo.BetaVaultGetParams { return anthropicsdkgo.BetaVaultGetParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaVaultGetParams) error {
			_, err := c.Beta.Vaults.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaVaultService.Update": with(func() anthropicsdkgo.BetaVaultUpdateParams { return anthropicsdkgo.BetaVaultUpdateParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaVaultUpdateParams) error {
			_, err := c.Beta.Vaults.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaVaultService.List": with(func() anthropicsdkgo.BetaVaultListParams { return anthropicsdkgo.BetaVaultListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaVaultListParams) error {
			_, err := c.Beta.Vaults.List(ctx, p)
			return err
		}),
	"BetaVaultService.Delete": with(func() anthropicsdkgo.BetaVaultDeleteParams { return anthropicsdkgo.BetaVaultDeleteParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaVaultDeleteParams) error {
			_, err := c.Beta.Vaults.Delete(ctx, "harness_id", p)
			return err
		}),
	"BetaVaultService.Archive": with(func() anthropicsdkgo.BetaVaultArchiveParams { return anthropicsdkgo.BetaVaultArchiveParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaVaultArchiveParams) error {
			_, err := c.Beta.Vaults.Archive(ctx, "harness_id", p)
			return err
		}),
	"BetaVaultCredentialService.New": with(func() anthropicsdkgo.BetaVaultCredentialNewParams {
		return anthropicsdkgo.BetaVaultCredentialNewParams{Auth: anthropicsdkgo.BetaVaultCredentialNewParamsAuthUnion{OfMCPOAuth: &anthropicsdkgo.BetaManagedAgentsMCPOAuthCreateParams{AccessToken: "harness", MCPServerURL: "harness", Type: anthropicsdkgo.BetaManagedAgentsMCPOAuthCreateParamsTypeMCPOAuth}}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaVaultCredentialNewParams) error {
			_, err := c.Beta.Vaults.Credentials.New(ctx, "harness_id", p)
			return err
		}),
	"BetaVaultCredentialService.Get": with(func() anthropicsdkgo.BetaVaultCredentialGetParams {
		return anthropicsdkgo.BetaVaultCredentialGetParams{VaultID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaVaultCredentialGetParams) error {
			_, err := c.Beta.Vaults.Credentials.Get(ctx, "harness_id", p)
			return err
		}),
	"BetaVaultCredentialService.Update": with(func() anthropicsdkgo.BetaVaultCredentialUpdateParams {
		return anthropicsdkgo.BetaVaultCredentialUpdateParams{VaultID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaVaultCredentialUpdateParams) error {
			_, err := c.Beta.Vaults.Credentials.Update(ctx, "harness_id", p)
			return err
		}),
	"BetaVaultCredentialService.List": with(func() anthropicsdkgo.BetaVaultCredentialListParams {
		return anthropicsdkgo.BetaVaultCredentialListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaVaultCredentialListParams) error {
			_, err := c.Beta.Vaults.Credentials.List(ctx, "harness_id", p)
			return err
		}),
	"BetaVaultCredentialService.Delete": with(func() anthropicsdkgo.BetaVaultCredentialDeleteParams {
		return anthropicsdkgo.BetaVaultCredentialDeleteParams{VaultID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaVaultCredentialDeleteParams) error {
			_, err := c.Beta.Vaults.Credentials.Delete(ctx, "harness_id", p)
			return err
		}),
	"BetaVaultCredentialService.Archive": with(func() anthropicsdkgo.BetaVaultCredentialArchiveParams {
		return anthropicsdkgo.BetaVaultCredentialArchiveParams{VaultID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaVaultCredentialArchiveParams) error {
			_, err := c.Beta.Vaults.Credentials.Archive(ctx, "harness_id", p)
			return err
		}),
	"BetaVaultCredentialService.MCPOAuthValidate": with(func() anthropicsdkgo.BetaVaultCredentialMCPOAuthValidateParams {
		return anthropicsdkgo.BetaVaultCredentialMCPOAuthValidateParams{VaultID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaVaultCredentialMCPOAuthValidateParams) error {
			_, err := c.Beta.Vaults.Credentials.MCPOAuthValidate(ctx, "harness_id", p)
			return err
		}),
	"CompletionService.New": with(func() anthropicsdkgo.CompletionNewParams {
		return anthropicsdkgo.CompletionNewParams{MaxTokensToSample: 1, Model: "harness", Prompt: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.CompletionNewParams) error {
			_, err := c.Completions.New(ctx, p)
			return err
		}),
	"CompletionService.NewStreaming": with(func() anthropicsdkgo.CompletionNewParams {
		return anthropicsdkgo.CompletionNewParams{MaxTokensToSample: 1, Model: "harness", Prompt: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.CompletionNewParams) error {
			return drain(c.Completions.NewStreaming(ctx, p))
		}),
	"FileService.List": with(func() anthropicsdkgo.FileListParams { return anthropicsdkgo.FileListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.FileListParams) error {
			_, err := c.Files.List(ctx, p)
			return err
		}),
	"FileService.Delete": with(func() anthropicsdkgo.FileDeleteParams { return anthropicsdkgo.FileDeleteParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.FileDeleteParams) error {
			_, err := c.Files.Delete(ctx, "harness_id", p)
			return err
		}),
	"FileService.Download": with(func() anthropicsdkgo.FileDownloadParams { return anthropicsdkgo.FileDownloadParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.FileDownloadParams) error {
			res, err := c.Files.Download(ctx, "harness_id", p)
			if res != nil {
				res.Body.Close()
			}
			return err
		}),
	"FileService.GetMetadata": with(func() anthropicsdkgo.FileGetMetadataParams { return anthropicsdkgo.FileGetMetadataParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.FileGetMetadataParams) error {
			_, err := c.Files.GetMetadata(ctx, "harness_id", p)
			return err
		}),
	"FileService.Upload": with(func() anthropicsdkgo.FileUploadParams {
		return anthropicsdkgo.FileUploadParams{File: strings.NewReader("harness")}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.FileUploadParams) error {
			_, err := c.Files.Upload(ctx, p)
			return err
		}),
	"MessageService.New": with(func() anthropicsdkgo.MessageNewParams {
		return anthropicsdkgo.MessageNewParams{MaxTokens: 1, Messages: []anthropicsdkgo.MessageParam{anthropicsdkgo.MessageParam{Content: []anthropicsdkgo.ContentBlockParamUnion{anthropicsdkgo.ContentBlockParamUnion{OfText: &anthropicsdkgo.TextBlockParam{Text: "harness"}}}, Role: anthropicsdkgo.MessageParamRoleUser}}, Model: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.MessageNewParams) error {
			_, err := c.Messages.New(ctx, p)
			return err
		}),
	"MessageService.NewStreaming": with(func() anthropicsdkgo.MessageNewParams {
		return anthropicsdkgo.MessageNewParams{MaxTokens: 1, Messages: []anthropicsdkgo.MessageParam{anthropicsdkgo.MessageParam{Content: []anthropicsdkgo.ContentBlockParamUnion{anthropicsdkgo.ContentBlockParamUnion{OfText: &anthropicsdkgo.TextBlockParam{Text: "harness"}}}, Role: anthropicsdkgo.MessageParamRoleUser}}, Model: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.MessageNewParams) error {
			return drain(c.Messages.NewStreaming(ctx, p))
		}),
	"MessageService.CountTokens": with(func() anthropicsdkgo.MessageCountTokensParams {
		return anthropicsdkgo.MessageCountTokensParams{Messages: []anthropicsdkgo.MessageParam{anthropicsdkgo.MessageParam{Content: []anthropicsdkgo.ContentBlockParamUnion{anthropicsdkgo.ContentBlockParamUnion{OfText: &anthropicsdkgo.TextBlockParam{Text: "harness"}}}, Role: anthropicsdkgo.MessageParamRoleUser}}, Model: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.MessageCountTokensParams) error {
			_, err := c.Messages.CountTokens(ctx, p)
			return err
		}),
	"MessageBatchService.New": with(func() anthropicsdkgo.MessageBatchNewParams {
		return anthropicsdkgo.MessageBatchNewParams{Requests: []anthropicsdkgo.MessageBatchNewParamsRequest{anthropicsdkgo.MessageBatchNewParamsRequest{CustomID: "harness", Params: anthropicsdkgo.MessageBatchNewParamsRequestParams{MaxTokens: 1, Messages: []anthropicsdkgo.MessageParam{anthropicsdkgo.MessageParam{Content: []anthropicsdkgo.ContentBlockParamUnion{anthropicsdkgo.ContentBlockParamUnion{OfText: &anthropicsdkgo.TextBlockParam{Text: "harness"}}}, Role: anthropicsdkgo.MessageParamRoleUser}}, Model: "harness"}}}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.MessageBatchNewParams) error {
			_, err := c.Messages.Batches.New(ctx, p)
			return err
		}),
	"MessageBatchService.Get": with(func() anthropicsdkgo.MessageBatchGetParams { return anthropicsdkgo.MessageBatchGetParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.MessageBatchGetParams) error {
			_, err := c.Messages.Batches.Get(ctx, "harness_id", p)
			return err
		}),
	"MessageBatchService.List": with(func() anthropicsdkgo.MessageBatchListParams { return anthropicsdkgo.MessageBatchListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.MessageBatchListParams) error {
			_, err := c.Messages.Batches.List(ctx, p)
			return err
		}),
	"MessageBatchService.Delete": with(func() anthropicsdkgo.MessageBatchDeleteParams { return anthropicsdkgo.MessageBatchDeleteParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.MessageBatchDeleteParams) error {
			_, err := c.Messages.Batches.Delete(ctx, "harness_id", p)
			return err
		}),
	"MessageBatchService.Cancel": with(func() anthropicsdkgo.MessageBatchCancelParams { return anthropicsdkgo.MessageBatchCancelParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.MessageBatchCancelParams) error {
			_, err := c.Messages.Batches.Cancel(ctx, "harness_id", p)
			return err
		}),
	"MessageBatchService.ResultsStreaming": with(func() anthropicsdkgo.MessageBatchResultsParams { return anthropicsdkgo.MessageBatchResultsParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.MessageBatchResultsParams) error {
			return drain(c.Messages.Batches.ResultsStreaming(ctx, "harness_id", p))
		}),
	"ModelService.Get": with(func() anthropicsdkgo.ModelGetParams { return anthropicsdkgo.ModelGetParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.ModelGetParams) error {
			_, err := c.Models.Get(ctx, "harness_id", p)
			return err
		}),
	"ModelService.List": with(func() anthropicsdkgo.ModelListParams { return anthropicsdkgo.ModelListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.ModelListParams) error {
			_, err := c.Models.List(ctx, p)
			return err
		}),
	"OrganizationService.Get": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Organization.Get(ctx)
		return err
	}),
	"OrganizationAPIKeyService.Get": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Organization.APIKeys.Get(ctx, "harness_id")
		return err
	}),
	"OrganizationAPIKeyService.Update": with(func() anthropicsdkgo.OrganizationAPIKeyUpdateParams {
		return anthropicsdkgo.OrganizationAPIKeyUpdateParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationAPIKeyUpdateParams) error {
			_, err := c.Organization.APIKeys.Update(ctx, "harness_id", p)
			return err
		}),
	"OrganizationAPIKeyService.List": with(func() anthropicsdkgo.OrganizationAPIKeyListParams {
		return anthropicsdkgo.OrganizationAPIKeyListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationAPIKeyListParams) error {
			_, err := c.Organization.APIKeys.List(ctx, p)
			return err
		}),
	"OrganizationComplianceSettingService.Get": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Organization.ComplianceSettings.Get(ctx)
		return err
	}),
	"OrganizationComplianceSettingService.Update": with(func() anthropicsdkgo.OrganizationComplianceSettingUpdateParams {
		return anthropicsdkgo.OrganizationComplianceSettingUpdateParams{State: anthropicsdkgo.ComplianceSettingsStateParamUnion{OfEnabled: &anthropicsdkgo.ComplianceSettingsStateEnabledParam{Type: constant.Enabled("").Default()}}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationComplianceSettingUpdateParams) error {
			_, err := c.Organization.ComplianceSettings.Update(ctx, p)
			return err
		}),
	"OrganizationExternalKeyService.New": with(func() anthropicsdkgo.OrganizationExternalKeyNewParams {
		return anthropicsdkgo.OrganizationExternalKeyNewParams{ProviderConfig: anthropicsdkgo.OrganizationExternalKeyNewParamsProviderConfigUnion{OfAWS: &anthropicsdkgo.AWSExternalKeyConfigParam{KMSARN: "harness"}}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationExternalKeyNewParams) error {
			_, err := c.Organization.ExternalKeys.New(ctx, p)
			return err
		}),
	"OrganizationExternalKeyService.Get": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Organization.ExternalKeys.Get(ctx, "harness_id")
		return err
	}),
	"OrganizationExternalKeyService.Update": with(func() anthropicsdkgo.OrganizationExternalKeyUpdateParams {
		return anthropicsdkgo.OrganizationExternalKeyUpdateParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationExternalKeyUpdateParams) error {
			_, err := c.Organization.ExternalKeys.Update(ctx, "harness_id", p)
			return err
		}),
	"OrganizationExternalKeyService.List": with(func() anthropicsdkgo.OrganizationExternalKeyListParams {
		return anthropicsdkgo.OrganizationExternalKeyListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationExternalKeyListParams) error {
			_, err := c.Organization.ExternalKeys.List(ctx, p)
			return err
		}),
	"OrganizationExternalKeyService.Delete": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Organization.ExternalKeys.Delete(ctx, "harness_id")
		return err
	}),
	"OrganizationExternalKeyService.Validate": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Organization.ExternalKeys.Validate(ctx, "harness_id")
		return err
	}),
	"OrganizationFederationIssuerService.New": with(func() anthropicsdkgo.OrganizationFederationIssuerNewParams {
		return anthropicsdkgo.OrganizationFederationIssuerNewParams{IssuerURL: "harness", Name: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationFederationIssuerNewParams) error {
			_, err := c.Organization.Federation.Issuers.New(ctx, p)
			return err
		}),
	"OrganizationFederationIssuerService.Get": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Organization.Federation.Issuers.Get(ctx, "harness_id")
		return err
	}),
	"OrganizationFederationIssuerService.Update": with(func() anthropicsdkgo.OrganizationFederationIssuerUpdateParams {
		return anthropicsdkgo.OrganizationFederationIssuerUpdateParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationFederationIssuerUpdateParams) error {
			_, err := c.Organization.Federation.Issuers.Update(ctx, "harness_id", p)
			return err
		}),
	"OrganizationFederationIssuerService.List": with(func() anthropicsdkgo.OrganizationFederationIssuerListParams {
		return anthropicsdkgo.OrganizationFederationIssuerListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationFederationIssuerListParams) error {
			_, err := c.Organization.Federation.Issuers.List(ctx, p)
			return err
		}),
	"OrganizationFederationIssuerService.Archive": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Organization.Federation.Issuers.Archive(ctx, "harness_id")
		return err
	}),
	"OrganizationFederationRuleService.New": with(func() anthropicsdkgo.OrganizationFederationRuleNewParams {
		return anthropicsdkgo.OrganizationFederationRuleNewParams{IssuerID: "harness", Match: anthropicsdkgo.FederationRuleMatchParam{Audience: param.NewOpt(string("harness"))}, Name: "harness", OAuthScope: "harness", Target: anthropicsdkgo.ServiceAccountTargetParam{ServiceAccountID: "harness"}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationFederationRuleNewParams) error {
			_, err := c.Organization.Federation.Rules.New(ctx, p)
			return err
		}),
	"OrganizationFederationRuleService.Get": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Organization.Federation.Rules.Get(ctx, "harness_id")
		return err
	}),
	"OrganizationFederationRuleService.Update": with(func() anthropicsdkgo.OrganizationFederationRuleUpdateParams {
		return anthropicsdkgo.OrganizationFederationRuleUpdateParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationFederationRuleUpdateParams) error {
			_, err := c.Organization.Federation.Rules.Update(ctx, "harness_id", p)
			return err
		}),
	"OrganizationFederationRuleService.List": with(func() anthropicsdkgo.OrganizationFederationRuleListParams {
		return anthropicsdkgo.OrganizationFederationRuleListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationFederationRuleListParams) error {
			_, err := c.Organization.Federation.Rules.List(ctx, p)
			return err
		}),
	"OrganizationFederationRuleService.Archive": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Organization.Federation.Rules.Archive(ctx, "harness_id")
		return err
	}),
	"OrganizationFederationRuleWorkspaceService.List": with(func() anthropicsdkgo.OrganizationFederationRuleWorkspaceListParams {
		return anthropicsdkgo.OrganizationFederationRuleWorkspaceListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationFederationRuleWorkspaceListParams) error {
			_, err := c.Organization.Federation.Rules.Workspaces.List(ctx, "harness_id", p)
			return err
		}),
	"OrganizationFederationRuleWorkspaceService.Add": with(func() anthropicsdkgo.OrganizationFederationRuleWorkspaceAddParams {
		return anthropicsdkgo.OrganizationFederationRuleWorkspaceAddParams{WorkspaceID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationFederationRuleWorkspaceAddParams) error {
			_, err := c.Organization.Federation.Rules.Workspaces.Add(ctx, "harness_id", p)
			return err
		}),
	"OrganizationFederationRuleWorkspaceService.Remove": with(func() anthropicsdkgo.OrganizationFederationRuleWorkspaceRemoveParams {
		return anthropicsdkgo.OrganizationFederationRuleWorkspaceRemoveParams{FederationRuleID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationFederationRuleWorkspaceRemoveParams) error {
			_, err := c.Organization.Federation.Rules.Workspaces.Remove(ctx, "harness_id", p)
			return err
		}),
	"OrganizationInviteService.New": with(func() anthropicsdkgo.OrganizationInviteNewParams {
		return anthropicsdkgo.OrganizationInviteNewParams{Email: "harness", Role: anthropicsdkgo.OrganizationInviteNewParamsRoleBilling}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationInviteNewParams) error {
			_, err := c.Organization.Invites.New(ctx, p)
			return err
		}),
	"OrganizationInviteService.Get": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Organization.Invites.Get(ctx, "harness_id")
		return err
	}),
	"OrganizationInviteService.List": with(func() anthropicsdkgo.OrganizationInviteListParams {
		return anthropicsdkgo.OrganizationInviteListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationInviteListParams) error {
			_, err := c.Organization.Invites.List(ctx, p)
			return err
		}),
	"OrganizationInviteService.Delete": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Organization.Invites.Delete(ctx, "harness_id")
		return err
	}),
	"OrganizationRateLimitService.List": with(func() anthropicsdkgo.OrganizationRateLimitListParams {
		return anthropicsdkgo.OrganizationRateLimitListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationRateLimitListParams) error {
			_, err := c.Organization.RateLimits.List(ctx, p)
			return err
		}),
	"OrganizationServiceAccountService.New": with(func() anthropicsdkgo.OrganizationServiceAccountNewParams {
		return anthropicsdkgo.OrganizationServiceAccountNewParams{Name: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationServiceAccountNewParams) error {
			_, err := c.Organization.ServiceAccounts.New(ctx, p)
			return err
		}),
	"OrganizationServiceAccountService.Get": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Organization.ServiceAccounts.Get(ctx, "harness_id")
		return err
	}),
	"OrganizationServiceAccountService.Update": with(func() anthropicsdkgo.OrganizationServiceAccountUpdateParams {
		return anthropicsdkgo.OrganizationServiceAccountUpdateParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationServiceAccountUpdateParams) error {
			_, err := c.Organization.ServiceAccounts.Update(ctx, "harness_id", p)
			return err
		}),
	"OrganizationServiceAccountService.List": with(func() anthropicsdkgo.OrganizationServiceAccountListParams {
		return anthropicsdkgo.OrganizationServiceAccountListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationServiceAccountListParams) error {
			_, err := c.Organization.ServiceAccounts.List(ctx, p)
			return err
		}),
	"OrganizationServiceAccountService.Archive": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Organization.ServiceAccounts.Archive(ctx, "harness_id")
		return err
	}),
	"OrganizationServiceAccountWorkspaceService.List": with(func() anthropicsdkgo.OrganizationServiceAccountWorkspaceListParams {
		return anthropicsdkgo.OrganizationServiceAccountWorkspaceListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationServiceAccountWorkspaceListParams) error {
			_, err := c.Organization.ServiceAccounts.Workspaces.List(ctx, "harness_id", p)
			return err
		}),
	"OrganizationServiceAccountWorkspaceService.Add": with(func() anthropicsdkgo.OrganizationServiceAccountWorkspaceAddParams {
		return anthropicsdkgo.OrganizationServiceAccountWorkspaceAddParams{WorkspaceID: "harness", WorkspaceRole: anthropicsdkgo.NoBillingWorkspaceRoleWorkspaceAdmin}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationServiceAccountWorkspaceAddParams) error {
			_, err := c.Organization.ServiceAccounts.Workspaces.Add(ctx, "harness_id", p)
			return err
		}),
	"OrganizationServiceAccountWorkspaceService.Remove": with(func() anthropicsdkgo.OrganizationServiceAccountWorkspaceRemoveParams {
		return anthropicsdkgo.OrganizationServiceAccountWorkspaceRemoveParams{ServiceAccountID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationServiceAccountWorkspaceRemoveParams) error {
			_, err := c.Organization.ServiceAccounts.Workspaces.Remove(ctx, "harness_id", p)
			return err
		}),
	"OrganizationUserService.Get": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Organization.Users.Get(ctx, "harness_id")
		return err
	}),
	"OrganizationUserService.Update": with(func() anthropicsdkgo.OrganizationUserUpdateParams {
		return anthropicsdkgo.OrganizationUserUpdateParams{Role: anthropicsdkgo.OrganizationUserUpdateParamsRoleBilling}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationUserUpdateParams) error {
			_, err := c.Organization.Users.Update(ctx, "harness_id", p)
			return err
		}),
	"OrganizationUserService.List": with(func() anthropicsdkgo.OrganizationUserListParams { return anthropicsdkgo.OrganizationUserListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationUserListParams) error {
			_, err := c.Organization.Users.List(ctx, p)
			return err
		}),
	"OrganizationUserService.Remove": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Organization.Users.Remove(ctx, "harness_id")
		return err
	}),
	"OrganizationWorkspaceService.New": with(func() anthropicsdkgo.OrganizationWorkspaceNewParams {
		return anthropicsdkgo.OrganizationWorkspaceNewParams{Name: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationWorkspaceNewParams) error {
			_, err := c.Organization.Workspaces.New(ctx, p)
			return err
		}),
	"OrganizationWorkspaceService.Get": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Organization.Workspaces.Get(ctx, "harness_id")
		return err
	}),
	"OrganizationWorkspaceService.Update": with(func() anthropicsdkgo.OrganizationWorkspaceUpdateParams {
		return anthropicsdkgo.OrganizationWorkspaceUpdateParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationWorkspaceUpdateParams) error {
			_, err := c.Organization.Workspaces.Update(ctx, "harness_id", p)
			return err
		}),
	"OrganizationWorkspaceService.List": with(func() anthropicsdkgo.OrganizationWorkspaceListParams {
		return anthropicsdkgo.OrganizationWorkspaceListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationWorkspaceListParams) error {
			_, err := c.Organization.Workspaces.List(ctx, p)
			return err
		}),
	"OrganizationWorkspaceService.Archive": noParams(func(ctx context.Context, c anthropicsdkgo.Client) error {
		_, err := c.Organization.Workspaces.Archive(ctx, "harness_id")
		return err
	}),
	"OrganizationWorkspaceMemberService.Get": with(func() anthropicsdkgo.OrganizationWorkspaceMemberGetParams {
		return anthropicsdkgo.OrganizationWorkspaceMemberGetParams{WorkspaceID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationWorkspaceMemberGetParams) error {
			_, err := c.Organization.Workspaces.Members.Get(ctx, "harness_id", p)
			return err
		}),
	"OrganizationWorkspaceMemberService.Update": with(func() anthropicsdkgo.OrganizationWorkspaceMemberUpdateParams {
		return anthropicsdkgo.OrganizationWorkspaceMemberUpdateParams{WorkspaceID: "harness", WorkspaceRole: anthropicsdkgo.WorkspaceRoleWorkspaceAdmin}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationWorkspaceMemberUpdateParams) error {
			_, err := c.Organization.Workspaces.Members.Update(ctx, "harness_id", p)
			return err
		}),
	"OrganizationWorkspaceMemberService.List": with(func() anthropicsdkgo.OrganizationWorkspaceMemberListParams {
		return anthropicsdkgo.OrganizationWorkspaceMemberListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationWorkspaceMemberListParams) error {
			_, err := c.Organization.Workspaces.Members.List(ctx, "harness_id", p)
			return err
		}),
	"OrganizationWorkspaceMemberService.Add": with(func() anthropicsdkgo.OrganizationWorkspaceMemberAddParams {
		return anthropicsdkgo.OrganizationWorkspaceMemberAddParams{UserID: "harness", WorkspaceRole: anthropicsdkgo.NoBillingWorkspaceRoleWorkspaceAdmin}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationWorkspaceMemberAddParams) error {
			_, err := c.Organization.Workspaces.Members.Add(ctx, "harness_id", p)
			return err
		}),
	"OrganizationWorkspaceMemberService.Remove": with(func() anthropicsdkgo.OrganizationWorkspaceMemberRemoveParams {
		return anthropicsdkgo.OrganizationWorkspaceMemberRemoveParams{WorkspaceID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationWorkspaceMemberRemoveParams) error {
			_, err := c.Organization.Workspaces.Members.Remove(ctx, "harness_id", p)
			return err
		}),
	"OrganizationWorkspaceRateLimitService.Update": with(func() anthropicsdkgo.OrganizationWorkspaceRateLimitUpdateParams {
		return anthropicsdkgo.OrganizationWorkspaceRateLimitUpdateParams{WorkspaceID: "harness", Limits: []anthropicsdkgo.WorkspaceRateLimitUpdateValueParam{anthropicsdkgo.WorkspaceRateLimitUpdateValueParam{Value: param.NewOpt(int64(1)), Type: anthropicsdkgo.WorkspaceRateLimitTypeFastItpmca}}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationWorkspaceRateLimitUpdateParams) error {
			_, err := c.Organization.Workspaces.RateLimits.Update(ctx, "harness_id", p)
			return err
		}),
	"OrganizationWorkspaceRateLimitService.List": with(func() anthropicsdkgo.OrganizationWorkspaceRateLimitListParams {
		return anthropicsdkgo.OrganizationWorkspaceRateLimitListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationWorkspaceRateLimitListParams) error {
			_, err := c.Organization.Workspaces.RateLimits.List(ctx, "harness_id", p)
			return err
		}),
	"OrganizationWorkspaceServiceAccountService.Get": with(func() anthropicsdkgo.OrganizationWorkspaceServiceAccountGetParams {
		return anthropicsdkgo.OrganizationWorkspaceServiceAccountGetParams{WorkspaceID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationWorkspaceServiceAccountGetParams) error {
			_, err := c.Organization.Workspaces.ServiceAccounts.Get(ctx, "harness_id", p)
			return err
		}),
	"OrganizationWorkspaceServiceAccountService.Update": with(func() anthropicsdkgo.OrganizationWorkspaceServiceAccountUpdateParams {
		return anthropicsdkgo.OrganizationWorkspaceServiceAccountUpdateParams{WorkspaceID: "harness", WorkspaceRole: anthropicsdkgo.NoBillingWorkspaceRoleWorkspaceAdmin}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationWorkspaceServiceAccountUpdateParams) error {
			_, err := c.Organization.Workspaces.ServiceAccounts.Update(ctx, "harness_id", p)
			return err
		}),
	"OrganizationWorkspaceServiceAccountService.List": with(func() anthropicsdkgo.OrganizationWorkspaceServiceAccountListParams {
		return anthropicsdkgo.OrganizationWorkspaceServiceAccountListParams{}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationWorkspaceServiceAccountListParams) error {
			_, err := c.Organization.Workspaces.ServiceAccounts.List(ctx, "harness_id", p)
			return err
		}),
	"OrganizationWorkspaceServiceAccountService.Add": with(func() anthropicsdkgo.OrganizationWorkspaceServiceAccountAddParams {
		return anthropicsdkgo.OrganizationWorkspaceServiceAccountAddParams{ServiceAccountID: "harness", WorkspaceRole: anthropicsdkgo.NoBillingWorkspaceRoleWorkspaceAdmin}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationWorkspaceServiceAccountAddParams) error {
			_, err := c.Organization.Workspaces.ServiceAccounts.Add(ctx, "harness_id", p)
			return err
		}),
	"OrganizationWorkspaceServiceAccountService.Remove": with(func() anthropicsdkgo.OrganizationWorkspaceServiceAccountRemoveParams {
		return anthropicsdkgo.OrganizationWorkspaceServiceAccountRemoveParams{WorkspaceID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.OrganizationWorkspaceServiceAccountRemoveParams) error {
			_, err := c.Organization.Workspaces.ServiceAccounts.Remove(ctx, "harness_id", p)
			return err
		}),
	"SkillService.New": with(func() anthropicsdkgo.SkillNewParams {
		return anthropicsdkgo.SkillNewParams{Files: []io.Reader{strings.NewReader("harness")}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.SkillNewParams) error {
			_, err := c.Skills.New(ctx, p)
			return err
		}),
	"SkillService.Get": with(func() anthropicsdkgo.SkillGetParams { return anthropicsdkgo.SkillGetParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.SkillGetParams) error {
			_, err := c.Skills.Get(ctx, "harness_id", p)
			return err
		}),
	"SkillService.List": with(func() anthropicsdkgo.SkillListParams { return anthropicsdkgo.SkillListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.SkillListParams) error {
			_, err := c.Skills.List(ctx, p)
			return err
		}),
	"SkillService.Delete": with(func() anthropicsdkgo.SkillDeleteParams { return anthropicsdkgo.SkillDeleteParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.SkillDeleteParams) error {
			_, err := c.Skills.Delete(ctx, "harness_id", p)
			return err
		}),
	"SkillVersionService.New": with(func() anthropicsdkgo.SkillVersionNewParams {
		return anthropicsdkgo.SkillVersionNewParams{Files: []io.Reader{strings.NewReader("harness")}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.SkillVersionNewParams) error {
			_, err := c.Skills.Versions.New(ctx, "harness_id", p)
			return err
		}),
	"SkillVersionService.Get": with(func() anthropicsdkgo.SkillVersionGetParams {
		return anthropicsdkgo.SkillVersionGetParams{SkillID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.SkillVersionGetParams) error {
			_, err := c.Skills.Versions.Get(ctx, "harness_id", p)
			return err
		}),
	"SkillVersionService.List": with(func() anthropicsdkgo.SkillVersionListParams { return anthropicsdkgo.SkillVersionListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.SkillVersionListParams) error {
			_, err := c.Skills.Versions.List(ctx, "harness_id", p)
			return err
		}),
	"SkillVersionService.Delete": with(func() anthropicsdkgo.SkillVersionDeleteParams {
		return anthropicsdkgo.SkillVersionDeleteParams{SkillID: "harness"}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.SkillVersionDeleteParams) error {
			_, err := c.Skills.Versions.Delete(ctx, "harness_id", p)
			return err
		}),
	"UserProfileService.New": with(func() anthropicsdkgo.UserProfileNewParams { return anthropicsdkgo.UserProfileNewParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.UserProfileNewParams) error {
			_, err := c.UserProfiles.New(ctx, p)
			return err
		}),
	"UserProfileService.Get": with(func() anthropicsdkgo.UserProfileGetParams { return anthropicsdkgo.UserProfileGetParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.UserProfileGetParams) error {
			_, err := c.UserProfiles.Get(ctx, "harness_id", p)
			return err
		}),
	"UserProfileService.Update": with(func() anthropicsdkgo.UserProfileUpdateParams { return anthropicsdkgo.UserProfileUpdateParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.UserProfileUpdateParams) error {
			_, err := c.UserProfiles.Update(ctx, "harness_id", p)
			return err
		}),
	"UserProfileService.List": with(func() anthropicsdkgo.UserProfileListParams { return anthropicsdkgo.UserProfileListParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.UserProfileListParams) error {
			_, err := c.UserProfiles.List(ctx, p)
			return err
		}),
	"UserProfileService.Delete": with(func() anthropicsdkgo.UserProfileDeleteParams { return anthropicsdkgo.UserProfileDeleteParams{} },
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.UserProfileDeleteParams) error {
			_, err := c.UserProfiles.Delete(ctx, "harness_id", p)
			return err
		}),
	"UserProfileActionURLService.New": with(func() anthropicsdkgo.UserProfileActionURLNewParams {
		return anthropicsdkgo.UserProfileActionURLNewParams{Action: anthropicsdkgo.UserProfileActionUnionParam{OfEnrollEndUser: &anthropicsdkgo.UserProfileEnrollEndUserActionParam{Type: constant.EnrollEndUser("").Default()}}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.UserProfileActionURLNewParams) error {
			_, err := c.UserProfiles.ActionURLs.New(ctx, "harness_id", p)
			return err
		}),
	"BetaOrganizationPluginService.New": with(func() anthropicsdkgo.BetaOrganizationPluginNewParams {
		return anthropicsdkgo.BetaOrganizationPluginNewParams{Files: []io.Reader{strings.NewReader("harness")}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationPluginNewParams) error {
			_, err := c.Beta.Organization.Plugins.New(ctx, p)
			return err
		}),
	"BetaOrganizationPluginMarketplaceService.ValidateArchive": with(func() anthropicsdkgo.BetaOrganizationPluginMarketplaceValidateArchiveParams {
		return anthropicsdkgo.BetaOrganizationPluginMarketplaceValidateArchiveParams{Archive: strings.NewReader("harness")}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationPluginMarketplaceValidateArchiveParams) error {
			_, err := c.Beta.Organization.PluginMarketplaces.ValidateArchive(ctx, p)
			return err
		}),
	"BetaOrganizationPluginVersionService.New": with(func() anthropicsdkgo.BetaOrganizationPluginVersionNewParams {
		return anthropicsdkgo.BetaOrganizationPluginVersionNewParams{Files: []io.Reader{strings.NewReader("harness")}}
	},
		func(ctx context.Context, c anthropicsdkgo.Client, p anthropicsdkgo.BetaOrganizationPluginVersionNewParams) error {
			_, err := c.Beta.Organization.Plugins.Versions.New(ctx, "harness_id", p)
			return err
		}),
}

// skipped lists the call-table SDK methods the generator wrote no call for, with the cause (spec FR-021).
var skipped = map[string]string{}
