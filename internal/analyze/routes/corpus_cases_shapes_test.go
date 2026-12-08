package routes

var shapeCases = map[string][]wantRoute{
	"anonymous": {{"api/login", map[string]wantMethod{"POST": {
		body: "struct", responses: []wantResponse{{status: 0, typeOf: "struct"}},
	}}, nil}},
	"direct": {{"api/notes", map[string]wantMethod{
		"GET":  {responses: []wantResponse{{typeOf: "[]Note"}}, query: []string{"limit"}},
		"POST": {body: "createNoteRequest", responses: []wantResponse{{status: 201, typeOf: "Note"}}},
	}, nil}},
	"dynamic": {
		{"api/users/[id]", map[string]wantMethod{"GET": {responses: []wantResponse{{typeOf: "User"}}}}, nil},
		{"api/audit/[...path]", map[string]wantMethod{"GET": {responses: []wantResponse{{typeOf: "auditEntry"}}}}, nil},
		{"docs/[[...slug]]", map[string]wantMethod{"GET": {responses: []wantResponse{{typeOf: "docPage"}}}}, nil},
	},
	"generics": {{"api/tasks", map[string]wantMethod{
		"GET":   {responses: []wantResponse{{status: 200, typeOf: "Page[Task]"}}},
		"PATCH": {body: "newTask", responses: []wantResponse{{status: 200, typeOf: "Task"}}},
	}, nil}},
	"helpers": {{"api/projects", map[string]wantMethod{
		"GET":  {responses: []wantResponse{{status: 200, typeOf: "projectList"}}},
		"POST": {body: "projectInput", responses: []wantResponse{{status: 201, typeOf: "Project"}}},
	}, nil}},
	"locations": {{"api/notes", map[string]wantMethod{
		"GET":  {responses: []wantResponse{{typeOf: "[]models.Note"}}},
		"POST": {body: "CreateNoteRequest", responses: []wantResponse{{typeOf: "noteResponse"}}},
	}, nil}},
	"maps": {{"api/issues", map[string]wantMethod{"GET": {
		query: []string{"state"},
		responses: []wantResponse{{typeOf: "map[string]any", fields: []wantField{
			{"count", "int", false},
			{"hasMore", "bool", false},
			{"issues", "[]IssueResponse", false},
			{"labels", "[]string", true},
			{"state", "string", false},
		}}},
	}}, nil}},
	"marshalers": {{"api/events", map[string]wantMethod{"GET": {responses: []wantResponse{{typeOf: "Event"}}}}, nil}},
}
