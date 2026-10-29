// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

//go:build wasix

package user

import (
	"slices"
	"testing"
)

func TestWasixUserDatabaseLookups(t *testing.T) {
	current, err := Current()
	if err != nil {
		t.Fatal(err)
	}
	byName, err := Lookup(current.Username)
	if err != nil {
		t.Fatal(err)
	}
	byID, err := LookupId(current.Uid)
	if err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string]*User{"Lookup": byName, "LookupId": byID} {
		if got.Uid != current.Uid || got.Gid != current.Gid || got.Username != current.Username {
			t.Errorf("%s = %+v, want current user %+v", name, got, current)
		}
	}

	groupByID, err := LookupGroupId(current.Gid)
	if err != nil {
		t.Fatal(err)
	}
	groupByName, err := LookupGroup(groupByID.Name)
	if err != nil {
		t.Fatal(err)
	}
	if *groupByName != *groupByID {
		t.Errorf("LookupGroup = %+v, want %+v", groupByName, groupByID)
	}
	groups, err := current.GroupIds()
	if err != nil {
		t.Fatal(err)
	}
	if !slices.Contains(groups, current.Gid) {
		t.Errorf("GroupIds = %q, missing primary group %q", groups, current.Gid)
	}
}
