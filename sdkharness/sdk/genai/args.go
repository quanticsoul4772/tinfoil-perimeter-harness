// Package genaicalls holds the Google GenAI SDK group's call table and hand-written argument builder (tasks.md T024,
// T032). Each call fills every parameter the SDK requires (the positional arguments its own validation refuses when
// empty) with a fixed placeholder value (research R-08; decisions.md D-PL-07, D-IM-11). Requests go to
// https://generativelanguage.googleapis.com/v1beta/ through the HTTP client the caller gives (ClientConfig.HTTPClient,
// HTTPOptions.BaseURL; decisions.md D-SP-02): the Gemini API rows through a Gemini API client, the Vertex AI rows
// through an express-mode Vertex client (API key, no project or location) on the same base URL (decisions.md D-IM-15).
package genaicalls

import (
	"context"
	_ "embed"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"cloud.google.com/go/auth"
	"google.golang.org/genai"

	"perimeter-failclosed/sdkcore/calltable"
)

// BaseURL is the Gemini API base URL; APIVersion its version.
const (
	BaseURL    = "https://generativelanguage.googleapis.com/"
	APIVersion = "v1beta"
)

//go:embed calltable.json
var tableJSON []byte

// Table returns the committed call table.
func Table() (calltable.Table, error) {
	var t calltable.Table
	if err := json.Unmarshal(tableJSON, &t); err != nil {
		return calltable.Table{}, err
	}
	for _, r := range t.Rows {
		if err := r.Validate(); err != nil {
			return calltable.Table{}, err
		}
	}
	return t, nil
}

// Clients are the Gemini API client and the express-mode Vertex AI client.
type Clients struct {
	Gemini *genai.Client
	Vertex *genai.Client
}

// NewClients returns both clients sending to BaseURL through h with apiKey.
func NewClients(h *http.Client, apiKey string) (Clients, error) {
	opts := genai.HTTPOptions{BaseURL: BaseURL, APIVersion: APIVersion}
	g, err := genai.NewClient(context.Background(), &genai.ClientConfig{APIKey: apiKey, Backend: genai.BackendGeminiAPI,
		HTTPClient: h, HTTPOptions: opts})
	if err != nil {
		return Clients{}, err
	}
	v, err := genai.NewClient(context.Background(), &genai.ClientConfig{APIKey: apiKey, Backend: genai.BackendVertexAI,
		HTTPClient: h, HTTPOptions: opts})
	if err != nil {
		return Clients{}, err
	}
	return Clients{Gemini: g, Vertex: v}, nil
}

// Call makes one SDK call.
type Call func(ctx context.Context, c Clients) error

// Arg is a required parameter of a call: where the request carries it ("path" or a JSON body key) and the fixed
// placeholder value the call passes.
type Arg struct {
	In    string
	Value any
}

type entry struct {
	required []Arg
	call     Call
}

// Fixed placeholder values (research R-08).
const (
	model       = "gemini-harness"
	embedModel  = "text-embedding-harness"
	imageModel  = "imagen-harness"
	name        = "harness"
	prompt      = "harness prompt"
	storeName   = "fileSearchStores/harness"
	fileName    = "files/harness"
	gcsURI      = "gs://harness/harness.jsonl"
	videoOpName = "models/harness/operations/harness"
	// The SDK's own name checks: a Vertex model keeps a models/ prefix (otherwise it becomes publishers/google/models/),
	// a Gemini API batch is batches/<id>, a Vertex batch a numeric id.
	vertexModel      = "models/gemini-harness"
	vertexEmbedModel = "models/text-embedding-harness"
	vertexImageModel = "models/imagen-harness"
	geminiBatch      = "batches/harness"
	vertexBatch      = "1"
)

var (
	contents = []*genai.Content{genai.NewContentFromText("harness", genai.RoleUser)}
	image    = &genai.Image{ImageBytes: []byte("harness"), MIMEType: "image/png"}
	creds    = auth.NewCredentials(&auth.CredentialsOptions{TokenProvider: staticToken{}})
)

// staticToken gives a fixed placeholder token, which Files.RegisterFiles requires.
type staticToken struct{}

func (staticToken) Token(context.Context) (*auth.Token, error) {
	return &auth.Token{Value: "harness-token", Expiry: time.Now().Add(time.Hour)}, nil
}

func ignore[T any](_ T, err error) error { return err }

func reader() *strings.Reader { return strings.NewReader("harness") }

// calls maps each call-table row's SDK source to its call.
var calls = map[string]entry{
	// Batches
	"batches.go:1019": {[]Arg{{"path", model}, {"batch", contents}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Batches.Create(ctx, model,
			&genai.BatchJobSource{InlinedRequests: []*genai.InlinedRequest{{Contents: contents}}}, nil))
	}},
	"batches.go:1017": {[]Arg{{"model", model}, {"inputConfig", gcsURI}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Vertex.Batches.Create(ctx, model,
			&genai.BatchJobSource{Format: "jsonl", GCSURI: []string{gcsURI}},
			&genai.CreateBatchJobConfig{Dest: &genai.BatchJobDestination{Format: "jsonl", GCSURI: "gs://harness/out"}}))
	}},
	"batches.go:1102": {[]Arg{{"path", model}, {"batch", contents}}, func(ctx context.Context, c Clients) error {
		m := model
		return ignore(c.Gemini.Batches.CreateEmbeddings(ctx, &m,
			&genai.EmbeddingsBatchJobSource{InlinedRequests: &genai.EmbedContentBatch{Contents: contents}}, nil))
	}},
	"batches.go:1185": {[]Arg{{"path", geminiBatch}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Batches.Get(ctx, geminiBatch, nil))
	}},
	"batches.go:1183": {[]Arg{{"path", vertexBatch}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Vertex.Batches.Get(ctx, vertexBatch, nil))
	}},
	"batches.go:1265": {[]Arg{{"path", geminiBatch}}, func(ctx context.Context, c Clients) error {
		return c.Gemini.Batches.Cancel(ctx, geminiBatch, nil)
	}},
	"batches.go:1263": {[]Arg{{"path", vertexBatch}}, func(ctx context.Context, c Clients) error {
		return c.Vertex.Batches.Cancel(ctx, vertexBatch, nil)
	}},
	"batches.go:1327": {nil, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Batches.List(ctx, nil))
	}},
	"batches.go:1325": {nil, func(ctx context.Context, c Clients) error {
		return ignore(c.Vertex.Batches.List(ctx, nil))
	}},
	"batches.go:1400": {[]Arg{{"path", geminiBatch}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Batches.Delete(ctx, geminiBatch, nil))
	}},
	"batches.go:1398": {[]Arg{{"path", vertexBatch}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Vertex.Batches.Delete(ctx, vertexBatch, nil))
	}},

	// Caches
	"caches.go:539": {[]Arg{{"model", model}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Caches.Create(ctx, model, &genai.CreateCachedContentConfig{Contents: contents}))
	}},
	"caches.go:824": {nil, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Caches.List(ctx, nil))
	}},
	"caches.go:611": {[]Arg{{"path", name}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Caches.Get(ctx, name, nil))
	}},
	"caches.go:684": {[]Arg{{"path", name}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Caches.Delete(ctx, name, nil))
	}},
	"caches.go:752": {[]Arg{{"path", name}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Caches.Update(ctx, name, &genai.UpdateCachedContentConfig{TTL: time.Hour}))
	}},

	// Documents
	"documents.go:169": {[]Arg{{"path", storeName + "/documents/harness"}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.FileSearchStores.Documents.Get(ctx, storeName+"/documents/harness", nil))
	}},
	"documents.go:243": {[]Arg{{"path", storeName + "/documents/harness"}}, func(ctx context.Context, c Clients) error {
		return c.Gemini.FileSearchStores.Documents.Delete(ctx, storeName+"/documents/harness", nil)
	}},
	"documents.go:306": {[]Arg{{"path", storeName}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.FileSearchStores.Documents.List(ctx, storeName, nil))
	}},

	// Files
	"files.go:222": {nil, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Files.List(ctx, nil))
	}},
	"files.go:295": {[]Arg{{"file", "text/plain"}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Files.Upload(ctx, reader(), &genai.UploadFileConfig{MIMEType: "text/plain"}))
	}},
	"files.go:367": {[]Arg{{"path", name}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Files.Get(ctx, name, nil))
	}},
	"files.go:434": {[]Arg{{"path", name}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Files.Delete(ctx, name, nil))
	}},
	"files.go:507": {[]Arg{{"uris", []string{gcsURI}}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Files.RegisterFiles(ctx, []string{gcsURI}, creds, nil))
	}},

	// File search stores
	"filesearchstores.go:360": {nil, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.FileSearchStores.Create(ctx, nil))
	}},
	"filesearchstores.go:573": {nil, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.FileSearchStores.List(ctx, nil))
	}},
	"filesearchstores.go:436": {[]Arg{{"path", storeName}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.FileSearchStores.Get(ctx, storeName, nil))
	}},
	"filesearchstores.go:510": {[]Arg{{"path", storeName}}, func(ctx context.Context, c Clients) error {
		return c.Gemini.FileSearchStores.Delete(ctx, storeName, nil)
	}},
	"filesearchstores.go:656": {[]Arg{{"path", storeName}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.FileSearchStores.UploadToFileSearchStore(ctx, reader(), storeName,
			&genai.UploadToFileSearchStoreConfig{MIMEType: "text/plain"}))
	}},
	"filesearchstores.go:729": {[]Arg{{"path", storeName}, {"fileName", fileName}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.FileSearchStores.ImportFile(ctx, storeName, fileName, nil))
	}},

	// Models
	"models.go:4376": {[]Arg{{"path", model}, {"contents", contents}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Models.GenerateContent(ctx, model, contents, nil))
	}},
	"models.go:4442": {[]Arg{{"path", model}, {"contents", contents}}, func(ctx context.Context, c Clients) error {
		for _, err := range c.Gemini.Models.GenerateContentStream(ctx, model, contents, nil) {
			return err
		}
		return nil
	}},
	"models.go:4511": {[]Arg{{"path", vertexModel}, {"content", contents}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Vertex.Models.EmbedContent(ctx, vertexModel, contents, nil))
	}},
	"models.go:4513": {[]Arg{{"path", vertexEmbedModel}, {"instances", contents}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Vertex.Models.EmbedContent(ctx, vertexEmbedModel, contents, nil))
	}},
	"models.go:4516": {[]Arg{{"path", model}, {"requests", contents}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Models.EmbedContent(ctx, model, contents, nil))
	}},
	"models.go:4588": {[]Arg{{"path", vertexImageModel}, {"instances", prompt}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Vertex.Models.GenerateImages(ctx, vertexImageModel, prompt, nil))
	}},
	"models.go:4662": {[]Arg{{"path", vertexImageModel}, {"instances", prompt}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Vertex.Models.EditImage(ctx, vertexImageModel, prompt,
			[]genai.ReferenceImage{genai.NewRawReferenceImage(image, 1)}, nil))
	}},
	"models.go:4736": {[]Arg{{"path", vertexImageModel}, {"instances", image}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Vertex.Models.UpscaleImage(ctx, vertexImageModel, image, "x2", nil))
	}},
	"models.go:4812": {[]Arg{{"path", vertexImageModel}, {"instances", prompt}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Vertex.Models.RecontextImage(ctx, vertexImageModel, &genai.RecontextImageSource{Prompt: prompt}, nil))
	}},
	"models.go:4896": {[]Arg{{"path", vertexImageModel}, {"instances", image}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Vertex.Models.SegmentImage(ctx, vertexImageModel, &genai.SegmentImageSource{Image: image}, nil))
	}},
	"models.go:4978": {[]Arg{{"path", model}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Models.Get(ctx, model, nil))
	}},
	"models.go:5139": {[]Arg{{"path", vertexModel}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Vertex.Models.Update(ctx, vertexModel, &genai.UpdateModelConfig{DisplayName: name}))
	}},
	"models.go:5141": {[]Arg{{"path", model}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Models.Update(ctx, model, &genai.UpdateModelConfig{DisplayName: name}))
	}},
	"models.go:5221": {[]Arg{{"path", model}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Models.Delete(ctx, model, nil))
	}},
	"models.go:5290": {[]Arg{{"path", model}, {"contents", contents}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Models.CountTokens(ctx, model, contents, nil))
	}},
	"models.go:5361": {[]Arg{{"path", vertexModel}, {"contents", contents}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Vertex.Models.ComputeTokens(ctx, vertexModel, contents, nil))
	}},
	"models.go:5435": {[]Arg{{"path", vertexImageModel}, {"instances", prompt}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Vertex.Models.GenerateVideos(ctx, vertexImageModel, prompt, nil, nil))
	}},

	// Operations
	"operations.go:271": {[]Arg{{"path", "operations/harness"}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Operations.GetVideosOperation(ctx, &genai.GenerateVideosOperation{Name: "operations/harness"}, nil))
	}},
	"operations.go:351": {[]Arg{{"operationName", videoOpName}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Vertex.Operations.GetVideosOperation(ctx, &genai.GenerateVideosOperation{Name: videoOpName}, nil))
	}},
	"operations.go:432": {[]Arg{{"path", storeName + "/operations/harness"}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Operations.GetUploadToFileSearchStoreOperation(ctx,
			&genai.UploadToFileSearchStoreOperation{Name: storeName + "/operations/harness"}, nil))
	}},
	"operations.go:510": {[]Arg{{"path", storeName + "/operations/harness"}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Operations.GetImportFileOperation(ctx,
			&genai.ImportFileOperation{Name: storeName + "/operations/harness"}, nil))
	}},

	// Tunings
	"tunings.go:1452": {[]Arg{{"path", name}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Tunings.Get(ctx, name, nil))
	}},
	"tunings.go:1522": {nil, func(ctx context.Context, c Clients) error {
		return ignore(c.Vertex.Tunings.List(ctx, nil))
	}},
	"tunings.go:1594": {[]Arg{{"path", name}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Tunings.Cancel(ctx, name, nil))
	}},
	"tunings.go:1664": {[]Arg{{"baseModel", model}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Vertex.Tunings.Tune(ctx, model, &genai.TuningDataset{GCSURI: gcsURI}, nil))
	}},
	"tunings.go:1739": {[]Arg{{"baseModel", model}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Gemini.Tunings.Tune(ctx, model, &genai.TuningDataset{
			Examples: []*genai.TuningExample{{TextInput: "harness", Output: "harness"}}}, nil))
	}},
	"tunings.go:1810": {[]Arg{{"path", "tuningJobs/harness"}}, func(ctx context.Context, c Clients) error {
		return ignore(c.Vertex.Tunings.ValidateReward(ctx, "tuningJobs/harness", genai.NewContentFromText("harness", genai.RoleModel),
			nil, nil, nil, nil))
	}},
}

// Build returns the call for a call-table row, or the reason it is not run (spec FR-021).
func Build(r calltable.Row) (Call, string) {
	if e, ok := calls[r.Source]; ok {
		return e.call, ""
	}
	return nil, "the argument builder has no call for " + r.SDKMethod + " (" + r.Source + ")"
}

// Required returns the row's required parameters as its call fills them, nil when the row has no call.
func Required(r calltable.Row) []Arg {
	if e, ok := calls[r.Source]; ok {
		return e.required
	}
	return nil
}
