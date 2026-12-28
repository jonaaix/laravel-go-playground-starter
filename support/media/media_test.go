package media_test

import (
	"testing"

	"app/support/media"
)

func TestADirectoryIsBuiltFromTheRecordAndTheSalt(t *testing.T) {
	directory, err := media.NewLibrary("testing", "test-salt").Directory("gads_campaigns", 7)
	if err != nil {
		t.Fatal(err)
	}
	if want := "testing/gads_campaigns/64/e2/da/655c8ff782685a897866622b52"; directory != want {
		t.Errorf("directory = %q, want %q", directory, want)
	}

	other, err := media.NewLibrary("testing", "another-salt").Directory("gads_campaigns", 7)
	if err != nil {
		t.Fatal(err)
	}
	if other == directory {
		t.Error("the directory does not depend on the salt")
	}
}

func TestADirectoryNeedsASaltAndAStoredRecord(t *testing.T) {
	if directory, err := media.NewLibrary("testing", "").Directory("users", 7); err == nil {
		t.Errorf("without a salt the directory is %q", directory)
	}
	if directory, err := media.NewLibrary("testing", "test-salt").Directory("users", 0); err == nil {
		t.Errorf("without a record the directory is %q", directory)
	}
}
