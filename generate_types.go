package main

import (
	"fmt"
	"os"
)

func main() {
	files := map[string]string{
		"user.go": `package types

import (
	"time"

	"github.com/lucsky/cuid"
	"gorm.io/gorm"
)

type User struct {
	ID        string     ` + "`" + `gorm:"primaryKey;column:id;type:varchar(255)" json:"id"` + "`" + `
	Email     string     ` + "`" + `gorm:"uniqueIndex;column:email;type:varchar(255);not null" json:"email"` + "`" + `
	FirstName string     ` + "`" + `gorm:"column:first_name;type:varchar(255)" json:"first_name"` + "`" + `
	LastName  string     ` + "`" + `gorm:"column:last_name;type:varchar(255)" json:"last_name"` + "`" + `
	FullName  string     ` + "`" + `gorm:"column:full_name;type:varchar(255)" json:"full_name"` + "`" + `
	Password  string     ` + "`" + `gorm:"column:password;type:varchar(255)" json:"-"` + "`" + `
	Created   time.Time  ` + "`" + `gorm:"autoCreateTime;column:created;type:timestamptz" json:"created"` + "`" + `
	Updated   time.Time  ` + "`" + `gorm:"autoUpdateTime;column:updated;type:timestamptz" json:"updated"` + "`" + `
	Roles     []UserRole ` + "`" + `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"roles,omitempty"` + "`" + `
}

func (User) TableName() string { return "users" }

func (u *User) BeforeCreate(tx *gorm.DB) error {
	if u.ID == "" {
		u.ID = cuid.New()
	}
	return nil
}

func (u *User) HasRole(name string) bool {
	for _, ur := range u.Roles {
		if ur.Role != nil && ur.Role.Name == name {
			return true
		}
	}
	return false
}

func (u *User) HasPermission(name string) bool {
	for _, ur := range u.Roles {
		if ur.Role != nil {
			for _, p := range ur.Role.Permissions {
				if p.Name == name {
					return true
				}
			}
		}
	}
	return false
}
`,
		"role.go": `package types

import (
	"github.com/lucsky/cuid"
	"gorm.io/gorm"
)

type Role struct {
	ID          string       ` + "`" + `gorm:"primaryKey;column:id;type:varchar(255)" json:"id"` + "`" + `
	Name        string       ` + "`" + `gorm:"uniqueIndex;column:name;type:varchar(255);not null" json:"name"` + "`" + `
	Permissions []Permission ` + "`" + `gorm:"many2many:role_permissions;" json:"permissions,omitempty"` + "`" + `
}

func (Role) TableName() string { return "roles" }

func (r *Role) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = cuid.New()
	}
	return nil
}

type Permission struct {
	ID   string ` + "`" + `gorm:"primaryKey;column:id;type:varchar(255)" json:"id"` + "`" + `
	Name string ` + "`" + `gorm:"uniqueIndex;column:name;type:varchar(255);not null" json:"name"` + "`" + `
}

func (Permission) TableName() string { return "permissions" }

func (p *Permission) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = cuid.New()
	}
	return nil
}

type UserRole struct {
	UserID string ` + "`" + `gorm:"primaryKey;column:user_id;type:varchar(255)" json:"user_id"` + "`" + `
	RoleID string ` + "`" + `gorm:"primaryKey;column:role_id;type:varchar(255)" json:"role_id"` + "`" + `
	Role   *Role  ` + "`" + `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"role,omitempty"` + "`" + `
}

func (UserRole) TableName() string { return "user_roles" }
`,
		"session.go": `package types

import (
	"time"

	"github.com/lucsky/cuid"
	"gorm.io/gorm"
)

type Session struct {
	ID      string    ` + "`" + `gorm:"primaryKey;column:id;type:varchar(255)" json:"id"` + "`" + `
	Created time.Time ` + "`" + `gorm:"autoCreateTime;column:created;type:timestamptz" json:"created"` + "`" + `
	Updated time.Time ` + "`" + `gorm:"autoUpdateTime;column:updated;type:timestamptz" json:"updated"` + "`" + `
	UserID  string    ` + "`" + `gorm:"column:user_id;type:varchar(255);not null;index" json:"user_id"` + "`" + `
	User    *User     ` + "`" + `gorm:"constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"user,omitempty"` + "`" + `
}

func (Session) TableName() string { return "sessions" }

func (s *Session) BeforeCreate(tx *gorm.DB) error {
	if s.ID == "" {
		s.ID = cuid.New()
	}
	return nil
}
`,
		"recipe.go": `package types

import (
	"time"

	"github.com/lucsky/cuid"
	"gorm.io/gorm"
)

type RecipeCategory string

const (
	RecipeCategoryMains     RecipeCategory = "MAINS"
	RecipeCategorySoups     RecipeCategory = "SOUPS"
	RecipeCategoryPasta     RecipeCategory = "PASTA"
	RecipeCategorySides     RecipeCategory = "SIDES"
	RecipeCategoryBreakfast RecipeCategory = "BREAKFAST"
	RecipeCategoryDesserts  RecipeCategory = "DESSERTS"
)

func (r RecipeCategory) Valid() bool {
	switch r {
	case RecipeCategoryMains, RecipeCategorySoups, RecipeCategoryPasta, RecipeCategorySides, RecipeCategoryBreakfast, RecipeCategoryDesserts:
		return true
	}
	return false
}

type RecipeDifficulty string

const (
	RecipeDifficultyEasy     RecipeDifficulty = "EASY"
	RecipeDifficultyMedium   RecipeDifficulty = "MEDIUM"
	RecipeDifficultyAdvanced RecipeDifficulty = "ADVANCED"
)

func (r RecipeDifficulty) Valid() bool {
	switch r {
	case RecipeDifficultyEasy, RecipeDifficultyMedium, RecipeDifficultyAdvanced:
		return true
	}
	return false
}

type RecipeStatus string

const (
	RecipeStatusDraft     RecipeStatus = "DRAFT"
	RecipeStatusPublished RecipeStatus = "PUBLISHED"
	RecipeStatusArchived  RecipeStatus = "ARCHIVED"
)

func (r RecipeStatus) Valid() bool {
	switch r {
	case RecipeStatusDraft, RecipeStatusPublished, RecipeStatusArchived:
		return true
	}
	return false
}

var RecipeStatusTransitions = map[RecipeStatus][]RecipeStatus{
	RecipeStatusDraft:     {RecipeStatusPublished},
	RecipeStatusPublished: {RecipeStatusDraft, RecipeStatusArchived},
}

func (r RecipeStatus) CanTransition(to RecipeStatus) bool {
	allowed, ok := RecipeStatusTransitions[r]
	if !ok {
		return false
	}
	for _, a := range allowed {
		if a == to {
			return true
		}
	}
	return false
}

type Recipe struct {
	ID          string           ` + "`" + `gorm:"primaryKey;column:id;type:varchar(255)" json:"id"` + "`" + `
	Slug        string           ` + "`" + `gorm:"uniqueIndex;column:slug;type:varchar(255);not null" json:"slug"` + "`" + `
	Title       string           ` + "`" + `gorm:"column:title;type:varchar(255);not null" json:"title"` + "`" + `
	Summary     string           ` + "`" + `gorm:"column:summary;type:text" json:"summary"` + "`" + `
	Category    RecipeCategory   ` + "`" + `gorm:"index;column:category;type:varchar(32);not null" json:"category"` + "`" + `
	Difficulty  RecipeDifficulty ` + "`" + `gorm:"index;column:difficulty;type:varchar(32);not null" json:"difficulty"` + "`" + `
	Tags        string           ` + "`" + `gorm:"column:tags;type:varchar(255)" json:"tags"` + "`" + `
	PrepMinutes int64            ` + "`" + `gorm:"column:prep_minutes;type:bigint" json:"prep_minutes"` + "`" + `
	CookMinutes int64            ` + "`" + `gorm:"column:cook_minutes;type:bigint" json:"cook_minutes"` + "`" + `
	Servings    int64            ` + "`" + `gorm:"column:servings;type:bigint" json:"servings"` + "`" + `
	Image       string           ` + "`" + `gorm:"column:image;type:varchar(500)" json:"image"` + "`" + `
	Status      RecipeStatus     ` + "`" + `gorm:"index;column:status;type:varchar(32);not null" json:"status"` + "`" + `
	Created     time.Time        ` + "`" + `gorm:"autoCreateTime;column:created;type:timestamptz" json:"created"` + "`" + `
	Updated     time.Time        ` + "`" + `gorm:"autoUpdateTime;column:updated;type:timestamptz" json:"updated"` + "`" + `

	Ingredients []Ingredient ` + "`" + `gorm:"foreignKey:RecipeID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"ingredients,omitempty"` + "`" + `
	Steps       []Step       ` + "`" + `gorm:"foreignKey:RecipeID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"steps,omitempty"` + "`" + `
}

func (Recipe) TableName() string { return "recipes" }

func (r *Recipe) BeforeCreate(tx *gorm.DB) error {
	if r.ID == "" {
		r.ID = cuid.New()
	}
	if r.Status == "" {
		r.Status = RecipeStatusDraft
	}
	return nil
}
`,
		"ingredient.go": `package types

import (
	"github.com/lucsky/cuid"
	"gorm.io/gorm"
)

type Ingredient struct {
	ID       string  ` + "`" + `gorm:"primaryKey;column:id;type:varchar(255)" json:"id"` + "`" + `
	RecipeID string  ` + "`" + `gorm:"index;column:recipe_id;type:varchar(255);not null" json:"recipe_id"` + "`" + `
	Position int64   ` + "`" + `gorm:"column:position;type:bigint" json:"position"` + "`" + `
	Quantity float64 ` + "`" + `gorm:"column:quantity;type:double precision" json:"quantity"` + "`" + `
	Unit     string  ` + "`" + `gorm:"column:unit;type:varchar(32)" json:"unit"` + "`" + `
	Name     string  ` + "`" + `gorm:"column:name;type:varchar(255);not null" json:"name"` + "`" + `
	Note     string  ` + "`" + `gorm:"column:note;type:varchar(255)" json:"note"` + "`" + `
}

func (Ingredient) TableName() string { return "ingredients" }

func (i *Ingredient) BeforeCreate(tx *gorm.DB) error {
	if i.ID == "" {
		i.ID = cuid.New()
	}
	return nil
}
`,
		"step.go": `package types

import (
	"github.com/lucsky/cuid"
	"gorm.io/gorm"
)

type Step struct {
	ID           string ` + "`" + `gorm:"primaryKey;column:id;type:varchar(255)" json:"id"` + "`" + `
	RecipeID     string ` + "`" + `gorm:"index;column:recipe_id;type:varchar(255);not null" json:"recipe_id"` + "`" + `
	Position     int64  ` + "`" + `gorm:"column:position;type:bigint" json:"position"` + "`" + `
	Text         string ` + "`" + `gorm:"column:text;type:text;not null" json:"text"` + "`" + `
	TimerSeconds int64  ` + "`" + `gorm:"column:timer_seconds;type:bigint" json:"timer_seconds"` + "`" + `
}

func (Step) TableName() string { return "steps" }

func (s *Step) BeforeCreate(tx *gorm.DB) error {
	if s.ID == "" {
		s.ID = cuid.New()
	}
	return nil
}
`,
		"course.go": `package types

import (
	"time"

	"github.com/lucsky/cuid"
	"gorm.io/gorm"
)

type CourseLevel string

const (
	CourseLevelBeginner     CourseLevel = "BEGINNER"
	CourseLevelIntermediate CourseLevel = "INTERMEDIATE"
	CourseLevelAdvanced     CourseLevel = "ADVANCED"
)

func (c CourseLevel) Valid() bool {
	switch c {
	case CourseLevelBeginner, CourseLevelIntermediate, CourseLevelAdvanced:
		return true
	}
	return false
}

type CourseStatus string

const (
	CourseStatusDraft     CourseStatus = "DRAFT"
	CourseStatusPublished CourseStatus = "PUBLISHED"
	CourseStatusArchived  CourseStatus = "ARCHIVED"
)

func (c CourseStatus) Valid() bool {
	switch c {
	case CourseStatusDraft, CourseStatusPublished, CourseStatusArchived:
		return true
	}
	return false
}

var CourseStatusTransitions = map[CourseStatus][]CourseStatus{
	CourseStatusDraft:     {CourseStatusPublished},
	CourseStatusPublished: {CourseStatusDraft, CourseStatusArchived},
}

func (c CourseStatus) CanTransition(to CourseStatus) bool {
	allowed, ok := CourseStatusTransitions[c]
	if !ok {
		return false
	}
	for _, a := range allowed {
		if a == to {
			return true
		}
	}
	return false
}

type Course struct {
	ID              string       ` + "`" + `gorm:"primaryKey;column:id;type:varchar(255)" json:"id"` + "`" + `
	Slug            string       ` + "`" + `gorm:"uniqueIndex;column:slug;type:varchar(255);not null" json:"slug"` + "`" + `
	Title           string       ` + "`" + `gorm:"column:title;type:varchar(255);not null" json:"title"` + "`" + `
	Summary         string       ` + "`" + `gorm:"column:summary;type:text" json:"summary"` + "`" + `
	Level           CourseLevel  ` + "`" + `gorm:"index;column:level;type:varchar(32);not null" json:"level"` + "`" + `
	Topic           string       ` + "`" + `gorm:"index;column:topic;type:varchar(64)" json:"topic"` + "`" + `
	DurationMinutes int64        ` + "`" + `gorm:"column:duration_minutes;type:bigint" json:"duration_minutes"` + "`" + `
	Image           string       ` + "`" + `gorm:"column:image;type:varchar(500)" json:"image"` + "`" + `
	Status          CourseStatus ` + "`" + `gorm:"index;column:status;type:varchar(32);not null" json:"status"` + "`" + `
	Created         time.Time    ` + "`" + `gorm:"autoCreateTime;column:created;type:timestamptz" json:"created"` + "`" + `
	Updated         time.Time    ` + "`" + `gorm:"autoUpdateTime;column:updated;type:timestamptz" json:"updated"` + "`" + `

	Lessons []Lesson ` + "`" + `gorm:"foreignKey:CourseID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"lessons,omitempty"` + "`" + `
}

func (Course) TableName() string { return "courses" }

func (c *Course) BeforeCreate(tx *gorm.DB) error {
	if c.ID == "" {
		c.ID = cuid.New()
	}
	if c.Status == "" {
		c.Status = CourseStatusDraft
	}
	return nil
}
`,
		"lesson.go": `package types

import (
	"github.com/lucsky/cuid"
	"gorm.io/gorm"
)

type Lesson struct {
	ID              string ` + "`" + `gorm:"primaryKey;column:id;type:varchar(255)" json:"id"` + "`" + `
	CourseID        string ` + "`" + `gorm:"index;column:course_id;type:varchar(255);not null" json:"course_id"` + "`" + `
	Slug            string ` + "`" + `gorm:"index;column:slug;type:varchar(255);not null" json:"slug"` + "`" + `
	Position        int64  ` + "`" + `gorm:"column:position;type:bigint" json:"position"` + "`" + `
	Title           string ` + "`" + `gorm:"column:title;type:varchar(255);not null" json:"title"` + "`" + `
	Body            string ` + "`" + `gorm:"column:body;type:text" json:"body"` + "`" + `
	Takeaway        string ` + "`" + `gorm:"column:takeaway;type:text" json:"takeaway"` + "`" + `
	Exercise        string ` + "`" + `gorm:"column:exercise;type:text" json:"exercise"` + "`" + `
	DurationMinutes int64  ` + "`" + `gorm:"column:duration_minutes;type:bigint" json:"duration_minutes"` + "`" + `
}

func (Lesson) TableName() string { return "lessons" }

func (l *Lesson) BeforeCreate(tx *gorm.DB) error {
	if l.ID == "" {
		l.ID = cuid.New()
	}
	return nil
}
`,
		"post.go": `package types

import (
	"time"

	"github.com/lucsky/cuid"
	"gorm.io/gorm"
)

type PostCategory string

const (
	PostCategoryTechniques       PostCategory = "TECHNIQUES"
	PostCategoryIngredients      PostCategory = "INGREDIENTS"
	PostCategoryKitchenEquipment PostCategory = "KITCHEN-EQUIPMENT"
	PostCategoryTroubleshooting  PostCategory = "TROUBLESHOOTING"
)

func (p PostCategory) Valid() bool {
	switch p {
	case PostCategoryTechniques, PostCategoryIngredients, PostCategoryKitchenEquipment, PostCategoryTroubleshooting:
		return true
	}
	return false
}

type PostStatus string

const (
	PostStatusDraft     PostStatus = "DRAFT"
	PostStatusPublished PostStatus = "PUBLISHED"
	PostStatusArchived  PostStatus = "ARCHIVED"
)

func (p PostStatus) Valid() bool {
	switch p {
	case PostStatusDraft, PostStatusPublished, PostStatusArchived:
		return true
	}
	return false
}

var PostStatusTransitions = map[PostStatus][]PostStatus{
	PostStatusDraft:     {PostStatusPublished},
	PostStatusPublished: {PostStatusDraft, PostStatusArchived},
}

func (p PostStatus) CanTransition(to PostStatus) bool {
	allowed, ok := PostStatusTransitions[p]
	if !ok {
		return false
	}
	for _, a := range allowed {
		if a == to {
			return true
		}
	}
	return false
}

type Post struct {
	ID          string       ` + "`" + `gorm:"primaryKey;column:id;type:varchar(255)" json:"id"` + "`" + `
	Slug        string       ` + "`" + `gorm:"uniqueIndex;column:slug;type:varchar(255);not null" json:"slug"` + "`" + `
	Title       string       ` + "`" + `gorm:"column:title;type:varchar(255);not null" json:"title"` + "`" + `
	Excerpt     string       ` + "`" + `gorm:"column:excerpt;type:text" json:"excerpt"` + "`" + `
	Body        string       ` + "`" + `gorm:"column:body;type:text" json:"body"` + "`" + `
	Category    PostCategory ` + "`" + `gorm:"index;column:category;type:varchar(32);not null" json:"category"` + "`" + `
	Tags        string       ` + "`" + `gorm:"column:tags;type:varchar(255)" json:"tags"` + "`" + `
	Cover       string       ` + "`" + `gorm:"column:cover;type:varchar(500)" json:"cover"` + "`" + `
	ReadMinutes int64        ` + "`" + `gorm:"column:read_minutes;type:bigint" json:"read_minutes"` + "`" + `
	Author      string       ` + "`" + `gorm:"column:author;type:varchar(255)" json:"author"` + "`" + `
	AuthorID    string       ` + "`" + `gorm:"index;column:author_id;type:varchar(255)" json:"-"` + "`" + `
	Status      PostStatus   ` + "`" + `gorm:"index;column:status;type:varchar(32);not null" json:"status"` + "`" + `
	Created     time.Time    ` + "`" + `gorm:"autoCreateTime;column:created;type:timestamptz" json:"created"` + "`" + `
	Updated     time.Time    ` + "`" + `gorm:"autoUpdateTime;column:updated;type:timestamptz" json:"updated"` + "`" + `
}

func (Post) TableName() string { return "posts" }

func (p *Post) BeforeCreate(tx *gorm.DB) error {
	if p.ID == "" {
		p.ID = cuid.New()
	}
	if p.Status == "" {
		p.Status = PostStatusDraft
	}
	return nil
}
`,
		"types_test.go": `package types

import (
	"encoding/json"
	"testing"
)

func TestEnums(t *testing.T) {
	if !RecipeCategoryMains.Valid() {
		t.Error("expected MAINS to be valid")
	}
	if RecipeCategory("UNKNOWN").Valid() {
		t.Error("expected UNKNOWN to be invalid")
	}

	if !RecipeDifficultyEasy.Valid() {
		t.Error("expected EASY to be valid")
	}
	if RecipeDifficulty("").Valid() {
		t.Error("expected empty string to be invalid")
	}

	if !CourseLevelBeginner.Valid() {
		t.Error("expected BEGINNER to be valid")
	}
	if CourseLevel("foo").Valid() {
		t.Error("expected foo to be invalid")
	}
	
	if !PostCategoryKitchenEquipment.Valid() {
		t.Error("expected KITCHEN-EQUIPMENT to be valid")
	}
	if PostCategory("BLA").Valid() {
		t.Error("expected BLA to be invalid")
	}
}

func TestWorkflows(t *testing.T) {
	if !RecipeStatusDraft.CanTransition(RecipeStatusPublished) {
		t.Error("DRAFT should transition to PUBLISHED")
	}
	if RecipeStatusDraft.CanTransition(RecipeStatusArchived) {
		t.Error("DRAFT should not transition to ARCHIVED")
	}
	if RecipeStatusArchived.CanTransition(RecipeStatusDraft) {
		t.Error("ARCHIVED should not transition to DRAFT")
	}
	if RecipeStatus("foo").CanTransition(RecipeStatusDraft) {
		t.Error("invalid status should not transition")
	}
}

func TestUserRoles(t *testing.T) {
	u := User{
		Roles: []UserRole{
			{Role: &Role{Name: "admin", Permissions: []Permission{{Name: "users.manage"}}}},
		},
	}
	if !u.HasRole("admin") {
		t.Error("expected user to have admin role")
	}
	if u.HasRole("editor") {
		t.Error("expected user not to have editor role")
	}
	if !u.HasPermission("users.manage") {
		t.Error("expected user to have users.manage permission")
	}
	if u.HasPermission("recipes.create") {
		t.Error("expected user not to have recipes.create permission")
	}

	uEmpty := User{}
	if uEmpty.HasRole("admin") {
		t.Error("empty user should not have role")
	}
	if uEmpty.HasPermission("users.manage") {
		t.Error("empty user should not have permission")
	}
}

func TestBeforeCreate(t *testing.T) {
	u := User{}
	u.BeforeCreate(nil)
	if u.ID == "" {
		t.Error("expected ID to be set")
	}

	r := Recipe{ID: "existing"}
	r.BeforeCreate(nil)
	if r.ID != "existing" {
		t.Error("expected ID to be kept")
	}
	if r.Status != RecipeStatusDraft {
		t.Error("expected default status to be DRAFT")
	}
}

func TestHiddenField(t *testing.T) {
	p := Post{AuthorID: "secret"}
	data, _ := json.Marshal(p)
	if strings.Contains(string(data), "secret") {
		t.Error("expected hidden field to be omitted from JSON")
	}
}
`,
		"tygo.yaml": `packages:
  - path: "github.com/mateothegreat/chefanna-types"
    output_path: "dist/types.ts"
    type_mappings:
      time.Time: "string"
`,
		"makefile": `.PHONY: dist

dist:
	@if ! command -v tygo &> /dev/null; then go install github.com/gzuidhof/tygo@latest; fi
	tygo generate
`,
	}

	for name, content := range files {
		err := os.WriteFile("/Users/mateo/workspace/chefanna.co/restskill/types/"+name, []byte(content), 0644)
		if err != nil {
			panic(err)
		}
	}
	fmt.Println("wrote types files")
}
