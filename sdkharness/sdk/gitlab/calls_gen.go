// Code written by scripts/gen-args.py gitlab from gitlab.com/gitlab-org/api/client-go/v2 and calltable.json (decisions.md D-IM-16);
// committed and read like hand-written code. Each entry fills every positional argument the SDK requires with a fixed
// placeholder value (research R-08; decisions.md D-IM-11).

package gitlabcalls

import (
	"context"
	"strings"

	gitlab "gitlab.com/gitlab-org/api/client-go/v2"
)

// calls maps each call-table row's SDK source to its call.
var calls = map[string]entry{
	"instance_variables.go:162": {[]Arg{{"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.InstanceVariables.RemoveVariable("harness")
		return err
	}},
	"instance_variables.go:99": {[]Arg{}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.InstanceVariables.ListVariables(&gitlab.ListInstanceVariablesOptions{})
		return err
	}},
	"award_emojis.go:238": {[]Arg{{"path", "harness/project"}, {"path", 1}}, func(ctx context.Context, c *gitlab.Client) error { // AwardEmojiService.listAwardEmoji through AwardEmojiService.ListIssueAwardEmoji
		_, _, err := c.AwardEmoji.ListIssueAwardEmoji("harness/project", 1, &gitlab.ListAwardEmojiOptions{})
		return err
	}},
	"award_emojis.go:259": {[]Arg{{"path", "harness/project"}, {"path", 1}, {"path", 1}}, func(ctx context.Context, c *gitlab.Client) error { // AwardEmojiService.getAwardEmoji through AwardEmojiService.GetIssueAwardEmoji
		_, _, err := c.AwardEmoji.GetIssueAwardEmoji("harness/project", 1, 1)
		return err
	}},
	"award_emojis.go:288": {[]Arg{{"path", "harness/project"}, {"path", 1}}, func(ctx context.Context, c *gitlab.Client) error { // AwardEmojiService.createAwardEmoji through AwardEmojiService.CreateIssueAwardEmoji
		_, _, err := c.AwardEmoji.CreateIssueAwardEmoji("harness/project", 1, &gitlab.CreateAwardEmojiOptions{})
		return err
	}},
	"award_emojis.go:313": {[]Arg{{"path", "harness/project"}, {"path", 1}, {"path", 1}}, func(ctx context.Context, c *gitlab.Client) error { // AwardEmojiService.deleteAwardEmoji through AwardEmojiService.DeleteIssueAwardEmoji
		_, err := c.AwardEmoji.DeleteIssueAwardEmoji("harness/project", 1, 1)
		return err
	}},
	"award_emojis.go:334": {[]Arg{{"path", "harness/project"}, {"path", 1}, {"path", 1}}, func(ctx context.Context, c *gitlab.Client) error { // AwardEmojiService.listAwardEmojiOnNote through AwardEmojiService.ListIssuesAwardEmojiOnNote
		_, _, err := c.AwardEmoji.ListIssuesAwardEmojiOnNote("harness/project", 1, 1, &gitlab.ListAwardEmojiOptions{})
		return err
	}},
	"award_emojis.go:356": {[]Arg{{"path", "harness/project"}, {"path", 1}, {"path", 1}, {"path", 1}}, func(ctx context.Context, c *gitlab.Client) error { // AwardEmojiService.getSingleNoteAwardEmoji through AwardEmojiService.GetIssuesAwardEmojiOnNote
		_, _, err := c.AwardEmoji.GetIssuesAwardEmojiOnNote("harness/project", 1, 1, 1)
		return err
	}},
	"award_emojis.go:380": {[]Arg{{"path", "harness/project"}, {"path", 1}, {"path", 1}}, func(ctx context.Context, c *gitlab.Client) error { // AwardEmojiService.createAwardEmojiOnNote through AwardEmojiService.CreateIssuesAwardEmojiOnNote
		_, _, err := c.AwardEmoji.CreateIssuesAwardEmojiOnNote("harness/project", 1, 1, &gitlab.CreateAwardEmojiOptions{})
		return err
	}},
	"award_emojis.go:402": {[]Arg{{"path", "harness/project"}, {"path", 1}, {"path", 1}, {"path", 1}}, func(ctx context.Context, c *gitlab.Client) error { // AwardEmojiService.deleteAwardEmojiOnNote through AwardEmojiService.DeleteIssuesAwardEmojiOnNote
		_, err := c.AwardEmoji.DeleteIssuesAwardEmojiOnNote("harness/project", 1, 1, 1)
		return err
	}},
	"custom_attributes.go:137": {[]Arg{{"path", 1}}, func(ctx context.Context, c *gitlab.Client) error { // CustomAttributesService.listCustomAttributes through CustomAttributesService.ListCustomGroupAttributes
		_, _, err := c.CustomAttribute.ListCustomGroupAttributes(1)
		return err
	}},
	"custom_attributes.go:162": {[]Arg{{"path", 1}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error { // CustomAttributesService.getCustomAttribute through CustomAttributesService.GetCustomGroupAttribute
		_, _, err := c.CustomAttribute.GetCustomGroupAttribute(1, "harness")
		return err
	}},
	"custom_attributes.go:187": {[]Arg{{"path", 1}, {"path", gitlab.CustomAttribute{Key: "harness", Value: "harness"}}}, func(ctx context.Context, c *gitlab.Client) error { // CustomAttributesService.setCustomAttribute through CustomAttributesService.SetCustomGroupAttribute
		_, _, err := c.CustomAttribute.SetCustomGroupAttribute(1, gitlab.CustomAttribute{Key: "harness", Value: "harness"})
		return err
	}},
	"custom_attributes.go:212": {[]Arg{{"path", 1}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error { // CustomAttributesService.deleteCustomAttribute through CustomAttributesService.DeleteCustomGroupAttribute
		_, err := c.CustomAttribute.DeleteCustomGroupAttribute(1, "harness")
		return err
	}},
	"epic_issues.go:87": {[]Arg{{"path", "harness/project"}, {"path", 1}, {"path", 1}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.EpicIssues.AssignEpicIssue("harness/project", 1, 1)
		return err
	}},
	"epic_issues.go:100": {[]Arg{{"path", "harness/project"}, {"path", 1}, {"path", 1}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.EpicIssues.RemoveEpicIssue("harness/project", 1, 1)
		return err
	}},
	"epic_issues.go:120": {[]Arg{{"path", "harness/project"}, {"path", 1}, {"path", 1}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.EpicIssues.UpdateEpicIssueAssignment("harness/project", 1, 1, &gitlab.UpdateEpicIssueAssignmentOptions{})
		return err
	}},
	"epics.go:170": {[]Arg{{"path", "harness/project"}, {"path", 1}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Epics.GetEpicLinks("harness/project", 1)
		return err
	}},
	"epics.go:196": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Epics.CreateEpic("harness/project", &gitlab.CreateEpicOptions{})
		return err
	}},
	"epics.go:231": {[]Arg{{"path", "harness/project"}, {"path", 1}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Epics.UpdateEpic("harness/project", 1, &gitlab.UpdateEpicOptions{})
		return err
	}},
	"epics.go:244": {[]Arg{{"path", "harness/project"}, {"path", 1}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Epics.DeleteEpic("harness/project", 1)
		return err
	}},
	"group_integrations.go:94": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.GetGroupMattermostIntegration("harness/project")
		return err
	}},
	"group_integrations.go:107": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.SetGroupMattermostIntegration("harness/project", &gitlab.GroupMattermostIntegrationOptions{})
		return err
	}},
	"group_integrations.go:121": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Integrations.DeleteGroupMattermostIntegration("harness/project")
		return err
	}},
	"group_integrations.go:158": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.GetGroupMattermostSlashCommandsIntegration("harness/project")
		return err
	}},
	"group_integrations.go:171": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.SetGroupMattermostSlashCommandsIntegration("harness/project", &gitlab.GroupMattermostSlashCommandsIntegrationOptions{})
		return err
	}},
	"group_integrations.go:185": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Integrations.DeleteGroupMattermostSlashCommandsIntegration("harness/project")
		return err
	}},
	"group_integrations.go:258": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.GetGroupDatadogIntegration("harness/project")
		return err
	}},
	"group_integrations.go:271": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.SetGroupDatadogIntegration("harness/project", &gitlab.GroupDatadogIntegrationOptions{})
		return err
	}},
	"group_integrations.go:285": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Integrations.DeleteGroupDatadogIntegration("harness/project")
		return err
	}},
	"integrations.go:580": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.SetUpGroupHarbor("harness/project", &gitlab.SetUpHarborOptions{})
		return err
	}},
	"integrations.go:590": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Integrations.DisableGroupHarbor("harness/project")
		return err
	}},
	"integrations.go:600": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.GetGroupHarborSettings("harness/project")
		return err
	}},
	"integrations.go:632": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.SetGroupMicrosoftTeamsNotifications("harness/project", &gitlab.SetMicrosoftTeamsNotificationsOptions{})
		return err
	}},
	"integrations.go:642": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Integrations.DisableGroupMicrosoftTeamsNotifications("harness/project")
		return err
	}},
	"integrations.go:652": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.GetGroupMicrosoftTeamsNotifications("harness/project")
		return err
	}},
	"integrations.go:684": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.SetUpGroupJira("harness/project", &gitlab.SetUpJiraOptions{})
		return err
	}},
	"integrations.go:694": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Integrations.DisableGroupJira("harness/project")
		return err
	}},
	"integrations.go:704": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.GetGroupJiraSettings("harness/project")
		return err
	}},
	"integrations.go:757": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.SetGroupSlackSettings("harness/project", &gitlab.SetGroupSlackOptions{})
		return err
	}},
	"integrations.go:767": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Integrations.DisableGroupSlack("harness/project")
		return err
	}},
	"integrations.go:777": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.GetGroupSlackSettings("harness/project")
		return err
	}},
	"integrations.go:786": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.GetGroupDiscordSettings("harness/project")
		return err
	}},
	"integrations.go:795": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.GetGroupTelegramSettings("harness/project")
		return err
	}},
	"integrations.go:804": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.GetGroupMattermostSettings("harness/project")
		return err
	}},
	"integrations.go:813": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.GetGroupMatrixSettings("harness/project")
		return err
	}},
	"integrations.go:822": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.GetGroupGoogleChatSettings("harness/project")
		return err
	}},
	"integrations.go:831": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.SetProjectGoogleChatSettings("harness/project", &gitlab.SetProjectGoogleChatOptions{})
		return err
	}},
	"integrations.go:841": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Integrations.DisableProjectGoogleChat("harness/project")
		return err
	}},
	"integrations.go:851": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.GetProjectGoogleChatSettings("harness/project")
		return err
	}},
	"integrations.go:860": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.GetGroupWebexTeamsSettings("harness/project")
		return err
	}},
	"integrations.go:869": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Integrations.SetGroupWebexTeamsSettings("harness/project", &gitlab.SetGroupWebexTeamsOptions{})
		return err
	}},
	"integrations.go:879": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Integrations.DisableGroupWebexTeams("harness/project")
		return err
	}},
	"markdown_uploads.go:81": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error { // listMarkdownUploads through GroupMarkdownUploadsService.ListGroupMarkdownUploads
		_, _, err := c.GroupMarkdownUploads.ListGroupMarkdownUploads("harness/project", &gitlab.ListMarkdownUploadsOptions{})
		return err
	}},
	"markdown_uploads.go:94": {[]Arg{{"path", "harness/project"}, {"path", 1}}, func(ctx context.Context, c *gitlab.Client) error { // downloadMarkdownUploadByID through GroupMarkdownUploadsService.DownloadGroupMarkdownUploadByID
		_, _, err := c.GroupMarkdownUploads.DownloadGroupMarkdownUploadByID("harness/project", 1)
		return err
	}},
	"markdown_uploads.go:110": {[]Arg{{"path", "harness/project"}, {"path", "harness"}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error { // downloadMarkdownUploadBySecretAndFilename through GroupMarkdownUploadsService.DownloadGroupMarkdownUploadBySecretAndFilename
		_, _, err := c.GroupMarkdownUploads.DownloadGroupMarkdownUploadBySecretAndFilename("harness/project", "harness", "harness")
		return err
	}},
	"markdown_uploads.go:123": {[]Arg{{"path", "harness/project"}, {"path", 1}}, func(ctx context.Context, c *gitlab.Client) error { // deleteMarkdownUploadByID through GroupMarkdownUploadsService.DeleteGroupMarkdownUploadByID
		_, err := c.GroupMarkdownUploads.DeleteGroupMarkdownUploadByID("harness/project", 1)
		return err
	}},
	"markdown_uploads.go:134": {[]Arg{{"path", "harness/project"}, {"path", "harness"}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error { // deleteMarkdownUploadBySecretAndFilename through GroupMarkdownUploadsService.DeleteGroupMarkdownUploadBySecretAndFilename
		_, err := c.GroupMarkdownUploads.DeleteGroupMarkdownUploadBySecretAndFilename("harness/project", "harness", "harness")
		return err
	}},
	"orbit.go:431": {[]Arg{}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Orbit.GetStatus(&gitlab.GetOrbitStatusOptions{})
		return err
	}},
	"orbit.go:448": {[]Arg{}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Orbit.GetSchema(&gitlab.GetOrbitSchemaOptions{})
		return err
	}},
	"orbit.go:465": {[]Arg{}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Orbit.GetTools()
		return err
	}},
	"orbit.go:661": {[]Arg{}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Orbit.GetGraphStatus(&gitlab.GetGraphStatusOptions{})
		return err
	}},
	"repositories.go:178": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Repositories.Archive("harness/project", &gitlab.ArchiveOptions{})
		return err
	}},
	"repository_files.go:265": {[]Arg{{"path", "harness/project"}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.RepositoryFiles.GetRawFileMetaData("harness/project", "harness", &gitlab.GetRawFileOptions{})
		return err
	}},
	"search.go:97": {[]Arg{{"path", "harness/project"}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Search.ProjectsByGroup("harness/project", "harness", &gitlab.SearchOptions{})
		return err
	}},
	"search.go:120": {[]Arg{{"path", "harness/project"}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Search.IssuesByGroup("harness/project", "harness", &gitlab.SearchOptions{})
		return err
	}},
	"search.go:132": {[]Arg{{"path", "harness/project"}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Search.IssuesByProject("harness/project", "harness", &gitlab.SearchOptions{})
		return err
	}},
	"search.go:157": {[]Arg{{"path", "harness/project"}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Search.MergeRequestsByGroup("harness/project", "harness", &gitlab.SearchOptions{})
		return err
	}},
	"search.go:170": {[]Arg{{"path", "harness/project"}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Search.MergeRequestsByProject("harness/project", "harness", &gitlab.SearchOptions{})
		return err
	}},
	"search.go:193": {[]Arg{{"path", "harness/project"}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Search.MilestonesByGroup("harness/project", "harness", &gitlab.SearchOptions{})
		return err
	}},
	"search.go:205": {[]Arg{{"path", "harness/project"}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Search.MilestonesByProject("harness/project", "harness", &gitlab.SearchOptions{})
		return err
	}},
	"search.go:229": {[]Arg{{"path", "harness/project"}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Search.NotesByProject("harness/project", "harness", &gitlab.SearchOptions{})
		return err
	}},
	"search.go:254": {[]Arg{{"path", "harness/project"}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Search.WikiBlobsByGroup("harness/project", "harness", &gitlab.SearchOptions{})
		return err
	}},
	"search.go:267": {[]Arg{{"path", "harness/project"}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Search.WikiBlobsByProject("harness/project", "harness", &gitlab.SearchOptions{})
		return err
	}},
	"search.go:290": {[]Arg{{"path", "harness/project"}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Search.CommitsByGroup("harness/project", "harness", &gitlab.SearchOptions{})
		return err
	}},
	"search.go:302": {[]Arg{{"path", "harness/project"}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Search.CommitsByProject("harness/project", "harness", &gitlab.SearchOptions{})
		return err
	}},
	"search.go:337": {[]Arg{{"path", "harness/project"}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Search.BlobsByGroup("harness/project", "harness", &gitlab.SearchOptions{})
		return err
	}},
	"search.go:349": {[]Arg{{"path", "harness/project"}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Search.BlobsByProject("harness/project", "harness", &gitlab.SearchOptions{})
		return err
	}},
	"search.go:375": {[]Arg{{"path", "harness/project"}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Search.UsersByGroup("harness/project", "harness", &gitlab.SearchOptions{})
		return err
	}},
	"search.go:387": {[]Arg{{"path", "harness/project"}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Search.UsersByProject("harness/project", "harness", &gitlab.SearchOptions{})
		return err
	}},
	"security_dependency_firewall.go:133": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.SecurityDependencyFirewall.EvaluatePackage("harness/project", &gitlab.EvaluatePackageOptions{})
		return err
	}},
	"services.go:172": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.GetCustomIssueTrackerService("harness/project")
		return err
	}},
	"services.go:210": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Services.DeleteCustomIssueTrackerService("harness/project")
		return err
	}},
	"services.go:247": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.GetDataDogService("harness/project")
		return err
	}},
	"services.go:291": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Services.DeleteDataDogService("harness/project")
		return err
	}},
	"services.go:322": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.GetDiscordService("harness/project")
		return err
	}},
	"services.go:384": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Services.DeleteDiscordService("harness/project")
		return err
	}},
	"services.go:415": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.GetDroneCIService("harness/project")
		return err
	}},
	"services.go:456": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Services.DeleteDroneCIService("harness/project")
		return err
	}},
	"services.go:494": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.GetEmailsOnPushService("harness/project")
		return err
	}},
	"services.go:535": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Services.DeleteEmailsOnPushService("harness/project")
		return err
	}},
	"services.go:565": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.GetExternalWikiService("harness/project")
		return err
	}},
	"services.go:601": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Services.DeleteExternalWikiService("harness/project")
		return err
	}},
	"services.go:632": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.GetGithubService("harness/project")
		return err
	}},
	"services.go:670": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Services.DeleteGithubService("harness/project")
		return err
	}},
	"services.go:704": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.GetHarborService("harness/project")
		return err
	}},
	"services.go:738": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Services.DeleteHarborService("harness/project")
		return err
	}},
	"services.go:789": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.GetSlackApplication("harness/project")
		return err
	}},
	"services.go:859": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Services.DisableSlackApplication("harness/project")
		return err
	}},
	"services.go:892": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.GetJenkinsCIService("harness/project")
		return err
	}},
	"services.go:935": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Services.DeleteJenkinsCIService("harness/project")
		return err
	}},
	"services.go:1021": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.GetJiraService("harness/project")
		return err
	}},
	"services.go:1083": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Services.DeleteJiraService("harness/project")
		return err
	}},
	"services.go:1119": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.GetMatrixService("harness/project")
		return err
	}},
	"services.go:1169": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Services.DeleteMatrixService("harness/project")
		return err
	}},
	"services.go:1213": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.GetMattermostService("harness/project")
		return err
	}},
	"services.go:1271": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Services.DeleteMattermostService("harness/project")
		return err
	}},
	"services.go:1302": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.GetMattermostSlashCommandsService("harness/project")
		return err
	}},
	"services.go:1339": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Services.DeleteMattermostSlashCommandsService("harness/project")
		return err
	}},
	"services.go:1379": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.GetMicrosoftTeamsService("harness/project")
		return err
	}},
	"services.go:1426": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Services.DeleteMicrosoftTeamsService("harness/project")
		return err
	}},
	"services.go:1459": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.GetPipelinesEmailService("harness/project")
		return err
	}},
	"services.go:1500": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Services.DeletePipelinesEmailService("harness/project")
		return err
	}},
	"services.go:1533": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.GetRedmineService("harness/project")
		return err
	}},
	"services.go:1572": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Services.DeleteRedmineService("harness/project")
		return err
	}},
	"services.go:1619": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.GetSlackService("harness/project")
		return err
	}},
	"services.go:1682": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Services.DeleteSlackService("harness/project")
		return err
	}},
	"services.go:1712": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.GetSlackSlashCommandsService("harness/project")
		return err
	}},
	"services.go:1734": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.SetSlackSlashCommandsService("harness/project", &gitlab.SetSlackSlashCommandsServiceOptions{})
		return err
	}},
	"services.go:1748": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Services.DeleteSlackSlashCommandsService("harness/project")
		return err
	}},
	"services.go:1780": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.GetTelegramService("harness/project")
		return err
	}},
	"services.go:1828": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Services.DeleteTelegramService("harness/project")
		return err
	}},
	"services.go:1861": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Services.GetYouTrackService("harness/project")
		return err
	}},
	"services.go:1900": {[]Arg{{"path", "harness/project"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, err := c.Services.DeleteYouTrackService("harness/project")
		return err
	}},
	"time_stats.go:67": {[]Arg{{"path", "harness/project"}, {"path", 1}}, func(ctx context.Context, c *gitlab.Client) error { // timeStatsService.setTimeEstimate through IssuesService.SetTimeEstimate
		_, _, err := c.Issues.SetTimeEstimate("harness/project", 1, &gitlab.SetTimeEstimateOptions{})
		return err
	}},
	"time_stats.go:79": {[]Arg{{"path", "harness/project"}, {"path", 1}}, func(ctx context.Context, c *gitlab.Client) error { // timeStatsService.resetTimeEstimate through IssuesService.ResetTimeEstimate
		_, _, err := c.Issues.ResetTimeEstimate("harness/project", 1)
		return err
	}},
	"time_stats.go:98": {[]Arg{{"path", "harness/project"}, {"path", 1}}, func(ctx context.Context, c *gitlab.Client) error { // timeStatsService.addSpentTime through IssuesService.AddSpentTime
		_, _, err := c.Issues.AddSpentTime("harness/project", 1, &gitlab.AddSpentTimeOptions{})
		return err
	}},
	"time_stats.go:110": {[]Arg{{"path", "harness/project"}, {"path", 1}}, func(ctx context.Context, c *gitlab.Client) error { // timeStatsService.resetSpentTime through IssuesService.ResetSpentTime
		_, _, err := c.Issues.ResetSpentTime("harness/project", 1)
		return err
	}},
	"time_stats.go:120": {[]Arg{{"path", "harness/project"}, {"path", 1}}, func(ctx context.Context, c *gitlab.Client) error { // timeStatsService.getTimeSpent through IssuesService.GetTimeSpent
		_, _, err := c.Issues.GetTimeSpent("harness/project", 1)
		return err
	}},
	"users.go:600": {[]Arg{}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Users.CreateUser(&gitlab.CreateUserOptions{})
		return err
	}},
	"users.go:1444": {[]Arg{{"root", strings.NewReader("harness")}, {"path", "harness"}}, func(ctx context.Context, c *gitlab.Client) error {
		_, _, err := c.Users.UploadAvatar(strings.NewReader("harness"), "harness")
		return err
	}},
}

// skipped lists the call-table rows the generator wrote no call for, with the cause (spec FR-021).
var skipped = map[string]string{}
