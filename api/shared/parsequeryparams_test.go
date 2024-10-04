package shared

import (
	"net/url"
	"testing"

	"github.com/go-test/deep"
)

func toPtr[T any](v T) *T {
	return &v
}

func TestParseQueryParams(t *testing.T) {

	type testStruct struct {
		Field1 string  `query:"field1,omitempty"`
		Field2 int     `query:"field2,omitempty"`
		Field3 bool    `query:"field3,omitempty"`
		Field4 uint    `query:"field4,omitempty"`
		Field5 float64 `query:"field5,omitempty"`

		Field6  *string  `query:"field6,omitempty"`
		Field7  *int     `query:"field7,omitempty"`
		Field8  *bool    `query:"field8,omitempty"`
		Field9  *uint    `query:"field9,omitempty"`
		Field10 *float64 `query:"field10,omitempty"`
	}

	tests := []struct {
		name    string
		q       url.Values
		expect  testStruct
		wantErr bool
	}{
		{
			name: "no field",
			q:    url.Values{},
			expect: testStruct{
				Field1: "",
				Field2: 0,
				Field3: false,
				Field4: 0,
				Field5: 0,
			},
			wantErr: false,
		},
		{
			name: "all fields",
			q: url.Values{
				"field1": {"value1"},
				"field2": {"2"},
				"field3": {"true"},
				"field4": {"4"},
				"field5": {"5.5"},

				"field6":  {"value6"},
				"field7":  {"7"},
				"field8":  {"true"},
				"field9":  {"9"},
				"field10": {"10.10"},
			},
			expect: testStruct{
				Field1: "value1",
				Field2: 2,
				Field3: true,
				Field4: 4,
				Field5: 5.5,

				Field6:  toPtr("value6"),
				Field7:  toPtr(7),
				Field8:  toPtr(true),
				Field9:  toPtr(uint(9)),
				Field10: toPtr(10.10),
			},
			wantErr: false,
		},
		{
			name: "omit empty",
			q: url.Values{
				"field1": {"value1"},
				"field2": {"2"},
				"field3": {"true"},
				"field4": {"4"},
				"field5": {"5.5"},

				"field6":  {""},
				"field7":  {""},
				"field8":  {""},
				"field9":  {""},
				"field10": {""},
			},
			expect: testStruct{
				Field1: "value1",
				Field2: 2,
				Field3: true,
				Field4: 4,
				Field5: 5.5,

				Field6:  nil,
				Field7:  nil,
				Field8:  nil,
				Field9:  nil,
				Field10: nil,
			},
			wantErr: false,
		},
		{
			name: "omit empty with zero value",
			q: url.Values{
				"field1": {""},
				"field2": {"0"},
				"field3": {"false"},
				"field4": {"0"},
				"field5": {"0"},
			},
			expect: testStruct{
				Field1: "",
				Field2: 0,
				Field3: false,
				Field4: 0,
				Field5: 0,
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := testStruct{}

			if err := ParseQueryParams(tt.q, &target); (err != nil) != tt.wantErr {
				t.Errorf("ParseQueryParams() error = %v, wantErr %v", err, tt.wantErr)
			}
			if deep.Equal(target, tt.expect) != nil {
				t.Errorf("ParseQueryParams() = %v, want %v", target, tt.expect)
			}
		})
	}
}

func TestParseQueryParamsNotPtr(t *testing.T) {
	type testStruct struct {
		Field1 string `query:"field1,omitempty"`
	}

	target := testStruct{}
	q := url.Values{
		"field1": {"value1"},
	}

	err := ParseQueryParams(q, target)
	if err == nil {
		t.Errorf("ParseQueryParams() error = %v, wantErr %v", err, true)
	}

}

func TestParseQueryParamsNested(t *testing.T) {

	type testNestedStruct struct {
		Field1 string  `query:"field1,omitempty"`
		Field2 int     `query:"field2,omitempty"`
		Field3 bool    `query:"field3,omitempty"`
		Field4 uint    `query:"field4,omitempty"`
		Field5 float64 `query:"field5,omitempty"`

		Field6  *string  `query:"field6,omitempty"`
		Field7  *int     `query:"field7,omitempty"`
		Field8  *bool    `query:"field8,omitempty"`
		Field9  *uint    `query:"field9,omitempty"`
		Field10 *float64 `query:"field10,omitempty"`
	}

	type testStruct struct {
		Nested testNestedStruct `query:"nested,omitempty"`
	}

	tests := []struct {
		name    string
		q       url.Values
		expect  testStruct
		wantErr bool
	}{
		{
			name: "no field",
			q:    url.Values{},
			expect: testStruct{
				Nested: testNestedStruct{
					Field1: "",
					Field2: 0,
					Field3: false,
					Field4: 0,
					Field5: 0,
				},
			},
			wantErr: false,
		},
		{
			name: "all fields",
			q: url.Values{
				"field1": {"value1"},
				"field2": {"2"},
				"field3": {"true"},
				"field4": {"4"},
				"field5": {"5.5"},

				"field6":  {"value6"},
				"field7":  {"7"},
				"field8":  {"true"},
				"field9":  {"9"},
				"field10": {"10.10"},
			},
			expect: testStruct{
				Nested: testNestedStruct{
					Field1: "value1",
					Field2: 2,
					Field3: true,
					Field4: 4,
					Field5: 5.5,

					Field6:  toPtr("value6"),
					Field7:  toPtr(7),
					Field8:  toPtr(true),
					Field9:  toPtr(uint(9)),
					Field10: toPtr(10.10),
				},
			},
			wantErr: false,
		},
		{
			name: "omit empty",
			q: url.Values{
				"field1": {"value1"},
				"field2": {"2"},
				"field3": {"true"},
				"field4": {"4"},
				"field5": {"5.5"},

				"field6":  {""},
				"field7":  {""},
				"field8":  {""},
				"field9":  {""},
				"field10": {""},
			},
			expect: testStruct{
				Nested: testNestedStruct{
					Field1: "value1",
					Field2: 2,
					Field3: true,
					Field4: 4,
					Field5: 5.5,

					Field6:  nil,
					Field7:  nil,
					Field8:  nil,
					Field9:  nil,
					Field10: nil,
				},
			},
			wantErr: false,
		},
		{
			name: "omit empty with zero value",
			q: url.Values{
				"field1": {""},
				"field2": {"0"},
				"field3": {"false"},
				"field4": {"0"},
				"field5": {"0"},
			},
			expect: testStruct{
				Nested: testNestedStruct{
					Field1: "",
					Field2: 0,
					Field3: false,
					Field4: 0,
					Field5: 0,
				},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := testStruct{}

			if err := ParseQueryParams(tt.q, &target); (err != nil) != tt.wantErr {
				t.Errorf("ParseQueryParams() error = %v, wantErr %v", err, tt.wantErr)
			}
			if deep.Equal(target, tt.expect) != nil {
				t.Errorf("ParseQueryParams() = %v, want %v", target, tt.expect)
			}
		})
	}
}

func TestParseQueryParamsNestedPtr(t *testing.T) {

	type testNestedStruct struct {
		Field1 string  `query:"field1,omitempty"`
		Field2 int     `query:"field2,omitempty"`
		Field3 bool    `query:"field3,omitempty"`
		Field4 uint    `query:"field4,omitempty"`
		Field5 float64 `query:"field5,omitempty"`

		Field6  *string  `query:"field6,omitempty"`
		Field7  *int     `query:"field7,omitempty"`
		Field8  *bool    `query:"field8,omitempty"`
		Field9  *uint    `query:"field9,omitempty"`
		Field10 *float64 `query:"field10,omitempty"`
	}

	type testStruct struct {
		Nested *testNestedStruct `query:"nested,omitempty"`
	}

	tests := []struct {
		name    string
		q       url.Values
		expect  testStruct
		wantErr bool
	}{
		{
			name: "no field",
			q:    url.Values{},
			expect: testStruct{
				Nested: toPtr(testNestedStruct{
					Field1: "",
					Field2: 0,
					Field3: false,
					Field4: 0,
					Field5: 0,
				}),
			},
			wantErr: false,
		},
		{
			name: "all fields",
			q: url.Values{
				"field1": {"value1"},
				"field2": {"2"},
				"field3": {"true"},
				"field4": {"4"},
				"field5": {"5.5"},

				"field6":  {"value6"},
				"field7":  {"7"},
				"field8":  {"true"},
				"field9":  {"9"},
				"field10": {"10.10"},
			},
			expect: testStruct{
				Nested: toPtr(testNestedStruct{
					Field1: "value1",
					Field2: 2,
					Field3: true,
					Field4: 4,
					Field5: 5.5,

					Field6:  toPtr("value6"),
					Field7:  toPtr(7),
					Field8:  toPtr(true),
					Field9:  toPtr(uint(9)),
					Field10: toPtr(10.10),
				}),
			},
			wantErr: false,
		},
		{
			name: "omit empty",
			q: url.Values{
				"field1": {"value1"},
				"field2": {"2"},
				"field3": {"true"},
				"field4": {"4"},
				"field5": {"5.5"},

				"field6":  {""},
				"field7":  {""},
				"field8":  {""},
				"field9":  {""},
				"field10": {""},
			},
			expect: testStruct{
				Nested: toPtr(testNestedStruct{
					Field1: "value1",
					Field2: 2,
					Field3: true,
					Field4: 4,
					Field5: 5.5,

					Field6:  nil,
					Field7:  nil,
					Field8:  nil,
					Field9:  nil,
					Field10: nil,
				}),
			},
			wantErr: false,
		},
		{
			name: "omit empty with zero value",
			q: url.Values{
				"field1": {""},
				"field2": {"0"},
				"field3": {"false"},
				"field4": {"0"},
				"field5": {"0"},
			},
			expect: testStruct{
				Nested: toPtr(testNestedStruct{
					Field1: "",
					Field2: 0,
					Field3: false,
					Field4: 0,
					Field5: 0,
				}),
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := testStruct{}

			if err := ParseQueryParams(tt.q, &target); (err != nil) != tt.wantErr {
				t.Errorf("ParseQueryParams() error = %v, wantErr %v", err, tt.wantErr)
			}
			if deep.Equal(target, tt.expect) != nil {
				t.Errorf("ParseQueryParams() = %v, want %v", target, tt.expect)
			}
		})
	}
}

func TestParseQueryParamsEmbeded(t *testing.T) {

	type TestNestedStruct struct {
		Field1 string  `query:"field1,omitempty"`
		Field2 int     `query:"field2,omitempty"`
		Field3 bool    `query:"field3,omitempty"`
		Field4 uint    `query:"field4,omitempty"`
		Field5 float64 `query:"field5,omitempty"`

		Field6  *string  `query:"field6,omitempty"`
		Field7  *int     `query:"field7,omitempty"`
		Field8  *bool    `query:"field8,omitempty"`
		Field9  *uint    `query:"field9,omitempty"`
		Field10 *float64 `query:"field10,omitempty"`
	}

	type testStruct struct {
		TestNestedStruct `query:"nested,omitempty"`
	}

	tests := []struct {
		name    string
		q       url.Values
		expect  testStruct
		wantErr bool
	}{
		{
			name: "no field",
			q:    url.Values{},
			expect: testStruct{
				TestNestedStruct{
					Field1: "",
					Field2: 0,
					Field3: false,
					Field4: 0,
					Field5: 0,
				},
			},
			wantErr: false,
		},
		{
			name: "all fields",
			q: url.Values{
				"field1": {"value1"},
				"field2": {"2"},
				"field3": {"true"},
				"field4": {"4"},
				"field5": {"5.5"},

				"field6":  {"value6"},
				"field7":  {"7"},
				"field8":  {"true"},
				"field9":  {"9"},
				"field10": {"10.10"},
			},
			expect: testStruct{
				TestNestedStruct{
					Field1: "value1",
					Field2: 2,
					Field3: true,
					Field4: 4,
					Field5: 5.5,

					Field6:  toPtr("value6"),
					Field7:  toPtr(7),
					Field8:  toPtr(true),
					Field9:  toPtr(uint(9)),
					Field10: toPtr(10.10),
				},
			},
			wantErr: false,
		},
		{
			name: "omit empty",
			q: url.Values{
				"field1": {"value1"},
				"field2": {"2"},
				"field3": {"true"},
				"field4": {"4"},
				"field5": {"5.5"},

				"field6":  {""},
				"field7":  {""},
				"field8":  {""},
				"field9":  {""},
				"field10": {""},
			},
			expect: testStruct{
				TestNestedStruct{
					Field1: "value1",
					Field2: 2,
					Field3: true,
					Field4: 4,
					Field5: 5.5,

					Field6:  nil,
					Field7:  nil,
					Field8:  nil,
					Field9:  nil,
					Field10: nil,
				},
			},
			wantErr: false,
		},
		{
			name: "omit empty with zero value",
			q: url.Values{
				"field1": {""},
				"field2": {"0"},
				"field3": {"false"},
				"field4": {"0"},
				"field5": {"0"},
			},
			expect: testStruct{
				TestNestedStruct{
					Field1: "",
					Field2: 0,
					Field3: false,
					Field4: 0,
					Field5: 0,
				},
			},
			wantErr: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := testStruct{}

			if err := ParseQueryParams(tt.q, &target); (err != nil) != tt.wantErr {
				t.Errorf("ParseQueryParams() error = %v, wantErr %v", err, tt.wantErr)
			}
			if deep.Equal(target, tt.expect) != nil {
				t.Errorf("ParseQueryParams() = %v, want %v", target, tt.expect)
			}
		})
	}
}
