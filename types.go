package paperlessngxgo

// String enum types
type DataTypeEnum string

const (
	DataTypeString       DataTypeEnum = "string"
	DataTypeURL          DataTypeEnum = "url"
	DataTypeDate         DataTypeEnum = "date"
	DataTypeBoolean      DataTypeEnum = "boolean"
	DataTypeInteger      DataTypeEnum = "integer"
	DataTypeFloat        DataTypeEnum = "float"
	DataTypeMonetary     DataTypeEnum = "monetary"
	DataTypeDocumentlink DataTypeEnum = "documentlink"
	DataTypeSelect       DataTypeEnum = "select"
	DataTypeLongtext     DataTypeEnum = "longtext"
)

type DisplayModeEnum string

const (
	DisplayModeTable      DisplayModeEnum = "table"
	DisplayModeSmallCards DisplayModeEnum = "smallCards"
	DisplayModeLargeCards DisplayModeEnum = "largeCards"
)

type ContentEnum string

const (
	ContentArchive   ContentEnum = "archive"
	ContentOriginals ContentEnum = "originals"
	ContentBoth      ContentEnum = "both"
)

type CompressionEnum string

const (
	CompressionNone     CompressionEnum = "none"
	CompressionDeflated CompressionEnum = "deflated"
	CompressionBzip2    CompressionEnum = "bzip2"
	CompressionLzma     CompressionEnum = "lzma"
)

type FileVersionEnum string

const (
	FileVersionArchive  FileVersionEnum = "archive"
	FileVersionOriginal FileVersionEnum = "original"
)

type MethodEnum string

const (
	MethodSetCorrespondent   MethodEnum = "set_correspondent"
	MethodSetDocumentType    MethodEnum = "set_document_type"
	MethodSetStoragePath     MethodEnum = "set_storage_path"
	MethodAddTag             MethodEnum = "add_tag"
	MethodRemoveTag          MethodEnum = "remove_tag"
	MethodModifyTags         MethodEnum = "modify_tags"
	MethodModifyCustomFields MethodEnum = "modify_custom_fields"
	MethodDelete             MethodEnum = "delete"
	MethodReprocess          MethodEnum = "reprocess"
	MethodSetPermissions     MethodEnum = "set_permissions"
	MethodRotate             MethodEnum = "rotate"
	MethodMerge              MethodEnum = "merge"
	MethodSplit              MethodEnum = "split"
	MethodDeletePages        MethodEnum = "delete_pages"
	MethodEditPdf            MethodEnum = "edit_pdf"
)

type ObjectTypeEnum string

const (
	ObjectTypeTags           ObjectTypeEnum = "tags"
	ObjectTypeCorrespondents ObjectTypeEnum = "correspondents"
	ObjectTypeDocumentTypes  ObjectTypeEnum = "document_types"
	ObjectTypeStoragePaths   ObjectTypeEnum = "storage_paths"
)

type OperationEnum string

const (
	OperationSetPermissions OperationEnum = "set_permissions"
	OperationDelete         OperationEnum = "delete"
)

type OutputTypeEnum string

const (
	OutputTypePdf   OutputTypeEnum = "pdf"
	OutputTypePdfa  OutputTypeEnum = "pdfa"
	OutputTypePdfa1 OutputTypeEnum = "pdfa-1"
	OutputTypePdfa2 OutputTypeEnum = "pdfa-2"
	OutputTypePdfa3 OutputTypeEnum = "pdfa-3"
)

type ModeEnum string

const (
	ModeSkip         ModeEnum = "skip"
	ModeRedo         ModeEnum = "redo"
	ModeForce        ModeEnum = "force"
	ModeSkipNoarchive ModeEnum = "skip_noarchive"
)

type SkipArchiveFileEnum string

const (
	SkipArchiveFileNever     SkipArchiveFileEnum = "never"
	SkipArchiveFileWithText  SkipArchiveFileEnum = "with_text"
	SkipArchiveFileAlways    SkipArchiveFileEnum = "always"
)

type ColorConversionStrategyEnum string

const (
	ColorConversionLeaveColorUnchanged ColorConversionStrategyEnum = "LeaveColorUnchanged"
	ColorConversionRGB                 ColorConversionStrategyEnum = "RGB"
	ColorConversionUseDeviceIndependent ColorConversionStrategyEnum = "UseDeviceIndependentColor"
	ColorConversionGray                ColorConversionStrategyEnum = "Gray"
	ColorConversionCMYK                ColorConversionStrategyEnum = "CMYK"
)

type UnpaperCleanEnum string

const (
	UnpaperCleanClean      UnpaperCleanEnum = "clean"
	UnpaperCleanCleanFinal UnpaperCleanEnum = "clean-final"
	UnpaperCleanNone       UnpaperCleanEnum = "none"
)

type StatusEnum string

const (
	StatusFailure  StatusEnum = "FAILURE"
	StatusPending  StatusEnum = "PENDING"
	StatusReceived StatusEnum = "RECEIVED"
	StatusRetry    StatusEnum = "RETRY"
	StatusRevoked  StatusEnum = "REVOKED"
	StatusStarted  StatusEnum = "STARTED"
	StatusSuccess  StatusEnum = "SUCCESS"
)

type TaskNameEnum string

const (
	TaskNameConsumeFile     TaskNameEnum = "consume_file"
	TaskNameTrainClassifier TaskNameEnum = "train_classifier"
	TaskNameCheckSanity     TaskNameEnum = "check_sanity"
	TaskNameIndexOptimize   TaskNameEnum = "index_optimize"
)

type TasksViewTypeEnum string

const (
	TasksViewTypeAutoTask     TasksViewTypeEnum = "auto_task"
	TasksViewTypeScheduledTask TasksViewTypeEnum = "scheduled_task"
	TasksViewTypeManualTask   TasksViewTypeEnum = "manual_task"
)

type TrashActionEnum string

const (
	TrashActionRestore TrashActionEnum = "restore"
	TrashActionEmpty   TrashActionEnum = "empty"
)

type ScheduleDateFieldEnum string

const (
	ScheduleDateAdded       ScheduleDateFieldEnum = "added"
	ScheduleDateCreated     ScheduleDateFieldEnum = "created"
	ScheduleDateModified    ScheduleDateFieldEnum = "modified"
	ScheduleDateCustomField ScheduleDateFieldEnum = "custom_field"
)

// Integer enum types
type WorkflowActionTypeEnum int

const (
	WorkflowActionTypeAssignment WorkflowActionTypeEnum = 1
	WorkflowActionTypeRemoval    WorkflowActionTypeEnum = 2
	WorkflowActionTypeEmail      WorkflowActionTypeEnum = 3
	WorkflowActionTypeWebhook    WorkflowActionTypeEnum = 4
)

type WorkflowTriggerTypeEnum int

const (
	WorkflowTriggerTypeConsumptionStarted WorkflowTriggerTypeEnum = 1
	WorkflowTriggerTypeDocumentAdded      WorkflowTriggerTypeEnum = 2
	WorkflowTriggerTypeDocumentUpdated    WorkflowTriggerTypeEnum = 3
	WorkflowTriggerTypeScheduled          WorkflowTriggerTypeEnum = 4
)

type WorkflowTriggerMatchingAlgorithmEnum int

const (
	WorkflowTriggerMatchNone    WorkflowTriggerMatchingAlgorithmEnum = 0
	WorkflowTriggerMatchAnyWord WorkflowTriggerMatchingAlgorithmEnum = 1
	WorkflowTriggerMatchAllWords WorkflowTriggerMatchingAlgorithmEnum = 2
	WorkflowTriggerMatchExact   WorkflowTriggerMatchingAlgorithmEnum = 3
	WorkflowTriggerMatchRegex   WorkflowTriggerMatchingAlgorithmEnum = 4
	WorkflowTriggerMatchFuzzy   WorkflowTriggerMatchingAlgorithmEnum = 5
)

type SourcesEnum int

const (
	SourceConsumeFolder SourcesEnum = 1
	SourceApiUpload     SourcesEnum = 2
	SourceMailFetch     SourcesEnum = 3
	SourceWebUI         SourcesEnum = 4
)

type MatchingAlgorithm int

const (
	MatchNone      MatchingAlgorithm = 0
	MatchAnyWord   MatchingAlgorithm = 1
	MatchAllWords  MatchingAlgorithm = 2
	MatchExact     MatchingAlgorithm = 3
	MatchRegex     MatchingAlgorithm = 4
	MatchFuzzyWord MatchingAlgorithm = 5
	MatchAutomatic MatchingAlgorithm = 6
)

type AccountTypeEnum int

const (
	AccountTypeIMAP         AccountTypeEnum = 1
	AccountTypeGmailOAuth   AccountTypeEnum = 2
	AccountTypeOutlookOAuth AccountTypeEnum = 3
)

type ImapSecurityEnum int

const (
	ImapSecurityNone     ImapSecurityEnum = 1
	ImapSecuritySSL      ImapSecurityEnum = 2
	ImapSecuritySTARTTLS ImapSecurityEnum = 3
)

type MailRuleActionEnum int

const (
	MailRuleActionDelete        MailRuleActionEnum = 1
	MailRuleActionMoveToFolder  MailRuleActionEnum = 2
	MailRuleActionMarkRead      MailRuleActionEnum = 3
	MailRuleActionFlag          MailRuleActionEnum = 4
	MailRuleActionTag           MailRuleActionEnum = 5
)

type AssignTitleFromEnum int

const (
	AssignTitleFromSubject    AssignTitleFromEnum = 1
	AssignTitleFromAttachment AssignTitleFromEnum = 2
	AssignTitleFromNone       AssignTitleFromEnum = 3
)

type AssignCorrespondentFromEnum int

const (
	AssignCorrespondentFromNone     AssignCorrespondentFromEnum = 1
	AssignCorrespondentFromAddress  AssignCorrespondentFromEnum = 2
	AssignCorrespondentFromName     AssignCorrespondentFromEnum = 3
	AssignCorrespondentFromSelected AssignCorrespondentFromEnum = 4
)

type AttachmentTypeEnum int

const (
	AttachmentTypeAttachmentsOnly AttachmentTypeEnum = 1
	AttachmentTypeAllFiles        AttachmentTypeEnum = 2
)

type ConsumptionScopeEnum int

const (
	ConsumptionScopeAttachmentsOnly        ConsumptionScopeEnum = 1
	ConsumptionScopeFullMailEml            ConsumptionScopeEnum = 2
	ConsumptionScopeFullMailWithAttachments ConsumptionScopeEnum = 3
)

type PdfLayoutEnum int

const (
	PdfLayoutSystemDefault PdfLayoutEnum = 0
	PdfLayoutTextThenHTML  PdfLayoutEnum = 1
	PdfLayoutHTMLThenText  PdfLayoutEnum = 2
	PdfLayoutHTMLOnly      PdfLayoutEnum = 3
	PdfLayoutTextOnly      PdfLayoutEnum = 4
)

type RuleTypeEnum int

const (
	RuleTypeTitleContains               RuleTypeEnum = 0
	RuleTypeContentContains             RuleTypeEnum = 1
	RuleTypeASNIs                       RuleTypeEnum = 2
	RuleTypeCorrespondentIs             RuleTypeEnum = 3
	RuleTypeDocumentTypeIs              RuleTypeEnum = 4
	RuleTypeIsInInbox                   RuleTypeEnum = 5
	RuleTypeHasTag                      RuleTypeEnum = 6
	RuleTypeHasAnyTag                   RuleTypeEnum = 7
	RuleTypeCreatedBefore               RuleTypeEnum = 8
	RuleTypeCreatedAfter                RuleTypeEnum = 9
	RuleTypeCreatedYearIs               RuleTypeEnum = 10
	RuleTypeCreatedMonthIs              RuleTypeEnum = 11
	RuleTypeCreatedDayIs                RuleTypeEnum = 12
	RuleTypeAddedBefore                 RuleTypeEnum = 13
	RuleTypeAddedAfter                  RuleTypeEnum = 14
	RuleTypeModifiedBefore              RuleTypeEnum = 15
	RuleTypeModifiedAfter               RuleTypeEnum = 16
	RuleTypeDoesNotHaveTag              RuleTypeEnum = 17
	RuleTypeDoesNotHaveASN              RuleTypeEnum = 18
	RuleTypeTitleOrContentContains      RuleTypeEnum = 19
	RuleTypeFulltextQuery               RuleTypeEnum = 20
	RuleTypeMoreLikeThis                RuleTypeEnum = 21
	RuleTypeHasTagsIn                   RuleTypeEnum = 22
	RuleTypeASNGreaterThan              RuleTypeEnum = 23
	RuleTypeASNLessThan                 RuleTypeEnum = 24
	RuleTypeStoragePathIs               RuleTypeEnum = 25
	RuleTypeHasCorrespondentIn          RuleTypeEnum = 26
	RuleTypeDoesNotHaveCorrespondentIn  RuleTypeEnum = 27
	RuleTypeHasDocumentTypeIn           RuleTypeEnum = 28
	RuleTypeDoesNotHaveDocumentTypeIn   RuleTypeEnum = 29
	RuleTypeHasStoragePathIn            RuleTypeEnum = 30
	RuleTypeDoesNotHaveStoragePathIn    RuleTypeEnum = 31
	RuleTypeOwnerIs                     RuleTypeEnum = 32
	RuleTypeHasOwnerIn                  RuleTypeEnum = 33
	RuleTypeDoesNotHaveOwner            RuleTypeEnum = 34
	RuleTypeDoesNotHaveOwnerIn          RuleTypeEnum = 35
	RuleTypeHasCustomFieldValue         RuleTypeEnum = 36
	RuleTypeIsSharedByMe                RuleTypeEnum = 37
	RuleTypeHasCustomFields             RuleTypeEnum = 38
	RuleTypeHasCustomFieldIn            RuleTypeEnum = 39
	RuleTypeDoesNotHaveCustomFieldIn    RuleTypeEnum = 40
	RuleTypeDoesNotHaveCustomField      RuleTypeEnum = 41
	RuleTypeCustomFieldsQuery           RuleTypeEnum = 42
	RuleTypeCreatedTo                   RuleTypeEnum = 43
	RuleTypeCreatedFrom                 RuleTypeEnum = 44
	RuleTypeAddedTo                     RuleTypeEnum = 45
	RuleTypeAddedFrom                   RuleTypeEnum = 46
	RuleTypeMimeTypeIs                  RuleTypeEnum = 47
)

// Response/Resource types
type Actor struct {
	ID       int    `json:"id"`
	Username string `json:"username"`
}

type BasicUser struct {
	ID        int    `json:"id"`
	Username  string `json:"username"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
}

type SocialAccount struct {
	ID       int    `json:"id"`
	Provider string `json:"provider"`
	Name     string `json:"name"`
}

type Profile struct {
	Email            string         `json:"email"`
	Password         string         `json:"password"`
	FirstName        string         `json:"first_name"`
	LastName         string         `json:"last_name"`
	AuthToken        string         `json:"auth_token"`
	SocialAccounts   []SocialAccount `json:"social_accounts"`
	HasUsablePassword bool          `json:"has_usable_password"`
	IsMFAEnabled     bool           `json:"is_mfa_enabled"`
}

type Notes struct {
	ID      int       `json:"id"`
	Note    string    `json:"note"`
	Created string    `json:"created"`
	User    BasicUser `json:"user"`
}

type Correspondent struct {
	ID                 int              `json:"id"`
	Slug               string           `json:"slug"`
	Name               string           `json:"name"`
	Match              string           `json:"match"`
	MatchingAlgorithm  MatchingAlgorithm `json:"matching_algorithm"`
	IsInsensitive      bool             `json:"is_insensitive"`
	DocumentCount      int              `json:"document_count"`
	LastCorrespondence string           `json:"last_correspondence"`
	Owner              *int             `json:"owner"`
	Permissions        any              `json:"permissions"`
	UserCanChange      bool             `json:"user_can_change"`
}

type DocumentType struct {
	ID                int              `json:"id"`
	Slug              string           `json:"slug"`
	Name              string           `json:"name"`
	Match             string           `json:"match"`
	MatchingAlgorithm MatchingAlgorithm `json:"matching_algorithm"`
	IsInsensitive     bool             `json:"is_insensitive"`
	DocumentCount     int              `json:"document_count"`
	Owner             *int             `json:"owner"`
	Permissions       any              `json:"permissions"`
	UserCanChange     bool             `json:"user_can_change"`
}

type Tag struct {
	ID                int              `json:"id"`
	Slug              string           `json:"slug"`
	Name              string           `json:"name"`
	Color             string           `json:"color"`
	TextColor         string           `json:"text_color"`
	Match             string           `json:"match"`
	MatchingAlgorithm MatchingAlgorithm `json:"matching_algorithm"`
	IsInsensitive     bool             `json:"is_insensitive"`
	IsInboxTag        bool             `json:"is_inbox_tag"`
	DocumentCount     int              `json:"document_count"`
	Owner             *int             `json:"owner"`
	UserCanChange     bool             `json:"user_can_change"`
	Parent            *int             `json:"parent"`
	Children          []int            `json:"children"`
}

type CustomField struct {
	ID            int          `json:"id"`
	Name          string       `json:"name"`
	DataType      DataTypeEnum `json:"data_type"`
	ExtraData     any          `json:"extra_data"`
	DocumentCount int          `json:"document_count"`
}

type CustomFieldInstance struct {
	Value any `json:"value"`
	Field int `json:"field"`
}

type StoragePath struct {
	ID                int              `json:"id"`
	Slug              string           `json:"slug"`
	Name              string           `json:"name"`
	Path              string           `json:"path"`
	Match             string           `json:"match"`
	MatchingAlgorithm MatchingAlgorithm `json:"matching_algorithm"`
	IsInsensitive     bool             `json:"is_insensitive"`
	DocumentCount     int              `json:"document_count"`
	Owner             *int             `json:"owner"`
	UserCanChange     bool             `json:"user_can_change"`
}

type SavedView struct {
	ID              int                   `json:"id"`
	Name            string                `json:"name"`
	ShowOnDashboard bool                  `json:"show_on_dashboard"`
	ShowInSidebar   bool                  `json:"show_in_sidebar"`
	SortField       *string               `json:"sort_field"`
	SortReverse     bool                  `json:"sort_reverse"`
	FilterRules     []SavedViewFilterRule `json:"filter_rules"`
	PageSize        *int                  `json:"page_size"`
	DisplayMode     *string               `json:"display_mode"`
	DisplayFields   any                   `json:"display_fields"`
	Owner           *int                  `json:"owner"`
	UserCanChange   bool                  `json:"user_can_change"`
}

type SavedViewFilterRule struct {
	RuleType RuleTypeEnum `json:"rule_type"`
	Value    *string      `json:"value"`
}

type ShareLink struct {
	ID          int            `json:"id"`
	Created     string         `json:"created"`
	Expiration  *string        `json:"expiration"`
	Slug        string         `json:"slug"`
	Document    int            `json:"document"`
	FileVersion FileVersionEnum `json:"file_version"`
}

type MailAccount struct {
	ID            int              `json:"id"`
	Name          string           `json:"name"`
	ImapServer    string           `json:"imap_server"`
	ImapPort      *int             `json:"imap_port"`
	ImapSecurity  ImapSecurityEnum `json:"imap_security"`
	Username      string           `json:"username"`
	Password      string           `json:"password"`
	CharacterSet  string           `json:"character_set"`
	IsToken       bool             `json:"is_token"`
	Owner         *int             `json:"owner"`
	UserCanChange bool             `json:"user_can_change"`
	AccountType   AccountTypeEnum  `json:"account_type"`
	Expiration    *string          `json:"expiration"`
}

type MailRule struct {
	ID                              int                       `json:"id"`
	Name                            string                    `json:"name"`
	Account                         int                       `json:"account"`
	Enabled                         bool                      `json:"enabled"`
	Folder                          string                    `json:"folder"`
	FilterFrom                      *string                   `json:"filter_from"`
	FilterTo                        *string                   `json:"filter_to"`
	FilterSubject                   *string                   `json:"filter_subject"`
	FilterBody                      *string                   `json:"filter_body"`
	FilterAttachmentFilenameInclude *string                   `json:"filter_attachment_filename_include"`
	FilterAttachmentFilenameExclude *string                   `json:"filter_attachment_filename_exclude"`
	MaximumAge                      int                       `json:"maximum_age"`
	Action                          MailRuleActionEnum        `json:"action"`
	ActionParameter                 *string                   `json:"action_parameter"`
	AssignTitleFrom                 AssignTitleFromEnum       `json:"assign_title_from"`
	AssignTags                      []int                     `json:"assign_tags"`
	AssignCorrespondentFrom         AssignCorrespondentFromEnum `json:"assign_correspondent_from"`
	AssignCorrespondent             *int                      `json:"assign_correspondent"`
	AssignDocumentType              *int                      `json:"assign_document_type"`
	AssignOwnerFromRule             bool                      `json:"assign_owner_from_rule"`
	Order                           int                       `json:"order"`
	AttachmentType                  AttachmentTypeEnum        `json:"attachment_type"`
	ConsumptionScope                ConsumptionScopeEnum      `json:"consumption_scope"`
	PdfLayout                       PdfLayoutEnum             `json:"pdf_layout"`
	Owner                           *int                      `json:"owner"`
	UserCanChange                   bool                      `json:"user_can_change"`
}

type User struct {
	ID                   int      `json:"id"`
	Username             string   `json:"username"`
	Email                string   `json:"email"`
	Password             string   `json:"password"`
	FirstName            string   `json:"first_name"`
	LastName             string   `json:"last_name"`
	DateJoined           string   `json:"date_joined"`
	IsStaff              bool     `json:"is_staff"`
	IsActive             bool     `json:"is_active"`
	IsSuperuser          bool     `json:"is_superuser"`
	Groups               []int    `json:"groups"`
	UserPermissions      []string `json:"user_permissions"`
	InheritedPermissions []string `json:"inherited_permissions"`
	IsMFAEnabled         bool     `json:"is_mfa_enabled"`
}

type Group struct {
	ID          int      `json:"id"`
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
}

type Workflow struct {
	ID       int               `json:"id"`
	Name     string            `json:"name"`
	Order    int               `json:"order"`
	Enabled  bool              `json:"enabled"`
	Triggers []WorkflowTrigger `json:"triggers"`
	Actions  []WorkflowAction  `json:"actions"`
}

type WorkflowTrigger struct {
	ID                          *int                             `json:"id"`
	Sources                     []int                            `json:"sources"`
	Type                        WorkflowTriggerTypeEnum          `json:"type"`
	FilterPath                  *string                          `json:"filter_path"`
	FilterFilename              *string                          `json:"filter_filename"`
	FilterMailrule              *int                             `json:"filter_mailrule"`
	MatchingAlgorithm           WorkflowTriggerMatchingAlgorithmEnum `json:"matching_algorithm"`
	Match                       string                           `json:"match"`
	IsInsensitive               bool                             `json:"is_insensitive"`
	FilterHasTags               []int                            `json:"filter_has_tags"`
	FilterHasAllTags            []int                            `json:"filter_has_all_tags"`
	FilterHasNotTags            []int                            `json:"filter_has_not_tags"`
	FilterCustomFieldQuery      *string                          `json:"filter_custom_field_query"`
	FilterHasNotCorrespondents  []int                            `json:"filter_has_not_correspondents"`
	FilterHasNotDocumentTypes   []int                            `json:"filter_has_not_document_types"`
	FilterHasNotStoragePaths    []int                            `json:"filter_has_not_storage_paths"`
	FilterHasCorrespondent      *int                             `json:"filter_has_correspondent"`
	FilterHasDocumentType       *int                             `json:"filter_has_document_type"`
	FilterHasStoragePath        *int                             `json:"filter_has_storage_path"`
	ScheduleOffsetDays          int                              `json:"schedule_offset_days"`
	ScheduleIsRecurring         bool                             `json:"schedule_is_recurring"`
	ScheduleRecurringIntervalDays int                            `json:"schedule_recurring_interval_days"`
	ScheduleDateField           ScheduleDateFieldEnum            `json:"schedule_date_field"`
	ScheduleDateCustomField     *int                             `json:"schedule_date_custom_field"`
}

type WorkflowAction struct {
	ID                       *int                   `json:"id"`
	Type                     WorkflowActionTypeEnum `json:"type"`
	AssignTitle              *string                `json:"assign_title"`
	AssignTags               []int                  `json:"assign_tags"`
	AssignCorrespondent      *int                   `json:"assign_correspondent"`
	AssignDocumentType       *int                   `json:"assign_document_type"`
	AssignStoragePath        *int                   `json:"assign_storage_path"`
	AssignOwner              *int                   `json:"assign_owner"`
	AssignViewUsers          []int                  `json:"assign_view_users"`
	AssignViewGroups         []int                  `json:"assign_view_groups"`
	AssignChangeUsers        []int                  `json:"assign_change_users"`
	AssignChangeGroups       []int                  `json:"assign_change_groups"`
	AssignCustomFields       []int                  `json:"assign_custom_fields"`
	AssignCustomFieldsValues any                    `json:"assign_custom_fields_values"`
	RemoveAllTags            bool                   `json:"remove_all_tags"`
	RemoveTags               []int                  `json:"remove_tags"`
	RemoveAllCorrespondents  bool                   `json:"remove_all_correspondents"`
	RemoveCorrespondents     []int                  `json:"remove_correspondents"`
	RemoveAllDocumentTypes   bool                   `json:"remove_all_document_types"`
	RemoveDocumentTypes      []int                  `json:"remove_document_types"`
	RemoveAllStoragePaths    bool                   `json:"remove_all_storage_paths"`
	RemoveStoragePaths       []int                  `json:"remove_storage_paths"`
	RemoveCustomFields       []int                  `json:"remove_custom_fields"`
	RemoveAllCustomFields    bool                   `json:"remove_all_custom_fields"`
	RemoveAllOwners          bool                   `json:"remove_all_owners"`
	RemoveOwners             []int                  `json:"remove_owners"`
	RemoveAllPermissions     bool                   `json:"remove_all_permissions"`
	RemoveViewUsers          []int                  `json:"remove_view_users"`
	RemoveViewGroups         []int                  `json:"remove_view_groups"`
	RemoveChangeUsers        []int                  `json:"remove_change_users"`
	RemoveChangeGroups       []int                  `json:"remove_change_groups"`
	Email                    *WorkflowActionEmail   `json:"email"`
	Webhook                  *WorkflowActionWebhook `json:"webhook"`
}

type WorkflowActionEmail struct {
	ID              *int    `json:"id"`
	Subject         string  `json:"subject"`
	Body            string  `json:"body"`
	To              string  `json:"to"`
	IncludeDocument bool    `json:"include_document"`
}

type WorkflowActionWebhook struct {
	ID              *int    `json:"id"`
	URL             string  `json:"url"`
	UseParams       bool    `json:"use_params"`
	AsJSON          bool    `json:"as_json"`
	Params          any     `json:"params"`
	Body            *string `json:"body"`
	Headers         any     `json:"headers"`
	IncludeDocument bool    `json:"include_document"`
}

type TasksView struct {
	ID              int              `json:"id"`
	TaskID          string           `json:"task_id"`
	TaskName        *string          `json:"task_name"`
	TaskFileName    *string          `json:"task_file_name"`
	DateCreated     *string          `json:"date_created"`
	DateDone        *string          `json:"date_done"`
	Type            TasksViewTypeEnum `json:"type"`
	Status          StatusEnum       `json:"status"`
	Result          *string          `json:"result"`
	Acknowledged    bool             `json:"acknowledged"`
	RelatedDocument *string          `json:"related_document"`
	Owner           *int             `json:"owner"`
}

type LogEntry struct {
	ID        int       `json:"id"`
	Timestamp string    `json:"timestamp"`
	Action    string    `json:"action"`
	Changes   any       `json:"changes"`
	Actor     Actor     `json:"actor"`
}

type Metadata struct {
	OriginalChecksum     string `json:"original_checksum"`
	OriginalSize         int    `json:"original_size"`
	OriginalMimeType     string `json:"original_mime_type"`
	MediaFilename        string `json:"media_filename"`
	HasArchiveVersion    bool   `json:"has_archive_version"`
	OriginalMetadata     any    `json:"original_metadata"`
	ArchiveChecksum      string `json:"archive_checksum"`
	ArchiveMediaFilename string `json:"archive_media_filename"`
	OriginalFilename     string `json:"original_filename"`
	ArchiveSize          int    `json:"archive_size"`
	ArchiveMetadata      any    `json:"archive_metadata"`
	Lang                 string `json:"lang"`
}

type Suggestions struct {
	Correspondents []int    `json:"correspondents"`
	Tags           []int    `json:"tags"`
	DocumentTypes  []int    `json:"document_types"`
	StoragePaths   []int    `json:"storage_paths"`
	Dates          []string `json:"dates"`
}

type SearchResult struct {
	Total          int             `json:"total"`
	Documents      []Document      `json:"documents"`
	SavedViews     []SavedView     `json:"saved_views"`
	Tags           []Tag           `json:"tags"`
	Correspondents []Correspondent `json:"correspondents"`
	DocumentTypes  []DocumentType  `json:"document_types"`
	StoragePaths   []StoragePath   `json:"storage_paths"`
	Users          []User          `json:"users"`
	Groups         []Group         `json:"groups"`
	MailRules      []MailRule      `json:"mail_rules"`
	MailAccounts   []MailAccount   `json:"mail_accounts"`
	Workflows      []Workflow      `json:"workflows"`
	CustomFields   []CustomField   `json:"custom_fields"`
}

type SelectionData struct {
	SelectedCorrespondents []CorrespondentCounts `json:"selected_correspondents"`
	SelectedTags           []TagCounts           `json:"selected_tags"`
	SelectedDocumentTypes  []DocumentTypeCounts  `json:"selected_document_types"`
	SelectedStoragePaths   []StoragePathCounts   `json:"selected_storage_paths"`
	SelectedCustomFields   []CustomFieldCounts   `json:"selected_custom_fields"`
}

type SystemStatus struct {
	PngxVersion string     `json:"pngx_version"`
	ServerOS    string     `json:"server_os"`
	InstallType string     `json:"install_type"`
	Storage     Storage     `json:"storage"`
	Database    Database    `json:"database"`
	Tasks       Tasks       `json:"tasks"`
	Index       Index       `json:"index"`
	Classifier  Classifier  `json:"classifier"`
	SanityCheck SanityCheck `json:"sanity_check"`
}

type Storage struct {
	Total     int `json:"total"`
	Available int `json:"available"`
}

type Database struct {
	Type            string          `json:"type"`
	URL             string          `json:"url"`
	Status          string          `json:"status"`
	Error           string          `json:"error"`
	MigrationStatus MigrationStatus `json:"migration_status"`
}

type Tasks struct {
	RedisURL     string `json:"redis_url"`
	RedisStatus  string `json:"redis_status"`
	RedisError   string `json:"redis_error"`
	CeleryStatus string `json:"celery_status"`
}

type Index struct {
	Status       string `json:"status"`
	Error        string `json:"error"`
	LastModified string `json:"last_modified"`
}

type Classifier struct {
	Status      string `json:"status"`
	Error       string `json:"error"`
	LastTrained string `json:"last_trained"`
}

type SanityCheck struct {
	Status  string `json:"status"`
	Error   string `json:"error"`
	LastRun string `json:"last_run"`
}

type MigrationStatus struct {
	LatestMigration     string   `json:"latest_migration"`
	UnappliedMigrations []string `json:"unapplied_migrations"`
}

type ApplicationConfiguration struct {
	ID                       int      `json:"id"`
	UserArgs                 any      `json:"user_args"`
	BarcodeTagMapping        any      `json:"barcode_tag_mapping"`
	OutputType               *string  `json:"output_type"`
	Pages                    *int     `json:"pages"`
	Language                 *string  `json:"language"`
	Mode                     *string  `json:"mode"`
	SkipArchiveFile          *string  `json:"skip_archive_file"`
	ImageDPI                 *int     `json:"image_dpi"`
	UnpaperClean             *string  `json:"unpaper_clean"`
	Deskew                   *bool    `json:"deskew"`
	RotatePages              *bool    `json:"rotate_pages"`
	RotatePagesThreshold     *float64 `json:"rotate_pages_threshold"`
	MaxImagePixels           *float64 `json:"max_image_pixels"`
	ColorConversionStrategy  *string  `json:"color_conversion_strategy"`
	AppTitle                 *string  `json:"app_title"`
	AppLogo                  *string  `json:"app_logo"`
	BarcodesEnabled          *bool    `json:"barcodes_enabled"`
	BarcodeEnableTiffSupport *bool    `json:"barcode_enable_tiff_support"`
	BarcodeString            *string  `json:"barcode_string"`
	BarcodeRetainSplitPages  *bool    `json:"barcode_retain_split_pages"`
	BarcodeEnableASN         *bool    `json:"barcode_enable_asn"`
	BarcodeASNPrefix         *string  `json:"barcode_asn_prefix"`
	BarcodeUpscale           *float64 `json:"barcode_upscale"`
	BarcodeDPI               *int     `json:"barcode_dpi"`
	BarcodeMaxPages          *int     `json:"barcode_max_pages"`
	BarcodeEnableTag         *bool    `json:"barcode_enable_tag"`
}

type UiSettingsView struct {
	ID       int  `json:"id"`
	Settings any  `json:"settings"`
}

type ProcessedMail struct {
	ID        int     `json:"id"`
	Owner     *int    `json:"owner"`
	Rule      int     `json:"rule"`
	Folder    string  `json:"folder"`
	UID       string  `json:"uid"`
	Subject   string  `json:"subject"`
	Received  string  `json:"received"`
	Processed string  `json:"processed"`
	Status    string  `json:"status"`
	Error     *string `json:"error"`
}

type EmailDocumentsResponse struct {
	Message string `json:"message"`
}

type EmailDocumentResponse struct {
	Message string `json:"message"`
}

type BulkDownload struct {
	Content          ContentEnum     `json:"content"`
	Compression      CompressionEnum `json:"compression"`
	FollowFormatting bool            `json:"follow_formatting"`
}

type AcknowledgeTasks struct {
	Result int `json:"result"`
}

type BulkEditDocumentsResult struct {
	Result string `json:"result"`
}

type BulkEditResult struct {
	Result string `json:"result"`
}

type MailAccountProcessResponse struct {
	Result string `json:"result"`
}

type MailAccountTestResponse struct {
	Success bool `json:"success"`
}

type PaperlessAuthToken struct {
	Token string `json:"token"`
}

// Count types
type CorrespondentCounts struct {
	ID            int `json:"id"`
	DocumentCount int `json:"document_count"`
}

type TagCounts struct {
	ID            int `json:"id"`
	DocumentCount int `json:"document_count"`
}

type DocumentTypeCounts struct {
	ID            int `json:"id"`
	DocumentCount int `json:"document_count"`
}

type StoragePathCounts struct {
	ID            int `json:"id"`
	DocumentCount int `json:"document_count"`
}

type CustomFieldCounts struct {
	ID            int `json:"id"`
	DocumentCount int `json:"document_count"`
}

// Request types
type CorrespondentRequest struct {
	Name              string           `json:"name"`
	Match             string           `json:"match,omitempty"`
	MatchingAlgorithm MatchingAlgorithm `json:"matching_algorithm,omitempty"`
	IsInsensitive     bool             `json:"is_insensitive,omitempty"`
	Owner             *int             `json:"owner,omitempty"`
	SetPermissions    any              `json:"set_permissions,omitempty"`
}

type PatchedCorrespondentRequest struct {
	Name              *string          `json:"name,omitempty"`
	Match             *string          `json:"match,omitempty"`
	MatchingAlgorithm *MatchingAlgorithm `json:"matching_algorithm,omitempty"`
	IsInsensitive     *bool            `json:"is_insensitive,omitempty"`
	Owner             *int             `json:"owner,omitempty"`
	SetPermissions    any              `json:"set_permissions,omitempty"`
}

type CustomFieldRequest struct {
	Name      string       `json:"name"`
	DataType  DataTypeEnum `json:"data_type"`
	ExtraData any          `json:"extra_data,omitempty"`
}

type PatchedCustomFieldRequest struct {
	Name      *string      `json:"name,omitempty"`
	DataType  *DataTypeEnum `json:"data_type,omitempty"`
	ExtraData any           `json:"extra_data,omitempty"`
}

type DocumentTypeRequest struct {
	Name              string           `json:"name"`
	Match             string           `json:"match,omitempty"`
	MatchingAlgorithm MatchingAlgorithm `json:"matching_algorithm,omitempty"`
	IsInsensitive     bool             `json:"is_insensitive,omitempty"`
	Owner             *int             `json:"owner,omitempty"`
	SetPermissions    any              `json:"set_permissions,omitempty"`
}

type PatchedDocumentTypeRequest struct {
	Name              *string          `json:"name,omitempty"`
	Match             *string          `json:"match,omitempty"`
	MatchingAlgorithm *MatchingAlgorithm `json:"matching_algorithm,omitempty"`
	IsInsensitive     *bool            `json:"is_insensitive,omitempty"`
	Owner             *int             `json:"owner,omitempty"`
	SetPermissions    any              `json:"set_permissions,omitempty"`
}

type TagRequest struct {
	Name              string           `json:"name"`
	Color             string           `json:"color,omitempty"`
	Match             string           `json:"match,omitempty"`
	MatchingAlgorithm MatchingAlgorithm `json:"matching_algorithm,omitempty"`
	IsInsensitive     bool             `json:"is_insensitive,omitempty"`
	IsInboxTag        bool             `json:"is_inbox_tag,omitempty"`
	Owner             *int             `json:"owner,omitempty"`
	SetPermissions    any              `json:"set_permissions,omitempty"`
	Parent            *int             `json:"parent,omitempty"`
}

type PatchedTagRequest struct {
	Name              *string          `json:"name,omitempty"`
	Color             *string          `json:"color,omitempty"`
	Match             *string          `json:"match,omitempty"`
	MatchingAlgorithm *MatchingAlgorithm `json:"matching_algorithm,omitempty"`
	IsInsensitive     *bool            `json:"is_insensitive,omitempty"`
	IsInboxTag        *bool            `json:"is_inbox_tag,omitempty"`
	Owner             *int             `json:"owner,omitempty"`
	SetPermissions    any              `json:"set_permissions,omitempty"`
	Parent            *int             `json:"parent,omitempty"`
}

type StoragePathRequest struct {
	Name              string           `json:"name"`
	Path              string           `json:"path"`
	Match             string           `json:"match,omitempty"`
	MatchingAlgorithm MatchingAlgorithm `json:"matching_algorithm,omitempty"`
	IsInsensitive     bool             `json:"is_insensitive,omitempty"`
	Owner             *int             `json:"owner,omitempty"`
	SetPermissions    any              `json:"set_permissions,omitempty"`
}

type PatchedStoragePathRequest struct {
	Name              *string          `json:"name,omitempty"`
	Path              *string          `json:"path,omitempty"`
	Match             *string          `json:"match,omitempty"`
	MatchingAlgorithm *MatchingAlgorithm `json:"matching_algorithm,omitempty"`
	IsInsensitive     *bool            `json:"is_insensitive,omitempty"`
	Owner             *int             `json:"owner,omitempty"`
	SetPermissions    any              `json:"set_permissions,omitempty"`
}

type MailAccountRequest struct {
	Name           string           `json:"name"`
	ImapServer     string           `json:"imap_server"`
	ImapPort       *int             `json:"imap_port,omitempty"`
	ImapSecurity   ImapSecurityEnum `json:"imap_security,omitempty"`
	Username       string           `json:"username"`
	Password       string           `json:"password"`
	CharacterSet   string           `json:"character_set,omitempty"`
	IsToken        bool             `json:"is_token,omitempty"`
	Owner          *int             `json:"owner,omitempty"`
	SetPermissions any              `json:"set_permissions,omitempty"`
	AccountType    AccountTypeEnum  `json:"account_type,omitempty"`
	Expiration     *string          `json:"expiration,omitempty"`
}

type PatchedMailAccountRequest struct {
	Name           *string          `json:"name,omitempty"`
	ImapServer     *string          `json:"imap_server,omitempty"`
	ImapPort       *int             `json:"imap_port,omitempty"`
	ImapSecurity   *ImapSecurityEnum `json:"imap_security,omitempty"`
	Username       *string          `json:"username,omitempty"`
	Password       *string          `json:"password,omitempty"`
	CharacterSet   *string          `json:"character_set,omitempty"`
	IsToken        *bool            `json:"is_token,omitempty"`
	Owner          *int             `json:"owner,omitempty"`
	SetPermissions any              `json:"set_permissions,omitempty"`
	AccountType    *AccountTypeEnum `json:"account_type,omitempty"`
	Expiration     *string          `json:"expiration,omitempty"`
}

type MailRuleRequest struct {
	Name                              string                     `json:"name"`
	Account                           int                        `json:"account"`
	Enabled                           bool                       `json:"enabled,omitempty"`
	Folder                            string                     `json:"folder,omitempty"`
	FilterFrom                        *string                    `json:"filter_from,omitempty"`
	FilterTo                          *string                    `json:"filter_to,omitempty"`
	FilterSubject                     *string                    `json:"filter_subject,omitempty"`
	FilterBody                        *string                    `json:"filter_body,omitempty"`
	FilterAttachmentFilenameInclude   *string                    `json:"filter_attachment_filename_include,omitempty"`
	FilterAttachmentFilenameExclude   *string                    `json:"filter_attachment_filename_exclude,omitempty"`
	MaximumAge                        int                        `json:"maximum_age,omitempty"`
	Action                            MailRuleActionEnum         `json:"action,omitempty"`
	ActionParameter                   *string                    `json:"action_parameter,omitempty"`
	AssignTitleFrom                   AssignTitleFromEnum        `json:"assign_title_from,omitempty"`
	AssignTags                        []int                      `json:"assign_tags,omitempty"`
	AssignCorrespondentFrom           AssignCorrespondentFromEnum `json:"assign_correspondent_from,omitempty"`
	AssignCorrespondent               *int                       `json:"assign_correspondent,omitempty"`
	AssignDocumentType                *int                       `json:"assign_document_type,omitempty"`
	AssignOwnerFromRule               bool                       `json:"assign_owner_from_rule,omitempty"`
	Order                             int                        `json:"order,omitempty"`
	AttachmentType                    AttachmentTypeEnum         `json:"attachment_type,omitempty"`
	ConsumptionScope                  ConsumptionScopeEnum       `json:"consumption_scope,omitempty"`
	PdfLayout                         PdfLayoutEnum              `json:"pdf_layout,omitempty"`
	Owner                             *int                       `json:"owner,omitempty"`
	SetPermissions                    any                        `json:"set_permissions,omitempty"`
}

type PatchedMailRuleRequest struct {
	Name                              *string                     `json:"name,omitempty"`
	Account                           *int                        `json:"account,omitempty"`
	Enabled                           *bool                       `json:"enabled,omitempty"`
	Folder                            *string                     `json:"folder,omitempty"`
	FilterFrom                        *string                     `json:"filter_from,omitempty"`
	FilterTo                          *string                     `json:"filter_to,omitempty"`
	FilterSubject                     *string                     `json:"filter_subject,omitempty"`
	FilterBody                        *string                     `json:"filter_body,omitempty"`
	FilterAttachmentFilenameInclude   *string                     `json:"filter_attachment_filename_include,omitempty"`
	FilterAttachmentFilenameExclude   *string                     `json:"filter_attachment_filename_exclude,omitempty"`
	MaximumAge                        *int                        `json:"maximum_age,omitempty"`
	Action                            *MailRuleActionEnum         `json:"action,omitempty"`
	ActionParameter                   *string                     `json:"action_parameter,omitempty"`
	AssignTitleFrom                   *AssignTitleFromEnum        `json:"assign_title_from,omitempty"`
	AssignTags                        []int                       `json:"assign_tags,omitempty"`
	AssignCorrespondentFrom           *AssignCorrespondentFromEnum `json:"assign_correspondent_from,omitempty"`
	AssignCorrespondent               *int                        `json:"assign_correspondent,omitempty"`
	AssignDocumentType                *int                        `json:"assign_document_type,omitempty"`
	AssignOwnerFromRule               *bool                       `json:"assign_owner_from_rule,omitempty"`
	Order                             *int                        `json:"order,omitempty"`
	AttachmentType                    *AttachmentTypeEnum         `json:"attachment_type,omitempty"`
	ConsumptionScope                  *ConsumptionScopeEnum        `json:"consumption_scope,omitempty"`
	PdfLayout                         *PdfLayoutEnum              `json:"pdf_layout,omitempty"`
	Owner                             *int                        `json:"owner,omitempty"`
	SetPermissions                    any                         `json:"set_permissions,omitempty"`
}

type SavedViewRequest struct {
	Name            string                      `json:"name"`
	ShowOnDashboard  bool                        `json:"show_on_dashboard,omitempty"`
	ShowInSidebar    bool                        `json:"show_in_sidebar,omitempty"`
	SortField       *string                     `json:"sort_field,omitempty"`
	SortReverse     bool                        `json:"sort_reverse,omitempty"`
	FilterRules     []SavedViewFilterRuleRequest `json:"filter_rules,omitempty"`
	PageSize        *int                        `json:"page_size,omitempty"`
	DisplayMode     *string                      `json:"display_mode,omitempty"`
	DisplayFields   any                         `json:"display_fields,omitempty"`
	Owner           *int                        `json:"owner,omitempty"`
}

type PatchedSavedViewRequest struct {
	Name            *string                     `json:"name,omitempty"`
	ShowOnDashboard  *bool                       `json:"show_on_dashboard,omitempty"`
	ShowInSidebar    *bool                       `json:"show_in_sidebar,omitempty"`
	SortField       *string                     `json:"sort_field,omitempty"`
	SortReverse     *bool                       `json:"sort_reverse,omitempty"`
	FilterRules     []SavedViewFilterRuleRequest `json:"filter_rules,omitempty"`
	PageSize        *int                        `json:"page_size,omitempty"`
	DisplayMode     *string                      `json:"display_mode,omitempty"`
	DisplayFields   any                         `json:"display_fields,omitempty"`
	Owner           *int                        `json:"owner,omitempty"`
}

type SavedViewFilterRuleRequest struct {
	RuleType RuleTypeEnum `json:"rule_type"`
	Value    *string      `json:"value,omitempty"`
}

type ShareLinkRequest struct {
	Expiration  *string        `json:"expiration,omitempty"`
	Document    int            `json:"document"`
	FileVersion FileVersionEnum `json:"file_version,omitempty"`
}

type PostDocumentRequest struct {
	Created             *string `json:"created,omitempty"`
	Title               string  `json:"title,omitempty"`
	Correspondent       *int    `json:"correspondent,omitempty"`
	DocumentType        *int    `json:"document_type,omitempty"`
	StoragePath         *int    `json:"storage_path,omitempty"`
	Tags                []int   `json:"tags,omitempty"`
	ArchiveSerialNumber *int64  `json:"archive_serial_number,omitempty"`
	CustomFields        any     `json:"custom_fields,omitempty"`
	FromWebUI           bool    `json:"from_webui,omitempty"`
}

type BulkEditRequest struct {
	Documents  []int      `json:"documents"`
	Method     MethodEnum `json:"method"`
	Parameters any        `json:"parameters,omitempty"`
}

type BulkDownloadRequest struct {
	Documents        []int            `json:"documents"`
	Content          ContentEnum      `json:"content,omitempty"`
	Compression      CompressionEnum  `json:"compression,omitempty"`
	FollowFormatting bool             `json:"follow_formatting,omitempty"`
}

type BulkEditObjectsRequest struct {
	Objects     []int          `json:"objects"`
	ObjectType  ObjectTypeEnum `json:"object_type"`
	Operation   OperationEnum  `json:"operation"`
	Owner       *int           `json:"owner,omitempty"`
	Permissions any            `json:"permissions,omitempty"`
	Merge       bool           `json:"merge,omitempty"`
}

type EmailRequest struct {
	Documents         []int  `json:"documents"`
	Addresses         string `json:"addresses"`
	Subject           string `json:"subject"`
	Message           string `json:"message"`
	UseArchiveVersion bool   `json:"use_archive_version,omitempty"`
}

type EmailDocumentRequestRequest struct {
	Addresses         string `json:"addresses"`
	Subject           string `json:"subject"`
	Message           string `json:"message"`
	UseArchiveVersion bool   `json:"use_archive_version,omitempty"`
}

type NoteCreateRequestRequest struct {
	Note string `json:"note"`
}

type DocumentListRequest struct {
	Documents []int `json:"documents"`
}

type UserRequest struct {
	Username        string   `json:"username"`
	Email           string   `json:"email,omitempty"`
	Password        string   `json:"password,omitempty"`
	FirstName       string   `json:"first_name,omitempty"`
	LastName        string   `json:"last_name,omitempty"`
	DateJoined      string   `json:"date_joined,omitempty"`
	IsStaff         bool     `json:"is_staff,omitempty"`
	IsActive        bool     `json:"is_active,omitempty"`
	IsSuperuser     bool     `json:"is_superuser,omitempty"`
	Groups          []int    `json:"groups,omitempty"`
	UserPermissions []string `json:"user_permissions,omitempty"`
}

type PatchedUserRequest struct {
	Username        *string  `json:"username,omitempty"`
	Email           *string  `json:"email,omitempty"`
	Password        *string  `json:"password,omitempty"`
	FirstName       *string  `json:"first_name,omitempty"`
	LastName        *string  `json:"last_name,omitempty"`
	DateJoined      *string  `json:"date_joined,omitempty"`
	IsStaff         *bool    `json:"is_staff,omitempty"`
	IsActive        *bool    `json:"is_active,omitempty"`
	IsSuperuser     *bool    `json:"is_superuser,omitempty"`
	Groups          []int    `json:"groups,omitempty"`
	UserPermissions []string `json:"user_permissions,omitempty"`
}

type GroupRequest struct {
	Name        string   `json:"name"`
	Permissions []string `json:"permissions"`
}

type PatchedGroupRequest struct {
	Name        *string  `json:"name,omitempty"`
	Permissions []string `json:"permissions,omitempty"`
}

type WorkflowRequest struct {
	Name     string                  `json:"name"`
	Order    int                     `json:"order,omitempty"`
	Enabled  bool                    `json:"enabled,omitempty"`
	Triggers []WorkflowTriggerRequest `json:"triggers"`
	Actions  []WorkflowActionRequest  `json:"actions"`
}

type PatchedWorkflowRequest struct {
	Name     *string                 `json:"name,omitempty"`
	Order    *int                    `json:"order,omitempty"`
	Enabled  *bool                   `json:"enabled,omitempty"`
	Triggers []WorkflowTriggerRequest `json:"triggers,omitempty"`
	Actions  []WorkflowActionRequest  `json:"actions,omitempty"`
}

type WorkflowTriggerRequest struct {
	ID                          *int                             `json:"id,omitempty"`
	Sources                     []int                            `json:"sources,omitempty"`
	Type                        WorkflowTriggerTypeEnum          `json:"type"`
	FilterPath                  *string                          `json:"filter_path,omitempty"`
	FilterFilename              *string                          `json:"filter_filename,omitempty"`
	FilterMailrule              *int                             `json:"filter_mailrule,omitempty"`
	MatchingAlgorithm           WorkflowTriggerMatchingAlgorithmEnum `json:"matching_algorithm,omitempty"`
	Match                       string                           `json:"match,omitempty"`
	IsInsensitive               bool                             `json:"is_insensitive,omitempty"`
	FilterHasTags               []int                            `json:"filter_has_tags,omitempty"`
	FilterHasAllTags            []int                            `json:"filter_has_all_tags,omitempty"`
	FilterHasNotTags            []int                            `json:"filter_has_not_tags,omitempty"`
	FilterCustomFieldQuery      *string                          `json:"filter_custom_field_query,omitempty"`
	FilterHasNotCorrespondents  []int                            `json:"filter_has_not_correspondents,omitempty"`
	FilterHasNotDocumentTypes   []int                            `json:"filter_has_not_document_types,omitempty"`
	FilterHasNotStoragePaths    []int                            `json:"filter_has_not_storage_paths,omitempty"`
	FilterHasCorrespondent      *int                             `json:"filter_has_correspondent,omitempty"`
	FilterHasDocumentType       *int                             `json:"filter_has_document_type,omitempty"`
	FilterHasStoragePath        *int                             `json:"filter_has_storage_path,omitempty"`
	ScheduleOffsetDays          int                              `json:"schedule_offset_days,omitempty"`
	ScheduleIsRecurring         bool                             `json:"schedule_is_recurring,omitempty"`
	ScheduleRecurringIntervalDays int                            `json:"schedule_recurring_interval_days,omitempty"`
	ScheduleDateField           ScheduleDateFieldEnum            `json:"schedule_date_field,omitempty"`
	ScheduleDateCustomField     *int                             `json:"schedule_date_custom_field,omitempty"`
}

type PatchedWorkflowTriggerRequest struct {
	ID                          *int                              `json:"id,omitempty"`
	Sources                     []int                             `json:"sources,omitempty"`
	Type                        *WorkflowTriggerTypeEnum          `json:"type,omitempty"`
	FilterPath                  *string                           `json:"filter_path,omitempty"`
	FilterFilename              *string                           `json:"filter_filename,omitempty"`
	FilterMailrule              *int                              `json:"filter_mailrule,omitempty"`
	MatchingAlgorithm           *WorkflowTriggerMatchingAlgorithmEnum `json:"matching_algorithm,omitempty"`
	Match                       *string                           `json:"match,omitempty"`
	IsInsensitive               *bool                             `json:"is_insensitive,omitempty"`
	FilterHasTags               []int                             `json:"filter_has_tags,omitempty"`
	FilterHasAllTags            []int                             `json:"filter_has_all_tags,omitempty"`
	FilterHasNotTags            []int                             `json:"filter_has_not_tags,omitempty"`
	FilterCustomFieldQuery      *string                           `json:"filter_custom_field_query,omitempty"`
	FilterHasNotCorrespondents  []int                             `json:"filter_has_not_correspondents,omitempty"`
	FilterHasNotDocumentTypes   []int                             `json:"filter_has_not_document_types,omitempty"`
	FilterHasNotStoragePaths    []int                             `json:"filter_has_not_storage_paths,omitempty"`
	FilterHasCorrespondent      *int                              `json:"filter_has_correspondent,omitempty"`
	FilterHasDocumentType       *int                              `json:"filter_has_document_type,omitempty"`
	FilterHasStoragePath        *int                              `json:"filter_has_storage_path,omitempty"`
	ScheduleOffsetDays          *int                              `json:"schedule_offset_days,omitempty"`
	ScheduleIsRecurring         *bool                             `json:"schedule_is_recurring,omitempty"`
	ScheduleRecurringIntervalDays *int                            `json:"schedule_recurring_interval_days,omitempty"`
	ScheduleDateField           *ScheduleDateFieldEnum            `json:"schedule_date_field,omitempty"`
	ScheduleDateCustomField     *int                              `json:"schedule_date_custom_field,omitempty"`
}

type WorkflowActionRequest struct {
	ID                       *int                         `json:"id,omitempty"`
	Type                     WorkflowActionTypeEnum       `json:"type"`
	AssignTitle              *string                      `json:"assign_title,omitempty"`
	AssignTags               []int                        `json:"assign_tags,omitempty"`
	AssignCorrespondent      *int                         `json:"assign_correspondent,omitempty"`
	AssignDocumentType       *int                         `json:"assign_document_type,omitempty"`
	AssignStoragePath        *int                         `json:"assign_storage_path,omitempty"`
	AssignOwner              *int                         `json:"assign_owner,omitempty"`
	AssignViewUsers          []int                        `json:"assign_view_users,omitempty"`
	AssignViewGroups         []int                        `json:"assign_view_groups,omitempty"`
	AssignChangeUsers        []int                        `json:"assign_change_users,omitempty"`
	AssignChangeGroups       []int                        `json:"assign_change_groups,omitempty"`
	AssignCustomFields       []int                        `json:"assign_custom_fields,omitempty"`
	AssignCustomFieldsValues any                          `json:"assign_custom_fields_values,omitempty"`
	RemoveAllTags            bool                         `json:"remove_all_tags,omitempty"`
	RemoveTags               []int                        `json:"remove_tags,omitempty"`
	RemoveAllCorrespondents  bool                         `json:"remove_all_correspondents,omitempty"`
	RemoveCorrespondents     []int                        `json:"remove_correspondents,omitempty"`
	RemoveAllDocumentTypes   bool                         `json:"remove_all_document_types,omitempty"`
	RemoveDocumentTypes      []int                        `json:"remove_document_types,omitempty"`
	RemoveAllStoragePaths    bool                         `json:"remove_all_storage_paths,omitempty"`
	RemoveStoragePaths       []int                        `json:"remove_storage_paths,omitempty"`
	RemoveCustomFields       []int                        `json:"remove_custom_fields,omitempty"`
	RemoveAllCustomFields    bool                         `json:"remove_all_custom_fields,omitempty"`
	RemoveAllOwners          bool                         `json:"remove_all_owners,omitempty"`
	RemoveOwners             []int                        `json:"remove_owners,omitempty"`
	RemoveAllPermissions     bool                         `json:"remove_all_permissions,omitempty"`
	RemoveViewUsers          []int                        `json:"remove_view_users,omitempty"`
	RemoveViewGroups         []int                        `json:"remove_view_groups,omitempty"`
	RemoveChangeUsers        []int                        `json:"remove_change_users,omitempty"`
	RemoveChangeGroups       []int                        `json:"remove_change_groups,omitempty"`
	Email                    *WorkflowActionEmailRequest   `json:"email,omitempty"`
	Webhook                  *WorkflowActionWebhookRequest `json:"webhook,omitempty"`
}

type PatchedWorkflowActionRequest struct {
	ID                       *int                          `json:"id,omitempty"`
	Type                     *WorkflowActionTypeEnum       `json:"type,omitempty"`
	AssignTitle              *string                       `json:"assign_title,omitempty"`
	AssignTags               []int                         `json:"assign_tags,omitempty"`
	AssignCorrespondent      *int                          `json:"assign_correspondent,omitempty"`
	AssignDocumentType       *int                          `json:"assign_document_type,omitempty"`
	AssignStoragePath        *int                          `json:"assign_storage_path,omitempty"`
	AssignOwner              *int                          `json:"assign_owner,omitempty"`
	AssignViewUsers          []int                         `json:"assign_view_users,omitempty"`
	AssignViewGroups         []int                         `json:"assign_view_groups,omitempty"`
	AssignChangeUsers        []int                         `json:"assign_change_users,omitempty"`
	AssignChangeGroups       []int                         `json:"assign_change_groups,omitempty"`
	AssignCustomFields       []int                         `json:"assign_custom_fields,omitempty"`
	AssignCustomFieldsValues any                           `json:"assign_custom_fields_values,omitempty"`
	RemoveAllTags            *bool                         `json:"remove_all_tags,omitempty"`
	RemoveTags               []int                         `json:"remove_tags,omitempty"`
	RemoveAllCorrespondents  *bool                         `json:"remove_all_correspondents,omitempty"`
	RemoveCorrespondents     []int                         `json:"remove_correspondents,omitempty"`
	RemoveAllDocumentTypes   *bool                         `json:"remove_all_document_types,omitempty"`
	RemoveDocumentTypes      []int                         `json:"remove_document_types,omitempty"`
	RemoveAllStoragePaths    *bool                         `json:"remove_all_storage_paths,omitempty"`
	RemoveStoragePaths       []int                         `json:"remove_storage_paths,omitempty"`
	RemoveCustomFields        []int                        `json:"remove_custom_fields,omitempty"`
	RemoveAllCustomFields     *bool                        `json:"remove_all_custom_fields,omitempty"`
	RemoveAllOwners          *bool                         `json:"remove_all_owners,omitempty"`
	RemoveOwners             []int                         `json:"remove_owners,omitempty"`
	RemoveAllPermissions     *bool                         `json:"remove_all_permissions,omitempty"`
	RemoveViewUsers          []int                         `json:"remove_view_users,omitempty"`
	RemoveViewGroups         []int                         `json:"remove_view_groups,omitempty"`
	RemoveChangeUsers        []int                         `json:"remove_change_users,omitempty"`
	RemoveChangeGroups       []int                         `json:"remove_change_groups,omitempty"`
	Email                    *WorkflowActionEmailRequest   `json:"email,omitempty"`
	Webhook                  *WorkflowActionWebhookRequest `json:"webhook,omitempty"`
}

type WorkflowActionEmailRequest struct {
	ID              *int   `json:"id,omitempty"`
	Subject         string `json:"subject"`
	Body            string `json:"body"`
	To              string `json:"to"`
	IncludeDocument bool   `json:"include_document"`
}

type WorkflowActionWebhookRequest struct {
	ID              *int    `json:"id,omitempty"`
	URL             string  `json:"url"`
	UseParams       bool    `json:"use_params,omitempty"`
	AsJSON          bool    `json:"as_json,omitempty"`
	Params          any     `json:"params,omitempty"`
	Body            *string `json:"body,omitempty"`
	Headers         any     `json:"headers,omitempty"`
	IncludeDocument bool    `json:"include_document,omitempty"`
}

type TasksViewRequest struct {
	TaskID       string           `json:"task_id"`
	TaskName     *string          `json:"task_name,omitempty"`
	TaskFileName *string          `json:"task_file_name,omitempty"`
	DateCreated  *string          `json:"date_created,omitempty"`
	DateDone     *string          `json:"date_done,omitempty"`
	Type         TasksViewTypeEnum `json:"type,omitempty"`
	Status       StatusEnum       `json:"status,omitempty"`
	Result       *string          `json:"result,omitempty"`
	Acknowledged bool             `json:"acknowledged,omitempty"`
	Owner        *int             `json:"owner,omitempty"`
}

type ApplicationConfigurationRequest struct {
	UserArgs                 any      `json:"user_args,omitempty"`
	BarcodeTagMapping        any      `json:"barcode_tag_mapping,omitempty"`
	OutputType               *string  `json:"output_type,omitempty"`
	Pages                    *int     `json:"pages,omitempty"`
	Language                 *string  `json:"language,omitempty"`
	Mode                     *string  `json:"mode,omitempty"`
	SkipArchiveFile          *string  `json:"skip_archive_file,omitempty"`
	ImageDPI                 *int     `json:"image_dpi,omitempty"`
	UnpaperClean             *string  `json:"unpaper_clean,omitempty"`
	Deskew                   *bool    `json:"deskew,omitempty"`
	RotatePages              *bool    `json:"rotate_pages,omitempty"`
	RotatePagesThreshold     *float64 `json:"rotate_pages_threshold,omitempty"`
	MaxImagePixels           *float64 `json:"max_image_pixels,omitempty"`
	ColorConversionStrategy  *string  `json:"color_conversion_strategy,omitempty"`
	AppTitle                 *string  `json:"app_title,omitempty"`
	AppLogo                  *string  `json:"app_logo,omitempty"`
	BarcodesEnabled          *bool    `json:"barcodes_enabled,omitempty"`
	BarcodeEnableTiffSupport *bool    `json:"barcode_enable_tiff_support,omitempty"`
	BarcodeString            *string  `json:"barcode_string,omitempty"`
	BarcodeRetainSplitPages  *bool    `json:"barcode_retain_split_pages,omitempty"`
	BarcodeEnableASN         *bool    `json:"barcode_enable_asn,omitempty"`
	BarcodeASNPrefix         *string  `json:"barcode_asn_prefix,omitempty"`
	BarcodeUpscale           *float64 `json:"barcode_upscale,omitempty"`
	BarcodeDPI               *int     `json:"barcode_dpi,omitempty"`
	BarcodeMaxPages          *int     `json:"barcode_max_pages,omitempty"`
	BarcodeEnableTag         *bool    `json:"barcode_enable_tag,omitempty"`
}

type PatchedApplicationConfigurationRequest struct {
	UserArgs                 any      `json:"user_args,omitempty"`
	BarcodeTagMapping        any      `json:"barcode_tag_mapping,omitempty"`
	OutputType               *string  `json:"output_type,omitempty"`
	Pages                    *int     `json:"pages,omitempty"`
	Language                 *string  `json:"language,omitempty"`
	Mode                     *string  `json:"mode,omitempty"`
	SkipArchiveFile          *string  `json:"skip_archive_file,omitempty"`
	ImageDPI                 *int     `json:"image_dpi,omitempty"`
	UnpaperClean             *string  `json:"unpaper_clean,omitempty"`
	Deskew                   *bool    `json:"deskew,omitempty"`
	RotatePages              *bool    `json:"rotate_pages,omitempty"`
	RotatePagesThreshold     *float64 `json:"rotate_pages_threshold,omitempty"`
	MaxImagePixels           *float64 `json:"max_image_pixels,omitempty"`
	ColorConversionStrategy  *string  `json:"color_conversion_strategy,omitempty"`
	AppTitle                 *string  `json:"app_title,omitempty"`
	AppLogo                  *string  `json:"app_logo,omitempty"`
	BarcodesEnabled          *bool    `json:"barcodes_enabled,omitempty"`
	BarcodeEnableTiffSupport *bool    `json:"barcode_enable_tiff_support,omitempty"`
	BarcodeString            *string  `json:"barcode_string,omitempty"`
	BarcodeRetainSplitPages  *bool    `json:"barcode_retain_split_pages,omitempty"`
	BarcodeEnableASN         *bool    `json:"barcode_enable_asn,omitempty"`
	BarcodeASNPrefix         *string  `json:"barcode_asn_prefix,omitempty"`
	BarcodeUpscale           *float64 `json:"barcode_upscale,omitempty"`
	BarcodeDPI               *int     `json:"barcode_dpi,omitempty"`
	BarcodeMaxPages          *int     `json:"barcode_max_pages,omitempty"`
	BarcodeEnableTag         *bool    `json:"barcode_enable_tag,omitempty"`
}

type PatchedProfileRequest struct {
	Email     *string `json:"email,omitempty"`
	Password  *string `json:"password,omitempty"`
	FirstName *string `json:"first_name,omitempty"`
	LastName  *string `json:"last_name,omitempty"`
}

type UiSettingsViewRequest struct {
	Settings any `json:"settings,omitempty"`
}

type TrashRequest struct {
	Documents []int           `json:"documents"`
	Action    TrashActionEnum `json:"action"`
}

type ProcessedMailRequest struct {
	Owner *int `json:"owner,omitempty"`
}

type PaperlessAuthTokenRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Code     string `json:"code,omitempty"`
}

type DocumentRequest struct {
	Correspondent       *int                      `json:"correspondent"`
	DocumentType        *int                      `json:"document_type"`
	StoragePath         *int                      `json:"storage_path"`
	Title               string                    `json:"title"`
	Content             string                    `json:"content"`
	Tags                []int                     `json:"tags"`
	Created             string                    `json:"created"`
	CreatedDate         string                    `json:"created_date"`
	DeletedAt           *string                   `json:"deleted_at,omitempty"`
	ArchiveSerialNumber *int64                    `json:"archive_serial_number,omitempty"`
	Owner               *int                      `json:"owner,omitempty"`
	SetPermissions      any                       `json:"set_permissions,omitempty"`
	CustomFields        []CustomFieldInstanceRequest `json:"custom_fields,omitempty"`
	RemoveInboxTags     *bool                     `json:"remove_inbox_tags,omitempty"`
}

type PatchedDocumentRequest struct {
	Correspondent       *int                      `json:"correspondent,omitempty"`
	DocumentType        *int                      `json:"document_type,omitempty"`
	StoragePath         *int                      `json:"storage_path,omitempty"`
	Title               *string                   `json:"title,omitempty"`
	Content             *string                   `json:"content,omitempty"`
	Tags                []int                     `json:"tags,omitempty"`
	Created             *string                   `json:"created,omitempty"`
	CreatedDate         *string                   `json:"created_date,omitempty"`
	DeletedAt           *string                   `json:"deleted_at,omitempty"`
	ArchiveSerialNumber *int64                    `json:"archive_serial_number,omitempty"`
	Owner               *int                      `json:"owner,omitempty"`
	SetPermissions      any                       `json:"set_permissions,omitempty"`
	CustomFields        []CustomFieldInstanceRequest `json:"custom_fields,omitempty"`
	RemoveInboxTags     *bool                     `json:"remove_inbox_tags,omitempty"`
}

type CustomFieldInstanceRequest struct {
	Value any `json:"value"`
	Field int `json:"field"`
}

type ShareLinkBasic struct {
	ID         int    `json:"id"`
	Created    string `json:"created"`
	Expiration string `json:"expiration"`
	Slug       string `json:"slug"`
}

type PaginatedResponse[T any] struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []T     `json:"results"`
	All      []int   `json:"all,omitempty"`
}
