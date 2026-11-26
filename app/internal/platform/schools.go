package platform

import (
	"context"
	"github.com/google/uuid"
	"learning-setu/app/internal/identity"
	"learning-setu/app/internal/store"
	"sort"
	"strings"
)

// Schools live in the organization's dedicated DynamoDB table.
func (a *Service) Schools(ctx context.Context, t Tenant) (Doc, error) {
	items, err := a.Repo.Query(ctx, t.Table, "SCHOOL", false)
	if err != nil {
		return nil, err
	}
	out := []Doc{}
	for _, school := range items {
		if s(school, "orgId") == t.ID() {
			out = append(out, school)
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(s(out[i], "name")) < strings.ToLower(s(out[j], "name")) })
	return Doc{"items": out}, nil
}
func (a *Service) CreateSchool(ctx context.Context, u identity.User, t Tenant, input Doc) (Doc, error) {
	if err := admin(t); err != nil {
		return nil, err
	}
	school := Doc{"pk": "SCHOOL", "sk": uuid.NewString(), "orgId": t.ID(), "createdAt": now(), "createdBy": u.Sub}
	if err := setSchoolFields(school, input); err != nil {
		return nil, err
	}
	writes := append(a.guards(t), store.Put(t.Table, school), a.put(audit(t.ID(), u.Sub, "SCHOOL_CREATED", s(school, "sk"))))
	return school, a.Repo.Commit(ctx, writes...)
}
func setSchoolFields(school, input Doc) error {
	for _, key := range []string{"name", "block", "district", "state"} {
		value := strings.TrimSpace(s(input, key))
		if value == "" || len(value) > 200 {
			return fail(422, "Enter "+key+" (up to 200 characters)")
		}
		school[key] = value
	}
	return nil
}
func (a *Service) organizationSchool(ctx context.Context, t Tenant, id string) (Doc, error) {
	if id == "" || len(id) > 64 {
		return nil, fail(404, "School not found")
	}
	school, err := a.Repo.Get(ctx, t.Table, "SCHOOL", id)
	if err != nil {
		return nil, err
	}
	if school == nil || s(school, "orgId") != t.ID() {
		return nil, fail(404, "School not found")
	}
	return school, nil
}
func (a *Service) UpdateSchool(ctx context.Context, u identity.User, t Tenant, id string, input Doc) (Doc, error) {
	if err := admin(t); err != nil {
		return nil, err
	}
	school, err := a.organizationSchool(ctx, t, id)
	if err != nil {
		return nil, err
	}
	delete(school, "deleting")
	if err := setSchoolFields(school, input); err != nil {
		return nil, err
	}
	writes := append(a.guards(t), store.Put(t.Table, school), a.put(audit(t.ID(), u.Sub, "SCHOOL_UPDATED", id)))
	return school, a.Repo.Commit(ctx, writes...)
}
func (a *Service) DeleteSchool(ctx context.Context, u identity.User, t Tenant, id string) error {
	if err := admin(t); err != nil {
		return err
	}
	school, err := a.organizationSchool(ctx, t, id)
	if err != nil {
		return err
	}
	if !b(school, "deleting") {
		school["deleting"] = true
		if err := a.Repo.Commit(ctx, append(a.guards(t), store.Put(t.Table, school))...); err != nil {
			return err
		}
		school, err = a.organizationSchool(ctx, t, id)
		if err != nil {
			return err
		}
	}
	students, err := a.Repo.QueryFields(ctx, t.Table, "STUDENT", false, []string{"orgId", "schoolId"})
	if err != nil {
		return err
	}
	for _, student := range students {
		if s(student, "orgId") == t.ID() && s(student, "schoolId") == id {
			delete(school, "deleting")
			if err := a.Repo.Commit(ctx, append(a.guards(t), store.Put(t.Table, school))...); err != nil {
				return err
			}
			return fail(409, "Ask a teacher to move or delete students linked to this school before deleting it")
		}
	}
	writes := append(a.guards(t), store.Write{Table: t.Table, Item: school, Delete: true}, a.put(audit(t.ID(), u.Sub, "SCHOOL_DELETED", id)))
	return a.Repo.Commit(ctx, writes...)
}
func (a *Service) school(ctx context.Context, t Tenant, id string) (Doc, error) {
	if id == "" || len(id) > 64 {
		return nil, fail(422, "Select a school added by your organization administrator")
	}
	school, err := a.Repo.Get(ctx, t.Table, "SCHOOL", id)
	if err != nil {
		return nil, err
	}
	if school == nil || s(school, "orgId") != t.ID() || b(school, "deleting") {
		return nil, fail(422, "Select a school belonging to this organization")
	}
	return school, nil
}
