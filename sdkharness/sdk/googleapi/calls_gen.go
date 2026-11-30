// Code written by scripts/gen-args.py googleapi from google.golang.org/api and calltable.json (decisions.md D-IM-16);
// committed and read like hand-written code. Each entry fills every positional argument of the call's constructor
// (path parameters and the request body) with a fixed placeholder value (research R-08; decisions.md D-IM-11).

package googleapicalls

import (
	"context"
	"net/http"

	admindirectoryv1 "google.golang.org/api/admin/directory/v1"
	analyticsadminv1beta "google.golang.org/api/analyticsadmin/v1beta"
	bigqueryv2 "google.golang.org/api/bigquery/v2"
	booksv1 "google.golang.org/api/books/v1"
	calendarv3 "google.golang.org/api/calendar/v3"
	chatv1 "google.golang.org/api/chat/v1"
	commentanalyzerv1alpha1 "google.golang.org/api/commentanalyzer/v1alpha1"
	docsv1 "google.golang.org/api/docs/v1"
	drivev3 "google.golang.org/api/drive/v3"
	firestorev1 "google.golang.org/api/firestore/v1"
	gmailv1 "google.golang.org/api/gmail/v1"
	languagev2 "google.golang.org/api/language/v2"
	mybusinessaccountmanagementv1 "google.golang.org/api/mybusinessaccountmanagement/v1"
	mybusinessnotificationsv1 "google.golang.org/api/mybusinessnotifications/v1"
	"google.golang.org/api/option"
	peoplev1 "google.golang.org/api/people/v1"
	sheetsv4 "google.golang.org/api/sheets/v4"
	slidesv1 "google.golang.org/api/slides/v1"
	storagev1 "google.golang.org/api/storage/v1"
	tasksv1 "google.golang.org/api/tasks/v1"
	translatev2 "google.golang.org/api/translate/v2"
	youtubev3 "google.golang.org/api/youtube/v3"
)

// calls maps each call-table row's SDK source to its call.
var calls = map[string]entry{
	"drive/v3/drive-gen.go:3799": {[]Arg{}, func(ctx context.Context, h *http.Client) error {
		svc, err := drivev3.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.About.Get().Context(ctx).Do()
		return err
	}},
	"youtube/v3/youtube-gen.go:9182": {[]Arg{{"path", []string{"harness"}}, {"filled", &youtubev3.AbuseReport{}}}, func(ctx context.Context, h *http.Client) error {
		svc, err := youtubev3.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.AbuseReports.Insert([]string{"harness"}, &youtubev3.AbuseReport{}).Context(ctx).Do()
		return err
	}},
	"analyticsadmin/v1beta/analyticsadmin-gen.go:2687": {[]Arg{}, func(ctx context.Context, h *http.Client) error {
		svc, err := analyticsadminv1beta.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.AccountSummaries.List().Context(ctx).Do()
		return err
	}},
	"mybusinessaccountmanagement/v1/mybusinessaccountmanagement-gen.go:759": {[]Arg{{"root", &mybusinessaccountmanagementv1.Account{AccountName: "harness"}}}, func(ctx context.Context, h *http.Client) error {
		svc, err := mybusinessaccountmanagementv1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Accounts.Create(&mybusinessaccountmanagementv1.Account{AccountName: "harness"}).Context(ctx).Do()
		return err
	}},
	"mybusinessnotifications/v1/mybusinessnotifications-gen.go:290": {[]Arg{{"path", "accounts/harness/notificationSetting"}}, func(ctx context.Context, h *http.Client) error {
		svc, err := mybusinessnotificationsv1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Accounts.GetNotificationSetting("accounts/harness/notificationSetting").Context(ctx).Do()
		return err
	}},
	"analyticsadmin/v1beta/analyticsadmin-gen.go:3405": {[]Arg{{"root", &analyticsadminv1beta.GoogleAnalyticsAdminV1betaProvisionAccountTicketRequest{RedirectUri: "harness"}}}, func(ctx context.Context, h *http.Client) error {
		svc, err := analyticsadminv1beta.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Accounts.ProvisionAccountTicket(&analyticsadminv1beta.GoogleAnalyticsAdminV1betaProvisionAccountTicketRequest{RedirectUri: "harness"}).Context(ctx).Do()
		return err
	}},
	"calendar/v3/calendar-gen.go:2417": {[]Arg{{"path", "harness"}, {"path", "harness"}}, func(ctx context.Context, h *http.Client) error {
		svc, err := calendarv3.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		err = svc.Acl.Delete("harness", "harness").Context(ctx).Do()
		return err
	}},
	"calendar/v3/calendar-gen.go:2508": {[]Arg{{"path", "harness"}, {"path", "harness"}}, func(ctx context.Context, h *http.Client) error {
		svc, err := calendarv3.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Acl.Get("harness", "harness").Context(ctx).Do()
		return err
	}},
	"youtube/v3/youtube-gen.go:9347": {[]Arg{{"path", []string{"harness"}}}, func(ctx context.Context, h *http.Client) error {
		svc, err := youtubev3.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Activities.List([]string{"harness"}).Context(ctx).Do()
		return err
	}},
	"storage/v1/storage-gen.go:3342": {[]Arg{{"path", "harness"}, {"path", "harness"}}, func(ctx context.Context, h *http.Client) error {
		svc, err := storagev1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.AnywhereCaches.Disable("harness", "harness").Context(ctx).Do()
		return err
	}},
	"storage/v1/storage-gen.go:3455": {[]Arg{{"path", "harness"}, {"path", "harness"}}, func(ctx context.Context, h *http.Client) error {
		svc, err := storagev1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.AnywhereCaches.Get("harness", "harness").Context(ctx).Do()
		return err
	}},
	"drive/v3/drive-gen.go:4255": {[]Arg{{"path", "harness"}, {"path", "harness"}, {"root", &drivev3.ApproveApprovalRequest{Message: "harness"}}}, func(ctx context.Context, h *http.Client) error {
		svc, err := drivev3.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Approvals.Approve("harness", "harness", &drivev3.ApproveApprovalRequest{Message: "harness"}).Context(ctx).Do()
		return err
	}},
	"books/v1/books-gen.go:3854": {[]Arg{{"path", "harness"}, {"path", "harness"}}, func(ctx context.Context, h *http.Client) error {
		svc, err := booksv1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Bookshelves.Get("harness", "harness").Context(ctx).Do()
		return err
	}},
	"admin/directory/v1/admin-gen.go:5957": {[]Arg{{"root", &admindirectoryv1.Channel{Address: "harness"}}}, func(ctx context.Context, h *http.Client) error {
		svc, err := admindirectoryv1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		err = svc.Channels.Stop(&admindirectoryv1.Channel{Address: "harness"}).Context(ctx).Do()
		return err
	}},
	"books/v1/books-gen.go:4233": {[]Arg{}, func(ctx context.Context, h *http.Client) error {
		svc, err := booksv1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Cloudloading.AddBook().Context(ctx).Do()
		return err
	}},
	"commentanalyzer/v1alpha1/commentanalyzer-gen.go:828": {[]Arg{{"root", &commentanalyzerv1alpha1.AnalyzeCommentRequest{ClientToken: "harness"}}}, func(ctx context.Context, h *http.Client) error {
		svc, err := commentanalyzerv1alpha1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Comments.Analyze(&commentanalyzerv1alpha1.AnalyzeCommentRequest{ClientToken: "harness"}).Context(ctx).Do()
		return err
	}},
	"people/v1/people-gen.go:2779": {[]Arg{}, func(ctx context.Context, h *http.Client) error {
		svc, err := peoplev1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.ContactGroups.BatchGet().Context(ctx).Do()
		return err
	}},
	"people/v1/people-gen.go:2880": {[]Arg{{"root", &peoplev1.CreateContactGroupRequest{ReadGroupFields: "harness"}}}, func(ctx context.Context, h *http.Client) error {
		svc, err := peoplev1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.ContactGroups.Create(&peoplev1.CreateContactGroupRequest{ReadGroupFields: "harness"}).Context(ctx).Do()
		return err
	}},
	"chat/v1/chat-gen.go:8302": {[]Arg{{"root", &chatv1.CustomEmoji{EmojiName: "harness"}}}, func(ctx context.Context, h *http.Client) error {
		svc, err := chatv1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.CustomEmojis.Create(&chatv1.CustomEmoji{EmojiName: "harness"}).Context(ctx).Do()
		return err
	}},
	"chat/v1/chat-gen.go:8682": {[]Arg{}, func(ctx context.Context, h *http.Client) error {
		svc, err := chatv1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.CustomEmojis.List().Context(ctx).Do()
		return err
	}},
	"admin/directory/v1/admin-gen.go:7202": {[]Arg{{"path", "harness"}, {"path", "harness"}, {"path", 1}}, func(ctx context.Context, h *http.Client) error {
		svc, err := admindirectoryv1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Customer.Devices.Chromeos.Commands.Get("harness", "harness", 1).Context(ctx).Do()
		return err
	}},
	"bigquery/v2/bigquery-gen.go:12646": {[]Arg{{"path", "harness"}, {"root", &bigqueryv2.Dataset{CatalogSource: "harness"}}}, func(ctx context.Context, h *http.Client) error {
		svc, err := bigqueryv2.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Datasets.Insert("harness", &bigqueryv2.Dataset{CatalogSource: "harness"}).Context(ctx).Do()
		return err
	}},
	"bigquery/v2/bigquery-gen.go:12792": {[]Arg{{"path", "harness"}}, func(ctx context.Context, h *http.Client) error {
		svc, err := bigqueryv2.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Datasets.List("harness").Context(ctx).Do()
		return err
	}},
	"language/v2/language-gen.go:6264": {[]Arg{{"root", &languagev2.AnalyzeEntitiesRequest{EncodingType: "harness"}}}, func(ctx context.Context, h *http.Client) error {
		svc, err := languagev2.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Documents.AnalyzeEntities(&languagev2.AnalyzeEntitiesRequest{EncodingType: "harness"}).Context(ctx).Do()
		return err
	}},
	"docs/v1/docs-gen.go:7630": {[]Arg{{"path", "harness"}, {"filled", &docsv1.BatchUpdateDocumentRequest{}}}, func(ctx context.Context, h *http.Client) error {
		svc, err := docsv1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Documents.BatchUpdate("harness", &docsv1.BatchUpdateDocumentRequest{}).Context(ctx).Do()
		return err
	}},
	"docs/v1/docs-gen.go:7923": {[]Arg{{"path", "harness"}}, func(ctx context.Context, h *http.Client) error {
		svc, err := docsv1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Documents.Get("harness").Context(ctx).Do()
		return err
	}},
	"gmail/v1/gmail-gen.go:2846": {[]Arg{{"path", "harness"}, {"path", "harness"}}, func(ctx context.Context, h *http.Client) error {
		svc, err := gmailv1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		err = svc.Users.Drafts.Delete("harness", "harness").Context(ctx).Do()
		return err
	}},
	"gmail/v1/gmail-gen.go:2963": {[]Arg{{"path", "harness"}, {"path", "harness"}}, func(ctx context.Context, h *http.Client) error {
		svc, err := gmailv1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Users.Drafts.Get("harness", "harness").Context(ctx).Do()
		return err
	}},
	"translate/v2/translate-gen.go:514": {[]Arg{{"filled", &translatev2.DetectLanguageRequest{}}}, func(ctx context.Context, h *http.Client) error {
		svc, err := translatev2.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Detections.Detect(&translatev2.DetectLanguageRequest{}).Context(ctx).Do()
		return err
	}},
	"translate/v2/translate-gen.go:745": {[]Arg{}, func(ctx context.Context, h *http.Client) error {
		svc, err := translatev2.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Languages.List().Context(ctx).Do()
		return err
	}},
	"slides/v1/slides-gen.go:6607": {[]Arg{{"path", "harness"}, {"filled", &slidesv1.BatchUpdatePresentationRequest{}}}, func(ctx context.Context, h *http.Client) error {
		svc, err := slidesv1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Presentations.BatchUpdate("harness", &slidesv1.BatchUpdatePresentationRequest{}).Context(ctx).Do()
		return err
	}},
	"slides/v1/slides-gen.go:6989": {[]Arg{{"path", "harness"}, {"path", "harness"}}, func(ctx context.Context, h *http.Client) error {
		svc, err := slidesv1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Presentations.Pages.Get("harness", "harness").Context(ctx).Do()
		return err
	}},
	"firestore/v1/firestore-gen.go:6526": {[]Arg{{"path", "projects/harness/databases/harness"}, {"root", &firestorev1.GoogleFirestoreAdminV1BackupSchedule{CreateTime: "harness"}}}, func(ctx context.Context, h *http.Client) error {
		svc, err := firestorev1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Projects.Databases.BackupSchedules.Create("projects/harness/databases/harness", &firestorev1.GoogleFirestoreAdminV1BackupSchedule{CreateTime: "harness"}).Context(ctx).Do()
		return err
	}},
	"firestore/v1/firestore-gen.go:6846": {[]Arg{{"path", "projects/harness/databases/harness"}}, func(ctx context.Context, h *http.Client) error {
		svc, err := firestorev1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Projects.Databases.BackupSchedules.List("projects/harness/databases/harness").Context(ctx).Do()
		return err
	}},
	"sheets/v4/sheets-gen.go:10240": {[]Arg{{"path", "harness"}, {"root", &sheetsv4.BatchUpdateSpreadsheetRequest{CommentsViewMode: "harness"}}}, func(ctx context.Context, h *http.Client) error {
		svc, err := sheetsv4.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Spreadsheets.BatchUpdate("harness", &sheetsv4.BatchUpdateSpreadsheetRequest{CommentsViewMode: "harness"}).Context(ctx).Do()
		return err
	}},
	"sheets/v4/sheets-gen.go:10747": {[]Arg{{"path", "harness"}, {"path", 1}}, func(ctx context.Context, h *http.Client) error {
		svc, err := sheetsv4.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Spreadsheets.DeveloperMetadata.Get("harness", 1).Context(ctx).Do()
		return err
	}},
	"tasks/v1/tasks-gen.go:531": {[]Arg{{"path", "harness"}}, func(ctx context.Context, h *http.Client) error {
		svc, err := tasksv1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		err = svc.Tasklists.Delete("harness").Context(ctx).Do()
		return err
	}},
	"tasks/v1/tasks-gen.go:617": {[]Arg{{"path", "harness"}}, func(ctx context.Context, h *http.Client) error {
		svc, err := tasksv1.NewService(ctx, option.WithHTTPClient(h))
		if err != nil {
			return err
		}
		_, err = svc.Tasklists.Get("harness").Context(ctx).Do()
		return err
	}},
}

// skipped lists the call-table rows the generator wrote no call for, with the cause (spec FR-021).
var skipped = map[string]string{}
