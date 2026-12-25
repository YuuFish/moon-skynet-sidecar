package lua

import (
	"bytes"
	"testing"
)

func TestArrayNilSlots(t *testing.T) {
	// Skynet packstring({"A", "B", "C"}) after clearing the second slot.
	want := []byte{0x1e, 0x0c, 'A', 0, 0x0c, 'C', 0}
	for _, missing := range []Value{Nil{}, nil} {
		row := Table{Array: []Value{String("A"), missing, String("C")}}
		wire, err := Serialize([]Value{row})
		if err != nil || !bytes.Equal(wire, want) {
			t.Fatalf("array with %T: got %x, %v, want %x", missing, wire, err, want)
		}
		batch := Table{Array: []Value{missing, row, missing}, Hash: map[Value]Value{String("ok"): Boolean(true)}}
		wire, err = Serialize([]Value{batch, Integer(42)})
		if err != nil {
			t.Fatal(err)
		}
		values, err := Deserialize(wire)
		if err != nil || len(values) != 2 || values[1] != Integer(42) {
			t.Fatalf("lost following return value: %v, %v", values, err)
		}
		got := values[0].(Table)
		if len(got.Array) != 3 || got.Array[0] != (Nil{}) || got.Array[2] != (Nil{}) || got.Hash[String("ok")] != Boolean(true) {
			t.Fatalf("wrong pipeline structure: %#v", got)
		}
		fields := got.Array[1].(Table).Array
		if len(fields) != 3 || fields[0] != String("A") || fields[1] != (Nil{}) || fields[2] != String("C") {
			t.Fatalf("wrong field positions: %#v", fields)
		}
	}
}

func TestNestedSerializationError(t *testing.T) {
	// A nil hash value is invalid even though nil array slots are valid.
	bad := Table{Hash: map[Value]Value{String("bad"): Nil{}}}
	batch := Table{Array: []Value{Integer(1), Table{Array: []Value{bad}}}}
	if wire, err := Serialize([]Value{String("prefix"), batch}); err == nil || wire != nil {
		t.Fatalf("expected error without partial output, got %x, %v", wire, err)
	}
}

func TestTableDepth(t *testing.T) {
	for _, kind := range []string{"array", "hash", "mixed"} {
		t.Run(kind, func(t *testing.T) {
			var v Value = Integer(1)
			for i := 1; i <= 32; i++ {
				if kind == "hash" || kind == "mixed" && i%2 == 0 {
					v = Table{Hash: map[Value]Value{String("x"): v}}
				} else {
					v = Table{Array: []Value{v}}
				}
			}
			wire, err := Serialize([]Value{v})
			if err != nil {
				t.Fatalf("32 levels: %v", err)
			}
			values, err := Deserialize(wire)
			if err != nil || len(values) != 1 {
				t.Fatalf("invalid 32-level payload: %x, %v", wire, err)
			}
			if data, err := Serialize([]Value{Table{Array: values}}); err == nil || data != nil {
				t.Fatal("serialized a value nested 33 levels deep")
			}
			// Wrap the known good wire in a one-element array to bypass Serialize.
			deeper := append([]byte{0x0e}, wire...)
			if _, err := Deserialize(append(deeper, 0)); err == nil {
				t.Fatal("decoded a value nested 33 levels deep")
			}
		})
	}
}

func TestSerilizeIntegerZero(t *testing.T) {
	buf := bytes.NewBuffer(nil)
	serilizeInteger(buf, 0)
	packed := buf.Bytes()
	unpacked, err := Deserialize(packed)
	if err != nil {
		t.Errorf("deserialize failed: %v", err)
	}
	if unpacked[0] != Integer(0) {
		t.Errorf("serilize integer failed")
	}
}

func TestSerilizeIntegerBig(t *testing.T) {
	buf := bytes.NewBuffer(nil)
	serilizeInteger(buf, 0x7FFFFFFFFF)
	packed := buf.Bytes()
	unpacked, err := Deserialize(packed)
	if err != nil {
		t.Errorf("deserialize failed: %v", err)
	}
	if unpacked[0] != Integer(0x7FFFFFFFFF) {
		t.Errorf("serilize integer failed")
	}
}

func TestSerilizeNil(t *testing.T) {
	buf := bytes.NewBuffer(nil)
	serilizeNil(buf)
	packed := buf.Bytes()
	unpacked, err := Deserialize(packed)
	if err != nil {
		t.Errorf("deserialize failed: %v", err)
	}
	if unpacked[0].LuaType() != LUA_NIL {
		t.Errorf("serilize nil failed")
	}
}

func TestSerilizeBoolean(t *testing.T) {
	buf := bytes.NewBuffer(nil)
	serilizeBoolean(buf, true)
	packed := buf.Bytes()
	unpacked, err := Deserialize(packed)
	if err != nil {
		t.Errorf("deserialize failed: %v", err)
	}
	if unpacked[0] != Boolean(true) {
		t.Errorf("serilize boolean failed")
	}
	buf = bytes.NewBuffer(nil)
	serilizeBoolean(buf, false)
	packed = buf.Bytes()
	unpacked, err = Deserialize(packed)
	if err != nil {
		t.Errorf("deserialize failed: %v", err)
	}
	if unpacked[0] != Boolean(false) {
		t.Errorf("serilize boolean failed")
	}
}

func TestSerilizeReal(t *testing.T) {
	buf := bytes.NewBuffer(nil)
	serilizeReal(buf, 3.1415926)
	packed := buf.Bytes()
	unpacked, err := Deserialize(packed)
	if err != nil {
		t.Errorf("deserialize failed: %v", err)
	}
	if unpacked[0] != Real(3.1415926) {
		t.Errorf("serilize real failed")
	}
}

func TestSerilizeShortString(t *testing.T) {
	buf := bytes.NewBuffer(nil)
	serilizeString(buf, "hello")
	packed := buf.Bytes()
	unpacked, err := Deserialize(packed)
	if err != nil {
		t.Errorf("deserialize failed: %v", err)
	}
	if unpacked[0] != String("hello") {
		t.Errorf("serilize short string failed")
	}
}

func TestSerilizeLongString(t *testing.T) {
	buf := bytes.NewBuffer(nil)
	serilizeString(buf, "hellohellohellohellohellohellohellohello")
	packed := buf.Bytes()
	unpacked, err := Deserialize(packed)
	if err != nil {
		t.Errorf("deserialize failed: %v", err)
	}
	if unpacked[0] != String("hellohellohellohellohellohellohellohello") {
		t.Errorf("serilize long string failed")
	}
}

func TestSerilizeTableArray(t *testing.T) {
	buf := bytes.NewBuffer(nil)
	arr := Table{
		Array: []Value{
			Integer(1000000001),
			String("username"),
			Real(3.1415926),
		},
	}
	err := serilizeTable(buf, arr, 0)
	if err != nil {
		t.Errorf("serilize table failed: %v", err)
	}
	packed := buf.Bytes()
	unpacked, err := Deserialize(packed)
	if err != nil {
		t.Errorf("deserialize failed: %v", err)
	}
	unpackedTable := unpacked[0].(Table)
	for i, v := range arr.Array {
		if v != unpackedTable.Array[i] {
			t.Errorf("value not match: %v != %v", v, unpackedTable.Array[i])
		}
	}
}

func TestSerilizeTableHash(t *testing.T) {
	buf := bytes.NewBuffer(nil)
	table := Table{
		Hash: map[Value]Value{
			Integer(1000000001): String("uid"),
			String("title"):     Integer(55),
			String("isOK"):      Boolean(true),
			String("msg"):       String("hello world"),
		},
	}
	err := serilizeTable(buf, table, 0)
	if err != nil {
		t.Errorf("serilize table failed: %v", err)
	}
	packed := buf.Bytes()
	unpacked, err := Deserialize(packed)
	if err != nil {
		t.Errorf("deserialize failed: %v", err)
	}
	unpackedTable := unpacked[0].(Table)
	for k, v := range table.Hash {
		unpackedTableValue, ok := unpackedTable.Hash[k]
		if !ok {
			t.Errorf("key not found: %v", k)
		}
		if v != unpackedTableValue {
			t.Errorf("value not match: %v != %v", v, unpackedTableValue)
		}
	}
}

func TestSerilizeMixedTable(t *testing.T) {
	tableMixed := Table{
		Array: []Value{
			Integer(1000000001),
			String("username"),
			Real(3.1415926),
		},
		Hash: map[Value]Value{
			Integer(1000000001): String("uid"),
			String("title"):     Integer(55),
			String("isOK"):      Boolean(true),
			String("msg"):       String("hello world"),
		},
	}
	buf := bytes.NewBuffer(nil)
	err := serilizeTable(buf, tableMixed, 0)
	if err != nil {
		t.Errorf("serilize table failed: %v", err)
	}
	packed := buf.Bytes()
	unpacked, err := Deserialize(packed)
	if err != nil {
		t.Errorf("deserialize failed: %v", err)
	}
	unpackedTable := unpacked[0].(Table)
	for i, v := range tableMixed.Array {
		if v != unpackedTable.Array[i] {
			t.Errorf("value not match: %v != %v", v, unpackedTable.Array[i])
		}
	}
	for k, v := range tableMixed.Hash {
		unpackedTableValue, ok := unpackedTable.Hash[k]
		if !ok {
			t.Errorf("key not found: %v", k)
		}
		if v != unpackedTableValue {
			t.Errorf("value not match: %v != %v", v, unpackedTableValue)
		}
	}
}
