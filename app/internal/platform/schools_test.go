package platform

import (
	"context"
	"learning-setu/app/internal/identity"
	"learning-setu/app/internal/store"
	"testing"
)

func TestSchoolsAuthorizationAndIsolation(t *testing.T) {
	a, r, _ := fixture(t)
	ctx := context.Background()
	u := identity.Accounts[2]
	tenant := active(t, a, u)
	other := active(t, a, identity.Accounts[3])
	input := Doc{"name": " New School ", "block": " Block A ", "district": "District A", "state": "State A", "orgId": other.ID()}
	school, err := a.CreateSchool(ctx, u, tenant, input)
	must(t, err)
	if s(school, "name") != "New School" || s(school, "block") != "Block A" || s(school, "orgId") != tenant.ID() {
		t.Fatal("incorrect school scope or normalization")
	}
	for _, role := range []string{"ASSESSOR", "VIEWER"} {
		restricted := tenant
		restricted.Member = store.Clone(tenant.Member)
		restricted.Member["role"] = role
		if _, err = a.CreateSchool(ctx, u, restricted, input); status(err) != 403 {
			t.Fatal("nonadmin created school")
		}
		if _, err = a.Schools(ctx, restricted); err != nil {
			t.Fatal("member cannot read schools")
		}
	}
	for _, key := range []string{"name", "block", "district", "state"} {
		invalid := store.Clone(input)
		invalid[key] = " "
		if _, err = a.CreateSchool(ctx, u, tenant, invalid); status(err) != 422 {
			t.Fatal("missing school field accepted", key)
		}
	}
	foreign, err := a.CreateSchool(ctx, identity.Accounts[3], other, input)
	must(t, err)
	student := Doc{"name": "Learner", "age": 8, "className": "3", "schoolId": foreign["sk"]}
	if _, err = a.CreateStudent(ctx, identity.Accounts[4], teacherTenant(t, a, tenant), Doc{"student": student, "consent": consent()}); status(err) != 422 {
		t.Fatal("foreign school accepted")
	}
	delete(student, "schoolId")
	if _, err = a.CreateStudent(ctx, identity.Accounts[4], teacherTenant(t, a, tenant), Doc{"student": student, "consent": consent()}); status(err) != 422 {
		t.Fatal("missing school accepted")
	}
	student["schoolId"] = school["sk"]
	student["schoolName"] = "Forged name"
	created, err := a.CreateStudent(ctx, identity.Accounts[4], teacherTenant(t, a, tenant), Doc{"student": student, "consent": consent()})
	must(t, err)
	if s(created, "schoolName") != "New School" || s(created, "schoolId") != s(school, "sk") {
		t.Fatal("student did not use authoritative school")
	}
	list, err := a.Schools(ctx, tenant)
	must(t, err)
	for _, item := range list["items"].([]Doc) {
		if s(item, "orgId") != tenant.ID() {
			t.Fatal("school list crossed tenants")
		}
	}
	org, err := r.Get(ctx, a.Config.ControlTable, "ORG", tenant.ID())
	must(t, err)
	org["state"] = "SUSPENDED"
	must(t, r.Commit(ctx, a.put(org)))
	if _, err = a.CreateSchool(ctx, u, tenant, input); err != store.ErrConflict {
		t.Fatal("stale administrator write accepted", err)
	}
}

func TestSchoolEditAndDeleteProtectLinkedStudents(t *testing.T) {
	a, _, _ := fixture(t)
	ctx := context.Background()
	adminUser, teacherUser := identity.Accounts[2], identity.Accounts[4]
	tenant := active(t, a, adminUser)
	teacher := teacherTenant(t, a, tenant)
	school, err := a.CreateSchool(ctx, adminUser, tenant, Doc{"name": "Old School", "block": "B", "district": "D", "state": "S"})
	must(t, err)
	id := s(school, "sk")
	input := Doc{"name": "Renamed School", "block": "New Block", "district": "D", "state": "S"}
	if _, err := a.UpdateSchool(ctx, teacherUser, teacher, id, input); status(err) != 403 {
		t.Fatal("teacher edited school")
	}
	if err := a.DeleteSchool(ctx, teacherUser, teacher, id); status(err) != 403 {
		t.Fatal("teacher deleted school")
	}
	if _, err := a.UpdateSchool(ctx, adminUser, tenant, id, Doc{"name": " ", "block": "B", "district": "D", "state": "S"}); status(err) != 422 {
		t.Fatal("invalid school edit accepted")
	}
	updated, err := a.UpdateSchool(ctx, adminUser, tenant, id, input)
	must(t, err)
	if s(updated, "name") != "Renamed School" || s(updated, "block") != "New Block" || s(updated, "sk") != id {
		t.Fatal("school edit did not preserve identity and update fields")
	}
	student, err := a.CreateStudent(ctx, teacherUser, teacher, Doc{"student": Doc{"name": "Reader", "age": 8, "className": "3", "schoolId": id}, "consent": consent()})
	must(t, err)
	_, err = a.UpdateSchool(ctx, adminUser, tenant, id, Doc{"name": "Final School", "block": "New Block", "district": "D", "state": "S"})
	must(t, err)
	current, err := a.Student(ctx, tenant, s(student, "sk"))
	must(t, err)
	if s(current, "schoolName") != "Final School" {
		t.Fatal("student did not show current school name")
	}
	progress, err := a.ReadingProgress(ctx, tenant, "english", "30")
	must(t, err)
	learners := progress["students"].([]Doc)
	if len(learners) != 1 || s(learners[0], "schoolName") != "Final School" {
		t.Fatal("progress did not show current school name")
	}
	if err := a.DeleteSchool(ctx, adminUser, tenant, id); status(err) != 409 {
		t.Fatal("linked school was deleted")
	}
	if _, err := a.school(ctx, tenant, id); err != nil {
		t.Fatal("blocked deletion left the school unavailable", err)
	}
	other, err := a.CreateSchool(ctx, adminUser, tenant, Doc{"name": "Other School", "block": "B", "district": "D", "state": "S"})
	must(t, err)
	_, err = a.Privacy(ctx, teacherUser, teacher, Doc{"kind": "correct", "studentId": student["sk"], "correction": Doc{"name": "Reader", "age": 8, "className": "3", "schoolId": other["sk"]}})
	must(t, err)
	must(t, a.DeleteSchool(ctx, adminUser, tenant, id))
	if _, err := a.organizationSchool(ctx, tenant, id); status(err) != 404 {
		t.Fatal("deleted school remains accessible")
	}
	if _, err := a.UpdateSchool(ctx, adminUser, tenant, id, input); status(err) != 404 {
		t.Fatal("deleted school could be edited")
	}
	foreign := active(t, a, identity.Accounts[3])
	if _, err := a.UpdateSchool(ctx, identity.Accounts[3], foreign, s(other, "sk"), input); status(err) != 404 {
		t.Fatal("school edit crossed organizations")
	}
	if err := a.DeleteSchool(ctx, identity.Accounts[3], foreign, s(other, "sk")); status(err) != 404 {
		t.Fatal("school deletion crossed organizations")
	}
}
