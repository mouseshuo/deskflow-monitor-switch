package display

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
)

const macOne = "BBBBBBBB-1111-2222-3333-444444444444"
const macTwo = "AAAAAAAA-FEED-9000-1234-567890ABCDEF"
const macJSONOne = `{"UUID":"` + macOne + `","name":"Studio (DP)","deviceType":"Display","tagID":"8"}`
const macJSONTwo = `{"UUID":"` + macTwo + `","productName":"Studio (DP)","displayID":12}`
const macM1One = "[1] Studio (DP) (" + macOne + ")"
const macM1Two = "[2] Studio (DP) (" + macTwo + ")"

func TestMacList(t *testing.T) {
	want := []Monitor{{ID: macOne, Name: "Studio (DP)"}, {ID: macTwo, Name: "Studio (DP)"}}
	for _, tt := range []struct {
		name  string
		data  string
		parse func([]byte) ([]Monitor, error)
	}{
		{"m1ddc", macM1One + "\r\n" + macM1Two + "\n", macM1List},
		{"native", "[" + macJSONOne + "," + macJSONTwo + "]", macJSONList},
		{"unbracketed records", macJSONOne + ", \n" + macJSONTwo, macJSONList},
		{"multi-line", macJSONOne + "\n\n" + strings.ReplaceAll(macJSONTwo, ",", ",\n"), macJSONList},
		{"skip non-physical", macJSONOne + macJSONTwo + `{"UUID":"UNKNOWN","name":"bad"}
		{"UUID":"` + macOne + `","deviceType":"VirtualScreen"}
		{"UUID":"` + macTwo + `","deviceType":"DisplayGroup"}`, macJSONList},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := tt.parse([]byte(tt.data))
			if err != nil || !reflect.DeepEqual(got, want) {
				t.Fatalf("monitors=%v, err=%v", got, err)
			}
		})
	}
}

func TestMacMissingOrInvalidUUID(t *testing.T) {
	for _, id := range []string{"", "0", "1", "UNKNOWN", "00000000-0000-0000-0000-000000000000", "X" + macOne[1:], macOne + " -nameLike=a", macOne[:35], strings.ReplaceAll(macOne, "-", "_")} {
		if macUUID(id) {
			t.Errorf("accepted invalid UUID %q", id)
		}
	}
	got, err := macJSONList([]byte("[]"))
	if err != nil || len(got) != 0 {
		t.Fatal("unexpected displays")
	}
	for _, s := range []string{"[", "null", "true", "[1]", macJSONOne + ",", macJSONOne + "unexpected", macJSONOne + macJSONOne, macJSONOne + strings.ToLower(macJSONOne)} {
		if _, err := macJSONList([]byte(s)); err == nil {
			t.Errorf("accepted ambiguous or invalid JSON: %s", s)
		}
	}
	for _, s := range []string{"oops", "[1] Name", "[0] (uuid)", "[1] Name (UNKNOWN)", "[a] Name (" + macOne + ")", macM1One + "\n" + macM1One} {
		if _, err := macM1List([]byte(s)); err == nil {
			t.Errorf("accepted invalid m1ddc output: %s", s)
		}
	}
}

func TestMacSourceCode(t *testing.T) {
	for raw, code := range map[string]int{"15": 15, " 18\n": 18, "015": 15, "0X12": 18, "0xff": 255} {
		number, err := macInput([]byte(raw))
		if err != nil || number != code {
			t.Errorf("%q got %d, err=%v", raw, number, err)
		}
	}
	for _, raw := range []string{"no valid reply", "", "0", "-1", "256", "0x100", "15\n18", "Failed. 15", "[1] 15", "15.1", "1 8"} {
		if _, err := macInput([]byte(raw)); err == nil {
			t.Errorf("accepted invalid code %q", raw)
		}
	}
}

func TestMacDDCUsesExactUUID(t *testing.T) {
	for _, test := range []struct {
		tool, listing     string
		list, read, write []string
	}{
		{macBD, macJSONOne + "\n" + macJSONTwo, []string{"get", "-type=Display", "-identifiers"},
			[]string{"get", "-type=Display", "-UUID=" + macTwo, "-ddc", "-vcp=inputSelect"},
			[]string{"set", "-type=Display", "-UUID=" + macTwo, "-ddc=18", "-vcp=inputSelect"}},
		{macM1, macM1One + "\n" + macM1Two, []string{"display", "list"},
			[]string{"display", macTwo, "get", "input"}, []string{"display", macTwo, "set", "input", "18"}},
	} {
		t.Run(test.tool, func(t *testing.T) {
			var calls [][]string
			driver := macBackend{tool: test.tool, run: func(ctx context.Context, args ...string) ([]byte, error) {
				calls = append(calls, args)
				if reflect.DeepEqual(args, test.list) {
					return []byte(test.listing), nil
				}
				if reflect.DeepEqual(args, test.read) {
					return []byte("15\n"), nil
				}
				if reflect.DeepEqual(args, test.write) {
					return []byte("Writing 18\n"), nil
				}
				t.Fatal("unexpected command", args)
				return nil, nil
			}}
			ctx := context.Background()
			value, err := driver.input(ctx, macTwo, false, 0)
			if err != nil || value != 15 {
				t.Fatal(value, err)
			}
			if _, err := driver.input(ctx, macTwo, true, 18); err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(calls, [][]string{test.list, test.read, test.list, test.write}) {
				t.Fatal(calls)
			}
		})
	}
}

func TestMacDDCRejectsUnsafeCommands(t *testing.T) {
	calls := 0
	listing := macJSONOne
	driver := macBackend{tool: macBD, run: func(_ context.Context, args ...string) ([]byte, error) {
		if len(args) == 0 || args[0] != "get" {
			t.Fatalf("unsafe write: %v", args)
		}
		calls++
		return []byte(listing), nil
	}}
	ctx := context.Background()
	for _, id := range []string{"", "Studio", "UNKNOWN", macOne[:24], macOne + " -vcp=powerMode", strings.ToLower(macOne)} {
		if _, err := driver.input(ctx, id, true, 15); err == nil {
			t.Errorf("accepted invalid selector %q", id)
		}
	}
	for _, value := range []int{-1, 0, 256} {
		if _, err := driver.input(ctx, macOne, true, value); err == nil {
			t.Errorf("accepted out-of-range input %d", value)
		}
	}
	if calls != 0 {
		t.Fatalf("backend invoked for invalid input: %d calls", calls)
	}
	if _, err := driver.input(ctx, macTwo, true, 15); err == nil {
		t.Fatal("accepted a disconnected display")
	}
	listing = macJSONOne + macJSONOne
	if _, err := driver.input(ctx, macOne, true, 15); err == nil {
		t.Fatal("accepted duplicate UUID")
	}
	if calls != 2 {
		t.Fatal("commands issued after failed selection")
	}
}

func TestMacDDCPropagatesErrors(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	n := 0
	driver := macBackend{tool: macBD, run: func(context.Context, ...string) ([]byte, error) {
		n++
		cancel()
		return []byte(macJSONOne), nil
	}}
	for i := 0; i < 2; i++ {
		if _, err := driver.input(ctx, macOne, true, 15); !errors.Is(err, context.Canceled) {
			t.Fatal(err)
		}
	}
	if n != 1 {
		t.Fatal("sent a command after cancellation")
	}
	offline := errors.New("offline")
	driver.run = func(context.Context, ...string) ([]byte, error) { return nil, offline }
	if _, err := driver.input(context.Background(), macOne, true, 15); !errors.Is(err, offline) {
		t.Fatal(err)
	}
	driver.run = func(_ context.Context, args ...string) ([]byte, error) {
		if args[0] == "get" {
			return []byte(macJSONOne), nil
		}
		return []byte("Failed. No DDC response"), nil
	}
	if _, err := driver.input(context.Background(), macOne, true, 15); err == nil {
		t.Fatal("accepted a failure response")
	}
}

func TestMacJSONNames(t *testing.T) {
	id := strings.ToLower(macOne)
	got, err := macJSONList([]byte(`{"UUID":"` + id + `","name":"Desk, {\tDP}"}, {"UUID":"` + macTwo + `"}`))
	if err != nil || !reflect.DeepEqual(got, []Monitor{{ID: macOne, Name: "Desk, { DP}"}, {ID: macTwo, Name: "Display"}}) {
		t.Fatalf("monitors=%v, err=%v", got, err)
	}
}

func TestMacUnknownBackendAndLateCancellation(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	driver := macBackend{tool: "unexpected"}
	if _, err := driver.input(ctx, macOne, true, 18); !errors.Is(err, ErrUnsupported) {
		t.Fatal("unexpected backend was accepted", err)
	}
	driver.tool = macM1
	failure := errors.New("DDC unavailable")
	driver.run = func(_ context.Context, args ...string) ([]byte, error) {
		if args[1] == "list" {
			return []byte(macM1One), nil
		}
		return nil, failure
	}
	if _, err := driver.input(ctx, macOne, false, 0); !errors.Is(err, failure) {
		t.Fatal(err)
	}
	driver.run = func(_ context.Context, args ...string) ([]byte, error) {
		if args[1] == "list" {
			return []byte(macM1One), nil
		}
		cancel()
		return []byte("15"), nil
	}
	if _, err := driver.input(ctx, macOne, false, 0); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
}
