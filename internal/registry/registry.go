// Package registry maps OpenAPI operations to CLI commands.
//
// The table below is the only hand-written part: it names each command and
// says which operation backs it. Arguments, flags, body fields and their
// descriptions come from the embedded OpenAPI document, so the CLI commands,
// the schema command and the MCP tools always describe the same thing.
package registry

import (
	"fmt"
	"sort"
	"strings"

	"github.com/OnPequod/academic.page-cli/internal/api"
	"github.com/OnPequod/academic.page-cli/internal/spec"
)

// Kind says what a command does to the site.
type Kind string

const (
	KindRead   Kind = "read"
	KindWrite  Kind = "write"
	KindDelete Kind = "delete"
	KindUpload Kind = "upload"
)

// Field is a value a command accepts: a positional argument, a query flag or
// a body field.
type Field struct {
	// Name is the API's name for the value, such as per_page.
	Name string `json:"name"`
	// Flag is the CLI flag, such as per-page. Empty for positional arguments.
	Flag        string `json:"flag,omitempty"`
	Type        string `json:"type"`
	Format      string `json:"format,omitempty"`
	Description string `json:"description,omitempty"`
	Required    bool   `json:"required,omitempty"`
	Nullable    bool   `json:"nullable,omitempty"`
	Default     any    `json:"default,omitempty"`
	// Option is the name MCP tools and the schema use, when it differs from
	// Name (the API's dry_run becomes preview, beside the CLI's dry_run).
	Option string `json:"option,omitempty"`
	// Items is an array's item type, such as integer or object.
	Items string `json:"items,omitempty"`
	// ItemSchema is the JSON Schema of an array's object items, such as a
	// course offering, with their own enums and limits.
	ItemSchema map[string]any `json:"item_schema,omitempty"`
	Enum       []any          `json:"enum,omitempty"`
	MaxLength  *int           `json:"max_length,omitempty"`
	// Param is the path parameter a positional argument fills.
	Param string `json:"-"`
	// Header is the HTTP header a header field fills, such as
	// Idempotency-Key.
	Header string `json:"header,omitempty"`
	// DraftsOnly and PublishedOnly mark query flags that only one of the two
	// operations behind a read command accepts.
	DraftsOnly    bool `json:"drafts_only,omitempty"`
	PublishedOnly bool `json:"published_only,omitempty"`
}

// Command is one CLI command, such as "posts list".
type Command struct {
	Group string
	Name  string
	Short string
	Kind  Kind
	Op    *spec.Operation
	// DraftsOp is the management operation used with --drafts (or
	// --manage, for records without drafts), if any.
	DraftsOp *spec.Operation
	// ManageFlag names the flag that selects DraftsOp: "drafts" where the
	// group's records have drafts, otherwise "manage".
	ManageFlag string
	// Paginated commands accept --page, --per-page and --all.
	Paginated bool
	// Text commands return a non-JSON body, such as BibTeX.
	Text bool
	// Publishable writes accept --publish and default to drafts.
	Publishable  bool
	PublishField string
	// EmptyHint is printed when the list, read without the manage flag,
	// is empty, for lists whose public form leaves records out.
	EmptyHint string
	// Tiptap lists body fields that take the editor's Tiptap JSON. Each has
	// a Markdown sibling (content_markdown for content_structured) that the
	// API converts; the Tiptap form stays available through --data.
	Tiptap []string
	// TextFiles lists string body fields that can be read from a file with
	// --<field>-file, such as the BibTeX of an import.
	TextFiles []string

	// Parents are the positional IDs of the records this one belongs to,
	// outermost first, such as the course and lesson of a material.
	Parents []*Field
	// Arg is the positional ID argument, if any.
	Arg *Field
	// FileArg is the positional file argument of an upload.
	FileArg *Field
	Query   []Field
	// Headers are the operation's header parameters, such as the
	// Idempotency-Key of an upload, named in snake case (idempotency_key).
	Headers []Field
	Body    []Field
}

// Path returns the command's words, such as "posts list".
func (c *Command) Path() string { return c.Group + " " + c.Name }

// PublishingField names the API field for publishing, with the timestamp
// default retained for commands constructed directly by callers.
func (c *Command) PublishingField() string {
	if c.PublishField != "" {
		return c.PublishField
	}
	return "published_at"
}

// ToolName returns the MCP tool name, such as posts_list.
func (c *Command) ToolName() string {
	return strings.ReplaceAll(c.Group, "-", "_") + "_" + strings.ReplaceAll(c.Name, "-", "_")
}

// Description returns the operation's description followed by its request
// body's, which is where the API explains write rules such as how a course
// maps to Course Info.
func (c *Command) Description() string {
	desc := c.Op.Description
	if c.Op.Body != nil && c.Op.Body.Description != "" {
		if desc != "" {
			desc += "\n\n"
		}
		desc += c.Op.Body.Description
	}
	return desc
}

// NeedsSite reports whether the command's path has a {site} parameter.
func (c *Command) NeedsSite() bool { return strings.Contains(c.Op.Path, "{site}") }

// Group describes a command group.
type Group struct {
	Name  string
	Short string
}

type entry struct {
	group, name, short string
	kind               Kind
	op, draftsOp       string
	text               bool
	// parents name the leading path arguments that identify parent
	// records, such as course_id and lesson_id for lesson materials.
	parents []string
	// textFile is a string body field that --<field>-file can fill.
	textFile string
	// emptyHint is printed when the default list comes back empty.
	emptyHint string
}

// RichPrefix returns the flag and option prefix of a rich-text field:
// content_structured and content_markdown give content, so
// --content-markdown and content_file.
func RichPrefix(field string) string {
	return strings.TrimSuffix(strings.TrimSuffix(field, "_structured"), "_markdown")
}

// Groups lists the command groups in help order.
var Groups = []Group{
	{"key", "The API key in use"},
	{"sites", "Sites you can reach with this key"},
	{"nested-address", "The address of a site nested under another site"},
	{"bluesky-handle", "The site's address as your Bluesky handle"},
	{"profile", "The site owner's profile"},
	{"profile-cv", "The CV file on the profile"},
	{"profile-degrees", "Degrees on the profile"},
	{"profile-positions", "Positions on the profile"},
	{"profile-links", "Links on the profile"},
	{"profile-honors", "Honors and awards on the profile"},
	{"profile-service", "Service on the profile: editorial roles, reviewing, committees"},
	{"profile-memberships", "Professional memberships on the profile"},
	{"profile-grants", "Grants and research funding (the Grants page)"},
	{"profile-media-appearances", "Interviews, podcasts, op-eds, and coverage (the In the Media page; not the media library)"},
	{"profile-mentees", "Students and trainees advised (the Teaching page's Mentoring section)"},
	{"navigation", "The header and footer menus"},
	{"appearance", "The theme, accent color, list view, and footer"},
	{"homepage-sections", "The homepage's sections: which show, in what order, and their headings, text, and settings"},
	{"posts", "Blog posts"},
	{"post-series", "Series: posts grouped on a page of their own, with an introduction and the posts in order"},
	{"post-settings", "Settings for all posts, such as the RSS feed"},
	{"pages", "Pages"},
	{"projects", "Projects"},
	{"publications", "Publications"},
	{"talks", "Talks"},
	{"courses", "Courses"},
	{"course-lessons", "Lessons in a course"},
	{"lesson-materials", "Materials in a lesson"},
	{"lesson-texts", "Course texts a lesson reads"},
	{"course-assignments", "Assignments in a course"},
	{"course-references", "References (readings) in a course"},
	{"lab-members", "Lab members (the study team on study sites)"},
	{"study", "Study details"},
	{"tags", "Tags"},
	{"imports", "CV and syllabus imports: what each found, and where it had trouble"},
	{"trash", "Deleted content, kept for 30 days: list it and restore it"},
	{"media", "Media library files"},
	{"search", "Search a site's content, drafts included, and the public search button"},
	{"email", "Which optional emails your account gets: setup reminders and product updates"},
	{"people", "People who work on your account's sites: admins, editors, and invitations"},
	{"docs", "Academic.page's own User Manual and API docs"},
}

var (
	course = []string{"course_id"}
	lesson = []string{"course_id", "lesson_id"}
)

var table = []entry{
	{group: "key", name: "show", short: "Show this key's abilities, site scope, Pro status and expiry", op: "getMe"},

	{group: "email", name: "show", short: "Show whether setup reminders and product updates are on", op: "getEmailPreferences"},
	{group: "email", name: "update", short: "Turn setup reminders or product updates on or off", op: "updateEmailPreferences", kind: KindWrite},

	{group: "people", name: "list", short: "List the people on your account and the invitations waiting for an answer", op: "listTeamPeople"},
	{group: "people", name: "invite", short: "Invite someone by email to edit your sites", op: "createTeamInvitation", kind: KindWrite},
	{group: "people", name: "withdraw", short: "Withdraw an invitation", op: "deleteTeamInvitation", kind: KindDelete},
	{group: "people", name: "update", short: "Change someone's role or the sites they edit", op: "updateTeamMember", kind: KindWrite},
	{group: "people", name: "remove", short: "Remove someone from your account", op: "deleteTeamMember", kind: KindDelete},

	{group: "sites", name: "list", short: "List the sites this key can read", op: "listSites"},
	{group: "sites", name: "get", short: "Show a site's settings, domains, sections and navigation", op: "getSite"},
	{group: "sites", name: "manifest", short: "List every public record's ID and timestamps", op: "getManifest"},
	{group: "sites", name: "create", short: "Create a site (personal, lab, study, or course) and print its ID", op: "createSite", kind: KindWrite},

	{group: "profile", name: "get", short: "Show the profile", op: "getProfile", draftsOp: "manageGetProfile"},
	{group: "profile", name: "update", short: "Update the profile (saves like the Save button)", op: "manageUpdateProfile", kind: KindWrite},

	{group: "navigation", name: "get", short: "Show the header or footer menu", op: "manageGetNavigation"},
	{group: "navigation", name: "update", short: "Replace the header or footer menu (send the whole menu with --data)", op: "manageUpdateNavigation", kind: KindWrite},

	{group: "appearance", name: "get", short: "Show the theme, accent color, list view, and footer, with the themes and colors this site can choose", op: "manageGetAppearance"},
	{group: "appearance", name: "update", short: "Change the theme, accent color, list view, or footer (a new theme adopts its own accent unless you set one)", op: "manageUpdateAppearance", kind: KindWrite},

	{group: "homepage-sections", name: "list", short: "List the homepage's sections in order, with the section types this site can add", op: "manageGetHomepageSections"},
	{group: "homepage-sections", name: "set", short: "Replace the homepage's sections: change, add, remove, and order them in one request", op: "manageUpdateHomepageSections", kind: KindWrite},
	{group: "homepage-sections", name: "reorder", short: "Put the homepage's sections in a new order", op: "manageReorderHomepageSections", kind: KindWrite},
	{group: "homepage-sections", name: "update", short: "Show or hide one homepage section, or change its heading, text, or settings", op: "manageUpdateHomepageSection", kind: KindWrite},

	{group: "profile-cv", name: "get", short: "Show the CV file attached to the profile", op: "manageGetProfileCv"},
	{group: "profile-cv", name: "set", short: "Attach a media file as the profile's CV", op: "manageSetProfileCv", kind: KindWrite},
	{group: "profile-cv", name: "delete", short: "Remove the profile's CV", op: "manageDeleteProfileCv", kind: KindDelete},

	{group: "profile-degrees", name: "list", short: "List degrees", op: "manageListProfileDegrees"},
	{group: "profile-degrees", name: "get", short: "Show a degree", op: "manageGetProfileDegree"},
	{group: "profile-degrees", name: "create", short: "Add a degree", op: "manageCreateProfileDegree", kind: KindWrite},
	{group: "profile-degrees", name: "update", short: "Update a degree", op: "manageUpdateProfileDegree", kind: KindWrite},
	{group: "profile-degrees", name: "delete", short: "Delete a degree", op: "manageDeleteProfileDegree", kind: KindDelete},
	{group: "profile-degrees", name: "reorder", short: "Set the order of the degrees", op: "manageReorderProfileDegrees", kind: KindWrite},

	{group: "profile-positions", name: "list", short: "List positions", op: "manageListProfilePositions"},
	{group: "profile-positions", name: "get", short: "Show a position", op: "manageGetProfilePosition"},
	{group: "profile-positions", name: "create", short: "Add a position", op: "manageCreateProfilePosition", kind: KindWrite},
	{group: "profile-positions", name: "update", short: "Update a position", op: "manageUpdateProfilePosition", kind: KindWrite},
	{group: "profile-positions", name: "delete", short: "Delete a position", op: "manageDeleteProfilePosition", kind: KindDelete},
	{group: "profile-positions", name: "reorder", short: "Set the order of the positions", op: "manageReorderProfilePositions", kind: KindWrite},

	{group: "profile-honors", name: "list", short: "List honors and awards", op: "manageListProfileHonors"},
	{group: "profile-honors", name: "get", short: "Show an honor", op: "manageGetProfileHonor"},
	{group: "profile-honors", name: "create", short: "Add an honor (placed newest first by year; shown on the About page)", op: "manageCreateProfileHonor", kind: KindWrite},
	{group: "profile-honors", name: "update", short: "Update an honor", op: "manageUpdateProfileHonor", kind: KindWrite},
	{group: "profile-honors", name: "delete", short: "Delete an honor", op: "manageDeleteProfileHonor", kind: KindDelete},
	{group: "profile-honors", name: "reorder", short: "Set the order of the honors", op: "manageReorderProfileHonors", kind: KindWrite},

	{group: "profile-service", name: "list", short: "List service roles", op: "manageListProfileServiceRoles"},
	{group: "profile-service", name: "get", short: "Show a service role", op: "manageGetProfileServiceRole"},
	{group: "profile-service", name: "create", short: "Add a service role (one per journal reviewed for; shown on the About page by kind)", op: "manageCreateProfileServiceRole", kind: KindWrite},
	{group: "profile-service", name: "update", short: "Update a service role", op: "manageUpdateProfileServiceRole", kind: KindWrite},
	{group: "profile-service", name: "delete", short: "Delete a service role", op: "manageDeleteProfileServiceRole", kind: KindDelete},
	{group: "profile-service", name: "reorder", short: "Set the order of the service roles", op: "manageReorderProfileServiceRoles", kind: KindWrite},

	{group: "profile-memberships", name: "list", short: "List memberships", op: "manageListProfileMemberships"},
	{group: "profile-memberships", name: "get", short: "Show a membership", op: "manageGetProfileMembership"},
	{group: "profile-memberships", name: "create", short: "Add a membership (a society the owner belongs to; shown on the About page)", op: "manageCreateProfileMembership", kind: KindWrite},
	{group: "profile-memberships", name: "update", short: "Update a membership", op: "manageUpdateProfileMembership", kind: KindWrite},
	{group: "profile-memberships", name: "delete", short: "Delete a membership", op: "manageDeleteProfileMembership", kind: KindDelete},
	{group: "profile-memberships", name: "reorder", short: "Set the order of the memberships", op: "manageReorderProfileMemberships", kind: KindWrite},

	{group: "profile-grants", name: "list", short: "List grants, pending ones included", op: "manageListProfileGrants"},
	{group: "profile-grants", name: "get", short: "Show a grant", op: "manageGetProfileGrant"},
	{group: "profile-grants", name: "create", short: "Add a grant (shown on the Grants page unless pending; the amount only with --show-amount)", op: "manageCreateProfileGrant", kind: KindWrite},
	{group: "profile-grants", name: "update", short: "Update a grant", op: "manageUpdateProfileGrant", kind: KindWrite},
	{group: "profile-grants", name: "delete", short: "Delete a grant", op: "manageDeleteProfileGrant", kind: KindDelete},
	{group: "profile-grants", name: "reorder", short: "Set the order of the grants", op: "manageReorderProfileGrants", kind: KindWrite},

	{group: "profile-media-appearances", name: "list", short: "List media appearances", op: "manageListProfileMediaAppearances"},
	{group: "profile-media-appearances", name: "get", short: "Show a media appearance", op: "manageGetProfileMediaAppearance"},
	{group: "profile-media-appearances", name: "create", short: "Add a media appearance (shown on the In the Media page; --date 2024, 2024-05, or 2024-05-14)", op: "manageCreateProfileMediaAppearance", kind: KindWrite},
	{group: "profile-media-appearances", name: "update", short: "Update a media appearance", op: "manageUpdateProfileMediaAppearance", kind: KindWrite},
	{group: "profile-media-appearances", name: "delete", short: "Delete a media appearance", op: "manageDeleteProfileMediaAppearance", kind: KindDelete},
	{group: "profile-media-appearances", name: "reorder", short: "Set the order of the media appearances", op: "manageReorderProfileMediaAppearances", kind: KindWrite},

	{group: "profile-mentees", name: "list", short: "List mentees", op: "manageListProfileMentees"},
	{group: "profile-mentees", name: "get", short: "Show a mentee", op: "manageGetProfileMentee"},
	{group: "profile-mentees", name: "create", short: "Add a mentee (shown on the Teaching page; --show-name=false lists them by level only)", op: "manageCreateProfileMentee", kind: KindWrite},
	{group: "profile-mentees", name: "update", short: "Update a mentee", op: "manageUpdateProfileMentee", kind: KindWrite},
	{group: "profile-mentees", name: "delete", short: "Delete a mentee", op: "manageDeleteProfileMentee", kind: KindDelete},
	{group: "profile-mentees", name: "reorder", short: "Set the order of the mentees", op: "manageReorderProfileMentees", kind: KindWrite},

	{group: "profile-links", name: "list", short: "List links", op: "manageListProfileLinks"},
	{group: "profile-links", name: "get", short: "Show a link", op: "manageGetProfileLink"},
	{group: "profile-links", name: "create", short: "Add a link", op: "manageCreateProfileLink", kind: KindWrite},
	{group: "profile-links", name: "update", short: "Update a link", op: "manageUpdateProfileLink", kind: KindWrite},
	{group: "profile-links", name: "delete", short: "Delete a link", op: "manageDeleteProfileLink", kind: KindDelete},
	{group: "profile-links", name: "reorder", short: "Set the order of the links", op: "manageReorderProfileLinks", kind: KindWrite},

	{group: "posts", name: "list", short: "List posts", op: "listPosts", draftsOp: "manageListPosts"},
	{group: "posts", name: "get", short: "Show a post", op: "getPost", draftsOp: "manageGetPost"},
	{group: "posts", name: "create", short: "Create a post (a draft unless --publish)", op: "manageCreatePost", kind: KindWrite},
	{group: "posts", name: "update", short: "Update a post", op: "manageUpdatePost", kind: KindWrite},
	{group: "posts", name: "delete", short: "Delete a post", op: "manageDeletePost", kind: KindDelete},

	{group: "post-series", name: "list", short: "List series, drafts included", op: "manageListPostSeries"},
	{group: "post-series", name: "get", short: "Show a series and its posts in order", op: "manageGetPostSeries"},
	{group: "post-series", name: "create", short: "Create a series (a draft unless --publish)", op: "manageCreatePostSeries", kind: KindWrite},
	{group: "post-series", name: "update", short: "Update a series' title, address, introduction, or summary", op: "manageUpdatePostSeries", kind: KindWrite},
	{group: "post-series", name: "delete", short: "Delete a series (its posts are kept and leave the series)", op: "manageDeletePostSeries", kind: KindDelete},
	{group: "post-series", name: "set-posts", short: "Set a series' posts and sections in order (posts left out leave the series)", op: "manageSetPostSeriesPosts", kind: KindWrite},

	{group: "nested-address", name: "get", short: "Show the nested site slug and public URL", op: "manageGetNestedAddress"},
	{group: "nested-address", name: "update", short: "Change the nested site slug", op: "manageUpdateNestedAddress", kind: KindWrite},
	{group: "bluesky-handle", name: "get", short: "Show the Bluesky handle on the site's address and the DID the site answers for it", op: "manageGetBlueskyHandle"},
	{group: "bluesky-handle", name: "update", short: "Set up or remove a Bluesky handle on the site's address", op: "manageUpdateBlueskyHandle", kind: KindWrite},

	{group: "post-settings", name: "get", short: "Show the settings for all posts, such as whether the RSS feed is on", op: "manageGetPostSettings"},
	{group: "post-settings", name: "update", short: "Change the settings for all posts, such as turning the RSS feed on or off", op: "manageUpdatePostSettings", kind: KindWrite},

	{group: "search", name: "run", short: "Search the site's content, drafts included, as the admin's search does", op: "manageSearch"},
	{group: "search", name: "settings", short: "Show whether the public site shows its search button", op: "manageGetSearchSettings"},
	{group: "search", name: "update-settings", short: "Show or hide the public site's search button", op: "manageUpdateSearchSettings", kind: KindWrite},

	{group: "docs", name: "search", short: "Search the User Manual and the API docs, best match first", op: "manageSearchDocs"},

	{group: "pages", name: "list", short: "List pages", op: "listPages", draftsOp: "manageListPages"},
	{group: "pages", name: "get", short: "Show a page", op: "getPage", draftsOp: "manageGetPage"},
	{group: "pages", name: "create", short: "Create a page (a draft unless --publish)", op: "manageCreatePage", kind: KindWrite},
	{group: "pages", name: "update", short: "Update a page", op: "manageUpdatePage", kind: KindWrite},
	{group: "pages", name: "reorder", short: "Put the pages under one parent in the order given", op: "manageReorderPages", kind: KindWrite},
	{group: "pages", name: "delete", short: "Delete a page", op: "manageDeletePage", kind: KindDelete},

	{group: "projects", name: "list", short: "List projects", op: "listProjects", draftsOp: "manageListProjects"},
	{group: "projects", name: "get", short: "Show a project", op: "getProject", draftsOp: "manageGetProject"},
	{group: "projects", name: "create", short: "Create a project (a draft unless --publish)", op: "manageCreateProject", kind: KindWrite},
	{group: "projects", name: "update", short: "Update a project", op: "manageUpdateProject", kind: KindWrite},
	{group: "projects", name: "reorder", short: "Put published projects in the order given", op: "manageReorderProjects", kind: KindWrite},
	{group: "projects", name: "delete", short: "Delete a project", op: "manageDeleteProject", kind: KindDelete},

	{group: "publications", name: "get-order", short: "Show how publications are ordered within each year", op: "manageGetPublicationsOrder"},
	{group: "publications", name: "set-order", short: "Order publications by date or by hand within each year", op: "manageUpdatePublicationsOrder", kind: KindWrite},
	{group: "publications", name: "reorder", short: "Put publications in the order given within their years", op: "manageReorderPublications", kind: KindWrite},
	{group: "publications", name: "list", short: "List publications (CSL-JSON, formatted citation, DOI)", op: "listPublications", draftsOp: "manageListPublications"},
	{group: "publications", name: "get", short: "Show a publication", op: "getPublication", draftsOp: "manageGetPublication"},
	{group: "publications", name: "bibtex", short: "Export every publication as BibTeX", op: "exportPublicationsBibtex", text: true},
	{group: "publications", name: "bibtex-entry", short: "Export one publication as BibTeX", op: "exportPublicationBibtex", text: true},
	{group: "publications", name: "create", short: "Add a publication (skips matches unless --on-match says otherwise)", op: "manageCreatePublication", kind: KindWrite},
	{group: "publications", name: "update", short: "Update a publication", op: "manageUpdatePublication", kind: KindWrite},
	{group: "publications", name: "delete", short: "Delete a publication", op: "manageDeletePublication", kind: KindDelete},
	{group: "publications", name: "import", short: "Import BibTeX (use --preview first to see what would change)", op: "manageImportPublications", kind: KindWrite, textFile: "bibtex"},
	{group: "publications", name: "apply-suggestion", short: "Apply a publication's pending suggested change", op: "manageApplyPublicationSuggestion", kind: KindWrite},
	{group: "publications", name: "keep-citation", short: "Dismiss a publication's suggestion and keep its citation", op: "manageKeepPublicationCitation", kind: KindWrite},

	{group: "talks", name: "get-order", short: "Show how talks are ordered within each year", op: "manageGetTalksOrder"},
	{group: "talks", name: "set-order", short: "Order talks by date or by hand within each year", op: "manageUpdateTalksOrder", kind: KindWrite},
	{group: "talks", name: "reorder", short: "Put talks in the order given within their years", op: "manageReorderTalks", kind: KindWrite},
	{group: "talks", name: "list", short: "List talks", op: "listTalks", draftsOp: "manageListTalks"},
	{group: "talks", name: "get", short: "Show a talk", op: "getTalk", draftsOp: "manageGetTalk"},
	{group: "talks", name: "create", short: "Create a talk (a draft unless --publish)", op: "manageCreateTalk", kind: KindWrite},
	{group: "talks", name: "update", short: "Update a talk", op: "manageUpdateTalk", kind: KindWrite},
	{group: "talks", name: "delete", short: "Delete a talk", op: "manageDeleteTalk", kind: KindDelete},

	{group: "courses", name: "list", short: "List courses", op: "listCourses", draftsOp: "manageListCourses"},
	{group: "courses", name: "get", short: "Show a course", op: "getCourse", draftsOp: "manageGetCourse"},
	{group: "courses", name: "create", short: "Create a course (a draft unless --publish)", op: "manageCreateCourse", kind: KindWrite},
	{group: "courses", name: "update", short: "Update a course", op: "manageUpdateCourse", kind: KindWrite},
	{group: "courses", name: "reorder", short: "Put published courses in the order given, or sort them by when each was last taught", op: "manageReorderCourses", kind: KindWrite},
	{group: "courses", name: "sort-offerings", short: "Sort a course's offerings by date, latest first", op: "manageSortCourseOfferings", kind: KindWrite},
	{group: "courses", name: "delete", short: "Delete a course", op: "manageDeleteCourse", kind: KindDelete},

	{group: "course-lessons", name: "list", short: "List a course's lessons", op: "manageListCourseLessons", parents: course},
	{group: "course-lessons", name: "get", short: "Show a lesson", op: "manageGetCourseLesson", parents: course},
	{group: "course-lessons", name: "create", short: "Add a lesson to a course", op: "manageCreateCourseLesson", kind: KindWrite, parents: course},
	{group: "course-lessons", name: "update", short: "Update a lesson", op: "manageUpdateCourseLesson", kind: KindWrite, parents: course},
	{group: "course-lessons", name: "delete", short: "Delete a lesson", op: "manageDeleteCourseLesson", kind: KindDelete, parents: course},
	{group: "course-lessons", name: "reorder", short: "Set the order of a course's lessons", op: "manageReorderCourseLessons", kind: KindWrite, parents: course},

	{group: "lesson-materials", name: "list", short: "List a lesson's materials", op: "manageListCourseMaterials", parents: lesson},
	{group: "lesson-materials", name: "get", short: "Show a material", op: "manageGetCourseMaterial", parents: lesson},
	{group: "lesson-materials", name: "create", short: "Add a material to a lesson", op: "manageCreateCourseMaterial", kind: KindWrite, parents: lesson},
	{group: "lesson-materials", name: "update", short: "Update a material", op: "manageUpdateCourseMaterial", kind: KindWrite, parents: lesson},
	{group: "lesson-materials", name: "delete", short: "Delete a material", op: "manageDeleteCourseMaterial", kind: KindDelete, parents: lesson},
	{group: "lesson-materials", name: "reorder", short: "Set the order of a lesson's materials", op: "manageReorderCourseMaterials", kind: KindWrite, parents: lesson},
	{group: "lesson-materials", name: "reorder-all", short: "Put a lesson's materials and texts in one order together", op: "manageReorderLessonItems", kind: KindWrite, parents: lesson},

	{group: "lesson-texts", name: "list", short: "List the course texts a lesson reads", op: "manageListLessonTexts", parents: lesson},
	{group: "lesson-texts", name: "get", short: "Show a text attached to a lesson", op: "manageGetLessonText", parents: lesson},
	{group: "lesson-texts", name: "create", short: "Attach one of the course's texts to a lesson, at the end", op: "manageCreateLessonText", kind: KindWrite, parents: lesson},
	{group: "lesson-texts", name: "update", short: "Update a text attached to a lesson", op: "manageUpdateLessonText", kind: KindWrite, parents: lesson},
	{group: "lesson-texts", name: "delete", short: "Detach a text from a lesson", op: "manageDeleteLessonText", kind: KindDelete, parents: lesson},

	{group: "course-assignments", name: "list", short: "List a course's assignments", op: "manageListCourseAssignments", parents: course},
	{group: "course-assignments", name: "get", short: "Show an assignment", op: "manageGetCourseAssignment", parents: course},
	{group: "course-assignments", name: "create", short: "Add an assignment to a course", op: "manageCreateCourseAssignment", kind: KindWrite, parents: course},
	{group: "course-assignments", name: "update", short: "Update an assignment", op: "manageUpdateCourseAssignment", kind: KindWrite, parents: course},
	{group: "course-assignments", name: "reorder", short: "Set the order of a course's assignments", op: "manageReorderCourseAssignments", kind: KindWrite, parents: course},
	{group: "course-assignments", name: "delete", short: "Delete an assignment", op: "manageDeleteCourseAssignment", kind: KindDelete, parents: course},

	{group: "course-references", name: "list", short: "List a course's references (readings)", op: "manageListCourseReferences", parents: course},
	{group: "course-references", name: "get", short: "Show a reference", op: "manageGetCourseReference", parents: course},
	{group: "course-references", name: "create", short: "Add a reference to a course", op: "manageCreateCourseReference", kind: KindWrite, parents: course},
	{group: "course-references", name: "update", short: "Update a reference", op: "manageUpdateCourseReference", kind: KindWrite, parents: course},
	{group: "course-references", name: "delete", short: "Delete a reference", op: "manageDeleteCourseReference", kind: KindDelete, parents: course},
	{group: "course-references", name: "reorder", short: "Set the order of a course's references", op: "manageReorderCourseReferences", kind: KindWrite, parents: course},

	{group: "lab-members", name: "list", short: "List lab members", op: "listLabMembers", draftsOp: "manageListLabMembers"},
	{group: "lab-members", name: "get", short: "Show a lab member", op: "getLabMember", draftsOp: "manageGetLabMember"},
	{group: "lab-members", name: "create", short: "Add a lab member (a draft unless --publish)", op: "manageCreateLabMember", kind: KindWrite},
	{group: "lab-members", name: "update", short: "Update a lab member", op: "manageUpdateLabMember", kind: KindWrite},
	{group: "lab-members", name: "reorder", short: "Set the order of the lab members", op: "manageReorderLabMembers", kind: KindWrite},
	{group: "lab-members", name: "delete", short: "Delete a lab member", op: "manageDeleteLabMember", kind: KindDelete},

	{group: "study", name: "get", short: "Show study details", op: "getStudy", draftsOp: "manageGetStudy"},
	{group: "study", name: "update", short: "Update study details", op: "manageUpdateStudy", kind: KindWrite},

	{group: "tags", name: "list", short: "List tags used by published content (--manage lists every tag)", op: "listTags", draftsOp: "manageListTags", emptyHint: "No published content uses a tag yet. Add --manage to list every tag, including unused ones."},
	{group: "tags", name: "get", short: "Show a tag", op: "getTag", draftsOp: "manageGetTag"},
	{group: "tags", name: "create", short: "Create a tag", op: "manageCreateTag", kind: KindWrite},
	{group: "tags", name: "update", short: "Rename a tag", op: "manageUpdateTag", kind: KindWrite},
	{group: "tags", name: "delete", short: "Delete a tag", op: "manageDeleteTag", kind: KindDelete},

	{group: "imports", name: "list", short: "List the site's imports, newest first", op: "manageListImports"},
	{group: "imports", name: "get", short: "Show one import: what it found, which suggestions it could not check, and where it had trouble", op: "manageGetImport"},

	{group: "trash", name: "list", short: "List what the site deleted in the last 30 days, newest first", op: "manageListTrash", emptyHint: "The trash is empty."},
	{group: "trash", name: "restore", short: "Restore a deleted record, as it was when deleted", op: "manageRestoreTrashItem", kind: KindWrite, parents: []string{"type"}},

	{group: "media", name: "list", short: "List media files", op: "listMedia", draftsOp: "manageListMedia"},
	{group: "media", name: "get", short: "Show a media file", op: "getMediaItem", draftsOp: "manageGetMedia"},
	{group: "media", name: "upload", short: "Upload a file (up to 1 GB) to the media library", op: "manageUploadMedia", kind: KindUpload},
	{group: "media", name: "update", short: "Update a media file's alt text, caption or description", op: "manageUpdateMedia", kind: KindWrite},
	{group: "media", name: "delete", short: "Delete a media file", op: "manageDeleteMedia", kind: KindDelete},
}

// Excluded lists operations the CLI deliberately has no command for, with
// the reason. Every other operation in the spec must appear in the table.
var Excluded = map[string]string{
	"getOpenApi":              "the spec is embedded; see `academic-page schema --openapi`",
	"manageMultipartInit":     "used by `media upload`, which sends every file in parts",
	"manageMultipartSign":     "used by `media upload`, which sends every file in parts",
	"manageMultipartComplete": "used by `media upload`, which sends every file in parts",
	"manageMultipartAbort":    "used by `media upload`, which sends every file in parts",
}

// Registry holds the built commands.
type Registry struct {
	Spec     *spec.Spec
	Commands []*Command
}

// Load builds the registry from the embedded spec.
func Load() (*Registry, error) {
	s, err := spec.Load()
	if err != nil {
		return nil, err
	}
	return Build(s)
}

// Build builds the registry from a spec.
func Build(s *spec.Spec) (*Registry, error) {
	r := &Registry{Spec: s}
	for _, e := range table {
		c, err := build(s, e)
		if err != nil {
			return nil, err
		}
		r.Commands = append(r.Commands, c)
	}
	drafts := map[string]bool{}
	for _, c := range r.Commands {
		if c.Publishable {
			drafts[c.Group] = true
		}
	}
	for _, c := range r.Commands {
		if c.DraftsOp == nil {
			continue
		}
		c.ManageFlag = "manage"
		if drafts[c.Group] {
			c.ManageFlag = "drafts"
		}
	}
	return r, nil
}

// Find returns the command with the given group and name.
func (r *Registry) Find(group, name string) *Command {
	for _, c := range r.Commands {
		if c.Group == group && c.Name == name {
			return c
		}
	}
	return nil
}

// FindTool returns the command with the given MCP tool name.
func (r *Registry) FindTool(name string) *Command {
	for _, c := range r.Commands {
		if c.ToolName() == name {
			return c
		}
	}
	return nil
}

// Unmapped returns spec operations with neither a command nor an exclusion.
func (r *Registry) Unmapped() []string {
	used := map[string]bool{}
	for _, c := range r.Commands {
		used[c.Op.ID] = true
		if c.DraftsOp != nil {
			used[c.DraftsOp.ID] = true
		}
	}
	var out []string
	for _, id := range r.Spec.OperationIDs() {
		if !used[id] && Excluded[id] == "" {
			out = append(out, id)
		}
	}
	return out
}

func build(s *spec.Spec, e entry) (*Command, error) {
	op, ok := s.Operations[e.op]
	if !ok {
		return nil, fmt.Errorf("%s %s: operation %s is not in the spec", e.group, e.name, e.op)
	}
	kind := e.kind
	if kind == "" {
		kind = KindRead
	}
	c := &Command{Group: e.group, Name: e.name, Short: e.short, Kind: kind, Op: op, Text: e.text, EmptyHint: e.emptyHint}
	if e.draftsOp != "" {
		if c.DraftsOp, ok = s.Operations[e.draftsOp]; !ok {
			return nil, fmt.Errorf("%s %s: operation %s is not in the spec", e.group, e.name, e.draftsOp)
		}
	}

	args := pathArgs(op)
	if len(e.parents) > len(args) {
		return nil, fmt.Errorf("%s %s: %s has fewer path arguments than parents", e.group, e.name, op.ID)
	}
	for i, name := range e.parents {
		args[i].Name = name
	}
	c.Parents, args = args[:len(e.parents)], args[len(e.parents):]
	if len(args) > 1 {
		return nil, fmt.Errorf("%s %s: %s has more path arguments than the CLI maps", e.group, e.name, op.ID)
	}
	if len(args) == 1 {
		c.Arg = args[0]
	}
	if c.DraftsOp != nil && (c.Arg == nil) != (len(pathArgs(c.DraftsOp)) == 0) {
		return nil, fmt.Errorf("%s %s: %s and %s take different path arguments", e.group, e.name, op.ID, c.DraftsOp.ID)
	}

	c.Query = queryFields(s, op, c.DraftsOp)
	for _, f := range params(s, op, "header") {
		f.Header = f.Name
		f.Name = strings.ToLower(strings.ReplaceAll(f.Name, "-", "_"))
		f.Flag = strings.ReplaceAll(f.Name, "_", "-")
		if f.Header == api.IdempotencyKeyHeader {
			f.Description += " Left out, the CLI makes a new key (a UUID) for each call and reuses it on its own retries."
		}
		c.Headers = append(c.Headers, f)
	}
	inQuery := map[string]bool{}
	for _, f := range c.Query {
		inQuery[f.Name] = true
		if f.Name == "page" || f.Name == "per_page" {
			c.Paginated = true
		}
	}

	if op.Body != nil {
		for _, name := range sortedKeys(op.Body.Properties) {
			if inQuery[name] {
				// Sent in the query string instead; one flag is enough.
				continue
			}
			prop := s.Resolve(op.Body.Properties[name])
			f := field(s, name, prop)
			f.Required = contains(op.Body.Required, name)
			if prop.Format == "binary" {
				f.Flag = ""
				c.FileArg = &f
				continue
			}
			if f.Type == "object" && (strings.HasSuffix(name, "_structured") || strings.Contains(prop.Description, "Tiptap")) {
				c.Tiptap = append(c.Tiptap, name)
			}
			if name == "published_at" || name == "published" {
				c.Publishable = true
				c.PublishField = name
			}
			c.Body = append(c.Body, f)
		}
	}
	for _, name := range c.Tiptap {
		md := MarkdownOption(name)
		if !hasField(c.Body, md) {
			return nil, fmt.Errorf("%s %s: rich-text field %s has no Markdown sibling %s", e.group, e.name, name, md)
		}
		c.TextFiles = append(c.TextFiles, md)
	}
	if e.textFile != "" {
		if !hasField(c.Body, e.textFile) {
			return nil, fmt.Errorf("%s %s: %s has no body field %s", e.group, e.name, op.ID, e.textFile)
		}
		c.TextFiles = append(c.TextFiles, e.textFile)
	}
	return c, nil
}

// pathArgs returns an operation's path arguments other than the site. The
// last one is always named "id", so every tool and command names it the
// same way.
func pathArgs(op *spec.Operation) []*Field {
	var out []*Field
	for _, p := range op.Params {
		if p.In == "path" && p.Name != "site" {
			f := field(nil, p.Name, p.Schema)
			f.Flag = ""
			f.Description = p.Description
			f.Required = true
			f.Param = p.Name
			out = append(out, &f)
		}
	}
	if len(out) > 0 {
		out[len(out)-1].Name = "id"
	}
	return out
}

func queryFields(s *spec.Spec, op, draftsOp *spec.Operation) []Field {
	published := params(s, op, "query")
	if draftsOp == nil {
		return published
	}
	drafts := params(s, draftsOp, "query")
	byName := map[string]bool{}
	for _, f := range drafts {
		byName[f.Name] = true
	}
	var out []Field
	seen := map[string]bool{}
	for _, f := range published {
		f.PublishedOnly = !byName[f.Name]
		out = append(out, f)
		seen[f.Name] = true
	}
	for _, f := range drafts {
		if !seen[f.Name] {
			f.DraftsOnly = true
			out = append(out, f)
		}
	}
	return out
}

func params(s *spec.Spec, op *spec.Operation, in string) []Field {
	var out []Field
	for _, p := range op.Params {
		if p.In != in {
			continue
		}
		f := field(s, p.Name, p.Schema)
		f.Description = p.Description
		f.Required = p.Required
		out = append(out, f)
	}
	return out
}

func field(s *spec.Spec, name string, schema *spec.Schema) Field {
	types, nullable := schema.Types()
	typ := "string"
	if len(types) > 0 {
		typ = types[0]
	}
	f := Field{
		Name:        name,
		Flag:        strings.ReplaceAll(name, "_", "-"),
		Type:        typ,
		Format:      schema.Format,
		Description: schema.Description,
		Nullable:    nullable,
		Default:     schema.Default,
		MaxLength:   schema.MaxLength,
	}
	for _, v := range schema.Enum {
		if v != nil {
			f.Enum = append(f.Enum, v)
		}
	}
	if typ == "array" {
		f.Items = "string"
		if item := schema.ItemSchema(); item != nil {
			if s != nil {
				item = s.Resolve(item)
			}
			f.Items = item.PrimaryType()
			if f.Items == "object" && len(item.Properties) > 0 {
				f.ItemSchema = valueSchema(s, item, 0)
			}
		}
	}
	if name == "dry_run" {
		// The API's own preview. The CLI's --dry-run sends nothing, so this
		// one gets another name.
		f.Flag, f.Option = "preview", "preview"
		f.Description = "Ask the API what would change, without saving anything (the request is sent). " + f.Description
	}
	return f
}

// OptionName returns the name MCP tools and the schema use for the field.
func (f Field) OptionName() string {
	if f.Option != "" {
		return f.Option
	}
	return f.Name
}

func hasField(fields []Field, name string) bool {
	for _, f := range fields {
		if f.Name == name {
			return true
		}
	}
	return false
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
