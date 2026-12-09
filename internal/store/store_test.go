package store

import (
	"errors"
	"path/filepath"
	"testing"
)

func openTestStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "drafts.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func TestDraftLifecycle(t *testing.T) {
	s := openTestStore(t)

	id, err := s.InsertDraft("body v1", "an article", "glm-5.3-flash", "rules-v1")
	if err != nil {
		t.Fatal(err)
	}
	d, err := s.GetDraft(id)
	if err != nil {
		t.Fatal(err)
	}
	if d.State != StateNew {
		t.Errorf("new draft state = %s, want new", d.State)
	}

	if err := s.Approve(id); err != nil {
		t.Fatalf("approve from new should be allowed: %v", err)
	}
	if err := s.MarkPublished(id, "urn:li:share:1"); err != nil {
		t.Fatalf("MarkPublished: %v", err)
	}
	d, _ = s.GetDraft(id)
	if d.State != StatePublished || d.PostID != "urn:li:share:1" {
		t.Errorf("published draft = %+v", d)
	}
}

func TestPublishRequiresApproved(t *testing.T) {
	s := openTestStore(t)
	id, _ := s.InsertDraft("body", "src", "m", "r")

	err := s.MarkPublished(id, "urn:li:share:2")
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("publishing a new draft should be an invalid transition, got: %v", err)
	}
}

func TestPublishedDraftIsImmutable(t *testing.T) {
	s := openTestStore(t)
	id, _ := s.InsertDraft("body", "src", "m", "r")
	_ = s.Approve(id)
	_ = s.MarkPublished(id, "urn:1")

	err := s.SetBody(id, "edited after publish")
	if !errors.Is(err, ErrInvalidTransition) {
		t.Errorf("editing a published draft should fail, got: %v", err)
	}
}

func TestListDraftsNewestFirst(t *testing.T) {
	s := openTestStore(t)
	first, _ := s.InsertDraft("first", "s", "m", "r")
	second, _ := s.InsertDraft("second", "s", "m", "r")

	drafts, err := s.ListDrafts()
	if err != nil {
		t.Fatal(err)
	}
	if len(drafts) != 2 {
		t.Fatalf("drafts = %d, want 2", len(drafts))
	}
	if drafts[0].ID != second || drafts[1].ID != first {
		t.Errorf("order = [%d %d], want newest first", drafts[0].ID, drafts[1].ID)
	}
}

func TestGetDraftMissing(t *testing.T) {
	s := openTestStore(t)
	_, err := s.GetDraft(999)
	if err == nil {
		t.Error("missing draft should error")
	}
}

func TestReopenPublishedDraft(t *testing.T) {
	s := openTestStore(t)
	id, err := s.InsertDraft("body", "src", "model", "v3")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.Approve(id); err != nil {
		t.Fatal(err)
	}
	if err := s.MarkPublished(id, "urn:li:share:1"); err != nil {
		t.Fatal(err)
	}
	if err := s.Reopen(id); err != nil {
		t.Fatal(err)
	}
	d, err := s.GetDraft(id)
	if err != nil {
		t.Fatal(err)
	}
	if d.State != StateApproved || d.PostID != "" {
		t.Fatalf("state=%s postID=%q", d.State, d.PostID)
	}
}

func TestSetBodyPersistsText(t *testing.T) {
	s := openTestStore(t)
	id, err := s.InsertDraft("before", "src", "model", "v3")
	if err != nil {
		t.Fatal(err)
	}
	if err := s.SetBody(id, "after"); err != nil {
		t.Fatal(err)
	}
	d, err := s.GetDraft(id)
	if err != nil {
		t.Fatal(err)
	}
	if d.Body != "after" || d.State != StateEdited {
		t.Fatalf("body=%q state=%s", d.Body, d.State)
	}
}
