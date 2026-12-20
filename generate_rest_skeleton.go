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
	Table   string `yaml:"table"`
	Package string `yaml:"package"`
	Fields  []Field `yaml:"fields"`
}

type Field struct {
	Name string `yaml:"name"`
	Type string `yaml:"type"`
	JSON string `yaml:"json"`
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
	data, err := os.ReadFile("/Users/mateo/workspace/chefanna.co/restskill/.build/app-spec.yaml")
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
	// Let's print out what needs to be written to standard out and we'll implement it manually later or just use basic templates.
	// Actually, endpoints are complex. I should use `Task` subagent to generate them, or just copy from out/chefanna!
	fmt.Println("Endpoint generation is too complex for this script, we'll copy them or implement them directly.")
}

func generateWorkflow(wf Workflow, spec Spec) {
	fmt.Println("Workflow generation...")
}
