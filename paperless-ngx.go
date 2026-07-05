package paperlessngxgo

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/xmtrxi/paperless-ngx.go/client"
)

type PaperlessNgxConfig struct {
	BaseURL    string
	Token      string
	HTTPClient *http.Client
}

type PaperlessNgx struct {
	http *client.HttpClient
}

func New(cfg PaperlessNgxConfig) *PaperlessNgx {
	httpClient := client.NewHttp(cfg.BaseURL, cfg.Token)
	if cfg.HTTPClient != nil {
		httpClient.HTTPClient = cfg.HTTPClient
	}
	return &PaperlessNgx{http: httpClient}
}

type Document struct {
	ID                  int     `json:"id"`
	Correspondent       *int    `json:"correspondent"`
	DocumentType        *int    `json:"document_type"`
	StoragePath         *int    `json:"storage_path"`
	Title               string  `json:"title"`
	Content             string  `json:"content"`
	Tags                []int   `json:"tags"`
	Created             string  `json:"created"`
	CreatedDate         string  `json:"created_date"`
	Modified            string  `json:"modified"`
	Added               string  `json:"added"`
	DeletedAt           *string `json:"deleted_at"`
	ArchiveSerialNumber *int64  `json:"archive_serial_number"`
	OriginalFileName    *string `json:"original_file_name"`
	ArchivedFileName    *string `json:"archived_file_name"`
	Owner               *int    `json:"owner"`
	PageCount           *int    `json:"page_count"`
	MimeType            string  `json:"mime_type"`
	UserCanChange       bool    `json:"user_can_change"`
	IsSharedByRequester bool    `json:"is_shared_by_requester"`
	Permissions         any     `json:"permissions"`
	Notes               []any   `json:"notes"`
	CustomFields        []any   `json:"custom_fields"`
}

type PaginatedDocuments struct {
	Count    int        `json:"count"`
	Next     *string    `json:"next"`
	Previous *string    `json:"previous"`
	Results  []Document `json:"results"`
	All      []int      `json:"all"`
}

type ListDocumentsParams struct {
	Page     int
	PageSize int
	Search   string
	Query    string
	Ordering string
	Fields   []string
}

type UploadDocumentInput struct {
	File                io.Reader
	FileName            string
	Title               string
	Created             string
	Correspondent       *int
	DocumentType        *int
	StoragePath         *int
	Tags                []int
	ArchiveSerialNumber *int64
	CustomFieldsJSON    string
	FromWebUI           bool
}

type Download struct {
	Body          io.ReadCloser
	ContentType   string
	ContentLength int64
	FileName      string
}

func (p *PaperlessNgx) HealthCheck(ctx context.Context) error {
	_, err := p.ListDocuments(ctx, ListDocumentsParams{PageSize: 1})
	return err
}

func (p *PaperlessNgx) ListDocuments(ctx context.Context, params ListDocumentsParams) (*PaginatedDocuments, error) {
	query := url.Values{}
	addInt(query, "page", params.Page)
	addInt(query, "page_size", params.PageSize)
	addString(query, "search", params.Search)
	addString(query, "query", params.Query)
	addString(query, "ordering", params.Ordering)
	for _, field := range params.Fields {
		if field != "" {
			query.Add("fields", field)
		}
	}

	return client.Get[PaginatedDocuments](p.http, "/api/documents/").Query(query).Do(ctx)
}

func (p *PaperlessNgx) GetDocument(ctx context.Context, id int) (*Document, error) {
	if id <= 0 {
		return nil, fmt.Errorf("document id must be positive")
	}
	return client.Get[Document](p.http, fmt.Sprintf("/api/documents/%d/", id)).Do(ctx)
}

func (p *PaperlessNgx) DeleteDocument(ctx context.Context, id int) error {
	if id <= 0 {
		return fmt.Errorf("document id must be positive")
	}
	_, err := client.Delete[struct{}](p.http, fmt.Sprintf("/api/documents/%d/", id)).Do(ctx)
	return err
}

func (p *PaperlessNgx) UploadDocument(ctx context.Context, input UploadDocumentInput) (string, error) {
	if input.File == nil {
		return "", fmt.Errorf("document file is required")
	}
	if strings.TrimSpace(input.FileName) == "" {
		input.FileName = "document"
	}

	result, err := client.Multipart[string](p.http, "/api/documents/post_document/", func(w *multipart.Writer) error {
		part, err := w.CreateFormFile("document", input.FileName)
		if err != nil {
			return fmt.Errorf("failed to create document form field: %w", err)
		}
		if _, err := io.Copy(part, input.File); err != nil {
			return fmt.Errorf("failed to copy document file: %w", err)
		}

		writeStringField(w, "title", input.Title)
		writeStringField(w, "created", input.Created)
		writeIntField(w, "correspondent", input.Correspondent)
		writeIntField(w, "document_type", input.DocumentType)
		writeIntField(w, "storage_path", input.StoragePath)
		if input.ArchiveSerialNumber != nil {
			_ = w.WriteField("archive_serial_number", strconv.FormatInt(*input.ArchiveSerialNumber, 10))
		}
		for _, tag := range input.Tags {
			_ = w.WriteField("tags", strconv.Itoa(tag))
		}
		writeStringField(w, "custom_fields", input.CustomFieldsJSON)
		if input.FromWebUI {
			_ = w.WriteField("from_webui", "true")
		}
		return nil
	}).Do(ctx)
	if err != nil {
		return "", err
	}
	if result == nil {
		return "", nil
	}
	return *result, nil
}

func (p *PaperlessNgx) DownloadDocument(ctx context.Context, id int, original bool) (*Download, error) {
	if id <= 0 {
		return nil, fmt.Errorf("document id must be positive")
	}

	path := fmt.Sprintf("/api/documents/%d/download/", id)
	if original {
		path += "?original=true"
	}

	req, err := p.http.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}

	resp, err := p.http.Do(req)
	if err != nil {
		return nil, err
	}

	return &Download{
		Body:          resp.Body,
		ContentType:   resp.Header.Get("Content-Type"),
		ContentLength: resp.ContentLength,
		FileName:      filenameFromDisposition(resp.Header.Get("Content-Disposition")),
	}, nil
}

func addInt(values url.Values, key string, value int) {
	if value > 0 {
		values.Set(key, strconv.Itoa(value))
	}
}

func addString(values url.Values, key, value string) {
	if value != "" {
		values.Set(key, value)
	}
}

func addStringPtr(values url.Values, key string, value *string) {
	if value != nil && *value != "" {
		values.Set(key, *value)
	}
}

func addIntPtr(values url.Values, key string, value *int) {
	if value != nil {
		values.Set(key, strconv.Itoa(*value))
	}
}

func addBool(values url.Values, key string, value *bool) {
	if value != nil {
		values.Set(key, strconv.FormatBool(*value))
	}
}

func addIntSlice(values url.Values, key string, value []int) {
	for _, v := range value {
		values.Add(key, strconv.Itoa(v))
	}
}

func writeStringField(w *multipart.Writer, key, value string) {
	if value != "" {
		_ = w.WriteField(key, value)
	}
}

func writeIntField(w *multipart.Writer, key string, value *int) {
	if value != nil {
		_ = w.WriteField(key, strconv.Itoa(*value))
	}
}

func filenameFromDisposition(disposition string) string {
	for part := range strings.SplitSeq(disposition, ";") {
		part = strings.TrimSpace(part)
		if strings.HasPrefix(strings.ToLower(part), "filename=") {
			return strings.Trim(strings.TrimPrefix(part, "filename="), `"`)
		}
	}
	return ""
}

func downloadBinary(ctx context.Context, p *PaperlessNgx, path string) (*Download, error) {
	req, err := p.http.NewRequest(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	resp, err := p.http.Do(req)
	if err != nil {
		return nil, err
	}
	return &Download{
		Body:          resp.Body,
		ContentType:   resp.Header.Get("Content-Type"),
		ContentLength: resp.ContentLength,
		FileName:      filenameFromDisposition(resp.Header.Get("Content-Disposition")),
	}, nil
}

// ==================== Query Parameter Structs ====================

type PageableParams struct {
	Page     int
	PageSize int
}

type ListCorrespondentsParams struct {
	FullPerms       *bool
	ID              *int
	IDIn            []int
	NameIContains   string
	NameIEndsWith   string
	NameIExact      string
	NameIStartsWith string
	Ordering        string
	Page            int
	PageSize        int
}

type ListCustomFieldsParams struct {
	ID              *int
	IDIn            []int
	NameIContains   string
	NameIEndsWith   string
	NameIExact      string
	NameIStartsWith string
	Ordering        string
	Page            int
	PageSize        int
}

type ListDocumentTypesParams struct {
	FullPerms       *bool
	ID              *int
	IDIn            []int
	NameIContains   string
	NameIEndsWith   string
	NameIExact      string
	NameIStartsWith string
	Ordering        string
	Page            int
	PageSize        int
}

type ListTagsParams struct {
	FullPerms       *bool
	ID              *int
	IDIn            []int
	NameIContains   string
	NameIEndsWith   string
	NameIExact      string
	NameIStartsWith string
	IsRoot          *bool
	Ordering        string
	Page            int
	PageSize        int
}

type ListStoragePathsParams struct {
	FullPerms       *bool
	ID              *int
	IDIn            []int
	NameIContains   string
	NameIEndsWith   string
	NameIExact      string
	NameIStartsWith string
	PathContains    string
	PathIExact      string
	PathIStartsWith string
	Ordering        string
	Page            int
	PageSize        int
}

type ListShareLinksParams struct {
	CreatedAfter           string
	CreatedBefore          string
	CreatedOrUpdatedAfter  string
	CreatedOrUpdatedBefore string
	DocumentID             *int
	ExpirationAfter        string
	ExpirationBefore       string
	ID                     *int
	IDIn                   []int
	Ordering               string
	Page                   int
	PageSize               int
}

type ListUsersParams struct {
	ID                  *int
	IDIn                []int
	Username            string
	UsernameIContains   string
	UsernameIExact      string
	UsernameIStartsWith string
	Ordering            string
	Page                int
	PageSize            int
}

type ListGroupsParams struct {
	ID            *int
	IDIn          []int
	Name          string
	NameIContains string
	NameIExact    string
	Ordering      string
	Page          int
	PageSize      int
}

type ListTasksParams struct {
	Acknowledged *bool
	Ordering     string
	Status       string
	TaskID       string
	TaskName     string
	Type         string
}

type ListProcessedMailParams struct {
	Ordering string
	Page     int
	PageSize int
	Rule     *int
	Status   string
}

// ==================== Query Builder ====================

func buildQuery(params any) url.Values {
	q := url.Values{}
	switch p := params.(type) {
	case PageableParams:
		addInt(q, "page", p.Page)
		addInt(q, "page_size", p.PageSize)
	case ListCorrespondentsParams:
		addBool(q, "full_perms", p.FullPerms)
		addIntPtr(q, "id", p.ID)
		addIntSlice(q, "id__in", p.IDIn)
		addString(q, "name__icontains", p.NameIContains)
		addString(q, "name__iendswith", p.NameIEndsWith)
		addString(q, "name__iexact", p.NameIExact)
		addString(q, "name__istartswith", p.NameIStartsWith)
		addString(q, "ordering", p.Ordering)
		addInt(q, "page", p.Page)
		addInt(q, "page_size", p.PageSize)
	case ListCustomFieldsParams:
		addIntPtr(q, "id", p.ID)
		addIntSlice(q, "id__in", p.IDIn)
		addString(q, "name__icontains", p.NameIContains)
		addString(q, "name__iendswith", p.NameIEndsWith)
		addString(q, "name__iexact", p.NameIExact)
		addString(q, "name__istartswith", p.NameIStartsWith)
		addString(q, "ordering", p.Ordering)
		addInt(q, "page", p.Page)
		addInt(q, "page_size", p.PageSize)
	case ListDocumentTypesParams:
		addBool(q, "full_perms", p.FullPerms)
		addIntPtr(q, "id", p.ID)
		addIntSlice(q, "id__in", p.IDIn)
		addString(q, "name__icontains", p.NameIContains)
		addString(q, "name__iendswith", p.NameIEndsWith)
		addString(q, "name__iexact", p.NameIExact)
		addString(q, "name__istartswith", p.NameIStartsWith)
		addString(q, "ordering", p.Ordering)
		addInt(q, "page", p.Page)
		addInt(q, "page_size", p.PageSize)
	case ListTagsParams:
		addBool(q, "full_perms", p.FullPerms)
		addIntPtr(q, "id", p.ID)
		addIntSlice(q, "id__in", p.IDIn)
		addString(q, "name__icontains", p.NameIContains)
		addString(q, "name__iendswith", p.NameIEndsWith)
		addString(q, "name__iexact", p.NameIExact)
		addString(q, "name__istartswith", p.NameIStartsWith)
		addBool(q, "is_root", p.IsRoot)
		addString(q, "ordering", p.Ordering)
		addInt(q, "page", p.Page)
		addInt(q, "page_size", p.PageSize)
	case ListStoragePathsParams:
		addBool(q, "full_perms", p.FullPerms)
		addIntPtr(q, "id", p.ID)
		addIntSlice(q, "id__in", p.IDIn)
		addString(q, "name__icontains", p.NameIContains)
		addString(q, "name__iendswith", p.NameIEndsWith)
		addString(q, "name__iexact", p.NameIExact)
		addString(q, "name__istartswith", p.NameIStartsWith)
		addString(q, "path__contains", p.PathContains)
		addString(q, "path__iexact", p.PathIExact)
		addString(q, "path__istartswith", p.PathIStartsWith)
		addString(q, "ordering", p.Ordering)
		addInt(q, "page", p.Page)
		addInt(q, "page_size", p.PageSize)
	case ListShareLinksParams:
		addString(q, "created__after", p.CreatedAfter)
		addString(q, "created__before", p.CreatedBefore)
		addString(q, "created_or_updated__after", p.CreatedOrUpdatedAfter)
		addString(q, "created_or_updated__before", p.CreatedOrUpdatedBefore)
		addIntPtr(q, "document__id", p.DocumentID)
		addString(q, "expiration__after", p.ExpirationAfter)
		addString(q, "expiration__before", p.ExpirationBefore)
		addIntPtr(q, "id", p.ID)
		addIntSlice(q, "id__in", p.IDIn)
		addString(q, "ordering", p.Ordering)
		addInt(q, "page", p.Page)
		addInt(q, "page_size", p.PageSize)
	case ListUsersParams:
		addIntPtr(q, "id", p.ID)
		addIntSlice(q, "id__in", p.IDIn)
		addString(q, "username", p.Username)
		addString(q, "username__icontains", p.UsernameIContains)
		addString(q, "username__iexact", p.UsernameIExact)
		addString(q, "username__istartswith", p.UsernameIStartsWith)
		addString(q, "ordering", p.Ordering)
		addInt(q, "page", p.Page)
		addInt(q, "page_size", p.PageSize)
	case ListGroupsParams:
		addIntPtr(q, "id", p.ID)
		addIntSlice(q, "id__in", p.IDIn)
		addString(q, "name", p.Name)
		addString(q, "name__icontains", p.NameIContains)
		addString(q, "name__iexact", p.NameIExact)
		addString(q, "ordering", p.Ordering)
		addInt(q, "page", p.Page)
		addInt(q, "page_size", p.PageSize)
	case ListTasksParams:
		addBool(q, "acknowledged", p.Acknowledged)
		addString(q, "ordering", p.Ordering)
		addString(q, "status", p.Status)
		addString(q, "task_id", p.TaskID)
		addString(q, "task_name", p.TaskName)
		addString(q, "type", p.Type)
	case ListProcessedMailParams:
		addString(q, "ordering", p.Ordering)
		addInt(q, "page", p.Page)
		addInt(q, "page_size", p.PageSize)
		addIntPtr(q, "rule", p.Rule)
		addString(q, "status", p.Status)
	}
	return q
}

// ==================== CORRESPONDENTS ====================

func (p *PaperlessNgx) ListCorrespondents(ctx context.Context, params ListCorrespondentsParams) (*PaginatedResponse[Correspondent], error) {
	return client.Get[PaginatedResponse[Correspondent]](p.http, "/api/correspondents/").Query(buildQuery(params)).Do(ctx)
}

func (p *PaperlessNgx) CreateCorrespondent(ctx context.Context, req *CorrespondentRequest) (*Correspondent, error) {
	return client.Post[Correspondent](p.http, "/api/correspondents/", req).Do(ctx)
}

func (p *PaperlessNgx) GetCorrespondent(ctx context.Context, id int) (*Correspondent, error) {
	return client.Get[Correspondent](p.http, fmt.Sprintf("/api/correspondents/%d/", id)).Do(ctx)
}

func (p *PaperlessNgx) UpdateCorrespondent(ctx context.Context, id int, req *CorrespondentRequest) (*Correspondent, error) {
	return client.Put[Correspondent](p.http, fmt.Sprintf("/api/correspondents/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) PatchCorrespondent(ctx context.Context, id int, req *PatchedCorrespondentRequest) (*Correspondent, error) {
	return client.Patch[Correspondent](p.http, fmt.Sprintf("/api/correspondents/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) DeleteCorrespondent(ctx context.Context, id int) error {
	_, err := client.Delete[struct{}](p.http, fmt.Sprintf("/api/correspondents/%d/", id)).Do(ctx)
	return err
}

// ==================== CUSTOM FIELDS ====================

func (p *PaperlessNgx) ListCustomFields(ctx context.Context, params ListCustomFieldsParams) (*PaginatedResponse[CustomField], error) {
	return client.Get[PaginatedResponse[CustomField]](p.http, "/api/custom_fields/").Query(buildQuery(params)).Do(ctx)
}

func (p *PaperlessNgx) CreateCustomField(ctx context.Context, req *CustomFieldRequest) (*CustomField, error) {
	return client.Post[CustomField](p.http, "/api/custom_fields/", req).Do(ctx)
}

func (p *PaperlessNgx) GetCustomField(ctx context.Context, id int) (*CustomField, error) {
	return client.Get[CustomField](p.http, fmt.Sprintf("/api/custom_fields/%d/", id)).Do(ctx)
}

func (p *PaperlessNgx) UpdateCustomField(ctx context.Context, id int, req *CustomFieldRequest) (*CustomField, error) {
	return client.Put[CustomField](p.http, fmt.Sprintf("/api/custom_fields/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) PatchCustomField(ctx context.Context, id int, req *PatchedCustomFieldRequest) (*CustomField, error) {
	return client.Patch[CustomField](p.http, fmt.Sprintf("/api/custom_fields/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) DeleteCustomField(ctx context.Context, id int) error {
	_, err := client.Delete[struct{}](p.http, fmt.Sprintf("/api/custom_fields/%d/", id)).Do(ctx)
	return err
}

// ==================== DOCUMENT TYPES ====================

func (p *PaperlessNgx) ListDocumentTypes(ctx context.Context, params ListDocumentTypesParams) (*PaginatedResponse[DocumentType], error) {
	return client.Get[PaginatedResponse[DocumentType]](p.http, "/api/document_types/").Query(buildQuery(params)).Do(ctx)
}

func (p *PaperlessNgx) CreateDocumentType(ctx context.Context, req *DocumentTypeRequest) (*DocumentType, error) {
	return client.Post[DocumentType](p.http, "/api/document_types/", req).Do(ctx)
}

func (p *PaperlessNgx) GetDocumentType(ctx context.Context, id int) (*DocumentType, error) {
	return client.Get[DocumentType](p.http, fmt.Sprintf("/api/document_types/%d/", id)).Do(ctx)
}

func (p *PaperlessNgx) UpdateDocumentType(ctx context.Context, id int, req *DocumentTypeRequest) (*DocumentType, error) {
	return client.Put[DocumentType](p.http, fmt.Sprintf("/api/document_types/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) PatchDocumentType(ctx context.Context, id int, req *PatchedDocumentTypeRequest) (*DocumentType, error) {
	return client.Patch[DocumentType](p.http, fmt.Sprintf("/api/document_types/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) DeleteDocumentType(ctx context.Context, id int) error {
	_, err := client.Delete[struct{}](p.http, fmt.Sprintf("/api/document_types/%d/", id)).Do(ctx)
	return err
}

// ==================== TAGS ====================

func (p *PaperlessNgx) ListTags(ctx context.Context, params ListTagsParams) (*PaginatedResponse[Tag], error) {
	return client.Get[PaginatedResponse[Tag]](p.http, "/api/tags/").Query(buildQuery(params)).Do(ctx)
}

func (p *PaperlessNgx) CreateTag(ctx context.Context, req *TagRequest) (*Tag, error) {
	return client.Post[Tag](p.http, "/api/tags/", req).Do(ctx)
}

func (p *PaperlessNgx) GetTag(ctx context.Context, id int) (*Tag, error) {
	return client.Get[Tag](p.http, fmt.Sprintf("/api/tags/%d/", id)).Do(ctx)
}

func (p *PaperlessNgx) UpdateTag(ctx context.Context, id int, req *TagRequest) (*Tag, error) {
	return client.Put[Tag](p.http, fmt.Sprintf("/api/tags/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) PatchTag(ctx context.Context, id int, req *PatchedTagRequest) (*Tag, error) {
	return client.Patch[Tag](p.http, fmt.Sprintf("/api/tags/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) DeleteTag(ctx context.Context, id int) error {
	_, err := client.Delete[struct{}](p.http, fmt.Sprintf("/api/tags/%d/", id)).Do(ctx)
	return err
}

// ==================== STORAGE PATHS ====================

func (p *PaperlessNgx) ListStoragePaths(ctx context.Context, params ListStoragePathsParams) (*PaginatedResponse[StoragePath], error) {
	return client.Get[PaginatedResponse[StoragePath]](p.http, "/api/storage_paths/").Query(buildQuery(params)).Do(ctx)
}

func (p *PaperlessNgx) CreateStoragePath(ctx context.Context, req *StoragePathRequest) (*StoragePath, error) {
	return client.Post[StoragePath](p.http, "/api/storage_paths/", req).Do(ctx)
}

func (p *PaperlessNgx) GetStoragePath(ctx context.Context, id int) (*StoragePath, error) {
	return client.Get[StoragePath](p.http, fmt.Sprintf("/api/storage_paths/%d/", id)).Do(ctx)
}

func (p *PaperlessNgx) UpdateStoragePath(ctx context.Context, id int, req *StoragePathRequest) (*StoragePath, error) {
	return client.Put[StoragePath](p.http, fmt.Sprintf("/api/storage_paths/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) PatchStoragePath(ctx context.Context, id int, req *PatchedStoragePathRequest) (*StoragePath, error) {
	return client.Patch[StoragePath](p.http, fmt.Sprintf("/api/storage_paths/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) DeleteStoragePath(ctx context.Context, id int) error {
	_, err := client.Delete[struct{}](p.http, fmt.Sprintf("/api/storage_paths/%d/", id)).Do(ctx)
	return err
}

// ==================== MAIL ACCOUNTS ====================

func (p *PaperlessNgx) ListMailAccounts(ctx context.Context, params PageableParams) (*PaginatedResponse[MailAccount], error) {
	return client.Get[PaginatedResponse[MailAccount]](p.http, "/api/mail_accounts/").Query(buildQuery(params)).Do(ctx)
}

func (p *PaperlessNgx) CreateMailAccount(ctx context.Context, req *MailAccountRequest) (*MailAccount, error) {
	return client.Post[MailAccount](p.http, "/api/mail_accounts/", req).Do(ctx)
}

func (p *PaperlessNgx) GetMailAccount(ctx context.Context, id int) (*MailAccount, error) {
	return client.Get[MailAccount](p.http, fmt.Sprintf("/api/mail_accounts/%d/", id)).Do(ctx)
}

func (p *PaperlessNgx) UpdateMailAccount(ctx context.Context, id int, req *MailAccountRequest) (*MailAccount, error) {
	return client.Put[MailAccount](p.http, fmt.Sprintf("/api/mail_accounts/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) PatchMailAccount(ctx context.Context, id int, req *PatchedMailAccountRequest) (*MailAccount, error) {
	return client.Patch[MailAccount](p.http, fmt.Sprintf("/api/mail_accounts/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) DeleteMailAccount(ctx context.Context, id int) error {
	_, err := client.Delete[struct{}](p.http, fmt.Sprintf("/api/mail_accounts/%d/", id)).Do(ctx)
	return err
}

func (p *PaperlessNgx) ProcessMailAccount(ctx context.Context, id int, req *MailAccountRequest) (*MailAccountProcessResponse, error) {
	return client.Post[MailAccountProcessResponse](p.http, fmt.Sprintf("/api/mail_accounts/%d/process/", id), req).Do(ctx)
}

func (p *PaperlessNgx) TestMailAccount(ctx context.Context, req *MailAccountRequest) (*MailAccountTestResponse, error) {
	return client.Post[MailAccountTestResponse](p.http, "/api/mail_accounts/test/", req).Do(ctx)
}

// ==================== MAIL RULES ====================

func (p *PaperlessNgx) ListMailRules(ctx context.Context, params PageableParams) (*PaginatedResponse[MailRule], error) {
	return client.Get[PaginatedResponse[MailRule]](p.http, "/api/mail_rules/").Query(buildQuery(params)).Do(ctx)
}

func (p *PaperlessNgx) CreateMailRule(ctx context.Context, req *MailRuleRequest) (*MailRule, error) {
	return client.Post[MailRule](p.http, "/api/mail_rules/", req).Do(ctx)
}

func (p *PaperlessNgx) GetMailRule(ctx context.Context, id int) (*MailRule, error) {
	return client.Get[MailRule](p.http, fmt.Sprintf("/api/mail_rules/%d/", id)).Do(ctx)
}

func (p *PaperlessNgx) UpdateMailRule(ctx context.Context, id int, req *MailRuleRequest) (*MailRule, error) {
	return client.Put[MailRule](p.http, fmt.Sprintf("/api/mail_rules/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) PatchMailRule(ctx context.Context, id int, req *PatchedMailRuleRequest) (*MailRule, error) {
	return client.Patch[MailRule](p.http, fmt.Sprintf("/api/mail_rules/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) DeleteMailRule(ctx context.Context, id int) error {
	_, err := client.Delete[struct{}](p.http, fmt.Sprintf("/api/mail_rules/%d/", id)).Do(ctx)
	return err
}

// ==================== SAVED VIEWS ====================

func (p *PaperlessNgx) ListSavedViews(ctx context.Context, params PageableParams) (*PaginatedResponse[SavedView], error) {
	return client.Get[PaginatedResponse[SavedView]](p.http, "/api/saved_views/").Query(buildQuery(params)).Do(ctx)
}

func (p *PaperlessNgx) CreateSavedView(ctx context.Context, req *SavedViewRequest) (*SavedView, error) {
	return client.Post[SavedView](p.http, "/api/saved_views/", req).Do(ctx)
}

func (p *PaperlessNgx) GetSavedView(ctx context.Context, id int) (*SavedView, error) {
	return client.Get[SavedView](p.http, fmt.Sprintf("/api/saved_views/%d/", id)).Do(ctx)
}

func (p *PaperlessNgx) UpdateSavedView(ctx context.Context, id int, req *SavedViewRequest) (*SavedView, error) {
	return client.Put[SavedView](p.http, fmt.Sprintf("/api/saved_views/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) PatchSavedView(ctx context.Context, id int, req *PatchedSavedViewRequest) (*SavedView, error) {
	return client.Patch[SavedView](p.http, fmt.Sprintf("/api/saved_views/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) DeleteSavedView(ctx context.Context, id int) error {
	_, err := client.Delete[struct{}](p.http, fmt.Sprintf("/api/saved_views/%d/", id)).Do(ctx)
	return err
}

// ==================== SHARE LINKS ====================

func (p *PaperlessNgx) ListShareLinks(ctx context.Context, params ListShareLinksParams) (*PaginatedResponse[ShareLink], error) {
	return client.Get[PaginatedResponse[ShareLink]](p.http, "/api/share_links/").Query(buildQuery(params)).Do(ctx)
}

func (p *PaperlessNgx) CreateShareLink(ctx context.Context, req *ShareLinkRequest) (*ShareLink, error) {
	return client.Post[ShareLink](p.http, "/api/share_links/", req).Do(ctx)
}

func (p *PaperlessNgx) GetShareLink(ctx context.Context, id int) (*ShareLink, error) {
	return client.Get[ShareLink](p.http, fmt.Sprintf("/api/share_links/%d/", id)).Do(ctx)
}

func (p *PaperlessNgx) DeleteShareLink(ctx context.Context, id int) error {
	_, err := client.Delete[struct{}](p.http, fmt.Sprintf("/api/share_links/%d/", id)).Do(ctx)
	return err
}

// ==================== USERS ====================

func (p *PaperlessNgx) ListUsers(ctx context.Context, params ListUsersParams) (*PaginatedResponse[User], error) {
	return client.Get[PaginatedResponse[User]](p.http, "/api/users/").Query(buildQuery(params)).Do(ctx)
}

func (p *PaperlessNgx) CreateUser(ctx context.Context, req *UserRequest) (*User, error) {
	return client.Post[User](p.http, "/api/users/", req).Do(ctx)
}

func (p *PaperlessNgx) GetUser(ctx context.Context, id int) (*User, error) {
	return client.Get[User](p.http, fmt.Sprintf("/api/users/%d/", id)).Do(ctx)
}

func (p *PaperlessNgx) UpdateUser(ctx context.Context, id int, req *UserRequest) (*User, error) {
	return client.Put[User](p.http, fmt.Sprintf("/api/users/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) PatchUser(ctx context.Context, id int, req *PatchedUserRequest) (*User, error) {
	return client.Patch[User](p.http, fmt.Sprintf("/api/users/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) DeleteUser(ctx context.Context, id int) error {
	_, err := client.Delete[struct{}](p.http, fmt.Sprintf("/api/users/%d/", id)).Do(ctx)
	return err
}

func (p *PaperlessNgx) DeactivateUserTOTP(ctx context.Context, id int) (bool, error) {
	_, err := client.Post[struct{}](p.http, fmt.Sprintf("/api/users/%d/deactivate_totp/", id), nil).Do(ctx)
	return err == nil, err
}

// ==================== GROUPS ====================

func (p *PaperlessNgx) ListGroups(ctx context.Context, params ListGroupsParams) (*PaginatedResponse[Group], error) {
	return client.Get[PaginatedResponse[Group]](p.http, "/api/groups/").Query(buildQuery(params)).Do(ctx)
}

func (p *PaperlessNgx) CreateGroup(ctx context.Context, req *GroupRequest) (*Group, error) {
	return client.Post[Group](p.http, "/api/groups/", req).Do(ctx)
}

func (p *PaperlessNgx) GetGroup(ctx context.Context, id int) (*Group, error) {
	return client.Get[Group](p.http, fmt.Sprintf("/api/groups/%d/", id)).Do(ctx)
}

func (p *PaperlessNgx) UpdateGroup(ctx context.Context, id int, req *GroupRequest) (*Group, error) {
	return client.Put[Group](p.http, fmt.Sprintf("/api/groups/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) PatchGroup(ctx context.Context, id int, req *PatchedGroupRequest) (*Group, error) {
	return client.Patch[Group](p.http, fmt.Sprintf("/api/groups/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) DeleteGroup(ctx context.Context, id int) error {
	_, err := client.Delete[struct{}](p.http, fmt.Sprintf("/api/groups/%d/", id)).Do(ctx)
	return err
}

// ==================== WORKFLOWS ====================

func (p *PaperlessNgx) ListWorkflows(ctx context.Context, params PageableParams) (*PaginatedResponse[Workflow], error) {
	return client.Get[PaginatedResponse[Workflow]](p.http, "/api/workflows/").Query(buildQuery(params)).Do(ctx)
}

func (p *PaperlessNgx) CreateWorkflow(ctx context.Context, req *WorkflowRequest) (*Workflow, error) {
	return client.Post[Workflow](p.http, "/api/workflows/", req).Do(ctx)
}

func (p *PaperlessNgx) GetWorkflow(ctx context.Context, id int) (*Workflow, error) {
	return client.Get[Workflow](p.http, fmt.Sprintf("/api/workflows/%d/", id)).Do(ctx)
}

func (p *PaperlessNgx) UpdateWorkflow(ctx context.Context, id int, req *WorkflowRequest) (*Workflow, error) {
	return client.Put[Workflow](p.http, fmt.Sprintf("/api/workflows/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) PatchWorkflow(ctx context.Context, id int, req *PatchedWorkflowRequest) (*Workflow, error) {
	return client.Patch[Workflow](p.http, fmt.Sprintf("/api/workflows/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) DeleteWorkflow(ctx context.Context, id int) error {
	_, err := client.Delete[struct{}](p.http, fmt.Sprintf("/api/workflows/%d/", id)).Do(ctx)
	return err
}

// ==================== WORKFLOW ACTIONS ====================

func (p *PaperlessNgx) ListWorkflowActions(ctx context.Context, params PageableParams) (*PaginatedResponse[WorkflowAction], error) {
	return client.Get[PaginatedResponse[WorkflowAction]](p.http, "/api/workflow_actions/").Query(buildQuery(params)).Do(ctx)
}

func (p *PaperlessNgx) CreateWorkflowAction(ctx context.Context, req *WorkflowActionRequest) (*WorkflowAction, error) {
	return client.Post[WorkflowAction](p.http, "/api/workflow_actions/", req).Do(ctx)
}

func (p *PaperlessNgx) GetWorkflowAction(ctx context.Context, id int) (*WorkflowAction, error) {
	return client.Get[WorkflowAction](p.http, fmt.Sprintf("/api/workflow_actions/%d/", id)).Do(ctx)
}

func (p *PaperlessNgx) UpdateWorkflowAction(ctx context.Context, id int, req *WorkflowActionRequest) (*WorkflowAction, error) {
	return client.Put[WorkflowAction](p.http, fmt.Sprintf("/api/workflow_actions/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) PatchWorkflowAction(ctx context.Context, id int, req *PatchedWorkflowActionRequest) (*WorkflowAction, error) {
	return client.Patch[WorkflowAction](p.http, fmt.Sprintf("/api/workflow_actions/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) DeleteWorkflowAction(ctx context.Context, id int) error {
	_, err := client.Delete[struct{}](p.http, fmt.Sprintf("/api/workflow_actions/%d/", id)).Do(ctx)
	return err
}

// ==================== WORKFLOW TRIGGERS ====================

func (p *PaperlessNgx) ListWorkflowTriggers(ctx context.Context, params PageableParams) (*PaginatedResponse[WorkflowTrigger], error) {
	return client.Get[PaginatedResponse[WorkflowTrigger]](p.http, "/api/workflow_triggers/").Query(buildQuery(params)).Do(ctx)
}

func (p *PaperlessNgx) CreateWorkflowTrigger(ctx context.Context, req *WorkflowTriggerRequest) (*WorkflowTrigger, error) {
	return client.Post[WorkflowTrigger](p.http, "/api/workflow_triggers/", req).Do(ctx)
}

func (p *PaperlessNgx) GetWorkflowTrigger(ctx context.Context, id int) (*WorkflowTrigger, error) {
	return client.Get[WorkflowTrigger](p.http, fmt.Sprintf("/api/workflow_triggers/%d/", id)).Do(ctx)
}

func (p *PaperlessNgx) UpdateWorkflowTrigger(ctx context.Context, id int, req *WorkflowTriggerRequest) (*WorkflowTrigger, error) {
	return client.Put[WorkflowTrigger](p.http, fmt.Sprintf("/api/workflow_triggers/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) PatchWorkflowTrigger(ctx context.Context, id int, req *PatchedWorkflowTriggerRequest) (*WorkflowTrigger, error) {
	return client.Patch[WorkflowTrigger](p.http, fmt.Sprintf("/api/workflow_triggers/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) DeleteWorkflowTrigger(ctx context.Context, id int) error {
	_, err := client.Delete[struct{}](p.http, fmt.Sprintf("/api/workflow_triggers/%d/", id)).Do(ctx)
	return err
}

// ==================== TASKS ====================

func (p *PaperlessNgx) ListTasks(ctx context.Context, params ListTasksParams) ([]TasksView, error) {
	result, err := client.Get[[]TasksView](p.http, "/api/tasks/").Query(buildQuery(params)).Do(ctx)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return *result, nil
}

func (p *PaperlessNgx) GetTask(ctx context.Context, id int) (*TasksView, error) {
	return client.Get[TasksView](p.http, fmt.Sprintf("/api/tasks/%d/", id)).Do(ctx)
}

func (p *PaperlessNgx) AcknowledgeTasks(ctx context.Context, taskIDs []int) (*AcknowledgeTasks, error) {
	return client.Post[AcknowledgeTasks](p.http, "/api/tasks/acknowledge/", map[string][]int{"tasks": taskIDs}).Do(ctx)
}

func (p *PaperlessNgx) RunTask(ctx context.Context, req *TasksViewRequest) (*TasksView, error) {
	return client.Post[TasksView](p.http, "/api/tasks/run/", req).Do(ctx)
}

// ==================== CONFIG ====================

func (p *PaperlessNgx) ListConfig(ctx context.Context) ([]ApplicationConfiguration, error) {
	result, err := client.Get[[]ApplicationConfiguration](p.http, "/api/config/").Do(ctx)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return *result, nil
}

func (p *PaperlessNgx) GetConfig(ctx context.Context, id int) (*ApplicationConfiguration, error) {
	return client.Get[ApplicationConfiguration](p.http, fmt.Sprintf("/api/config/%d/", id)).Do(ctx)
}

func (p *PaperlessNgx) UpdateConfig(ctx context.Context, id int, req *ApplicationConfigurationRequest) (*ApplicationConfiguration, error) {
	return client.Put[ApplicationConfiguration](p.http, fmt.Sprintf("/api/config/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) PatchConfig(ctx context.Context, id int, req *PatchedApplicationConfigurationRequest) (*ApplicationConfiguration, error) {
	return client.Patch[ApplicationConfiguration](p.http, fmt.Sprintf("/api/config/%d/", id), req).Do(ctx)
}

func (p *PaperlessNgx) DeleteConfig(ctx context.Context, id int) error {
	_, err := client.Delete[struct{}](p.http, fmt.Sprintf("/api/config/%d/", id)).Do(ctx)
	return err
}

// ==================== PROFILE ====================

func (p *PaperlessNgx) GetProfile(ctx context.Context) (*Profile, error) {
	return client.Get[Profile](p.http, "/api/profile/").Do(ctx)
}

func (p *PaperlessNgx) UpdateProfile(ctx context.Context, req *PatchedProfileRequest) (*Profile, error) {
	return client.Patch[Profile](p.http, "/api/profile/", req).Do(ctx)
}

func (p *PaperlessNgx) GenerateAuthToken(ctx context.Context) (string, error) {
	result, err := client.Post[map[string]any](p.http, "/api/profile/generate_auth_token/", nil).Do(ctx)
	if err != nil {
		return "", err
	}
	if result == nil {
		return "", nil
	}
	token, _ := (*result)["token"].(string)
	return token, nil
}

func (p *PaperlessNgx) GetSocialAccountProviders(ctx context.Context) (map[string]any, error) {
	result, err := client.Get[map[string]any](p.http, "/api/profile/social_account_providers/").Do(ctx)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return *result, nil
}

func (p *PaperlessNgx) DisconnectSocialAccount(ctx context.Context, id int) (int, error) {
	req, err := p.http.NewRequest(ctx, http.MethodPost, fmt.Sprintf("/api/profile/social_accounts/%d/disconnect/", id), nil)
	if err != nil {
		return 0, err
	}
	resp, err := p.http.Do(req)
	if err != nil {
		return 0, err
	}
	resp.Body.Close()
	return resp.StatusCode, nil
}

func (p *PaperlessNgx) GetTOTPSecret(ctx context.Context) (map[string]any, error) {
	result, err := client.Get[map[string]any](p.http, "/api/profile/totp_secret/").Do(ctx)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return *result, nil
}

func (p *PaperlessNgx) ActivateTOTP(ctx context.Context, secret, code string) (map[string]any, error) {
	result, err := client.Post[map[string]any](p.http, "/api/profile/totp/", map[string]string{
		"secret": secret,
		"code":   code,
	}).Do(ctx)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return *result, nil
}

func (p *PaperlessNgx) DeactivateTOTP(ctx context.Context) (bool, error) {
	_, err := client.Post[struct{}](p.http, "/api/profile/deactivate_totp/", nil).Do(ctx)
	return err == nil, err
}

// ==================== SEARCH ====================

func (p *PaperlessNgx) Search(ctx context.Context, query string, dbOnly bool) (*SearchResult, error) {
	q := url.Values{}
	addString(q, "query", query)
	if dbOnly {
		q.Set("db_only", "true")
	}
	return client.Get[SearchResult](p.http, "/api/search/").Query(q).Do(ctx)
}

func (p *PaperlessNgx) SearchAutocomplete(ctx context.Context, term string, limit int) ([]string, error) {
	q := url.Values{}
	addString(q, "term", term)
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	result, err := client.Get[[]string](p.http, "/api/search/autocomplete/").Query(q).Do(ctx)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return *result, nil
}

// ==================== LOGS ====================

func (p *PaperlessNgx) ListLogs(ctx context.Context) ([]string, error) {
	result, err := client.Get[[]string](p.http, "/api/logs/").Do(ctx)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return *result, nil
}

func (p *PaperlessNgx) GetLog(ctx context.Context, id string, limit int) ([]string, error) {
	q := url.Values{}
	if limit > 0 {
		q.Set("limit", strconv.Itoa(limit))
	}
	result, err := client.Get[[]string](p.http, fmt.Sprintf("/api/logs/%s/", id)).Query(q).Do(ctx)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return *result, nil
}

// ==================== DOCUMENTS (Additional) ====================

func (p *PaperlessNgx) GetDocumentMetadata(ctx context.Context, id int) (*Metadata, error) {
	return client.Get[Metadata](p.http, fmt.Sprintf("/api/documents/%d/metadata/", id)).Do(ctx)
}

func (p *PaperlessNgx) GetDocumentPreview(ctx context.Context, id int) (*Download, error) {
	return downloadBinary(ctx, p, fmt.Sprintf("/api/documents/%d/preview/", id))
}

func (p *PaperlessNgx) GetDocumentThumbnail(ctx context.Context, id int) (*Download, error) {
	return downloadBinary(ctx, p, fmt.Sprintf("/api/documents/%d/thumbnail/", id))
}

func (p *PaperlessNgx) GetDocumentHistory(ctx context.Context, id int, params PageableParams) (*PaginatedResponse[LogEntry], error) {
	return client.Get[PaginatedResponse[LogEntry]](p.http, fmt.Sprintf("/api/documents/%d/history/", id)).Query(buildQuery(params)).Do(ctx)
}

func (p *PaperlessNgx) GetDocumentSuggestions(ctx context.Context, id int) (*Suggestions, error) {
	return client.Get[Suggestions](p.http, fmt.Sprintf("/api/documents/%d/suggestions/", id)).Do(ctx)
}

func (p *PaperlessNgx) GetDocumentNotes(ctx context.Context, id int) ([]Notes, error) {
	result, err := client.Get[[]Notes](p.http, fmt.Sprintf("/api/documents/%d/notes/", id)).Do(ctx)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return *result, nil
}

func (p *PaperlessNgx) CreateDocumentNote(ctx context.Context, id int, req *NoteCreateRequestRequest) ([]Notes, error) {
	result, err := client.Post[[]Notes](p.http, fmt.Sprintf("/api/documents/%d/notes/", id), req).Do(ctx)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return *result, nil
}

func (p *PaperlessNgx) DeleteDocumentNote(ctx context.Context, docID, noteID int) ([]Notes, error) {
	result, err := client.Delete[[]Notes](p.http, fmt.Sprintf("/api/documents/%d/notes/%d/", docID, noteID)).Do(ctx)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return *result, nil
}

func (p *PaperlessNgx) GetDocumentShareLinks(ctx context.Context, id string) ([]ShareLinkBasic, error) {
	result, err := client.Get[[]ShareLinkBasic](p.http, fmt.Sprintf("/api/documents/%s/share_links/", id)).Do(ctx)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return *result, nil
}

func (p *PaperlessNgx) GetNextASN(ctx context.Context) (int, error) {
	result, err := client.Get[map[string]any](p.http, "/api/documents/next_asn/").Do(ctx)
	if err != nil {
		return 0, err
	}
	if result == nil {
		return 0, nil
	}
	asn, _ := (*result)["next_asn"].(float64)
	return int(asn), nil
}

func (p *PaperlessNgx) GetSelectionData(ctx context.Context, req *DocumentListRequest) (*SelectionData, error) {
	return client.Post[SelectionData](p.http, "/api/documents/selection_data/", req).Do(ctx)
}

func (p *PaperlessNgx) BulkDownload(ctx context.Context, reqData *BulkDownloadRequest) (*Download, error) {
	body := new(bytes.Buffer)
	if err := json.NewEncoder(body).Encode(reqData); err != nil {
		return nil, fmt.Errorf("failed to encode request body: %w", err)
	}
	httpReq, err := p.http.NewRequest(ctx, http.MethodPost, "/api/documents/bulk_download/", body)
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")
	resp, err := p.http.Do(httpReq)
	if err != nil {
		return nil, err
	}
	return &Download{
		Body:          resp.Body,
		ContentType:   resp.Header.Get("Content-Type"),
		ContentLength: resp.ContentLength,
		FileName:      filenameFromDisposition(resp.Header.Get("Content-Disposition")),
	}, nil
}

func (p *PaperlessNgx) BulkEdit(ctx context.Context, req *BulkEditRequest) (*BulkEditDocumentsResult, error) {
	return client.Post[BulkEditDocumentsResult](p.http, "/api/documents/bulk_edit/", req).Do(ctx)
}

func (p *PaperlessNgx) EmailDocuments(ctx context.Context, req *EmailRequest) (*EmailDocumentsResponse, error) {
	return client.Post[EmailDocumentsResponse](p.http, "/api/documents/email/", req).Do(ctx)
}

func (p *PaperlessNgx) EmailDocument(ctx context.Context, id int, req *EmailDocumentRequestRequest) (*EmailDocumentResponse, error) {
	return client.Post[EmailDocumentResponse](p.http, fmt.Sprintf("/api/documents/%d/email/", id), req).Do(ctx)
}

// ==================== BULK EDIT OBJECTS ====================

func (p *PaperlessNgx) BulkEditObjects(ctx context.Context, req *BulkEditObjectsRequest) (*BulkEditResult, error) {
	return client.Post[BulkEditResult](p.http, "/api/bulk_edit_objects/", req).Do(ctx)
}

// ==================== STATUS / STATS ====================

func (p *PaperlessNgx) GetSystemStatus(ctx context.Context) (*SystemStatus, error) {
	return client.Get[SystemStatus](p.http, "/api/status/").Do(ctx)
}

func (p *PaperlessNgx) GetStatistics(ctx context.Context) (map[string]any, error) {
	result, err := client.Get[map[string]any](p.http, "/api/statistics/").Do(ctx)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return *result, nil
}

func (p *PaperlessNgx) GetRemoteVersion(ctx context.Context) (map[string]any, error) {
	result, err := client.Get[map[string]any](p.http, "/api/remote_version/").Do(ctx)
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return *result, nil
}

// ==================== UI SETTINGS ====================

func (p *PaperlessNgx) GetUISettings(ctx context.Context) (*UiSettingsView, error) {
	return client.Get[UiSettingsView](p.http, "/api/ui_settings/").Do(ctx)
}

func (p *PaperlessNgx) SaveUISettings(ctx context.Context, req *UiSettingsViewRequest) (*UiSettingsView, error) {
	return client.Put[UiSettingsView](p.http, "/api/ui_settings/", req).Do(ctx)
}

// ==================== TRASH ====================

func (p *PaperlessNgx) ListTrash(ctx context.Context, params PageableParams) error {
	_, err := client.Get[struct{}](p.http, "/api/trash/").Query(buildQuery(params)).Do(ctx)
	return err
}

func (p *PaperlessNgx) TrashAction(ctx context.Context, req *TrashRequest) error {
	_, err := client.Post[struct{}](p.http, "/api/trash/", req).Do(ctx)
	return err
}

// ==================== TOKEN ====================

func (p *PaperlessNgx) CreateToken(ctx context.Context, req *PaperlessAuthTokenRequest) (*PaperlessAuthToken, error) {
	return client.Post[PaperlessAuthToken](p.http, "/api/token/", req).Do(ctx)
}

// ==================== MAIL PROCESSED ====================

func (p *PaperlessNgx) ListProcessedMail(ctx context.Context, params ListProcessedMailParams) (*PaginatedResponse[ProcessedMail], error) {
	return client.Get[PaginatedResponse[ProcessedMail]](p.http, "/api/processed_mail/").Query(buildQuery(params)).Do(ctx)
}

func (p *PaperlessNgx) GetProcessedMail(ctx context.Context, id int) (*ProcessedMail, error) {
	return client.Get[ProcessedMail](p.http, fmt.Sprintf("/api/processed_mail/%d/", id)).Do(ctx)
}

func (p *PaperlessNgx) BulkDeleteProcessedMail(ctx context.Context, req *ProcessedMailRequest) (*ProcessedMail, error) {
	return client.Post[ProcessedMail](p.http, "/api/processed_mail/bulk_delete/", req).Do(ctx)
}
