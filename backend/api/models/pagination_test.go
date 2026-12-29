package models

import (
	"testing"

	"github.com/jinzhu/gorm"
	_ "github.com/jinzhu/gorm/dialects/sqlite"
)

func TestSheetListPagination(t *testing.T) {
	db, err := gorm.Open("sqlite3", ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	db.DB().SetMaxOpenConns(1)
	if err := db.AutoMigrate(&Sheet{}).Error; err != nil {
		t.Fatal(err)
	}
	for name, composer := range map[string]string{"a": "bach", "b": "bach", "c": "mozart"} {
		if err := db.Create(&Sheet{SafeSheetName: name, SafeComposer: composer}).Error; err != nil {
			t.Fatal(err)
		}
	}

	for _, tc := range []struct {
		name, composer string
		page, limit    int
		total, pages   int
		wantNames      string
	}{
		{"filtered second page", "bach", 2, 1, 2, 2, "b"},
		{"missing composer", "absent", 1, 1, 0, 0, ""},
		{"unfiltered second page", "", 2, 2, 3, 2, "c"},
		{"default limit", "", 1, 0, 3, 1, "abc"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			result, err := (&Sheet{}).List(db, Pagination{Limit: tc.limit, Page: tc.page, Sort: "safe_sheet_name asc"}, tc.composer)
			if err != nil {
				t.Fatal(err)
			}
			if result.TotalRows != int64(tc.total) || result.TotalPages != tc.pages {
				t.Errorf("got %d rows and %d pages, want %d rows and %d pages", result.TotalRows, result.TotalPages, tc.total, tc.pages)
			}
			var names string
			for _, sheet := range result.Rows.([]*Sheet) {
				names += sheet.SafeSheetName
			}
			if names != tc.wantNames {
				t.Errorf("got sheets %q, want %q", names, tc.wantNames)
			}
		})
	}
}
