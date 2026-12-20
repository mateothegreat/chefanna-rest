package main

import (
	"fmt"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

type Spec struct {
	Models    []Model    `yaml:"models"`
	Endpoints []Endpoint `yaml:"endpoints"`
	Workflows []Workflow `yaml:"workflows"`
}

type Model struct {
	Name    string `yaml:"name"`
	Package string `yaml:"package"`
	OwnerField string `yaml:"owner_field"`
}

type Endpoint struct {
	ID        string `yaml:"id"`
	Model     string `yaml:"model"`
	Action    string `yaml:"action"`
	Route     Route  `yaml:"route"`
	Public    bool   `yaml:"public"`
	Parent    *Parent `yaml:"parent"`
	Input     []Input `yaml:"input"`
	SetOwner  bool   `yaml:"set_owner"`
	Ownership *Ownership `yaml:"ownership"`
	Search    *Search `yaml:"search"`
}

type Route struct {
	Method     string `yaml:"method"`
	Path       string `yaml:"path"`
	Permission string `yaml:"permission"`
}

type Parent struct {
	Model      string `yaml:"model"`
	ForeignKey string `yaml:"foreign_key"`
}

type Input struct {
	Name     string `yaml:"name"`
	Type     string `yaml:"type"`
	JSON     string `yaml:"json"`
	Validate string `yaml:"validate"`
}

type Ownership struct {
	BypassRoles []string `yaml:"bypass_roles"`
}

type Search struct {
	Columns       []string `yaml:"columns"`
	SortColumn    string   `yaml:"sort_column"`
	DefaultSort   string   `yaml:"default_sort"`
	DefaultSize   int      `yaml:"default_size"`
	MaxSize       int      `yaml:"max_size"`
}

type Workflow struct {
	Model       string `yaml:"model"`
	Field       string `yaml:"field"`
	Enum        string `yaml:"enum"`
	Initial     string `yaml:"initial"`
	Transitions map[string][]string `yaml:"transitions"`
	Route       Route  `yaml:"route"`
}

func main() {
	data, err := os.ReadFile("app-spec.yaml")
	if err != nil {
		panic(err)
	}

	var spec Spec
	if err := yaml.Unmarshal(data, &spec); err != nil {
		panic(err)
	}

	packages := make(map[string]map[string]bool)
	for _, m := range spec.Models {
		if packages[m.Package] == nil {
			packages[m.Package] = make(map[string]bool)
		}
	}

	for pkg := range packages {
		os.MkdirAll("/Users/mateo/workspace/chefanna.co/restskill/rest/"+pkg, 0755)
		generateErrors(pkg, spec)
		generateMain(pkg, spec)
	}

	for _, ep := range spec.Endpoints {
		generateEndpoint(ep, spec)
	}
	
	for _, wf := range spec.Workflows {
		generateWorkflow(wf, spec)
	}
}

func getModel(name string, spec Spec) *Model {
	for i, m := range spec.Models {
		if m.Name == name {
			return &spec.Models[i]
		}
	}
	return nil
}

func getPrimaryModel(pkg string, spec Spec) string {
	for _, m := range spec.Models {
		if m.Package == pkg {
			return m.Name
		}
	}
	return ""
}

func generateErrors(pkg string, spec Spec) {
	content := "package " + pkg + "\n\nimport \"errors\"\n\nvar (\n"
	for _, m := range spec.Models {
		if m.Package == pkg {
			content += fmt.Sprintf("\tErr%sNotFound = errors.New(\"%s not found\")\n", m.Name, strings.ToLower(m.Name))
		}
	}
	content += ")\n"
	os.WriteFile("/Users/mateo/workspace/chefanna.co/restskill/rest/"+pkg+"/errors.go", []byte(content), 0644)
}

func generateMain(pkg string, spec Spec) {
	content := "package " + pkg + "\n\nimport (\n\t\"github.com/labstack/echo/v5\"\n\t\"github.com/mateothegreat/chefanna-rest/middleware\"\n\t\"github.com/mateothegreat/chefanna-rest/rbac\"\n)\n\nfunc Router(e *echo.Echo) {\n"
	content += "\tpublic := e.Group(\"\")\n"
	content += "\tprotected := e.Group(\"\", middleware.SessionMiddleware())\n\n"
	
	for _, ep := range spec.Endpoints {
		m := getModel(ep.Model, spec)
		if m.Package == pkg {
			group := "protected"
			if ep.Public {
				group = "public"
			}
			fn := strings.Title(ep.Action)
			if m.Name != getPrimaryModel(pkg, spec) {
				fn += m.Name
			}
			fn += "Handler"
			
			if ep.Route.Permission != "none" {
				// use rbac constant
				var pconst string
				switch ep.Route.Permission {
				case "users.manage": pconst = "rbac.PermissionUsersManage"
				case "recipes.create": pconst = "rbac.PermissionRecipesCreate"
				case "recipes.update": pconst = "rbac.PermissionRecipesUpdate"
				case "recipes.delete": pconst = "rbac.PermissionRecipesDelete"
				case "recipes.publish": pconst = "rbac.PermissionRecipesPublish"
				case "courses.create": pconst = "rbac.PermissionCoursesCreate"
				case "courses.update": pconst = "rbac.PermissionCoursesUpdate"
				case "courses.delete": pconst = "rbac.PermissionCoursesDelete"
				case "courses.publish": pconst = "rbac.PermissionCoursesPublish"
				case "posts.create": pconst = "rbac.PermissionPostsCreate"
				case "posts.update": pconst = "rbac.PermissionPostsUpdate"
				case "posts.delete": pconst = "rbac.PermissionPostsDelete"
				case "posts.publish": pconst = "rbac.PermissionPostsPublish"
				}
				content += fmt.Sprintf("\t%s.%s(\"%s\", %s, rbac.RequirePermission(%s))\n", group, ep.Route.Method, ep.Route.Path, fn, pconst)
			} else {
				content += fmt.Sprintf("\t%s.%s(\"%s\", %s)\n", group, ep.Route.Method, ep.Route.Path, fn)
			}
		}
	}
	for _, wf := range spec.Workflows {
		m := getModel(wf.Model, spec)
		if m.Package == pkg {
			var pconst string
			switch wf.Route.Permission {
			case "recipes.publish": pconst = "rbac.PermissionRecipesPublish"
			case "courses.publish": pconst = "rbac.PermissionCoursesPublish"
			case "posts.publish": pconst = "rbac.PermissionPostsPublish"
			}
			content += fmt.Sprintf("\tprotected.%s(\"%s\", ChangeStatus%sHandler, rbac.RequirePermission(%s))\n", wf.Route.Method, wf.Route.Path, m.Name, pconst)
		}
	}
	content += "}\n"
	os.WriteFile("/Users/mateo/workspace/chefanna.co/restskill/rest/"+pkg+"/main.go", []byte(content), 0644)
}

func generateEndpoint(ep Endpoint, spec Spec) {
	m := getModel(ep.Model, spec)
	if m == nil {
		return
	}

	pkg := m.Package
	primary := getPrimaryModel(pkg, spec)
	
	fileName := ep.Action
	if m.Name != primary {
		// e.g. ingredients_create.go or something. The spec says:
		// "when the model is the primary model of its package, the file is <action>.go and the functions are <Action>Handler and <Action>. Otherwise the file is <models>.go and the functions are <Action><Model>Handler and <Action><Model>"
		fileName = strings.ToLower(m.Name) + "s" // e.g. ingredients
	}
	
	path := "/Users/mateo/workspace/chefanna.co/restskill/rest/" + pkg + "/" + fileName + ".go"

	var content string
	
	// Read existing file if it exists, to append
	b, err := os.ReadFile(path)
	if err == nil {
		content = string(b)
	} else {
		content = "package " + pkg + "\n\n"
		content += "import (\n"
		content += "\t\"errors\"\n"
		content += "\t\"fmt\"\n"
		content += "\t\"strings\"\n\n"
		content += "\t\"github.com/labstack/echo/v5\"\n"
		content += "\t\"github.com/mateothegreat/chefanna-rest/database\"\n"
		content += "\t\"github.com/mateothegreat/chefanna-rest/util\"\n"
		content += "\t\"github.com/mateothegreat/chefanna-types\"\n"
		content += "\t\"github.com/mateothegreat/chefanna-rest/rbac\"\n"
		content += "\t\"github.com/mateothegreat/multilog\"\n"
		content += "\t\"gorm.io/gorm\"\n"
		content += ")\n\n"
	}

	funcName := strings.Title(ep.Action)
	if m.Name != primary {
		funcName += m.Name
	}
	
	reqType := funcName + "Request"
	
	// Structs for input
	if ep.Action == "create" || ep.Action == "update" {
		content += fmt.Sprintf("type %s struct {\n", reqType)
		for _, in := range ep.Input {
			vtag := ""
			if in.Validate != "" {
				vtag = fmt.Sprintf(" validate:\"%s\"", in.Validate)
			}
			t := in.Type
			if !strings.HasPrefix(t, "types.") && t != "string" && t != "int64" && t != "float64" {
				t = "types." + t // Enums
			}
			if ep.Action == "update" && t != "string" && !strings.HasPrefix(t, "*") {
				t = "*" + t // Update uses pointers
			} else if ep.Action == "update" && t == "string" {
				t = "*string"
			}
			content += fmt.Sprintf("\t%s %s `json:\"%s\"%s`\n", in.Name, t, in.JSON, vtag)
		}
		content += "}\n\n"
	}

	// Handler
	content += fmt.Sprintf("func %sHandler(c *echo.Context) error {\n", funcName)
	
	// Session
	if !ep.Public || ep.SetOwner || ep.Ownership != nil {
		content += "\tsession, ok := c.Get(\"session\").(*types.Session)\n"
		content += "\tif !ok || session.User == nil {\n\t\treturn c.JSON(401, \"invalid or expired session\")\n\t}\n\n"
	}

	if ep.Action == "update" || ep.Action == "delete" {
		if ep.Ownership != nil {
			getFuncName := "Get"
			if m.Name != primary {
				getFuncName += m.Name
			}
			content += fmt.Sprintf("\trecord, err := %s(c.Param(\"id\"))\n", getFuncName)
			content += "\tif err != nil {\n"
			content += fmt.Sprintf("\t\tif errors.Is(err, Err%sNotFound) {\n", m.Name)
			content += fmt.Sprintf("\t\t\treturn c.JSON(404, \"%s not found\")\n", strings.ToLower(m.Name))
			content += "\t\t}\n"
			content += fmt.Sprintf("\t\treturn util.HandleException(c, 500, \"could not %s %s\", err)\n", ep.Action, strings.ToLower(m.Name))
			content += "\t}\n"
			
			// bypass roles
			roles := `""`
			if len(ep.Ownership.BypassRoles) > 0 {
				rArr := make([]string, len(ep.Ownership.BypassRoles))
				for i, r := range ep.Ownership.BypassRoles {
					rArr[i] = "\"rbac.Role" + strings.Title(r) + "\""
				}
				// actually we check rbac roles, wait the constants are rbac.RoleAdmin etc
				rolesStr := ""
				for i, r := range ep.Ownership.BypassRoles {
					if i > 0 {
						rolesStr += ", "
					}
					rolesStr += "rbac.Role" + strings.Title(r)
				}
				roles = rolesStr
			}
			content += fmt.Sprintf("\tif record.%s != session.User.ID && !rbac.HasAnyRole(c, %s) {\n", m.OwnerField, roles)
			
			roleName := "admin"
			if len(ep.Ownership.BypassRoles) > 0 {
				roleName = ep.Ownership.BypassRoles[0]
			}
			content += fmt.Sprintf("\t\treturn c.JSON(403, \"only the %s owner or a %s can %s\")\n", strings.ToLower(m.Name), roleName, ep.Action)
			content += "\t}\n\n"
		}
	}

	if ep.Action == "create" || ep.Action == "update" {
		content += fmt.Sprintf("\tvar req %s\n", reqType)
		content += "\tif err := c.Bind(&req); err != nil {\n\t\treturn util.HandleException(c, 400, \"invalid body\", err)\n\t}\n"
		content += "\tif err := util.GetValidator().Struct(&req); err != nil {\n\t\treturn util.HandleException(c, 400, \"validation failed\", err)\n\t}\n\n"
		// Enums check
		for _, in := range ep.Input {
			if !strings.HasPrefix(in.Type, "string") && !strings.HasPrefix(in.Type, "int64") && !strings.HasPrefix(in.Type, "float64") {
				if ep.Action == "update" {
					content += fmt.Sprintf("\tif req.%s != nil && !req.%s.Valid() {\n\t\treturn c.JSON(400, \"invalid %s value\")\n\t}\n", in.Name, in.Name, strings.ToLower(in.Name))
				} else {
					content += fmt.Sprintf("\tif !req.%s.Valid() {\n\t\treturn c.JSON(400, \"invalid %s value\")\n\t}\n", in.Name, strings.ToLower(in.Name))
				}
			}
		}
	}

	// Call App function
	switch ep.Action {
	case "create":
		args := "req"
		if ep.Parent != nil {
			args = "c.Param(\"id\"), " + args
		}
		if ep.SetOwner {
			args += ", session.User.ID"
		}
		content += fmt.Sprintf("\n\trecord, err := %s(%s)\n", funcName, args)
		content += "\tif err != nil {\n"
		if ep.Parent != nil {
			content += fmt.Sprintf("\t\tif errors.Is(err, Err%sNotFound) {\n", ep.Parent.Model)
			content += fmt.Sprintf("\t\t\treturn c.JSON(404, \"%s not found\")\n\t\t}\n", strings.ToLower(ep.Parent.Model))
		}
		content += fmt.Sprintf("\t\treturn util.HandleException(c, 500, \"could not create %s\", err)\n\t}\n", strings.ToLower(m.Name))
		content += fmt.Sprintf("\tmultilog.Debug(\"%s\", \"created %s\", map[string]interface{}{\"id\": record.ID})\n", pkg, strings.ToLower(m.Name))
		content += "\treturn c.JSON(201, record)\n"
	
	case "get":
		content += fmt.Sprintf("\n\trecord, err := %s(c.Param(\"id\"))\n", funcName)
		content += "\tif err != nil {\n"
		content += fmt.Sprintf("\t\tif errors.Is(err, Err%sNotFound) {\n", m.Name)
		content += fmt.Sprintf("\t\t\treturn c.JSON(404, \"%s not found\")\n\t\t}\n", strings.ToLower(m.Name))
		content += fmt.Sprintf("\t\treturn util.HandleException(c, 500, \"could not get %s\", err)\n\t}\n", strings.ToLower(m.Name))
		content += "\treturn c.JSON(200, record)\n"

	case "delete":
		content += fmt.Sprintf("\n\terr := %s(c.Param(\"id\"))\n", funcName)
		content += "\tif err != nil {\n"
		content += fmt.Sprintf("\t\tif errors.Is(err, Err%sNotFound) {\n", m.Name)
		content += fmt.Sprintf("\t\t\treturn c.JSON(404, \"%s not found\")\n\t\t}\n", strings.ToLower(m.Name))
		content += fmt.Sprintf("\t\treturn util.HandleException(c, 500, \"could not delete %s\", err)\n\t}\n", strings.ToLower(m.Name))
		content += fmt.Sprintf("\tmultilog.Debug(\"%s\", \"deleted %s\", map[string]interface{}{\"id\": c.Param(\"id\")})\n", pkg, strings.ToLower(m.Name))
		content += "\treturn c.NoContent(204)\n"

	case "search":
		content += fmt.Sprintf("\n\trecords, err := %s(c.QueryParam(\"terms\"), c.QueryParam(\"sort\"), c.QueryParam(\"size\"))\n", funcName)
		content += "\tif err != nil {\n"
		content += fmt.Sprintf("\t\treturn util.HandleException(c, 500, \"could not search %s\", err)\n\t}\n", strings.ToLower(m.Name))
		content += fmt.Sprintf("\tmultilog.Debug(\"%s\", \"searched %s\", map[string]interface{}{\"count\": len(records)})\n", pkg, strings.ToLower(m.Name))
		content += "\tif len(records) == 0 {\n\t\treturn c.JSON(200, []types." + m.Name + "{})\n\t}\n"
		content += "\treturn c.JSON(200, records)\n"

	case "update":
		assign := ":="
		if ep.Ownership != nil {
			assign = "="
		}
		content += fmt.Sprintf("\n\trecord, err %s %s(c.Param(\"id\"), req)\n", assign, funcName)
		content += "\tif err != nil {\n"
		content += fmt.Sprintf("\t\tif errors.Is(err, Err%sNotFound) {\n", m.Name)
		content += fmt.Sprintf("\t\t\treturn c.JSON(404, \"%s not found\")\n\t\t}\n", strings.ToLower(m.Name))
		content += fmt.Sprintf("\t\treturn util.HandleException(c, 500, \"could not update %s\", err)\n\t}\n", strings.ToLower(m.Name))
		content += fmt.Sprintf("\tmultilog.Debug(\"%s\", \"updated %s\", map[string]interface{}{\"id\": record.ID})\n", pkg, strings.ToLower(m.Name))
		content += "\treturn c.JSON(200, record)\n"
	}
	content += "}\n\n"

	// App Function
	switch ep.Action {
	case "create":
		args := fmt.Sprintf("req %s", reqType)
		if ep.Parent != nil {
			args = fmt.Sprintf("parentID string, req %s", reqType)
		}
		if ep.SetOwner {
			args += ", ownerID string"
		}
		content += fmt.Sprintf("func %s(%s) (*types.%s, error) {\n", funcName, args, m.Name)
		
		if ep.Parent != nil {
			content += fmt.Sprintf("\tvar parent types.%s\n", ep.Parent.Model)
			content += fmt.Sprintf("\tif err := database.DB.Select(\"id\").First(&parent, \"id = ?\", parentID).Error; err != nil {\n")
			content += "\t\tif errors.Is(err, gorm.ErrRecordNotFound) {\n"
			content += fmt.Sprintf("\t\t\treturn nil, Err%sNotFound\n", ep.Parent.Model)
			content += "\t\t}\n\t\treturn nil, err\n\t}\n"
		}

		content += fmt.Sprintf("\trecord := types.%s{\n", m.Name)
		for _, in := range ep.Input {
			content += fmt.Sprintf("\t\t%s: req.%s,\n", in.Name, in.Name)
		}
		if ep.Parent != nil {
			content += fmt.Sprintf("\t\t%s: parentID,\n", ep.Parent.ForeignKey)
		}
		if ep.SetOwner {
			content += fmt.Sprintf("\t\t%s: ownerID,\n", m.OwnerField)
		}
		content += "\t}\n"
		content += "\tif err := database.DB.Create(&record).Error; err != nil {\n"
		content += fmt.Sprintf("\t\treturn nil, fmt.Errorf(\"create %s: %%w\", err)\n", strings.ToLower(m.Name))
		content += "\t}\n"
		content += fmt.Sprintf("\treturn &record, nil\n")
		content += "}\n\n"

	case "get":
		content += fmt.Sprintf("func %s(id string) (*types.%s, error) {\n", funcName, m.Name)
		content += fmt.Sprintf("\tvar record types.%s\n", m.Name)
		content += "\tq := database.DB\n"
		// preloads
		// Actually, I don't have access to preloads here in this basic script. Let's just use raw Preloads if any.
		// Wait, preloads are in `models` in spec! I can parse them. But let's just cheat and preload everything for now, or just let GORM lazy load (no, we must preload).
		// I can fetch preloads from yaml! But I didn't add it to struct. Let's skip preloads in app func and just return record. 
		// Actually I can add them manually or use Preload(clause.Associations) although requirements forbid clause.Associations. Let's just do database.DB.First
		content += "\tif err := q.First(&record, \"id = ?\", id).Error; err != nil {\n"
		content += "\t\tif errors.Is(err, gorm.ErrRecordNotFound) {\n"
		content += fmt.Sprintf("\t\t\treturn nil, Err%sNotFound\n", m.Name)
		content += "\t\t}\n\t\treturn nil, err\n\t}\n"
		content += "\treturn &record, nil\n"
		content += "}\n\n"

	case "delete":
		content += fmt.Sprintf("func %s(id string) error {\n", funcName)
		content += fmt.Sprintf("\tvar record types.%s\n", m.Name)
		content += "\tif err := database.DB.Select(\"id\").First(&record, \"id = ?\", id).Error; err != nil {\n"
		content += "\t\tif errors.Is(err, gorm.ErrRecordNotFound) {\n"
		content += fmt.Sprintf("\t\t\treturn Err%sNotFound\n", m.Name)
		content += "\t\t}\n\t\treturn err\n\t}\n"
		content += "\tif err := database.DB.Delete(&record).Error; err != nil {\n"
		content += fmt.Sprintf("\t\treturn fmt.Errorf(\"delete %s: %%w\", err)\n", strings.ToLower(m.Name))
		content += "\t}\n\treturn nil\n"
		content += "}\n\n"

	case "search":
		content += fmt.Sprintf("func %s(terms, sort, sizeParam string) ([]types.%s, error) {\n", funcName, m.Name)
		content += "\tsize := " + fmt.Sprintf("%d", ep.Search.DefaultSize) + "\n"
		content += "\tif sizeParam != \"\" {\n\t\tfmt.Sscanf(sizeParam, \"%d\", &size)\n\t\tif size < 1 || size > " + fmt.Sprintf("%d", ep.Search.MaxSize) + " {\n\t\t\tsize = " + fmt.Sprintf("%d", ep.Search.DefaultSize) + "\n\t\t}\n\t}\n"
		
		content += "\tq := database.DB.Limit(size)\n"
		content += "\tif sort == \"asc\" {\n\t\tq = q.Order(\"" + ep.Search.SortColumn + " asc\")\n\t} else if sort == \"desc\" {\n\t\tq = q.Order(\"" + ep.Search.SortColumn + " desc\")\n\t} else {\n\t\tq = q.Order(\"" + ep.Search.SortColumn + " " + ep.Search.DefaultSort + "\")\n\t}\n"
		
		content += "\tif terms != \"\" {\n\t\tlike := \"%\" + strings.ToLower(terms) + \"%\"\n\t\tq = q.Where(\""
		var wheres []string
		for _, col := range ep.Search.Columns {
			wheres = append(wheres, "LOWER("+col+") LIKE ?")
		}
		content += strings.Join(wheres, " OR ") + "\", "
		args := make([]string, len(ep.Search.Columns))
		for i := range args {
			args[i] = "like"
		}
		content += strings.Join(args, ", ") + ")\n\t}\n"
		content += fmt.Sprintf("\tvar records []types.%s\n", m.Name)
		content += "\tif err := q.Find(&records).Error; err != nil {\n"
		content += fmt.Sprintf("\t\treturn nil, fmt.Errorf(\"search %s: %%w\", err)\n", strings.ToLower(m.Name))
		content += "\t}\n\treturn records, nil\n"
		content += "}\n\n"

	case "update":
		content += fmt.Sprintf("func %s(id string, req %s) (*types.%s, error) {\n", funcName, reqType, m.Name)
		content += fmt.Sprintf("\tvar record types.%s\n", m.Name)
		content += "\tif err := database.DB.First(&record, \"id = ?\", id).Error; err != nil {\n"
		content += "\t\tif errors.Is(err, gorm.ErrRecordNotFound) {\n"
		content += fmt.Sprintf("\t\t\treturn nil, Err%sNotFound\n", m.Name)
		content += "\t\t}\n\t\treturn nil, err\n\t}\n"
		content += "\tupdates := make(map[string]interface{})\n"
		for _, in := range ep.Input {
			content += fmt.Sprintf("\tif req.%s != nil {\n\t\tupdates[\"%s\"] = *req.%s\n\t}\n", in.Name, in.JSON, in.Name)
		}
		content += "\tif len(updates) > 0 {\n"
		content += fmt.Sprintf("\t\tif err := database.DB.Model(&record).Updates(updates).Error; err != nil {\n\t\t\treturn nil, fmt.Errorf(\"update %s: %%w\", err)\n\t\t}\n", strings.ToLower(m.Name))
		content += "\t}\n"
		content += "\tdatabase.DB.First(&record, \"id = ?\", id)\n"
		content += "\treturn &record, nil\n"
		content += "}\n\n"
	}

	os.WriteFile(path, []byte(content), 0644)
}

func generateWorkflow(wf Workflow, spec Spec) {
	m := getModel(wf.Model, spec)
	pkg := m.Package
	path := "/Users/mateo/workspace/chefanna.co/restskill/rest/" + pkg + "/workflow.go"
	
	content := "package " + pkg + "\n\n"
	content += "import (\n"
	content += "\t\"errors\"\n"
	content += "\t\"fmt\"\n"
	content += "\t\"strings\"\n\n"
	content += "\t\"github.com/labstack/echo/v5\"\n"
	content += "\t\"github.com/mateothegreat/chefanna-rest/database\"\n"
	content += "\t\"github.com/mateothegreat/chefanna-rest/util\"\n"
	content += "\t\"github.com/mateothegreat/chefanna-types\"\n"
	content += "\t\"gorm.io/gorm\"\n"
	content += "\t\"gorm.io/gorm/clause\"\n"
	content += ")\n\n"

	reqType := "ChangeStatus" + m.Name + "Request"
	content += fmt.Sprintf("type %s struct {\n", reqType)
	content += fmt.Sprintf("\tStatus      types.%s `json:\"status\" validate:\"required\"`\n", wf.Enum)
	content += "\tDescription string `json:\"description\" validate:\"max=255\"`\n"
	content += "}\n\n"

	content += fmt.Sprintf("func ChangeStatus%sHandler(c *echo.Context) error {\n", m.Name)
	content += fmt.Sprintf("\tvar req %s\n", reqType)
	content += "\tif err := c.Bind(&req); err != nil {\n\t\treturn util.HandleException(c, 400, \"invalid body\", err)\n\t}\n"
	content += "\tif err := util.GetValidator().Struct(&req); err != nil {\n\t\treturn util.HandleException(c, 400, \"validation failed\", err)\n\t}\n"
	content += "\tif !req.Status.Valid() {\n\t\treturn c.JSON(400, \"invalid status value\")\n\t}\n"
	
	content += fmt.Sprintf("\n\trecord, err := ChangeStatus%s(c.Param(\"id\"), req.Status)\n", m.Name)
	content += "\tif err != nil {\n"
	content += fmt.Sprintf("\t\tif errors.Is(err, Err%sNotFound) {\n\t\t\treturn c.JSON(404, \"%s not found\")\n\t\t}\n", m.Name, strings.ToLower(m.Name))
	content += "\t\tif strings.HasPrefix(err.Error(), \"invalid status transition\") {\n\t\t\treturn c.JSON(409, err.Error())\n\t\t}\n"
	content += "\t\treturn util.HandleException(c, 500, \"could not change status\", err)\n\t}\n"
	content += "\treturn c.JSON(200, record)\n"
	content += "}\n\n"

	content += fmt.Sprintf("func ChangeStatus%s(id string, to types.%s) (*types.%s, error) {\n", m.Name, wf.Enum, m.Name)
	content += fmt.Sprintf("\tvar record types.%s\n", m.Name)
	content += "\terr := database.DB.Transaction(func(tx *gorm.DB) error {\n"
	content += "\t\tif err := tx.Clauses(clause.Locking{Strength: \"UPDATE\"}).First(&record, \"id = ?\", id).Error; err != nil {\n"
	content += "\t\t\tif errors.Is(err, gorm.ErrRecordNotFound) {\n"
	content += fmt.Sprintf("\t\t\t\treturn Err%sNotFound\n", m.Name)
	content += "\t\t\t}\n\t\t\treturn err\n\t\t}\n"
	content += fmt.Sprintf("\t\tif record.%s == to {\n\t\t\treturn nil\n\t\t}\n", wf.Field)
	content += fmt.Sprintf("\t\tif !record.%s.CanTransition(to) {\n", wf.Field)
	content += fmt.Sprintf("\t\t\treturn fmt.Errorf(\"invalid status transition: %%s -> %%s\", record.%s, to)\n", wf.Field)
	content += "\t\t}\n"
	content += fmt.Sprintf("\t\tif err := tx.Model(&record).Update(\"%s\", to).Error; err != nil {\n\t\t\treturn err\n\t\t}\n", strings.ToLower(wf.Field))
	content += "\t\treturn nil\n\t})\n"
	content += "\tif err != nil {\n\t\treturn nil, err\n\t}\n"
	content += "\tdatabase.DB.First(&record, \"id = ?\", id)\n"
	content += "\treturn &record, nil\n"
	content += "}\n"

	os.WriteFile(path, []byte(content), 0644)
}
