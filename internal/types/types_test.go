package types

import "testing"

func TestUnescapeIfNeeded(t *testing.T) {
	cases := []struct {
		name string
		in   string
		want string
	}{
		{"empty", "", ""},
		{"plain", "abc", "abc"},
		{"space", "hello%20world", "hello world"},
		{"chinese", "%E4%B8%AD%E6%96%87", "中文"},
		{"plus-in-decoded", "a+b%20c", "a b c"}, // 含 % 时才解码，QueryUnescape 会把 + 当空格
		{"invalid-percent", "100%", ""},         // 非法转义 → 解码失败返回空串
		{"invalid-hex", "%ZZ", ""},              // 非法十六进制 → 空串
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := UnescapeIfNeeded(c.in); got != c.want {
				t.Errorf("UnescapeIfNeeded(%q) = %q, want %q", c.in, got, c.want)
			}
		})
	}
}

func TestNullableBoolUnmarshalJSON(t *testing.T) {
	tests := []struct {
		name      string
		data      string
		wantErr   bool
		wantSet   bool
		wantEmpty bool
		wantValue bool
	}{
		{"null", "null", false, false, true, false},
		{"empty", "", false, false, true, false},
		{"empty-string", `""`, false, false, true, false},
		{"true", "true", false, true, false, true},
		{"false", "false", false, true, false, false},
		{"number-error", "1", true, false, true, false},
		{"quoted-string-error", `"true"`, true, false, true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var nb NullableBool
			err := nb.UnmarshalJSON([]byte(tt.data))
			if (err != nil) != tt.wantErr {
				t.Fatalf("UnmarshalJSON err = %v, wantErr = %v", err, tt.wantErr)
			}
			if nb.Set != tt.wantSet {
				t.Errorf("Set = %v, want %v", nb.Set, tt.wantSet)
			}
			if nb.IsEmpty() != tt.wantEmpty {
				t.Errorf("IsEmpty = %v, want %v", nb.IsEmpty(), tt.wantEmpty)
			}
			if nb.Value() != tt.wantValue {
				t.Errorf("Value = %v, want %v", nb.Value(), tt.wantValue)
			}
		})
	}
}

func TestNullableBoolUnmarshalText(t *testing.T) {
	tests := []struct {
		in      string
		wantErr bool
		wantSet bool
		wantVal bool
	}{
		{"true", false, true, true},
		{"false", false, true, false},
		{"1", false, true, true}, // ParseBool 接受 "1"
		{"0", false, true, false},
		{"", false, false, false},
		{"null", false, false, false},
		{"abc", true, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			var nb NullableBool
			err := nb.UnmarshalText([]byte(tt.in))
			if (err != nil) != tt.wantErr {
				t.Fatalf("UnmarshalText(%q) err = %v, wantErr = %v", tt.in, err, tt.wantErr)
			}
			if nb.Set != tt.wantSet {
				t.Errorf("Set = %v, want %v", nb.Set, tt.wantSet)
			}
			if nb.Value() != tt.wantVal {
				t.Errorf("Value = %v, want %v", nb.Value(), tt.wantVal)
			}
		})
	}
}

func TestNullableBoolUnmarshalParam(t *testing.T) {
	tests := []struct {
		in      string
		wantErr bool
		wantSet bool
		wantVal bool
	}{
		{"true", false, true, true},
		{"false", false, true, false},
		{"", false, false, false},
		{"null", false, false, false},
		{"abc", true, false, false},
	}
	for _, tt := range tests {
		t.Run(tt.in, func(t *testing.T) {
			var nb NullableBool
			err := nb.UnmarshalParam(tt.in)
			if (err != nil) != tt.wantErr {
				t.Fatalf("UnmarshalParam(%q) err = %v, wantErr = %v", tt.in, err, tt.wantErr)
			}
			if nb.Set != tt.wantSet {
				t.Errorf("Set = %v, want %v", nb.Set, tt.wantSet)
			}
			if nb.Value() != tt.wantVal {
				t.Errorf("Value = %v, want %v", nb.Value(), tt.wantVal)
			}
		})
	}
}

func TestNullableBoolAccessors(t *testing.T) {
	// 未设置
	var empty NullableBool
	if !empty.IsEmpty() {
		t.Error("zero NullableBool should be empty")
	}
	if empty.IsTrue() || empty.IsFalse() {
		t.Error("zero NullableBool should be neither true nor false")
	}
	if empty.Get() != nil {
		t.Error("zero NullableBool Get should be nil")
	}
	if empty.Value() != false {
		t.Error("zero NullableBool Value should default false")
	}
	if empty.ValueOr(true) != true {
		t.Error("zero NullableBool ValueOr(true) should be true")
	}

	// 明确 true
	var yes NullableBool
	if err := yes.UnmarshalText([]byte("true")); err != nil {
		t.Fatal(err)
	}
	if !yes.IsTrue() || yes.IsFalse() || yes.IsEmpty() {
		t.Error("true NullableBool state wrong")
	}
	if yes.Get() == nil || *yes.Get() != true {
		t.Error("true NullableBool Get should point to true")
	}
	if yes.ValueOr(false) != true {
		t.Error("true NullableBool ValueOr(false) should be true")
	}

	// 明确 false
	var no NullableBool
	if err := no.UnmarshalText([]byte("false")); err != nil {
		t.Fatal(err)
	}
	if no.IsTrue() || !no.IsFalse() || no.IsEmpty() {
		t.Error("false NullableBool state wrong")
	}
	if no.ValueOr(true) != false {
		t.Error("false NullableBool ValueOr(true) should be false")
	}
}

func TestBasePageDataSetters(t *testing.T) {
	var b BasePageData[string]
	b.SetActiveMenu("dashboard")
	b.SetTitle("首页")
	b.SetData("hello")
	b.SetCurrentPath("/dashboard")
	b.SetCurrentPathWithQuery("/dashboard?x=1")

	if b.ActiveMenu != "dashboard" {
		t.Errorf("ActiveMenu = %q", b.ActiveMenu)
	}
	if b.Title != "首页" {
		t.Errorf("Title = %q", b.Title)
	}
	if b.Data != "hello" {
		t.Errorf("Data = %q", b.Data)
	}
	if b.CurrentPath != "/dashboard" {
		t.Errorf("CurrentPath = %q", b.CurrentPath)
	}
	if b.CurrentPathWithQuery != "/dashboard?x=1" {
		t.Errorf("CurrentPathWithQuery = %q", b.CurrentPathWithQuery)
	}
}

func TestCommonPageRequest(t *testing.T) {
	c := CommonPageRequest{Page: 1, PageSize: 50}
	if c.GetPageSize() != 50 {
		t.Errorf("GetPageSize = %d, want 50", c.GetPageSize())
	}
	c.SetPageSize(20)
	if c.GetPageSize() != 20 {
		t.Errorf("after SetPageSize, GetPageSize = %d, want 20", c.GetPageSize())
	}
}
