package types

import (
	"encoding/json"
	"strings"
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
