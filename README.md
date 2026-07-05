# paperless-ngx.go

Full-featured Go client SDK for the [Paperless-ngx](https://docs.paperless-ngx.com/api/) REST API.

Generated from the Paperless-ngx OpenAPI spec (v6.0.0). Covers all API endpoints including documents, correspondents, document types, tags, storage paths, mail accounts/rules, workflows, tasks, users, groups, search, profile, config, and more.

## Install

```sh
go get github.com/xmtrxi/paperless-ngx.go
```

## Quick Start

```go
package main

import (
	"context"
	"log"

	paperlessngx "github.com/xmtrxi/paperless-ngx.go"
)

func main() {
	client := paperlessngx.New(paperlessngx.PaperlessNgxConfig{
		BaseURL: "http://localhost:8000",
		Token:   "your-api-token",
	})

	if err := client.HealthCheck(context.Background()); err != nil {
		log.Fatal(err)
	}
}
```

`BaseURL` should be the Paperless-ngx origin without a trailing `/api` path.

## API Reference

### Documents

```go
// List documents with filtering, pagination, and search
docs, err := client.ListDocuments(ctx, paperlessngx.ListDocumentsParams{
    Page:     1,
    PageSize: 25,
    Search:   "contract",
    Ordering: "-added",
})

// Get a single document
doc, err := client.GetDocument(ctx, 123)

// Upload a document
taskID, err := client.UploadDocument(ctx, paperlessngx.UploadDocumentInput{
    File:     file,
    FileName: "contract.pdf",
    Title:    "Supplier Contract",
    Tags:     []int{4, 9},
})

// Download a document (set original=false for archive version)
download, err := client.DownloadDocument(ctx, 123, true)
defer download.Body.Close()

// Delete a document
err := client.DeleteDocument(ctx, 123)

// Update a document (full update)
doc, err := client.UpdateDocument(ctx, 123, &paperlessngx.DocumentRequest{
    Title: ptr("New Title"),
})

// Partial update
doc, err := client.PatchDocument(ctx, 123, &paperlessngx.PatchedDocumentRequest{
    Title: ptr("New Title"),
})
```

**Note:** `UpdateDocument` and `PatchDocument` take the request types `DocumentRequest` and `PatchedDocumentRequest` (defined in `types.go`). `PatchDocument` was added as an alias to the underlying partial update endpoint.

#### Document Extras

```go
// Metadata
meta, err := client.GetDocumentMetadata(ctx, 123)

// Preview image (returns binary download)
preview, err := client.GetDocumentPreview(ctx, 123)

// Thumbnail
thumb, err := client.GetDocumentThumbnail(ctx, 123)

// History
history, err := client.GetDocumentHistory(ctx, 123, paperlessngx.PageableParams{Page: 1, PageSize: 50})

// Suggestions (AI-powered metadata suggestions)
suggestions, err := client.GetDocumentSuggestions(ctx, 123)

// Notes - list, create, delete
notes, err := client.GetDocumentNotes(ctx, 123)
notes, err = client.CreateDocumentNote(ctx, 123, &paperlessngx.NoteCreateRequestRequest{Note: "Reviewed"}))
notes, err = client.DeleteDocumentNote(ctx, 123, noteID)

// Share links
links, err := client.GetDocumentShareLinks(ctx, "123")

// Next available archive serial number
asn, err := client.GetNextASN(ctx)

// Selection data for bulk operations
selData, err := client.GetSelectionData(ctx, &paperlessngx.DocumentListRequest{Documents: []int{1, 2, 3}})
```

#### Bulk Operations

```go
// Bulk download
dl, err := client.BulkDownload(ctx, &paperlessngx.BulkDownloadRequest{
    Documents:   []int{1, 2, 3},
    Content:     paperlessngx.ContentEnumArchive,
    Compression: paperlessngx.CompressionEnumNone,
})

// Bulk edit (set correspondent, add tags, delete, etc.)
result, err := client.BulkEdit(ctx, &paperlessngx.BulkEditRequest{
    Documents: []int{1, 2, 3},
    Method:    paperlessngx.MethodEnumAddTag,
    Parameters: map[string]any{"tags": []int{5}},
})

// Email one or more documents
resp, err := client.EmailDocuments(ctx, &paperlessngx.EmailRequest{
    Documents: []int{1, 2},
    Addresses: "user@example.com",
    Subject:   "Documents",
    Message:   "Please find attached",
})

// Email a single document (deprecated in API)
resp, err := client.EmailDocument(ctx, 123, &paperlessngx.EmailDocumentRequestRequest{
    Addresses: "user@example.com",
    Subject:   "Document",
    Message:   "Please see attached",
})
```

### Correspondents

```go
client.ListCorrespondents(ctx, paperlessngx.ListCorrespondentsParams{
    Page: 1, PageSize: 25, Ordering: "name",
})
client.CreateCorrespondent(ctx, &paperlessngx.CorrespondentRequest{Name: "ACME Corp"})
client.GetCorrespondent(ctx, 1)
client.UpdateCorrespondent(ctx, 1, &paperlessngx.CorrespondentRequest{Name: "ACME Inc"})
client.PatchCorrespondent(ctx, 1, &paperlessngx.PatchedCorrespondentRequest{Name: ptr("ACME Inc")})
client.DeleteCorrespondent(ctx, 1)
```

### Document Types

```go
client.ListDocumentTypes(ctx, paperlessngx.ListDocumentTypesParams{Page: 1, PageSize: 25})
client.CreateDocumentType(ctx, &paperlessngx.DocumentTypeRequest{Name: "Invoice"})
client.GetDocumentType(ctx, 1)
client.UpdateDocumentType(ctx, 1, &paperlessngx.DocumentTypeRequest{Name: "Invoice"})
client.PatchDocumentType(ctx, 1, &paperlessngx.PatchedDocumentTypeRequest{Name: ptr("Invoice")})
client.DeleteDocumentType(ctx, 1)
```

### Tags

```go
client.ListTags(ctx, paperlessngx.ListTagsParams{Page: 1, PageSize: 25})
client.CreateTag(ctx, &paperlessngx.TagRequest{Name: "Important", Color: "#ff0000"})
client.GetTag(ctx, 1)
client.UpdateTag(ctx, 1, &paperlessngx.TagRequest{Name: "Urgent"})
client.PatchTag(ctx, 1, &paperlessngx.PatchedTagRequest{Name: ptr("Urgent")})
client.DeleteTag(ctx, 1)
```

### Custom Fields

```go
client.ListCustomFields(ctx, paperlessngx.ListCustomFieldsParams{Page: 1, PageSize: 25})
client.CreateCustomField(ctx, &paperlessngx.CustomFieldRequest{
    Name:     "Invoice Number",
    DataType: paperlessngx.DataTypeEnumString,
})
client.GetCustomField(ctx, 1)
client.UpdateCustomField(ctx, 1, &paperlessngx.CustomFieldRequest{Name: "PO Number"})
client.PatchCustomField(ctx, 1, &paperlessngx.PatchedCustomFieldRequest{Name: ptr("PO Number")})
client.DeleteCustomField(ctx, 1)
```

### Storage Paths

```go
client.ListStoragePaths(ctx, paperlessngx.ListStoragePathsParams{Page: 1, PageSize: 25})
client.CreateStoragePath(ctx, &paperlessngx.StoragePathRequest{
    Name: "Invoices",
    Path: "{correspondent}/{title}",
})
client.GetStoragePath(ctx, 1)
client.UpdateStoragePath(ctx, 1, &paperlessngx.StoragePathRequest{Name: "Bills"})
client.PatchStoragePath(ctx, 1, &paperlessngx.PatchedStoragePathRequest{Name: ptr("Bills")})
client.DeleteStoragePath(ctx, 1)
```

### Mail Accounts

```go
client.ListMailAccounts(ctx, paperlessngx.PageableParams{Page: 1, PageSize: 25})
client.CreateMailAccount(ctx, &paperlessngx.MailAccountRequest{
    Name:        "Personal",
    ImapServer:  "imap.gmail.com",
    ImapPort:    ptr(993),
    ImapSecurity: paperlessngx.ImapSecurityEnumSSL,
    Username:    "user@gmail.com",
    Password:    "app-password",
})
client.GetMailAccount(ctx, 1)
client.UpdateMailAccount(ctx, 1, &paperlessngx.MailAccountRequest{/*...*/})
client.PatchMailAccount(ctx, 1, &paperlessngx.PatchedMailAccountRequest{Name: ptr("Work")})
client.DeleteMailAccount(ctx, 1)
client.ProcessMailAccount(ctx, 1, &paperlessngx.MailAccountRequest{})
client.TestMailAccount(ctx, &paperlessngx.MailAccountRequest{/*...*/})
```

### Mail Rules

```go
client.ListMailRules(ctx, paperlessngx.PageableParams{Page: 1, PageSize: 25})
client.CreateMailRule(ctx, &paperlessngx.MailRuleRequest{
    Name:    "Invoices",
    Account: 1,
    Folder:  "INBOX",
    Action:  paperlessngx.MailRuleActionEnumTag,
})
client.GetMailRule(ctx, 1)
client.UpdateMailRule(ctx, 1, &paperlessngx.MailRuleRequest{/*...*/})
client.PatchMailRule(ctx, 1, &paperlessngx.PatchedMailRuleRequest{Name: ptr("Receipts")})
client.DeleteMailRule(ctx, 1)
```

### Saved Views

```go
client.ListSavedViews(ctx, paperlessngx.PageableParams{Page: 1, PageSize: 25})
client.CreateSavedView(ctx, &paperlessngx.SavedViewRequest{
    Name:            "Unprocessed",
    ShowOnDashboard: true,
    ShowInSidebar:   true,
    FilterRules: []paperlessngx.SavedViewFilterRuleRequest{
        {RuleType: 5}, // "is in inbox"
    },
})
client.GetSavedView(ctx, 1)
client.PatchSavedView(ctx, 1, &paperlessngx.PatchedSavedViewRequest{Name: ptr("Inbox")})
client.DeleteSavedView(ctx, 1)
```

### Share Links

```go
client.ListShareLinks(ctx, paperlessngx.ListShareLinksParams{Page: 1, PageSize: 25})
client.CreateShareLink(ctx, &paperlessngx.ShareLinkRequest{
    Document:    123,
    FileVersion: paperlessngx.FileVersionEnumArchive,
})
client.GetShareLink(ctx, 1)
client.DeleteShareLink(ctx, 1)
```

### Users

```go
client.ListUsers(ctx, paperlessngx.ListUsersParams{Page: 1, PageSize: 25})
client.CreateUser(ctx, &paperlessngx.UserRequest{Username: "jdoe", Password: "secret"})
client.GetUser(ctx, 1)
client.UpdateUser(ctx, 1, &paperlessngx.UserRequest{Username: "johndoe"})
client.PatchUser(ctx, 1, &paperlessngx.PatchedUserRequest{FirstName: ptr("John")})
client.DeleteUser(ctx, 1)
client.DeactivateUserTOTP(ctx, 1) // returns (true, nil) on success
```

### Groups

```go
client.ListGroups(ctx, paperlessngx.ListGroupsParams{Page: 1, PageSize: 25})
client.CreateGroup(ctx, &paperlessngx.GroupRequest{
    Name: "Editors",
    Permissions: []string{"add_document", "change_document"},
})
client.GetGroup(ctx, 1)
client.UpdateGroup(ctx, 1, &paperlessngx.GroupRequest{Name: "Viewers"})
client.PatchGroup(ctx, 1, &paperlessngx.PatchedGroupRequest{Name: ptr("Viewers")})
client.DeleteGroup(ctx, 1)
```

### Workflows

```go
client.ListWorkflows(ctx, paperlessngx.PageableParams{Page: 1, PageSize: 25})
client.CreateWorkflow(ctx, &paperlessngx.WorkflowRequest{
    Name:    "Auto Tag Invoices",
    Order:   1,
    Enabled: true,
    Triggers: []paperlessngx.WorkflowTriggerRequest{{
        Type:                   1, // "Consumption Started"
        FilterHasDocumentType:  ptr(1),
        MatchingAlgorithm:      paperlessngx.WorkflowTriggerMatchingAlgorithmEnumNone,
    }},
    Actions: []paperlessngx.WorkflowActionRequest{{
        Type:       1, // "Assignment"
        AssignTags: []int{5},
    }},
})
client.GetWorkflow(ctx, 1)
client.PatchWorkflow(ctx, 1, &paperlessngx.PatchedWorkflowRequest{Name: ptr("Auto Tag")})
client.DeleteWorkflow(ctx, 1)
```

### Workflow Actions & Triggers

```go
// Standalone management (not nested under workflows)
client.ListWorkflowActions(ctx, paperlessngx.PageableParams{Page: 1})
client.CreateWorkflowAction(ctx, &paperlessngx.WorkflowActionRequest{/*...*/})
client.GetWorkflowAction(ctx, 1)
client.DeleteWorkflowAction(ctx, 1)

client.ListWorkflowTriggers(ctx, paperlessngx.PageableParams{Page: 1})
client.CreateWorkflowTrigger(ctx, &paperlessngx.WorkflowTriggerRequest{Type: 1})
client.GetWorkflowTrigger(ctx, 1)
client.DeleteWorkflowTrigger(ctx, 1)
```

### Tasks

```go
// List tasks with optional filters
tasks, err := client.ListTasks(ctx, paperlessngx.ListTasksParams{
    Status: "SUCCESS",
})
for _, t := range tasks {
    log.Println(t.TaskID, t.Status)
}

// Get single task
task, err := client.GetTask(ctx, 123)

// Acknowledge tasks
result, err := client.AcknowledgeTasks(ctx, []int{1, 2, 3})

// Run a task manually
task, err := client.RunTask(ctx, &paperlessngx.TasksViewRequest{
    TaskID:   "celery-uuid",
    TaskName: ptr("consume_file"),
})
```

### Config

```go
configs, err := client.ListConfig(ctx)
cfg, err := client.GetConfig(ctx, 1)
cfg, err = client.UpdateConfig(ctx, 1, &paperlessngx.ApplicationConfigurationRequest{
    AppTitle: ptr("My Paperless"),
})
cfg, err = client.PatchConfig(ctx, 1, &paperlessngx.PatchedApplicationConfigurationRequest{
    AppTitle: ptr("My Paperless"),
})
client.DeleteConfig(ctx, 1)
```

### Profile

```go
profile, err := client.GetProfile(ctx)
profile, err = client.UpdateProfile(ctx, &paperlessngx.PatchedProfileRequest{
    Email: ptr("new@email.com"),
})

// Auth token
token, err := client.GenerateAuthToken(ctx)

// Social accounts
providers, err := client.GetSocialAccountProviders(ctx)
count, err := client.DisconnectSocialAccount(ctx, socialAccountID)

// TOTP / 2FA
totpSecret, err := client.GetTOTPSecret(ctx)
result, err := client.ActivateTOTP(ctx, "secret", "123456")
ok, err := client.DeactivateTOTP(ctx)
```

### Search

```go
// Global search across all resource types
result, err := client.Search(ctx, "invoice", false)
for _, doc := range result.Documents {
    log.Println(doc.Title)
}

// Autocomplete
completions, err := client.SearchAutocomplete(ctx, "invo", 10)
```

### Logs

```go
logFiles, err := client.ListLogs(ctx)
entries, err := client.GetLog(ctx, "paperless.log", 100)
```

### System

```go
status, err := client.GetSystemStatus(ctx)
log.Println("Version:", status.PngxVersion)

stats, err := client.GetStatistics(ctx)

remoteVer, err := client.GetRemoteVersion(ctx)
```

### UI Settings

```go
settings, err := client.GetUISettings(ctx)
settings, err = client.SaveUISettings(ctx, &paperlessngx.UiSettingsViewRequest{
    Settings: map[string]any{"dark_mode": true},
})
```

### Trash

```go
client.ListTrash(ctx, paperlessngx.PageableParams{Page: 1})
client.TrashAction(ctx, &paperlessngx.TrashRequest{
    Documents: []int{1, 2},
    Action:    paperlessngx.TrashActionEnumEmpty,
})
```

### Token (Auth)

```go
// Obtain an auth token via username/password (with optional MFA code)
authToken, err := client.CreateToken(ctx, &paperlessngx.PaperlessAuthTokenRequest{
    Username: "admin",
    Password: "password",
})
```

### Processed Mail

```go
client.ListProcessedMail(ctx, paperlessngx.ListProcessedMailParams{Page: 1, PageSize: 25})
client.GetProcessedMail(ctx, 1)
client.BulkDeleteProcessedMail(ctx, &paperlessngx.ProcessedMailRequest{})
```

### Bulk Edit Objects

```go
result, err := client.BulkEditObjects(ctx, &paperlessngx.BulkEditObjectsRequest{
    Objects:    []int{1, 2, 3},
    ObjectType: paperlessngx.ObjectTypeEnumTags,
    Operation:  paperlessngx.OperationEnumDelete,
})
```

## Pagination

List endpoints return a generic `PaginatedResponse[T]`:

```go
type PaginatedResponse[T any] struct {
    Count    int     `json:"count"`
    Next     *string `json:"next"`
    Previous *string `json:"previous"`
    Results  []T     `json:"results"`
    All      []int   `json:"all,omitempty"`
}
```

The `All` field contains IDs of all matching items (useful for bulk operations). Use `Next`/`Previous` for page navigation.

## Custom HTTP Client

```go
client := paperlessngx.New(paperlessngx.PaperlessNgxConfig{
    BaseURL: "http://localhost:8000",
    Token:   "your-api-token",
    HTTPClient: &http.Client{
        Timeout: 60 * time.Second,
    },
})
```

## Using the Download Response

`DownloadDocument`, `GetDocumentPreview`, and `GetDocumentThumbnail` return a `*Download`:

```go
dl, _ := client.DownloadDocument(ctx, 123, true)
defer dl.Body.Close()

log.Println("Type:", dl.ContentType)
log.Println("Size:", dl.ContentLength)
log.Println("Filename:", dl.FileName)

out, _ := os.Create(dl.FileName)
io.Copy(out, dl.Body)
```

Bulk downloads return the archive directly:

```go
dl, _ := client.BulkDownload(ctx, &paperlessngx.BulkDownloadRequest{
    Documents: []int{1, 2, 3},
})
defer dl.Body.Close()
io.Copy(out, dl.Body)
```

## Helper: Pointer Values

Some fields use pointers. Use a small helper for literals:

```go
func ptr[T any](v T) *T { return &v }
```
