// Code written by scripts/gen-args.py from github.com/cloudflare/cloudflare-go/v7 and calltable.json (decisions.md D-IM-14); committed
// and read like hand-written code. Each entry fills every field the SDK marks api:"required" with a fixed placeholder
// value (research R-08; decisions.md D-IM-11).

package cloudflarecalls

import (
	"context"
	"strings"

	cloudflarego "github.com/cloudflare/cloudflare-go/v7"
	"github.com/cloudflare/cloudflare-go/v7/accounts"
	"github.com/cloudflare/cloudflare-go/v7/custom_csrs"
	"github.com/cloudflare/cloudflare-go/v7/custom_pages"
	"github.com/cloudflare/cloudflare-go/v7/email_routing"
	"github.com/cloudflare/cloudflare-go/v7/firewall"
	"github.com/cloudflare/cloudflare-go/v7/load_balancers"
	"github.com/cloudflare/cloudflare-go/v7/logpush"
	"github.com/cloudflare/cloudflare-go/v7/logs"
	"github.com/cloudflare/cloudflare-go/v7/magic_transit"
	"github.com/cloudflare/cloudflare-go/v7/rulesets"
	"github.com/cloudflare/cloudflare-go/v7/security_center"
	"github.com/cloudflare/cloudflare-go/v7/shared"
	"github.com/cloudflare/cloudflare-go/v7/waiting_rooms"
	"github.com/cloudflare/cloudflare-go/v7/zero_trust"
)

// calls maps each call-table SDK method to its call.
var calls = map[string]entry{
	"AccountProfileService.Get": with(func() accounts.AccountProfileGetParams {
		return accounts.AccountProfileGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p accounts.AccountProfileGetParams) error {
			_, err := c.Accounts.AccountProfile.Get(ctx, p)
			return err
		}),
	"AccountProfileService.Update": with(func() accounts.AccountProfileUpdateParams {
		return accounts.AccountProfileUpdateParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p accounts.AccountProfileUpdateParams) error {
			return c.Accounts.AccountProfile.Update(ctx, p)
		}),
	"SubscriptionService.New": with(func() accounts.SubscriptionNewParams {
		return accounts.SubscriptionNewParams{Subscription: shared.SubscriptionParam{Frequency: cloudflarego.F[shared.SubscriptionFrequency](shared.SubscriptionFrequencyWeekly)}, AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p accounts.SubscriptionNewParams) error {
			_, err := c.Accounts.Subscriptions.New(ctx, p)
			return err
		}),
	"SubscriptionService.Get": with(func() accounts.SubscriptionGetParams {
		return accounts.SubscriptionGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p accounts.SubscriptionGetParams) error {
			_, err := c.Accounts.Subscriptions.Get(ctx, p)
			return err
		}),
	"CustomCsrService.New": with(func() custom_csrs.CustomCsrNewParams {
		return custom_csrs.CustomCsrNewParams{CommonName: cloudflarego.F[string]("harness"), Country: cloudflarego.F[string]("harness"), Locality: cloudflarego.F[string]("harness"), Organization: cloudflarego.F[string]("harness"), Sans: cloudflarego.F[[]string]([]string{"harness"}), State: cloudflarego.F[string]("harness"), AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p custom_csrs.CustomCsrNewParams) error {
			_, err := c.CustomCsrs.New(ctx, p)
			return err
		}),
	"CustomCsrService.List": with(func() custom_csrs.CustomCsrListParams {
		return custom_csrs.CustomCsrListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p custom_csrs.CustomCsrListParams) error {
			_, err := c.CustomCsrs.List(ctx, p)
			return err
		}),
	"CustomCsrService.Delete": with(func() custom_csrs.CustomCsrDeleteParams {
		return custom_csrs.CustomCsrDeleteParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p custom_csrs.CustomCsrDeleteParams) error {
			_, err := c.CustomCsrs.Delete(ctx, "harness_id", p)
			return err
		}),
	"CustomCsrService.Get": with(func() custom_csrs.CustomCsrGetParams {
		return custom_csrs.CustomCsrGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p custom_csrs.CustomCsrGetParams) error {
			_, err := c.CustomCsrs.Get(ctx, "harness_id", p)
			return err
		}),
	"AssetService.New": with(func() custom_pages.AssetNewParams {
		return custom_pages.AssetNewParams{Description: cloudflarego.F[string]("harness"), Name: cloudflarego.F[string]("harness"), URL: cloudflarego.F[string]("harness"), AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p custom_pages.AssetNewParams) error {
			_, err := c.CustomPages.Assets.New(ctx, p)
			return err
		}),
	"AssetService.Update": with(func() custom_pages.AssetUpdateParams {
		return custom_pages.AssetUpdateParams{Description: cloudflarego.F[string]("harness"), URL: cloudflarego.F[string]("harness"), AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p custom_pages.AssetUpdateParams) error {
			_, err := c.CustomPages.Assets.Update(ctx, "harness_id", p)
			return err
		}),
	"AssetService.List": with(func() custom_pages.AssetListParams {
		return custom_pages.AssetListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p custom_pages.AssetListParams) error {
			_, err := c.CustomPages.Assets.List(ctx, p)
			return err
		}),
	"AssetService.Delete": with(func() custom_pages.AssetDeleteParams {
		return custom_pages.AssetDeleteParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p custom_pages.AssetDeleteParams) error {
			return c.CustomPages.Assets.Delete(ctx, "harness_id", p)
		}),
	"AssetService.Get": with(func() custom_pages.AssetGetParams {
		return custom_pages.AssetGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p custom_pages.AssetGetParams) error {
			_, err := c.CustomPages.Assets.Get(ctx, "harness_id", p)
			return err
		}),
	"CustomPageService.Update": with(func() custom_pages.CustomPageUpdateParams {
		return custom_pages.CustomPageUpdateParams{State: cloudflarego.F[custom_pages.CustomPageUpdateParamsState](custom_pages.CustomPageUpdateParamsStateDefault), URL: cloudflarego.F[string]("harness"), AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p custom_pages.CustomPageUpdateParams) error {
			_, err := c.CustomPages.Update(ctx, custom_pages.CustomPageUpdateParamsIdentifier1000Errors, p)
			return err
		}),
	"CustomPageService.List": with(func() custom_pages.CustomPageListParams {
		return custom_pages.CustomPageListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p custom_pages.CustomPageListParams) error {
			_, err := c.CustomPages.List(ctx, p)
			return err
		}),
	"CustomPageService.Get": with(func() custom_pages.CustomPageGetParams {
		return custom_pages.CustomPageGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p custom_pages.CustomPageGetParams) error {
			_, err := c.CustomPages.Get(ctx, custom_pages.CustomPageGetParamsIdentifier1000Errors, p)
			return err
		}),
	"AccountRuleService.List": with(func() email_routing.AccountRuleListParams {
		return email_routing.AccountRuleListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p email_routing.AccountRuleListParams) error {
			_, err := c.EmailRouting.AccountRules.List(ctx, p)
			return err
		}),
	"RuleService.List": with(func() email_routing.RuleListParams {
		return email_routing.RuleListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p email_routing.RuleListParams) error {
			_, err := c.EmailRouting.Rules.List(ctx, p)
			return err
		}),
	"AccessRuleService.New": with(func() firewall.AccessRuleNewParams {
		return firewall.AccessRuleNewParams{Configuration: cloudflarego.F[firewall.AccessRuleNewParamsConfigurationUnion](firewall.AccessRuleCIDRConfigurationParam{Target: cloudflarego.F[firewall.AccessRuleCIDRConfigurationTarget](firewall.AccessRuleCIDRConfigurationTargetIPRange)}), Mode: cloudflarego.F[firewall.AccessRuleNewParamsMode](firewall.AccessRuleNewParamsModeBlock), AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p firewall.AccessRuleNewParams) error {
			_, err := c.Firewall.AccessRules.New(ctx, p)
			return err
		}),
	"AccessRuleService.List": with(func() firewall.AccessRuleListParams {
		return firewall.AccessRuleListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p firewall.AccessRuleListParams) error {
			_, err := c.Firewall.AccessRules.List(ctx, p)
			return err
		}),
	"AccessRuleService.Delete": with(func() firewall.AccessRuleDeleteParams {
		return firewall.AccessRuleDeleteParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p firewall.AccessRuleDeleteParams) error {
			_, err := c.Firewall.AccessRules.Delete(ctx, "harness_id", p)
			return err
		}),
	"AccessRuleService.Edit": with(func() firewall.AccessRuleEditParams {
		return firewall.AccessRuleEditParams{Configuration: cloudflarego.F[firewall.AccessRuleEditParamsConfigurationUnion](firewall.AccessRuleCIDRConfigurationParam{Target: cloudflarego.F[firewall.AccessRuleCIDRConfigurationTarget](firewall.AccessRuleCIDRConfigurationTargetIPRange)}), Mode: cloudflarego.F[firewall.AccessRuleEditParamsMode](firewall.AccessRuleEditParamsModeBlock), AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p firewall.AccessRuleEditParams) error {
			_, err := c.Firewall.AccessRules.Edit(ctx, "harness_id", p)
			return err
		}),
	"AccessRuleService.Get": with(func() firewall.AccessRuleGetParams {
		return firewall.AccessRuleGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p firewall.AccessRuleGetParams) error {
			_, err := c.Firewall.AccessRules.Get(ctx, "harness_id", p)
			return err
		}),
	"LoadBalancerService.New": with(func() load_balancers.LoadBalancerNewParams {
		return load_balancers.LoadBalancerNewParams{DefaultPools: cloudflarego.F[[]load_balancers.DefaultPoolsParam]([]load_balancers.DefaultPoolsParam{"harness"}), FallbackPool: cloudflarego.F[string]("harness"), Name: cloudflarego.F[string]("harness"), AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p load_balancers.LoadBalancerNewParams) error {
			_, err := c.LoadBalancers.New(ctx, p)
			return err
		}),
	"LoadBalancerService.Update": with(func() load_balancers.LoadBalancerUpdateParams {
		return load_balancers.LoadBalancerUpdateParams{DefaultPools: cloudflarego.F[[]load_balancers.DefaultPoolsParam]([]load_balancers.DefaultPoolsParam{"harness"}), FallbackPool: cloudflarego.F[string]("harness"), Name: cloudflarego.F[string]("harness"), AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p load_balancers.LoadBalancerUpdateParams) error {
			_, err := c.LoadBalancers.Update(ctx, "harness_id", p)
			return err
		}),
	"LoadBalancerService.List": with(func() load_balancers.LoadBalancerListParams {
		return load_balancers.LoadBalancerListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p load_balancers.LoadBalancerListParams) error {
			_, err := c.LoadBalancers.List(ctx, p)
			return err
		}),
	"LoadBalancerService.Delete": with(func() load_balancers.LoadBalancerDeleteParams {
		return load_balancers.LoadBalancerDeleteParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p load_balancers.LoadBalancerDeleteParams) error {
			_, err := c.LoadBalancers.Delete(ctx, "harness_id", p)
			return err
		}),
	"LoadBalancerService.Edit": with(func() load_balancers.LoadBalancerEditParams {
		return load_balancers.LoadBalancerEditParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p load_balancers.LoadBalancerEditParams) error {
			_, err := c.LoadBalancers.Edit(ctx, "harness_id", p)
			return err
		}),
	"LoadBalancerService.Get": with(func() load_balancers.LoadBalancerGetParams {
		return load_balancers.LoadBalancerGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p load_balancers.LoadBalancerGetParams) error {
			_, err := c.LoadBalancers.Get(ctx, "harness_id", p)
			return err
		}),
	"DatasetFieldService.Get": with(func() logpush.DatasetFieldGetParams {
		return logpush.DatasetFieldGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p logpush.DatasetFieldGetParams) error {
			_, err := c.Logpush.Datasets.Fields.Get(ctx, logpush.DatasetFieldGetParamsDatasetIDAccessRequests, p)
			return err
		}),
	"DatasetJobService.Get": with(func() logpush.DatasetJobGetParams {
		return logpush.DatasetJobGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p logpush.DatasetJobGetParams) error {
			_, err := c.Logpush.Datasets.Jobs.Get(ctx, logpush.DatasetJobGetParamsDatasetIDAccessRequests, p)
			return err
		}),
	"JobService.New": with(func() logpush.JobNewParams {
		return logpush.JobNewParams{DestinationConf: cloudflarego.F[string]("harness"), AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p logpush.JobNewParams) error {
			_, err := c.Logpush.Jobs.New(ctx, p)
			return err
		}),
	"JobService.Update": with(func() logpush.JobUpdateParams {
		return logpush.JobUpdateParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p logpush.JobUpdateParams) error {
			_, err := c.Logpush.Jobs.Update(ctx, 1, p)
			return err
		}),
	"JobService.List": with(func() logpush.JobListParams {
		return logpush.JobListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p logpush.JobListParams) error {
			_, err := c.Logpush.Jobs.List(ctx, p)
			return err
		}),
	"JobService.Delete": with(func() logpush.JobDeleteParams {
		return logpush.JobDeleteParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p logpush.JobDeleteParams) error {
			_, err := c.Logpush.Jobs.Delete(ctx, 1, p)
			return err
		}),
	"JobService.Get": with(func() logpush.JobGetParams { return logpush.JobGetParams{AccountID: cloudflarego.F[string]("harness")} },
		func(ctx context.Context, c *cloudflarego.Client, p logpush.JobGetParams) error {
			_, err := c.Logpush.Jobs.Get(ctx, 1, p)
			return err
		}),
	"OwnershipService.New": with(func() logpush.OwnershipNewParams {
		return logpush.OwnershipNewParams{DestinationConf: cloudflarego.F[string]("harness"), AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p logpush.OwnershipNewParams) error {
			_, err := c.Logpush.Ownership.New(ctx, p)
			return err
		}),
	"OwnershipService.Validate": with(func() logpush.OwnershipValidateParams {
		return logpush.OwnershipValidateParams{DestinationConf: cloudflarego.F[string]("harness"), OwnershipChallenge: cloudflarego.F[string]("harness"), AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p logpush.OwnershipValidateParams) error {
			_, err := c.Logpush.Ownership.Validate(ctx, p)
			return err
		}),
	"ValidateService.Destination": with(func() logpush.ValidateDestinationParams {
		return logpush.ValidateDestinationParams{DestinationConf: cloudflarego.F[string]("harness"), AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p logpush.ValidateDestinationParams) error {
			_, err := c.Logpush.Validate.Destination(ctx, p)
			return err
		}),
	"ValidateService.DestinationExists": with(func() logpush.ValidateDestinationExistsParams {
		return logpush.ValidateDestinationExistsParams{DestinationConf: cloudflarego.F[string]("harness"), AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p logpush.ValidateDestinationExistsParams) error {
			_, err := c.Logpush.Validate.DestinationExists(ctx, p)
			return err
		}),
	"ValidateService.Origin": with(func() logpush.ValidateOriginParams {
		return logpush.ValidateOriginParams{LogpullOptions: cloudflarego.F[string]("harness"), AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p logpush.ValidateOriginParams) error {
			_, err := c.Logpush.Validate.Origin(ctx, p)
			return err
		}),
	"LogExplorerDatasetService.New": with(func() logs.LogExplorerDatasetNewParams {
		return logs.LogExplorerDatasetNewParams{CreateRequest: logs.CreateRequestParam{Dataset: cloudflarego.F[string]("harness")}, AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p logs.LogExplorerDatasetNewParams) error {
			_, err := c.Logs.LogExplorer.Datasets.New(ctx, p)
			return err
		}),
	"LogExplorerDatasetService.Update": with(func() logs.LogExplorerDatasetUpdateParams {
		return logs.LogExplorerDatasetUpdateParams{UpdateRequest: logs.UpdateRequestParam{Enabled: cloudflarego.F[bool](true)}, AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p logs.LogExplorerDatasetUpdateParams) error {
			_, err := c.Logs.LogExplorer.Datasets.Update(ctx, "harness_id", p)
			return err
		}),
	"LogExplorerDatasetService.List": with(func() logs.LogExplorerDatasetListParams {
		return logs.LogExplorerDatasetListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p logs.LogExplorerDatasetListParams) error {
			_, err := c.Logs.LogExplorer.Datasets.List(ctx, p)
			return err
		}),
	"LogExplorerDatasetService.Delete": with(func() logs.LogExplorerDatasetDeleteParams {
		return logs.LogExplorerDatasetDeleteParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p logs.LogExplorerDatasetDeleteParams) error {
			_, err := c.Logs.LogExplorer.Datasets.Delete(ctx, "harness_id", p)
			return err
		}),
	"LogExplorerDatasetService.Get": with(func() logs.LogExplorerDatasetGetParams {
		return logs.LogExplorerDatasetGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p logs.LogExplorerDatasetGetParams) error {
			_, err := c.Logs.LogExplorer.Datasets.Get(ctx, "harness_id", p)
			return err
		}),
	"LogExplorerDatasetAvailableService.List": with(func() logs.LogExplorerDatasetAvailableListParams {
		return logs.LogExplorerDatasetAvailableListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p logs.LogExplorerDatasetAvailableListParams) error {
			_, err := c.Logs.LogExplorer.Datasets.Available.List(ctx, p)
			return err
		}),
	"LogExplorerQueryService.Sql": with(func() logs.LogExplorerQuerySqlParams {
		return logs.LogExplorerQuerySqlParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p logs.LogExplorerQuerySqlParams) error {
			_, err := c.Logs.LogExplorer.Query.Sql(ctx, strings.NewReader("harness"), p)
			return err
		}),
	"ConnectorEventService.Get": with(func() magic_transit.ConnectorEventGetParams {
		return magic_transit.ConnectorEventGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p magic_transit.ConnectorEventGetParams) error {
			_, err := c.MagicTransit.Connectors.Events.Get(ctx, "harness_id", 1, 1, p)
			return err
		}),
	"PhaseService.Update": with(func() rulesets.PhaseUpdateParams {
		return rulesets.PhaseUpdateParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p rulesets.PhaseUpdateParams) error {
			_, err := c.Rulesets.Phases.Update(ctx, rulesets.PhaseDDoSL4, p)
			return err
		}),
	"PhaseService.Get": with(func() rulesets.PhaseGetParams {
		return rulesets.PhaseGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p rulesets.PhaseGetParams) error {
			_, err := c.Rulesets.Phases.Get(ctx, rulesets.PhaseDDoSL4, p)
			return err
		}),
	"PhaseVersionService.List": with(func() rulesets.PhaseVersionListParams {
		return rulesets.PhaseVersionListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p rulesets.PhaseVersionListParams) error {
			_, err := c.Rulesets.Phases.Versions.List(ctx, rulesets.PhaseDDoSL4, p)
			return err
		}),
	"PhaseVersionService.Get": with(func() rulesets.PhaseVersionGetParams {
		return rulesets.PhaseVersionGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p rulesets.PhaseVersionGetParams) error {
			_, err := c.Rulesets.Phases.Versions.Get(ctx, rulesets.PhaseDDoSL4, "harness_id", p)
			return err
		}),
	"RuleService.New": with(func() rulesets.RuleNewParams {
		return rulesets.RuleNewParams{Body: rulesets.RuleNewParamsBody{ID: cloudflarego.F[string]("harness")}, AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p rulesets.RuleNewParams) error {
			_, err := c.Rulesets.Rules.New(ctx, "harness_id", p)
			return err
		}),
	"RuleService.Delete": with(func() rulesets.RuleDeleteParams {
		return rulesets.RuleDeleteParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p rulesets.RuleDeleteParams) error {
			_, err := c.Rulesets.Rules.Delete(ctx, "harness_id", "harness_id", p)
			return err
		}),
	"RuleService.Edit": with(func() rulesets.RuleEditParams {
		return rulesets.RuleEditParams{Body: rulesets.RuleEditParamsBody{ID: cloudflarego.F[string]("harness")}, AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p rulesets.RuleEditParams) error {
			_, err := c.Rulesets.Rules.Edit(ctx, "harness_id", "harness_id", p)
			return err
		}),
	"RulesetService.New": with(func() rulesets.RulesetNewParams {
		return rulesets.RulesetNewParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p rulesets.RulesetNewParams) error {
			_, err := c.Rulesets.New(ctx, p)
			return err
		}),
	"RulesetService.Update": with(func() rulesets.RulesetUpdateParams {
		return rulesets.RulesetUpdateParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p rulesets.RulesetUpdateParams) error {
			_, err := c.Rulesets.Update(ctx, "harness_id", p)
			return err
		}),
	"RulesetService.List": with(func() rulesets.RulesetListParams {
		return rulesets.RulesetListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p rulesets.RulesetListParams) error {
			_, err := c.Rulesets.List(ctx, p)
			return err
		}),
	"RulesetService.Delete": with(func() rulesets.RulesetDeleteParams {
		return rulesets.RulesetDeleteParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p rulesets.RulesetDeleteParams) error {
			return c.Rulesets.Delete(ctx, "harness_id", p)
		}),
	"RulesetService.Get": with(func() rulesets.RulesetGetParams {
		return rulesets.RulesetGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p rulesets.RulesetGetParams) error {
			_, err := c.Rulesets.Get(ctx, "harness_id", p)
			return err
		}),
	"VersionService.List": with(func() rulesets.VersionListParams {
		return rulesets.VersionListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p rulesets.VersionListParams) error {
			_, err := c.Rulesets.Versions.List(ctx, "harness_id", p)
			return err
		}),
	"VersionService.Delete": with(func() rulesets.VersionDeleteParams {
		return rulesets.VersionDeleteParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p rulesets.VersionDeleteParams) error {
			return c.Rulesets.Versions.Delete(ctx, "harness_id", "harness_id", p)
		}),
	"VersionService.Get": with(func() rulesets.VersionGetParams {
		return rulesets.VersionGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p rulesets.VersionGetParams) error {
			_, err := c.Rulesets.Versions.Get(ctx, "harness_id", "harness_id", p)
			return err
		}),
	"InsightService.List": with(func() security_center.InsightListParams {
		return security_center.InsightListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p security_center.InsightListParams) error {
			_, err := c.SecurityCenter.Insights.List(ctx, p)
			return err
		}),
	"InsightService.Dismiss": with(func() security_center.InsightDismissParams {
		return security_center.InsightDismissParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p security_center.InsightDismissParams) error {
			_, err := c.SecurityCenter.Insights.Dismiss(ctx, "harness_id", p)
			return err
		}),
	"InsightAuditLogService.List": with(func() security_center.InsightAuditLogListParams {
		return security_center.InsightAuditLogListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p security_center.InsightAuditLogListParams) error {
			_, err := c.SecurityCenter.Insights.AuditLogs.List(ctx, p)
			return err
		}),
	"InsightAuditLogService.ListByInsight": with(func() security_center.InsightAuditLogListByInsightParams {
		return security_center.InsightAuditLogListByInsightParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p security_center.InsightAuditLogListByInsightParams) error {
			_, err := c.SecurityCenter.Insights.AuditLogs.ListByInsight(ctx, "harness_id", p)
			return err
		}),
	"InsightClassService.Get": with(func() security_center.InsightClassGetParams {
		return security_center.InsightClassGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p security_center.InsightClassGetParams) error {
			_, err := c.SecurityCenter.Insights.Class.Get(ctx, p)
			return err
		}),
	"InsightClassificationService.Update": with(func() security_center.InsightClassificationUpdateParams {
		return security_center.InsightClassificationUpdateParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p security_center.InsightClassificationUpdateParams) error {
			_, err := c.SecurityCenter.Insights.Classification.Update(ctx, "harness_id", p)
			return err
		}),
	"InsightSeverityService.Get": with(func() security_center.InsightSeverityGetParams {
		return security_center.InsightSeverityGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p security_center.InsightSeverityGetParams) error {
			_, err := c.SecurityCenter.Insights.Severity.Get(ctx, p)
			return err
		}),
	"InsightTypeService.Get": with(func() security_center.InsightTypeGetParams {
		return security_center.InsightTypeGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p security_center.InsightTypeGetParams) error {
			_, err := c.SecurityCenter.Insights.Type.Get(ctx, p)
			return err
		}),
	"WaitingRoomService.List": with(func() waiting_rooms.WaitingRoomListParams {
		return waiting_rooms.WaitingRoomListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p waiting_rooms.WaitingRoomListParams) error {
			_, err := c.WaitingRooms.List(ctx, p)
			return err
		}),
	"AccessApplicationService.New": with(func() zero_trust.AccessApplicationNewParams {
		return zero_trust.AccessApplicationNewParams{Body: zero_trust.AccessApplicationNewParamsBody{AllowAuthenticateViaWARP: cloudflarego.F[bool](true)}, AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessApplicationNewParams) error {
			_, err := c.ZeroTrust.Access.Applications.New(ctx, p)
			return err
		}),
	"AccessApplicationService.Update": with(func() zero_trust.AccessApplicationUpdateParams {
		return zero_trust.AccessApplicationUpdateParams{Body: zero_trust.AccessApplicationUpdateParamsBody{AllowAuthenticateViaWARP: cloudflarego.F[bool](true)}, AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessApplicationUpdateParams) error {
			_, err := c.ZeroTrust.Access.Applications.Update(ctx, "harness", p)
			return err
		}),
	"AccessApplicationService.List": with(func() zero_trust.AccessApplicationListParams {
		return zero_trust.AccessApplicationListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessApplicationListParams) error {
			_, err := c.ZeroTrust.Access.Applications.List(ctx, p)
			return err
		}),
	"AccessApplicationService.Delete": with(func() zero_trust.AccessApplicationDeleteParams {
		return zero_trust.AccessApplicationDeleteParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessApplicationDeleteParams) error {
			_, err := c.ZeroTrust.Access.Applications.Delete(ctx, "harness", p)
			return err
		}),
	"AccessApplicationService.Get": with(func() zero_trust.AccessApplicationGetParams {
		return zero_trust.AccessApplicationGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessApplicationGetParams) error {
			_, err := c.ZeroTrust.Access.Applications.Get(ctx, "harness", p)
			return err
		}),
	"AccessApplicationService.RevokeTokens": with(func() zero_trust.AccessApplicationRevokeTokensParams {
		return zero_trust.AccessApplicationRevokeTokensParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessApplicationRevokeTokensParams) error {
			_, err := c.ZeroTrust.Access.Applications.RevokeTokens(ctx, "harness", p)
			return err
		}),
	"AccessApplicationCAService.New": with(func() zero_trust.AccessApplicationCANewParams {
		return zero_trust.AccessApplicationCANewParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessApplicationCANewParams) error {
			_, err := c.ZeroTrust.Access.Applications.CAs.New(ctx, "harness_id", p)
			return err
		}),
	"AccessApplicationCAService.List": with(func() zero_trust.AccessApplicationCAListParams {
		return zero_trust.AccessApplicationCAListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessApplicationCAListParams) error {
			_, err := c.ZeroTrust.Access.Applications.CAs.List(ctx, p)
			return err
		}),
	"AccessApplicationCAService.Delete": with(func() zero_trust.AccessApplicationCADeleteParams {
		return zero_trust.AccessApplicationCADeleteParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessApplicationCADeleteParams) error {
			_, err := c.ZeroTrust.Access.Applications.CAs.Delete(ctx, "harness_id", p)
			return err
		}),
	"AccessApplicationCAService.Get": with(func() zero_trust.AccessApplicationCAGetParams {
		return zero_trust.AccessApplicationCAGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessApplicationCAGetParams) error {
			_, err := c.ZeroTrust.Access.Applications.CAs.Get(ctx, "harness_id", p)
			return err
		}),
	"AccessApplicationPolicyService.New": with(func() zero_trust.AccessApplicationPolicyNewParams {
		return zero_trust.AccessApplicationPolicyNewParams{Body: zero_trust.AccessApplicationPolicyNewParamsBody{ApprovalGroups: cloudflarego.F[interface{}]("harness")}, AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessApplicationPolicyNewParams) error {
			_, err := c.ZeroTrust.Access.Applications.Policies.New(ctx, "harness_id", p)
			return err
		}),
	"AccessApplicationPolicyService.Update": with(func() zero_trust.AccessApplicationPolicyUpdateParams {
		return zero_trust.AccessApplicationPolicyUpdateParams{Body: zero_trust.AccessApplicationPolicyUpdateParamsBody{ApprovalGroups: cloudflarego.F[interface{}]("harness")}, AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessApplicationPolicyUpdateParams) error {
			_, err := c.ZeroTrust.Access.Applications.Policies.Update(ctx, "harness_id", "harness_id", p)
			return err
		}),
	"AccessApplicationPolicyService.List": with(func() zero_trust.AccessApplicationPolicyListParams {
		return zero_trust.AccessApplicationPolicyListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessApplicationPolicyListParams) error {
			_, err := c.ZeroTrust.Access.Applications.Policies.List(ctx, "harness_id", p)
			return err
		}),
	"AccessApplicationPolicyService.Delete": with(func() zero_trust.AccessApplicationPolicyDeleteParams {
		return zero_trust.AccessApplicationPolicyDeleteParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessApplicationPolicyDeleteParams) error {
			_, err := c.ZeroTrust.Access.Applications.Policies.Delete(ctx, "harness_id", "harness_id", p)
			return err
		}),
	"AccessApplicationPolicyService.Get": with(func() zero_trust.AccessApplicationPolicyGetParams {
		return zero_trust.AccessApplicationPolicyGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessApplicationPolicyGetParams) error {
			_, err := c.ZeroTrust.Access.Applications.Policies.Get(ctx, "harness_id", "harness_id", p)
			return err
		}),
	"AccessApplicationSettingService.Update": with(func() zero_trust.AccessApplicationSettingUpdateParams {
		return zero_trust.AccessApplicationSettingUpdateParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessApplicationSettingUpdateParams) error {
			_, err := c.ZeroTrust.Access.Applications.Settings.Update(ctx, "harness", p)
			return err
		}),
	"AccessApplicationSettingService.Edit": with(func() zero_trust.AccessApplicationSettingEditParams {
		return zero_trust.AccessApplicationSettingEditParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessApplicationSettingEditParams) error {
			_, err := c.ZeroTrust.Access.Applications.Settings.Edit(ctx, "harness", p)
			return err
		}),
	"AccessApplicationUserPolicyCheckService.List": with(func() zero_trust.AccessApplicationUserPolicyCheckListParams {
		return zero_trust.AccessApplicationUserPolicyCheckListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessApplicationUserPolicyCheckListParams) error {
			_, err := c.ZeroTrust.Access.Applications.UserPolicyChecks.List(ctx, "harness", p)
			return err
		}),
	"AccessCertificateService.New": with(func() zero_trust.AccessCertificateNewParams {
		return zero_trust.AccessCertificateNewParams{Certificate: cloudflarego.F[string]("harness"), Name: cloudflarego.F[string]("harness"), AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessCertificateNewParams) error {
			_, err := c.ZeroTrust.Access.Certificates.New(ctx, p)
			return err
		}),
	"AccessCertificateService.Update": with(func() zero_trust.AccessCertificateUpdateParams {
		return zero_trust.AccessCertificateUpdateParams{AssociatedHostnames: cloudflarego.F[[]zero_trust.AssociatedHostnamesParam]([]zero_trust.AssociatedHostnamesParam{"harness"}), AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessCertificateUpdateParams) error {
			_, err := c.ZeroTrust.Access.Certificates.Update(ctx, "harness_id", p)
			return err
		}),
	"AccessCertificateService.List": with(func() zero_trust.AccessCertificateListParams {
		return zero_trust.AccessCertificateListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessCertificateListParams) error {
			_, err := c.ZeroTrust.Access.Certificates.List(ctx, p)
			return err
		}),
	"AccessCertificateService.Delete": with(func() zero_trust.AccessCertificateDeleteParams {
		return zero_trust.AccessCertificateDeleteParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessCertificateDeleteParams) error {
			_, err := c.ZeroTrust.Access.Certificates.Delete(ctx, "harness_id", p)
			return err
		}),
	"AccessCertificateService.Get": with(func() zero_trust.AccessCertificateGetParams {
		return zero_trust.AccessCertificateGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessCertificateGetParams) error {
			_, err := c.ZeroTrust.Access.Certificates.Get(ctx, "harness_id", p)
			return err
		}),
	"AccessCertificateSettingService.Update": with(func() zero_trust.AccessCertificateSettingUpdateParams {
		return zero_trust.AccessCertificateSettingUpdateParams{Settings: cloudflarego.F[[]zero_trust.CertificateSettingsParam]([]zero_trust.CertificateSettingsParam{zero_trust.CertificateSettingsParam{ChinaNetwork: cloudflarego.F[bool](true), ClientCertificateForwarding: cloudflarego.F[bool](true), Hostname: cloudflarego.F[string]("harness")}}), AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessCertificateSettingUpdateParams) error {
			_, err := c.ZeroTrust.Access.Certificates.Settings.Update(ctx, p)
			return err
		}),
	"AccessCertificateSettingService.Get": with(func() zero_trust.AccessCertificateSettingGetParams {
		return zero_trust.AccessCertificateSettingGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessCertificateSettingGetParams) error {
			_, err := c.ZeroTrust.Access.Certificates.Settings.Get(ctx, p)
			return err
		}),
	"AccessGroupService.New": with(func() zero_trust.AccessGroupNewParams {
		return zero_trust.AccessGroupNewParams{Include: cloudflarego.F[[]zero_trust.AccessRuleUnionParam]([]zero_trust.AccessRuleUnionParam{zero_trust.AccessDevicePostureRuleParam{DevicePosture: cloudflarego.F[zero_trust.AccessDevicePostureRuleDevicePostureParam](zero_trust.AccessDevicePostureRuleDevicePostureParam{IntegrationUID: cloudflarego.F[string]("harness")})}}), Name: cloudflarego.F[string]("harness"), AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessGroupNewParams) error {
			_, err := c.ZeroTrust.Access.Groups.New(ctx, p)
			return err
		}),
	"AccessGroupService.Update": with(func() zero_trust.AccessGroupUpdateParams {
		return zero_trust.AccessGroupUpdateParams{Include: cloudflarego.F[[]zero_trust.AccessRuleUnionParam]([]zero_trust.AccessRuleUnionParam{zero_trust.AccessDevicePostureRuleParam{DevicePosture: cloudflarego.F[zero_trust.AccessDevicePostureRuleDevicePostureParam](zero_trust.AccessDevicePostureRuleDevicePostureParam{IntegrationUID: cloudflarego.F[string]("harness")})}}), Name: cloudflarego.F[string]("harness"), AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessGroupUpdateParams) error {
			_, err := c.ZeroTrust.Access.Groups.Update(ctx, "harness_id", p)
			return err
		}),
	"AccessGroupService.List": with(func() zero_trust.AccessGroupListParams {
		return zero_trust.AccessGroupListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessGroupListParams) error {
			_, err := c.ZeroTrust.Access.Groups.List(ctx, p)
			return err
		}),
	"AccessGroupService.Delete": with(func() zero_trust.AccessGroupDeleteParams {
		return zero_trust.AccessGroupDeleteParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessGroupDeleteParams) error {
			_, err := c.ZeroTrust.Access.Groups.Delete(ctx, "harness_id", p)
			return err
		}),
	"AccessGroupService.Get": with(func() zero_trust.AccessGroupGetParams {
		return zero_trust.AccessGroupGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessGroupGetParams) error {
			_, err := c.ZeroTrust.Access.Groups.Get(ctx, "harness_id", p)
			return err
		}),
	"AccessServiceTokenService.New": with(func() zero_trust.AccessServiceTokenNewParams {
		return zero_trust.AccessServiceTokenNewParams{Name: cloudflarego.F[string]("harness"), AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessServiceTokenNewParams) error {
			_, err := c.ZeroTrust.Access.ServiceTokens.New(ctx, p)
			return err
		}),
	"AccessServiceTokenService.Update": with(func() zero_trust.AccessServiceTokenUpdateParams {
		return zero_trust.AccessServiceTokenUpdateParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessServiceTokenUpdateParams) error {
			_, err := c.ZeroTrust.Access.ServiceTokens.Update(ctx, "harness_id", p)
			return err
		}),
	"AccessServiceTokenService.List": with(func() zero_trust.AccessServiceTokenListParams {
		return zero_trust.AccessServiceTokenListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessServiceTokenListParams) error {
			_, err := c.ZeroTrust.Access.ServiceTokens.List(ctx, p)
			return err
		}),
	"AccessServiceTokenService.Delete": with(func() zero_trust.AccessServiceTokenDeleteParams {
		return zero_trust.AccessServiceTokenDeleteParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessServiceTokenDeleteParams) error {
			_, err := c.ZeroTrust.Access.ServiceTokens.Delete(ctx, "harness_id", p)
			return err
		}),
	"AccessServiceTokenService.Get": with(func() zero_trust.AccessServiceTokenGetParams {
		return zero_trust.AccessServiceTokenGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.AccessServiceTokenGetParams) error {
			_, err := c.ZeroTrust.Access.ServiceTokens.Get(ctx, "harness_id", p)
			return err
		}),
	"IdentityProviderService.New": with(func() zero_trust.IdentityProviderNewParams {
		return zero_trust.IdentityProviderNewParams{IdentityProvider: zero_trust.AzureADParam{Config: cloudflarego.F[zero_trust.AzureADConfigParam](zero_trust.AzureADConfigParam{Claims: cloudflarego.F[[]string]([]string{"harness"})}), Name: cloudflarego.F[string]("harness"), Type: cloudflarego.F[zero_trust.IdentityProviderType](zero_trust.IdentityProviderTypeOnetimepin)}, AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.IdentityProviderNewParams) error {
			_, err := c.ZeroTrust.IdentityProviders.New(ctx, p)
			return err
		}),
	"IdentityProviderService.Update": with(func() zero_trust.IdentityProviderUpdateParams {
		return zero_trust.IdentityProviderUpdateParams{IdentityProvider: zero_trust.AzureADParam{Config: cloudflarego.F[zero_trust.AzureADConfigParam](zero_trust.AzureADConfigParam{Claims: cloudflarego.F[[]string]([]string{"harness"})}), Name: cloudflarego.F[string]("harness"), Type: cloudflarego.F[zero_trust.IdentityProviderType](zero_trust.IdentityProviderTypeOnetimepin)}, AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.IdentityProviderUpdateParams) error {
			_, err := c.ZeroTrust.IdentityProviders.Update(ctx, "harness_id", p)
			return err
		}),
	"IdentityProviderService.List": with(func() zero_trust.IdentityProviderListParams {
		return zero_trust.IdentityProviderListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.IdentityProviderListParams) error {
			_, err := c.ZeroTrust.IdentityProviders.List(ctx, p)
			return err
		}),
	"IdentityProviderService.Delete": with(func() zero_trust.IdentityProviderDeleteParams {
		return zero_trust.IdentityProviderDeleteParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.IdentityProviderDeleteParams) error {
			_, err := c.ZeroTrust.IdentityProviders.Delete(ctx, "harness_id", p)
			return err
		}),
	"IdentityProviderService.Get": with(func() zero_trust.IdentityProviderGetParams {
		return zero_trust.IdentityProviderGetParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.IdentityProviderGetParams) error {
			_, err := c.ZeroTrust.IdentityProviders.Get(ctx, "harness_id", p)
			return err
		}),
	"OrganizationService.New": with(func() zero_trust.OrganizationNewParams {
		return zero_trust.OrganizationNewParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.OrganizationNewParams) error {
			_, err := c.ZeroTrust.Organizations.New(ctx, p)
			return err
		}),
	"OrganizationService.Update": with(func() zero_trust.OrganizationUpdateParams {
		return zero_trust.OrganizationUpdateParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.OrganizationUpdateParams) error {
			_, err := c.ZeroTrust.Organizations.Update(ctx, p)
			return err
		}),
	"OrganizationService.List": with(func() zero_trust.OrganizationListParams {
		return zero_trust.OrganizationListParams{AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.OrganizationListParams) error {
			_, err := c.ZeroTrust.Organizations.List(ctx, p)
			return err
		}),
	"OrganizationService.RevokeUsers": with(func() zero_trust.OrganizationRevokeUsersParams {
		return zero_trust.OrganizationRevokeUsersParams{Email: cloudflarego.F[string]("harness"), AccountID: cloudflarego.F[string]("harness")}
	},
		func(ctx context.Context, c *cloudflarego.Client, p zero_trust.OrganizationRevokeUsersParams) error {
			_, err := c.ZeroTrust.Organizations.RevokeUsers(ctx, p)
			return err
		}),
}

// skipped lists the call-table SDK methods the generator wrote no call for, with the cause (spec FR-021).
var skipped = map[string]string{}
