// Code written by scripts/gen-args.py from github.com/openai/openai-go/v3 and calltable.json (decisions.md D-IM-14); committed
// and read like hand-written code. Each entry fills every field the SDK marks api:"required" with a fixed placeholder
// value (research R-08; decisions.md D-IM-11).

package openaicalls

import (
	"context"
	"strings"

	openaigo "github.com/openai/openai-go/v3"
	"github.com/openai/openai-go/v3/conversations"
	"github.com/openai/openai-go/v3/live"
	"github.com/openai/openai-go/v3/packages/param"
	"github.com/openai/openai-go/v3/realtime"
	"github.com/openai/openai-go/v3/responses"
	"github.com/openai/openai-go/v3/shared/constant"
	"github.com/openai/openai-go/v3/webhooks"
)

// calls maps each call-table SDK method to its call.
var calls = map[string]entry{
	"AdminOrganizationAdminAPIKeyService.New": with(func() openaigo.AdminOrganizationAdminAPIKeyNewParams {
		return openaigo.AdminOrganizationAdminAPIKeyNewParams{Name: "harness"}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationAdminAPIKeyNewParams) error {
			_, err := c.Admin.Organization.AdminAPIKeys.New(ctx, p)
			return err
		}),
	"AdminOrganizationAdminAPIKeyService.List": with(func() openaigo.AdminOrganizationAdminAPIKeyListParams {
		return openaigo.AdminOrganizationAdminAPIKeyListParams{}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationAdminAPIKeyListParams) error {
			_, err := c.Admin.Organization.AdminAPIKeys.List(ctx, p)
			return err
		}),
	"AdminOrganizationAuditLogService.List": with(func() openaigo.AdminOrganizationAuditLogListParams {
		return openaigo.AdminOrganizationAuditLogListParams{}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationAuditLogListParams) error {
			_, err := c.Admin.Organization.AuditLogs.List(ctx, p)
			return err
		}),
	"AdminOrganizationCertificateService.New": with(func() openaigo.AdminOrganizationCertificateNewParams {
		return openaigo.AdminOrganizationCertificateNewParams{Certificate: "harness"}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationCertificateNewParams) error {
			_, err := c.Admin.Organization.Certificates.New(ctx, p)
			return err
		}),
	"AdminOrganizationCertificateService.List": with(func() openaigo.AdminOrganizationCertificateListParams {
		return openaigo.AdminOrganizationCertificateListParams{}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationCertificateListParams) error {
			_, err := c.Admin.Organization.Certificates.List(ctx, p)
			return err
		}),
	"AdminOrganizationCertificateService.Activate": with(func() openaigo.AdminOrganizationCertificateActivateParams {
		return openaigo.AdminOrganizationCertificateActivateParams{CertificateIDs: []string{"harness"}}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationCertificateActivateParams) error {
			_, err := c.Admin.Organization.Certificates.Activate(ctx, p)
			return err
		}),
	"AdminOrganizationCertificateService.Deactivate": with(func() openaigo.AdminOrganizationCertificateDeactivateParams {
		return openaigo.AdminOrganizationCertificateDeactivateParams{CertificateIDs: []string{"harness"}}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationCertificateDeactivateParams) error {
			_, err := c.Admin.Organization.Certificates.Deactivate(ctx, p)
			return err
		}),
	"AdminOrganizationDataRetentionService.Get": noParams(func(ctx context.Context, c openaigo.Client) error {
		_, err := c.Admin.Organization.DataRetention.Get(ctx)
		return err
	}),
	"AdminOrganizationDataRetentionService.Update": with(func() openaigo.AdminOrganizationDataRetentionUpdateParams {
		return openaigo.AdminOrganizationDataRetentionUpdateParams{RetentionType: openaigo.AdminOrganizationDataRetentionUpdateParamsRetentionTypeZeroDataRetention}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationDataRetentionUpdateParams) error {
			_, err := c.Admin.Organization.DataRetention.Update(ctx, p)
			return err
		}),
	"AdminOrganizationExternalKeyService.New": with(func() openaigo.AdminOrganizationExternalKeyNewParams {
		return openaigo.AdminOrganizationExternalKeyNewParams{OfAws: &openaigo.AdminOrganizationExternalKeyNewParamsBodyAws{ExternalID: "harness", KmsArn: "harness", Name: "harness", RoleArn: "harness"}}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationExternalKeyNewParams) error {
			_, err := c.Admin.Organization.ExternalKeys.New(ctx, p)
			return err
		}),
	"AdminOrganizationExternalKeyService.List": with(func() openaigo.AdminOrganizationExternalKeyListParams {
		return openaigo.AdminOrganizationExternalKeyListParams{}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationExternalKeyListParams) error {
			_, err := c.Admin.Organization.ExternalKeys.List(ctx, p)
			return err
		}),
	"AdminOrganizationExternalStorageService.New": with(func() openaigo.AdminOrganizationExternalStorageNewParams {
		return openaigo.AdminOrganizationExternalStorageNewParams{ProjectID: "harness", Provider: openaigo.AdminOrganizationExternalStorageNewParamsProviderUnion{OfAws: &openaigo.AdminOrganizationExternalStorageNewParamsProviderAws{Bucket: "harness", RoleArn: "harness"}}}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationExternalStorageNewParams) error {
			_, err := c.Admin.Organization.ExternalStorage.New(ctx, p)
			return err
		}),
	"AdminOrganizationExternalStorageService.List": with(func() openaigo.AdminOrganizationExternalStorageListParams {
		return openaigo.AdminOrganizationExternalStorageListParams{}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationExternalStorageListParams) error {
			_, err := c.Admin.Organization.ExternalStorage.List(ctx, p)
			return err
		}),
	"AdminOrganizationGroupService.New": with(func() openaigo.AdminOrganizationGroupNewParams {
		return openaigo.AdminOrganizationGroupNewParams{Name: "harness"}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationGroupNewParams) error {
			_, err := c.Admin.Organization.Groups.New(ctx, p)
			return err
		}),
	"AdminOrganizationGroupService.List": with(func() openaigo.AdminOrganizationGroupListParams { return openaigo.AdminOrganizationGroupListParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationGroupListParams) error {
			_, err := c.Admin.Organization.Groups.List(ctx, p)
			return err
		}),
	"AdminOrganizationInviteService.New": with(func() openaigo.AdminOrganizationInviteNewParams {
		return openaigo.AdminOrganizationInviteNewParams{Email: "harness", Role: openaigo.AdminOrganizationInviteNewParamsRoleReader}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationInviteNewParams) error {
			_, err := c.Admin.Organization.Invites.New(ctx, p)
			return err
		}),
	"AdminOrganizationInviteService.List": with(func() openaigo.AdminOrganizationInviteListParams { return openaigo.AdminOrganizationInviteListParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationInviteListParams) error {
			_, err := c.Admin.Organization.Invites.List(ctx, p)
			return err
		}),
	"AdminOrganizationProjectService.New": with(func() openaigo.AdminOrganizationProjectNewParams {
		return openaigo.AdminOrganizationProjectNewParams{Name: "harness"}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationProjectNewParams) error {
			_, err := c.Admin.Organization.Projects.New(ctx, p)
			return err
		}),
	"AdminOrganizationProjectService.List": with(func() openaigo.AdminOrganizationProjectListParams {
		return openaigo.AdminOrganizationProjectListParams{}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationProjectListParams) error {
			_, err := c.Admin.Organization.Projects.List(ctx, p)
			return err
		}),
	"AdminOrganizationRoleService.New": with(func() openaigo.AdminOrganizationRoleNewParams {
		return openaigo.AdminOrganizationRoleNewParams{Permissions: []string{"harness"}, RoleName: "harness"}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationRoleNewParams) error {
			_, err := c.Admin.Organization.Roles.New(ctx, p)
			return err
		}),
	"AdminOrganizationRoleService.List": with(func() openaigo.AdminOrganizationRoleListParams { return openaigo.AdminOrganizationRoleListParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationRoleListParams) error {
			_, err := c.Admin.Organization.Roles.List(ctx, p)
			return err
		}),
	"AdminOrganizationSpendAlertService.New": with(func() openaigo.AdminOrganizationSpendAlertNewParams {
		return openaigo.AdminOrganizationSpendAlertNewParams{Currency: openaigo.AdminOrganizationSpendAlertNewParamsCurrencyUsd, Interval: openaigo.AdminOrganizationSpendAlertNewParamsIntervalMonth, NotificationChannel: openaigo.AdminOrganizationSpendAlertNewParamsNotificationChannel{Recipients: []string{"harness"}}, ThresholdAmount: 1}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationSpendAlertNewParams) error {
			_, err := c.Admin.Organization.SpendAlerts.New(ctx, p)
			return err
		}),
	"AdminOrganizationSpendAlertService.List": with(func() openaigo.AdminOrganizationSpendAlertListParams {
		return openaigo.AdminOrganizationSpendAlertListParams{}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationSpendAlertListParams) error {
			_, err := c.Admin.Organization.SpendAlerts.List(ctx, p)
			return err
		}),
	"AdminOrganizationSpendLimitService.Get": noParams(func(ctx context.Context, c openaigo.Client) error {
		_, err := c.Admin.Organization.SpendLimit.Get(ctx)
		return err
	}),
	"AdminOrganizationSpendLimitService.Update": with(func() openaigo.AdminOrganizationSpendLimitUpdateParams {
		return openaigo.AdminOrganizationSpendLimitUpdateParams{Currency: openaigo.AdminOrganizationSpendLimitUpdateParamsCurrencyUsd, Interval: openaigo.AdminOrganizationSpendLimitUpdateParamsIntervalMonth, ThresholdAmount: 1}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationSpendLimitUpdateParams) error {
			_, err := c.Admin.Organization.SpendLimit.Update(ctx, p)
			return err
		}),
	"AdminOrganizationSpendLimitService.Delete": noParams(func(ctx context.Context, c openaigo.Client) error {
		_, err := c.Admin.Organization.SpendLimit.Delete(ctx)
		return err
	}),
	"AdminOrganizationUsageService.AudioSpeeches": with(func() openaigo.AdminOrganizationUsageAudioSpeechesParams {
		return openaigo.AdminOrganizationUsageAudioSpeechesParams{StartTime: 1}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationUsageAudioSpeechesParams) error {
			_, err := c.Admin.Organization.Usage.AudioSpeeches(ctx, p)
			return err
		}),
	"AdminOrganizationUsageService.AudioTranscriptions": with(func() openaigo.AdminOrganizationUsageAudioTranscriptionsParams {
		return openaigo.AdminOrganizationUsageAudioTranscriptionsParams{StartTime: 1}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationUsageAudioTranscriptionsParams) error {
			_, err := c.Admin.Organization.Usage.AudioTranscriptions(ctx, p)
			return err
		}),
	"AdminOrganizationUsageService.CodeInterpreterSessions": with(func() openaigo.AdminOrganizationUsageCodeInterpreterSessionsParams {
		return openaigo.AdminOrganizationUsageCodeInterpreterSessionsParams{StartTime: 1}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationUsageCodeInterpreterSessionsParams) error {
			_, err := c.Admin.Organization.Usage.CodeInterpreterSessions(ctx, p)
			return err
		}),
	"AdminOrganizationUsageService.Completions": with(func() openaigo.AdminOrganizationUsageCompletionsParams {
		return openaigo.AdminOrganizationUsageCompletionsParams{StartTime: 1}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationUsageCompletionsParams) error {
			_, err := c.Admin.Organization.Usage.Completions(ctx, p)
			return err
		}),
	"AdminOrganizationUsageService.Costs": with(func() openaigo.AdminOrganizationUsageCostsParams {
		return openaigo.AdminOrganizationUsageCostsParams{StartTime: 1}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationUsageCostsParams) error {
			_, err := c.Admin.Organization.Usage.Costs(ctx, p)
			return err
		}),
	"AdminOrganizationUsageService.Decisions": with(func() openaigo.AdminOrganizationUsageDecisionsParams {
		return openaigo.AdminOrganizationUsageDecisionsParams{StartTime: 1}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationUsageDecisionsParams) error {
			_, err := c.Admin.Organization.Usage.Decisions(ctx, p)
			return err
		}),
	"AdminOrganizationUsageService.Embeddings": with(func() openaigo.AdminOrganizationUsageEmbeddingsParams {
		return openaigo.AdminOrganizationUsageEmbeddingsParams{StartTime: 1}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationUsageEmbeddingsParams) error {
			_, err := c.Admin.Organization.Usage.Embeddings(ctx, p)
			return err
		}),
	"AdminOrganizationUsageService.FileSearchCalls": with(func() openaigo.AdminOrganizationUsageFileSearchCallsParams {
		return openaigo.AdminOrganizationUsageFileSearchCallsParams{StartTime: 1}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationUsageFileSearchCallsParams) error {
			_, err := c.Admin.Organization.Usage.FileSearchCalls(ctx, p)
			return err
		}),
	"AdminOrganizationUsageService.Images": with(func() openaigo.AdminOrganizationUsageImagesParams {
		return openaigo.AdminOrganizationUsageImagesParams{StartTime: 1}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationUsageImagesParams) error {
			_, err := c.Admin.Organization.Usage.Images(ctx, p)
			return err
		}),
	"AdminOrganizationUsageService.Moderations": with(func() openaigo.AdminOrganizationUsageModerationsParams {
		return openaigo.AdminOrganizationUsageModerationsParams{StartTime: 1}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationUsageModerationsParams) error {
			_, err := c.Admin.Organization.Usage.Moderations(ctx, p)
			return err
		}),
	"AdminOrganizationUsageService.VectorStores": with(func() openaigo.AdminOrganizationUsageVectorStoresParams {
		return openaigo.AdminOrganizationUsageVectorStoresParams{StartTime: 1}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationUsageVectorStoresParams) error {
			_, err := c.Admin.Organization.Usage.VectorStores(ctx, p)
			return err
		}),
	"AdminOrganizationUsageService.WebSearchCalls": with(func() openaigo.AdminOrganizationUsageWebSearchCallsParams {
		return openaigo.AdminOrganizationUsageWebSearchCallsParams{StartTime: 1}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationUsageWebSearchCallsParams) error {
			_, err := c.Admin.Organization.Usage.WebSearchCalls(ctx, p)
			return err
		}),
	"AdminOrganizationUserService.List": with(func() openaigo.AdminOrganizationUserListParams { return openaigo.AdminOrganizationUserListParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationUserListParams) error {
			_, err := c.Admin.Organization.Users.List(ctx, p)
			return err
		}),
	"AdminOrganizationWorkloadIdentityProviderService.New": with(func() openaigo.AdminOrganizationWorkloadIdentityProviderNewParams {
		return openaigo.AdminOrganizationWorkloadIdentityProviderNewParams{Audience: "harness", Issuer: "harness", Name: "harness"}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationWorkloadIdentityProviderNewParams) error {
			_, err := c.Admin.Organization.WorkloadIdentityProviders.New(ctx, p)
			return err
		}),
	"AdminOrganizationWorkloadIdentityProviderService.List": with(func() openaigo.AdminOrganizationWorkloadIdentityProviderListParams {
		return openaigo.AdminOrganizationWorkloadIdentityProviderListParams{}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AdminOrganizationWorkloadIdentityProviderListParams) error {
			_, err := c.Admin.Organization.WorkloadIdentityProviders.List(ctx, p)
			return err
		}),
	"AudioSpeechService.New": with(func() openaigo.AudioSpeechNewParams {
		return openaigo.AudioSpeechNewParams{Input: "harness", Model: "harness", Voice: openaigo.AudioSpeechNewParamsVoiceUnion{OfString: param.NewOpt(string("harness"))}}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AudioSpeechNewParams) error {
			res, err := c.Audio.Speech.New(ctx, p)
			if res != nil {
				res.Body.Close()
			}
			return err
		}),
	"AudioTranscriptionService.New": with(func() openaigo.AudioTranscriptionNewParams {
		return openaigo.AudioTranscriptionNewParams{File: strings.NewReader("harness"), Model: "harness"}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AudioTranscriptionNewParams) error {
			_, err := c.Audio.Transcriptions.New(ctx, p)
			return err
		}),
	"AudioTranscriptionService.NewStreaming": with(func() openaigo.AudioTranscriptionNewParams {
		return openaigo.AudioTranscriptionNewParams{File: strings.NewReader("harness"), Model: "harness"}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AudioTranscriptionNewParams) error {
			return drain(c.Audio.Transcriptions.NewStreaming(ctx, p))
		}),
	"AudioTranslationService.New": with(func() openaigo.AudioTranslationNewParams {
		return openaigo.AudioTranslationNewParams{File: strings.NewReader("harness"), Model: "harness"}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AudioTranslationNewParams) error {
			_, err := c.Audio.Translations.New(ctx, p)
			return err
		}),
	"AudioVoiceService.New": with(func() openaigo.AudioVoiceNewParams {
		return openaigo.AudioVoiceNewParams{OfAudioSample: &openaigo.AudioVoiceNewParamsBodyAudioSample{AudioSample: strings.NewReader("harness"), Consent: "harness", Name: "harness"}}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AudioVoiceNewParams) error {
			_, err := c.Audio.Voices.New(ctx, p)
			return err
		}),
	"AudioVoiceConsentService.New": with(func() openaigo.AudioVoiceConsentNewParams {
		return openaigo.AudioVoiceConsentNewParams{Language: "harness", Name: "harness", Recording: strings.NewReader("harness")}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.AudioVoiceConsentNewParams) error {
			_, err := c.Audio.VoiceConsents.New(ctx, p)
			return err
		}),
	"AudioVoiceConsentService.List": with(func() openaigo.AudioVoiceConsentListParams { return openaigo.AudioVoiceConsentListParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.AudioVoiceConsentListParams) error {
			_, err := c.Audio.VoiceConsents.List(ctx, p)
			return err
		}),
	"BatchService.New": with(func() openaigo.BatchNewParams {
		return openaigo.BatchNewParams{CompletionWindow: openaigo.BatchNewParamsCompletionWindow24h, Endpoint: openaigo.BatchNewParamsEndpointV1Responses, InputFileID: "harness"}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.BatchNewParams) error {
			_, err := c.Batches.New(ctx, p)
			return err
		}),
	"BatchService.List": with(func() openaigo.BatchListParams { return openaigo.BatchListParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.BatchListParams) error {
			_, err := c.Batches.List(ctx, p)
			return err
		}),
	"BetaAgentService.New": with(func() openaigo.BetaAgentNewParams { return openaigo.BetaAgentNewParams{Model: "harness"} },
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaAgentNewParams) error {
			_, err := c.Beta.Agents.New(ctx, p)
			return err
		}),
	"BetaAgentService.List": with(func() openaigo.BetaAgentListParams { return openaigo.BetaAgentListParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaAgentListParams) error {
			_, err := c.Beta.Agents.List(ctx, p)
			return err
		}),
	"BetaAgentAutomationService.New": with(func() openaigo.BetaAgentAutomationNewParams {
		return openaigo.BetaAgentAutomationNewParams{CreateAutomationParams: openaigo.AutomationScheduleParamUnion{OfParamPeriodic: &openaigo.AutomationScheduleParamPeriodic{Expression: "harness", Name: "harness", Target: openaigo.AutomationTargetParamUnion{OfParamNewSession: &openaigo.AutomationTargetParamNewSession{Environment: openaigo.EnvironmentParamUnion{OfParamNone: &openaigo.EnvironmentParamNone{Type: constant.None("").Default()}}, Input: []openaigo.AgentSessionInputMessageParam{openaigo.AgentSessionInputMessageParam{Content: []openaigo.InputContentParamUnion{openaigo.InputContentParamUnion{OfParamInputText: &openaigo.InputContentParamInputText{Text: "harness"}}}}}}}, Timezone: "harness"}}}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaAgentAutomationNewParams) error {
			_, err := c.Beta.Agents.Automations.New(ctx, p)
			return err
		}),
	"BetaAgentAutomationService.List": with(func() openaigo.BetaAgentAutomationListParams { return openaigo.BetaAgentAutomationListParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaAgentAutomationListParams) error {
			_, err := c.Beta.Agents.Automations.List(ctx, p)
			return err
		}),
	"BetaAgentEnvironmentService.New": with(func() openaigo.BetaAgentEnvironmentNewParams {
		return openaigo.BetaAgentEnvironmentNewParams{Environment: openaigo.BetaAgentEnvironmentNewParamsEnvironment{EnvironmentTemplateID: param.NewOpt(string("harness"))}}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaAgentEnvironmentNewParams) error {
			_, err := c.Beta.Agents.Environments.New(ctx, p)
			return err
		}),
	"BetaAgentEnvironmentService.List": with(func() openaigo.BetaAgentEnvironmentListParams { return openaigo.BetaAgentEnvironmentListParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaAgentEnvironmentListParams) error {
			_, err := c.Beta.Agents.Environments.List(ctx, p)
			return err
		}),
	"BetaAgentEnvironmentTemplateService.New": with(func() openaigo.BetaAgentEnvironmentTemplateNewParams {
		return openaigo.BetaAgentEnvironmentTemplateNewParams{}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaAgentEnvironmentTemplateNewParams) error {
			_, err := c.Beta.Agents.Environments.Templates.New(ctx, p)
			return err
		}),
	"BetaAgentEnvironmentTemplateService.List": with(func() openaigo.BetaAgentEnvironmentTemplateListParams {
		return openaigo.BetaAgentEnvironmentTemplateListParams{}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaAgentEnvironmentTemplateListParams) error {
			_, err := c.Beta.Agents.Environments.Templates.List(ctx, p)
			return err
		}),
	"BetaAgentSessionService.New": with(func() openaigo.BetaAgentSessionNewParams {
		return openaigo.BetaAgentSessionNewParams{Environment: openaigo.EnvironmentParamUnion{OfParamNone: &openaigo.EnvironmentParamNone{Type: constant.None("").Default()}}}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaAgentSessionNewParams) error {
			_, err := c.Beta.Agents.Sessions.New(ctx, p)
			return err
		}),
	"BetaAgentSessionService.NewStreaming": with(func() openaigo.BetaAgentSessionNewParams {
		return openaigo.BetaAgentSessionNewParams{Environment: openaigo.EnvironmentParamUnion{OfParamNone: &openaigo.EnvironmentParamNone{Type: constant.None("").Default()}}}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaAgentSessionNewParams) error {
			return drain(c.Beta.Agents.Sessions.NewStreaming(ctx, p))
		}),
	"BetaAgentSessionService.List": with(func() openaigo.BetaAgentSessionListParams { return openaigo.BetaAgentSessionListParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaAgentSessionListParams) error {
			_, err := c.Beta.Agents.Sessions.List(ctx, p)
			return err
		}),
	"BetaAgentVaultService.New": with(func() openaigo.BetaAgentVaultNewParams { return openaigo.BetaAgentVaultNewParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaAgentVaultNewParams) error {
			_, err := c.Beta.Agents.Vaults.New(ctx, p)
			return err
		}),
	"BetaAgentVaultService.List": with(func() openaigo.BetaAgentVaultListParams { return openaigo.BetaAgentVaultListParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaAgentVaultListParams) error {
			_, err := c.Beta.Agents.Vaults.List(ctx, p)
			return err
		}),
	"BetaAssistantService.New": with(func() openaigo.BetaAssistantNewParams { return openaigo.BetaAssistantNewParams{Model: "harness"} },
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaAssistantNewParams) error {
			_, err := c.Beta.Assistants.New(ctx, p)
			return err
		}),
	"BetaAssistantService.List": with(func() openaigo.BetaAssistantListParams { return openaigo.BetaAssistantListParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaAssistantListParams) error {
			_, err := c.Beta.Assistants.List(ctx, p)
			return err
		}),
	"BetaChatKitSessionService.New": with(func() openaigo.BetaChatKitSessionNewParams {
		return openaigo.BetaChatKitSessionNewParams{User: "harness", Workflow: openaigo.ChatSessionWorkflowParam{ID: "harness"}}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaChatKitSessionNewParams) error {
			_, err := c.Beta.ChatKit.Sessions.New(ctx, p)
			return err
		}),
	"BetaChatKitThreadService.List": with(func() openaigo.BetaChatKitThreadListParams { return openaigo.BetaChatKitThreadListParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaChatKitThreadListParams) error {
			_, err := c.Beta.ChatKit.Threads.List(ctx, p)
			return err
		}),
	"BetaResponseService.New": with(func() openaigo.BetaResponseNewParams { return openaigo.BetaResponseNewParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaResponseNewParams) error {
			_, err := c.Beta.Responses.New(ctx, p)
			return err
		}),
	"BetaResponseService.NewStreaming": with(func() openaigo.BetaResponseNewParams { return openaigo.BetaResponseNewParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaResponseNewParams) error {
			return drain(c.Beta.Responses.NewStreaming(ctx, p))
		}),
	"BetaResponseService.Compact": with(func() openaigo.BetaResponseCompactParams {
		return openaigo.BetaResponseCompactParams{Model: openaigo.BetaResponseCompactParamsModelGPT6Astra}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaResponseCompactParams) error {
			_, err := c.Beta.Responses.Compact(ctx, p)
			return err
		}),
	"BetaResponseInputTokenService.Count": with(func() openaigo.BetaResponseInputTokenCountParams { return openaigo.BetaResponseInputTokenCountParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaResponseInputTokenCountParams) error {
			_, err := c.Beta.Responses.InputTokens.Count(ctx, p)
			return err
		}),
	"BetaThreadService.New": with(func() openaigo.BetaThreadNewParams { return openaigo.BetaThreadNewParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaThreadNewParams) error {
			_, err := c.Beta.Threads.New(ctx, p)
			return err
		}),
	"BetaThreadService.NewAndRun": with(func() openaigo.BetaThreadNewAndRunParams {
		return openaigo.BetaThreadNewAndRunParams{AssistantID: "harness"}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaThreadNewAndRunParams) error {
			_, err := c.Beta.Threads.NewAndRun(ctx, p)
			return err
		}),
	"BetaThreadService.NewAndRunStreaming": with(func() openaigo.BetaThreadNewAndRunParams {
		return openaigo.BetaThreadNewAndRunParams{AssistantID: "harness"}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.BetaThreadNewAndRunParams) error {
			return drain(c.Beta.Threads.NewAndRunStreaming(ctx, p))
		}),
	"ChatCompletionService.New": with(func() openaigo.ChatCompletionNewParams {
		return openaigo.ChatCompletionNewParams{Messages: []openaigo.ChatCompletionMessageParamUnion{openaigo.ChatCompletionMessageParamUnion{OfDeveloper: &openaigo.ChatCompletionDeveloperMessageParam{Content: openaigo.ChatCompletionDeveloperMessageParamContentUnion{OfString: param.NewOpt(string("harness"))}}}}, Model: "harness"}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.ChatCompletionNewParams) error {
			_, err := c.Chat.Completions.New(ctx, p)
			return err
		}),
	"ChatCompletionService.NewStreaming": with(func() openaigo.ChatCompletionNewParams {
		return openaigo.ChatCompletionNewParams{Messages: []openaigo.ChatCompletionMessageParamUnion{openaigo.ChatCompletionMessageParamUnion{OfDeveloper: &openaigo.ChatCompletionDeveloperMessageParam{Content: openaigo.ChatCompletionDeveloperMessageParamContentUnion{OfString: param.NewOpt(string("harness"))}}}}, Model: "harness"}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.ChatCompletionNewParams) error {
			return drain(c.Chat.Completions.NewStreaming(ctx, p))
		}),
	"ChatCompletionService.List": with(func() openaigo.ChatCompletionListParams { return openaigo.ChatCompletionListParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.ChatCompletionListParams) error {
			_, err := c.Chat.Completions.List(ctx, p)
			return err
		}),
	"CompletionService.New": with(func() openaigo.CompletionNewParams {
		return openaigo.CompletionNewParams{Prompt: openaigo.CompletionNewParamsPromptUnion{OfString: param.NewOpt(string("harness"))}, Model: openaigo.CompletionNewParamsModelGPT3_5TurboInstruct}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.CompletionNewParams) error {
			_, err := c.Completions.New(ctx, p)
			return err
		}),
	"CompletionService.NewStreaming": with(func() openaigo.CompletionNewParams {
		return openaigo.CompletionNewParams{Prompt: openaigo.CompletionNewParamsPromptUnion{OfString: param.NewOpt(string("harness"))}, Model: openaigo.CompletionNewParamsModelGPT3_5TurboInstruct}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.CompletionNewParams) error {
			return drain(c.Completions.NewStreaming(ctx, p))
		}),
	"ContainerService.New": with(func() openaigo.ContainerNewParams { return openaigo.ContainerNewParams{Name: "harness"} },
		func(ctx context.Context, c openaigo.Client, p openaigo.ContainerNewParams) error {
			_, err := c.Containers.New(ctx, p)
			return err
		}),
	"ContainerService.List": with(func() openaigo.ContainerListParams { return openaigo.ContainerListParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.ContainerListParams) error {
			_, err := c.Containers.List(ctx, p)
			return err
		}),
	"ContentProvenanceCheckService.New": with(func() openaigo.ContentProvenanceCheckNewParams {
		return openaigo.ContentProvenanceCheckNewParams{File: strings.NewReader("harness")}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.ContentProvenanceCheckNewParams) error {
			_, err := c.ContentProvenanceChecks.New(ctx, p)
			return err
		}),
	"ConversationService.New": with(func() conversations.ConversationNewParams { return conversations.ConversationNewParams{} },
		func(ctx context.Context, c openaigo.Client, p conversations.ConversationNewParams) error {
			_, err := c.Conversations.New(ctx, p)
			return err
		}),
	"DecisionService.New": with(func() openaigo.DecisionNewParams {
		return openaigo.DecisionNewParams{Input: openaigo.DecisionNewParamsInputUnion{OfString: param.NewOpt(string("harness"))}, Model: "harness", Questions: []openaigo.DecisionNewParamsQuestionUnion{openaigo.DecisionNewParamsQuestionUnion{OfPredicate: &openaigo.DecisionNewParamsQuestionPredicate{Instructions: openaigo.DecisionNewParamsQuestionPredicateInstructionsUnion{OfString: param.NewOpt(string("harness"))}}}}}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.DecisionNewParams) error {
			_, err := c.Decisions.New(ctx, p)
			return err
		}),
	"EmbeddingService.New": with(func() openaigo.EmbeddingNewParams {
		return openaigo.EmbeddingNewParams{Input: openaigo.EmbeddingNewParamsInputUnion{OfString: param.NewOpt(string("harness"))}, Model: "harness"}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.EmbeddingNewParams) error {
			_, err := c.Embeddings.New(ctx, p)
			return err
		}),
	"FileService.New": with(func() openaigo.FileNewParams {
		return openaigo.FileNewParams{File: strings.NewReader("harness"), Purpose: openaigo.FilePurposeAssistants}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.FileNewParams) error {
			_, err := c.Files.New(ctx, p)
			return err
		}),
	"FileService.List": with(func() openaigo.FileListParams { return openaigo.FileListParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.FileListParams) error {
			_, err := c.Files.List(ctx, p)
			return err
		}),
	"FineTuningAlphaGraderService.Run": with(func() openaigo.FineTuningAlphaGraderRunParams {
		return openaigo.FineTuningAlphaGraderRunParams{Grader: openaigo.FineTuningAlphaGraderRunParamsGraderUnion{OfStringCheck: &openaigo.StringCheckGraderParam{Input: "harness", Name: "harness", Operation: openaigo.StringCheckGraderOperationEq, Reference: "harness"}}, ModelSample: "harness"}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.FineTuningAlphaGraderRunParams) error {
			_, err := c.FineTuning.Alpha.Graders.Run(ctx, p)
			return err
		}),
	"FineTuningAlphaGraderService.Validate": with(func() openaigo.FineTuningAlphaGraderValidateParams {
		return openaigo.FineTuningAlphaGraderValidateParams{Grader: openaigo.FineTuningAlphaGraderValidateParamsGraderUnion{OfStringCheckGrader: &openaigo.StringCheckGraderParam{Input: "harness", Name: "harness", Operation: openaigo.StringCheckGraderOperationEq, Reference: "harness"}}}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.FineTuningAlphaGraderValidateParams) error {
			_, err := c.FineTuning.Alpha.Graders.Validate(ctx, p)
			return err
		}),
	"FineTuningJobService.New": with(func() openaigo.FineTuningJobNewParams {
		return openaigo.FineTuningJobNewParams{Model: openaigo.FineTuningJobNewParamsModelGPT4_1Mini2025_04_14, TrainingFile: "harness"}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.FineTuningJobNewParams) error {
			_, err := c.FineTuning.Jobs.New(ctx, p)
			return err
		}),
	"FineTuningJobService.List": with(func() openaigo.FineTuningJobListParams { return openaigo.FineTuningJobListParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.FineTuningJobListParams) error {
			_, err := c.FineTuning.Jobs.List(ctx, p)
			return err
		}),
	"ImageService.NewVariation": with(func() openaigo.ImageNewVariationParams {
		return openaigo.ImageNewVariationParams{Image: strings.NewReader("harness")}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.ImageNewVariationParams) error {
			_, err := c.Images.NewVariation(ctx, p)
			return err
		}),
	"ImageService.Edit": with(func() openaigo.ImageEditParams {
		return openaigo.ImageEditParams{Image: openaigo.ImageEditParamsImageUnion{OfFile: strings.NewReader("harness")}, Prompt: "harness"}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.ImageEditParams) error {
			_, err := c.Images.Edit(ctx, p)
			return err
		}),
	"ImageService.EditStreaming": with(func() openaigo.ImageEditParams {
		return openaigo.ImageEditParams{Image: openaigo.ImageEditParamsImageUnion{OfFile: strings.NewReader("harness")}, Prompt: "harness"}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.ImageEditParams) error {
			return drain(c.Images.EditStreaming(ctx, p))
		}),
	"ImageService.Generate": with(func() openaigo.ImageGenerateParams { return openaigo.ImageGenerateParams{Prompt: "harness"} },
		func(ctx context.Context, c openaigo.Client, p openaigo.ImageGenerateParams) error {
			_, err := c.Images.Generate(ctx, p)
			return err
		}),
	"ImageService.GenerateStreaming": with(func() openaigo.ImageGenerateParams { return openaigo.ImageGenerateParams{Prompt: "harness"} },
		func(ctx context.Context, c openaigo.Client, p openaigo.ImageGenerateParams) error {
			return drain(c.Images.GenerateStreaming(ctx, p))
		}),
	"LiveService.New": with(func() live.LiveNewParams {
		return live.LiveNewParams{Session: live.MediaSessionConfigParam{Model: "harness"}, Transport: live.LiveNewParamsTransport{Sdp: "harness"}}
	},
		func(ctx context.Context, c openaigo.Client, p live.LiveNewParams) error {
			_, err := c.Live.New(ctx, p)
			return err
		}),
	"ModelService.List": noParams(func(ctx context.Context, c openaigo.Client) error {
		_, err := c.Models.List(ctx)
		return err
	}),
	"ModerationService.New": with(func() openaigo.ModerationNewParams {
		return openaigo.ModerationNewParams{Input: openaigo.ModerationNewParamsInputUnion{OfString: param.NewOpt(string("harness"))}}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.ModerationNewParams) error {
			_, err := c.Moderations.New(ctx, p)
			return err
		}),
	"CallService.New": with(func() realtime.CallNewParams { return realtime.CallNewParams{Sdp: "harness"} },
		func(ctx context.Context, c openaigo.Client, p realtime.CallNewParams) error {
			res, err := c.Realtime.Calls.New(ctx, p)
			if res != nil {
				res.Body.Close()
			}
			return err
		}),
	"ClientSecretService.New": with(func() realtime.ClientSecretNewParams { return realtime.ClientSecretNewParams{} },
		func(ctx context.Context, c openaigo.Client, p realtime.ClientSecretNewParams) error {
			_, err := c.Realtime.ClientSecrets.New(ctx, p)
			return err
		}),
	"TranslationClientSecretService.New": with(func() realtime.TranslationClientSecretNewParams {
		return realtime.TranslationClientSecretNewParams{RealtimeTranslationClientSecretCreateRequest: realtime.RealtimeTranslationClientSecretCreateRequestParam{Session: realtime.RealtimeTranslationSessionCreateRequestParam{Model: "harness"}}}
	},
		func(ctx context.Context, c openaigo.Client, p realtime.TranslationClientSecretNewParams) error {
			_, err := c.Realtime.Translations.ClientSecrets.New(ctx, p)
			return err
		}),
	"InputTokenService.Count": with(func() responses.InputTokenCountParams { return responses.InputTokenCountParams{} },
		func(ctx context.Context, c openaigo.Client, p responses.InputTokenCountParams) error {
			_, err := c.Responses.InputTokens.Count(ctx, p)
			return err
		}),
	"ResponseService.New": with(func() responses.ResponseNewParams { return responses.ResponseNewParams{} },
		func(ctx context.Context, c openaigo.Client, p responses.ResponseNewParams) error {
			_, err := c.Responses.New(ctx, p)
			return err
		}),
	"ResponseService.NewStreaming": with(func() responses.ResponseNewParams { return responses.ResponseNewParams{} },
		func(ctx context.Context, c openaigo.Client, p responses.ResponseNewParams) error {
			return drain(c.Responses.NewStreaming(ctx, p))
		}),
	"ResponseService.Compact": with(func() responses.ResponseCompactParams {
		return responses.ResponseCompactParams{Model: responses.ResponseCompactParamsModelGPT6Astra}
	},
		func(ctx context.Context, c openaigo.Client, p responses.ResponseCompactParams) error {
			_, err := c.Responses.Compact(ctx, p)
			return err
		}),
	"SkillService.New": with(func() openaigo.SkillNewParams { return openaigo.SkillNewParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.SkillNewParams) error {
			_, err := c.Skills.New(ctx, p)
			return err
		}),
	"SkillService.List": with(func() openaigo.SkillListParams { return openaigo.SkillListParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.SkillListParams) error {
			_, err := c.Skills.List(ctx, p)
			return err
		}),
	"UploadService.New": with(func() openaigo.UploadNewParams {
		return openaigo.UploadNewParams{Bytes: 1, Filename: "harness", MimeType: "harness", Purpose: openaigo.FilePurposeAssistants}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.UploadNewParams) error {
			_, err := c.Uploads.New(ctx, p)
			return err
		}),
	"VectorStoreService.New": with(func() openaigo.VectorStoreNewParams { return openaigo.VectorStoreNewParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.VectorStoreNewParams) error {
			_, err := c.VectorStores.New(ctx, p)
			return err
		}),
	"VectorStoreService.List": with(func() openaigo.VectorStoreListParams { return openaigo.VectorStoreListParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.VectorStoreListParams) error {
			_, err := c.VectorStores.List(ctx, p)
			return err
		}),
	"VideoService.New": with(func() openaigo.VideoNewParams { return openaigo.VideoNewParams{Prompt: "harness"} },
		func(ctx context.Context, c openaigo.Client, p openaigo.VideoNewParams) error {
			_, err := c.Videos.New(ctx, p)
			return err
		}),
	"VideoService.List": with(func() openaigo.VideoListParams { return openaigo.VideoListParams{} },
		func(ctx context.Context, c openaigo.Client, p openaigo.VideoListParams) error {
			_, err := c.Videos.List(ctx, p)
			return err
		}),
	"VideoService.NewCharacter": with(func() openaigo.VideoNewCharacterParams {
		return openaigo.VideoNewCharacterParams{Name: "harness", Video: strings.NewReader("harness")}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.VideoNewCharacterParams) error {
			_, err := c.Videos.NewCharacter(ctx, p)
			return err
		}),
	"VideoService.Edit": with(func() openaigo.VideoEditParams {
		return openaigo.VideoEditParams{Prompt: "harness", Video: openaigo.VideoEditParamsVideoUnion{OfFile: strings.NewReader("harness")}}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.VideoEditParams) error {
			_, err := c.Videos.Edit(ctx, p)
			return err
		}),
	"VideoService.Extend": with(func() openaigo.VideoExtendParams {
		return openaigo.VideoExtendParams{Prompt: "harness", Seconds: openaigo.VideoSeconds4, Video: openaigo.VideoExtendParamsVideoUnion{OfFile: strings.NewReader("harness")}}
	},
		func(ctx context.Context, c openaigo.Client, p openaigo.VideoExtendParams) error {
			_, err := c.Videos.Extend(ctx, p)
			return err
		}),
	"EventTypeService.List": noParams(func(ctx context.Context, c openaigo.Client) error {
		_, err := c.Webhooks.EventTypes.List(ctx)
		return err
	}),
	"WebhookService.New": with(func() webhooks.WebhookNewParams {
		return webhooks.WebhookNewParams{EventTypes: []string{"harness"}, Name: "harness", URL: "harness"}
	},
		func(ctx context.Context, c openaigo.Client, p webhooks.WebhookNewParams) error {
			_, err := c.Webhooks.New(ctx, p)
			return err
		}),
	"WebhookService.List": with(func() webhooks.WebhookListParams { return webhooks.WebhookListParams{} },
		func(ctx context.Context, c openaigo.Client, p webhooks.WebhookListParams) error {
			_, err := c.Webhooks.List(ctx, p)
			return err
		}),
}

// skipped lists the call-table SDK methods the generator wrote no call for, with the cause (spec FR-021).
var skipped = map[string]string{}
