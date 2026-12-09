package article

import (
	"strings"
	"testing"
)

const sample = `---
title: "Python: Reading check-digit codes"
date: 2026-11-20
description: "Barcodes and IBANs from degraded images."
og_image: "/images/check-digit-ocr-article.webp"
---

## Introduction

Body text.
`

func TestParseFrontmatter(t *testing.T) {
	a := Parse(sample)
	if a.Title != "Python: Reading check-digit codes" {
		t.Errorf("title = %q", a.Title)
	}
	if a.Description != "Barcodes and IBANs from degraded images." {
		t.Errorf("description = %q", a.Description)
	}
	if a.OGImage != "/images/check-digit-ocr-article.webp" {
		t.Errorf("og_image = %q", a.OGImage)
	}
	if !strings.Contains(a.Body, "## Introduction") {
		t.Errorf("body missing content: %q", a.Body)
	}
	if strings.Contains(a.Body, "og_image") {
		t.Error("frontmatter leaked into the body")
	}
}

func TestParseNoFrontmatter(t *testing.T) {
	a := Parse("# Just markdown\n\nNo frontmatter here.\n")
	if a.Title != "" || a.OGImage != "" {
		t.Errorf("unexpected fields: %+v", a)
	}
	if !strings.Contains(a.Body, "No frontmatter here.") {
		t.Errorf("body = %q", a.Body)
	}
}

func TestParseUnterminatedFrontmatter(t *testing.T) {
	// A missing closing delimiter must not drop the document: drafting the
	// whole file is safer than drafting nothing.
	in := "---\ntitle: broken\n\nBody that should survive.\n"
	a := Parse(in)
	if a.Title != "" {
		t.Errorf("title = %q, want empty for unterminated frontmatter", a.Title)
	}
	if !strings.Contains(a.Body, "Body that should survive.") {
		t.Errorf("body lost content: %q", a.Body)
	}
}
