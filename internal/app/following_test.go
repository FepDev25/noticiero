package app

import (
	"encoding/json"
	"mi-noticiero/internal/domain"
	"testing"
)

func TestFollowFacadeCreatesEditsAndDeletesWithRevisions(t *testing.T) {
	s := serviceForTest(t)
	f, err := s.PutFollow(domain.Follow{Name: "Guild Wars 2", Scope: "games", Enabled: true, Matchers: []domain.FollowMatcher{{SourceID: "s", Rule: domain.Rule{Terms: []string{"guild wars 2"}}}}})
	if err != nil || f.ID == "" {
		t.Fatalf("create %+v %v", f, err)
	}
	b, err := s.Bootstrap()
	if err != nil || len(b.Follows) != 1 || b.FeatureCategories["games"] == "" {
		t.Fatalf("bootstrap %+v %v", b, err)
	}
	revision := b.Revision
	if err = s.SetFollowEnabled(f.ID, false); err != nil {
		t.Fatal(err)
	}
	b, err = s.Bootstrap()
	if err != nil || b.Follows[0].Enabled || b.Revision <= revision {
		t.Fatalf("disable %+v %v", b, err)
	}
	raw, _ := json.Marshal(f)
	response := s.Dispatch(`{"id":1,"method":"putFollow","args":` + string(raw) + `}`)
	var r Response
	if err = json.Unmarshal([]byte(response), &r); err != nil || r.Error != "" {
		t.Fatal(response, err)
	}
	if err = s.DeleteFollow(f.ID); err != nil {
		t.Fatal(err)
	}
	b, _ = s.Bootstrap()
	if len(b.Follows) != 0 {
		t.Fatal("not deleted")
	}
}
func TestFollowFacadeRejectsInvalidInputWithoutPartialCategory(t *testing.T) {
	s := serviceForTest(t)
	if _, err := s.PutFollow(domain.Follow{Name: "Bad", Scope: "games", Enabled: true, Matchers: []domain.FollowMatcher{{SourceID: "missing"}}}); err == nil {
		t.Fatal("unknown source accepted")
	}
	if _, err := s.PutFollow(domain.Follow{Name: "Bad", Scope: "games", OfficialURL: "javascript:bad"}); err == nil {
		t.Fatal("bad URL accepted")
	}
	if _, err := s.PutFollow(domain.Follow{Name: "Bad", Scope: "games", Matchers: []domain.FollowMatcher{{SourceID: "s", Rule: domain.Rule{Paths: []string{"https://not-a-path"}}}}}); err == nil {
		t.Fatal("bad section accepted")
	}
	b, err := s.Bootstrap()
	if err != nil || len(b.Follows) != 0 || len(b.Categories) != 1 {
		t.Fatalf("partial save %+v %v", b, err)
	}
}
