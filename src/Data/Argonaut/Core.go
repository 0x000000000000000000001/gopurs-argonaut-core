

import (
	"bytes"
	"encoding/json"
	"sort"
	"gopurs/output/gopurs_runtime"
)

func argonautDeepUnbox(v interface{}) interface{} {
	if object, ok := v.(gopurs_runtime.JSONObject); ok {
		result := make(map[string]any, object.JSONLength())
		for i := 0; i < object.JSONLength(); i++ {
			key, value := object.JSONEntry(i)
			result[key] = argonautDeepUnbox(value)
		}
		return result
	}
	if val, ok := v.(gopurs_runtime.Value); ok {
		switch val.Type {
		case gopurs_runtime.TypeInt:
			return val.IntVal
		case gopurs_runtime.TypeFloat:
			return val.FloatVal()
		case gopurs_runtime.TypeString:
			if val.UnsafePtr != nil {
				return gopurs_runtime.StrValue(val)
			}
			return ""
		case gopurs_runtime.TypeBool:
			return val.IntVal != 0
		case gopurs_runtime.TypeArray, gopurs_runtime.TypeIntArray, gopurs_runtime.TypeInt32Array, gopurs_runtime.TypeStringArray, gopurs_runtime.TypeFloatArray:
			if val.UnsafePtr != nil {
				arr := gopurs_runtime.ArrayValues(val)
				res := make([]interface{}, len(arr))
				for i, x := range arr {
					res[i] = argonautDeepUnbox(x)
				}
				return res
			}
			return []interface{}{}
		case gopurs_runtime.TypeObject, gopurs_runtime.TypeObjectTable:
			m := gopurs_runtime.AsObjectMap(val)
			res := make(map[string]interface{}, len(m))
			for k, x := range m {
				res[k] = argonautDeepUnbox(x)
			}
			return res
		case gopurs_runtime.TypeRecord, gopurs_runtime.TypeRecord0, gopurs_runtime.TypeRecord1, gopurs_runtime.TypeRecord2, gopurs_runtime.TypeRecord2Int32, gopurs_runtime.TypeRecord3, gopurs_runtime.TypeRecord4, gopurs_runtime.TypeRecord5, gopurs_runtime.TypeRecordData:
			rec := gopurs_runtime.RecordToMap(val)
			res := make(map[string]interface{}, len(rec))
			for k, x := range rec {
				res[k] = argonautDeepUnbox(x)
			}
			return res
		case gopurs_runtime.TypeAny:
			if val.UnsafePtr == nil {
				return nil
			}
			if *(*any)(val.UnsafePtr) == nil {
				return nil
			}
			return argonautDeepUnbox(*(*any)(val.UnsafePtr))
		default:
			return nil
		}
	}
	if valSlice, ok := v.([]gopurs_runtime.Value); ok {
		res := make([]interface{}, len(valSlice))
		for i, x := range valSlice {
			res[i] = argonautDeepUnbox(x)
		}
		return res
	}
	if mapVal, ok := v.(map[string]gopurs_runtime.Value); ok {
		res := make(map[string]interface{}, len(mapVal))
		for k, x := range mapVal {
			res[k] = argonautDeepUnbox(x)
		}
		return res
	}
	if mapRaw, ok := v.(map[string]interface{}); ok {
		res := make(map[string]interface{})
		for k, x := range mapRaw {
			res[k] = argonautDeepUnbox(x)
		}
		return res
	}
	if arrRaw, ok := v.([]interface{}); ok {
		res := make([]interface{}, len(arrRaw))
		for i, x := range arrRaw {
			res[i] = argonautDeepUnbox(x)
		}
		return res
	}
	return v
}

func FromBoolean(b any) any {
	return b
}

func FromNumber(n any) any {
	return n
}

func FromString(s any) any {
	return s
}

func FromArray(a any) any {
	return a
}

func FromObject(o any) any {
	return o
}

var JsonNull any = nil

func Stringify(j any) string {
	b, _ := json.Marshal(argonautDeepUnbox(j))
	return string(b)
}

func StringifyWithIndent(i int, j any) string {
	spaces := ""
	if i > 0 {
		if i > 10 {
			i = 10
		}
		for k := 0; k < i; k++ {
			spaces += " "
		}
	}
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetIndent("", spaces)
	enc.SetEscapeHTML(false)
	enc.Encode(argonautDeepUnbox(j))
	return buf.String()
}

func isArray(a any) bool {
	_, ok := argonautDeepUnbox(a).([]any)
	return ok
}

func _Compare(EQ any, GT any, LT any, a any, b any) any {
	return argonautCompare(EQ, GT, LT, a, b)
}

func argonautCompare(EQ any, GT any, LT any, a any, b any) any {
	a = argonautDeepUnbox(a)
	b = argonautDeepUnbox(b)
	if a == nil {
		if b == nil {
			return EQ
		}
		return LT
	}
	switch va := a.(type) {
	case bool:
		if vb, ok := b.(bool); ok {
			if va == vb {
				return EQ
			} else if !va {
				return LT
			}
			return GT
		}
		if b == nil {
			return GT
		}
		return LT
	case float64:
		if vb, ok := b.(float64); ok {
			if va == vb {
				return EQ
			} else if va < vb {
				return LT
			}
			return GT
		}
		if b == nil || isBool(b) {
			return GT
		}
		return LT
	case string:
		if vb, ok := b.(string); ok {
			if va == vb {
				return EQ
			} else if va < vb {
				return LT
			}
			return GT
		}
		if b == nil || isBool(b) || isFloat64(b) {
			return GT
		}
		return LT
	case []any:
		if vb, ok := b.([]any); ok {
			minLen := len(va)
			if len(vb) < minLen {
				minLen = len(vb)
			}
			for i := 0; i < minLen; i++ {
				ca := argonautCompare(EQ, GT, LT, va[i], vb[i])
				if ca != EQ {
					return ca
				}
			}
			if len(va) == len(vb) {
				return EQ
			} else if len(va) < len(vb) {
				return LT
			}
			return GT
		}
		if b == nil || isBool(b) || isFloat64(b) || isString(b) {
			return GT
		}
		return LT
	case map[string]any:
		if vb, ok := b.(map[string]any); ok {
			if len(va) < len(vb) {
				return LT
			} else if len(va) > len(vb) {
				return GT
			}
			akeys := make([]string, 0, len(va))
			bkeys := make([]string, 0, len(vb))
			for k := range va {
				akeys = append(akeys, k)
			}
			for k := range vb {
				bkeys = append(bkeys, k)
			}
			keysMap := make(map[string]bool)
			for _, k := range akeys {
				keysMap[k] = true
			}
			for _, k := range bkeys {
				keysMap[k] = true
			}
			keys := make([]string, 0, len(keysMap))
			for k := range keysMap {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			for _, k := range keys {
				valA, okA := va[k]
				valB, okB := vb[k]
				if !okA {
					return LT
				} else if !okB {
					return GT
				}
				ck := argonautCompare(EQ, GT, LT, valA, valB)
				if ck != EQ {
					return ck
				}
			}
			return EQ
		}
		return GT
	default:
		panic("unknown JSON type in argonautCompare")
	}
}

func isBool(v any) bool {
	_, ok := argonautDeepUnbox(v).(bool)
	return ok
}

func isFloat64(v any) bool {
	_, ok := argonautDeepUnbox(v).(float64)
	return ok
}

func isString(v any) bool {
	_, ok := argonautDeepUnbox(v).(string)
	return ok
}


func CaseJsonImpl(onNull, onBool, onNum, onStr, onArr, onObj, j gopurs_runtime.Value) gopurs_runtime.Value {
	switch j.Type {
	case gopurs_runtime.TypeBool:
		return gopurs_runtime.Apply(onBool, j)
	case gopurs_runtime.TypeInt, gopurs_runtime.TypeFloat:
		return gopurs_runtime.Apply(onNum, j)
	case gopurs_runtime.TypeString:
		return gopurs_runtime.Apply(onStr, j)
	case gopurs_runtime.TypeArray, gopurs_runtime.TypeIntArray, gopurs_runtime.TypeInt32Array, gopurs_runtime.TypeStringArray, gopurs_runtime.TypeFloatArray:
		return gopurs_runtime.Apply(onArr, j)
	case 0:
		return gopurs_runtime.Apply(onNull, gopurs_runtime.Value{})
	case gopurs_runtime.TypeRecord, gopurs_runtime.TypeRecord0, gopurs_runtime.TypeRecord1, gopurs_runtime.TypeRecord2, gopurs_runtime.TypeRecord2Int32, gopurs_runtime.TypeRecord3, gopurs_runtime.TypeRecord4, gopurs_runtime.TypeRecord5, gopurs_runtime.TypeRecordData:
		return gopurs_runtime.Apply(onObj, j)
	case gopurs_runtime.TypeAny:
		if j.UnsafePtr == nil {
			return gopurs_runtime.Apply(onNull, gopurs_runtime.Value{})
		}
		if *(*any)(j.UnsafePtr) == nil {
			return gopurs_runtime.Apply(onNull, gopurs_runtime.Value{})
		}
		return gopurs_runtime.Apply(onObj, j)
	default:
		return gopurs_runtime.Apply(onObj, j)
	}
}

// Single-type case analysis. These replace the generic caseJson path that
// builds six constant callbacks per call. Dispatch matches CaseJsonImpl.
func argoJsonIsNull(j gopurs_runtime.Value) bool {
	if j.Type == 0 {
		return true
	}
	if j.Type == gopurs_runtime.TypeAny {
		if j.UnsafePtr == nil {
			return true
		}
		return *(*any)(j.UnsafePtr) == nil
	}
	return false
}

func argoJsonIsScalarOrNull(j gopurs_runtime.Value) bool {
	switch j.Type {
	case gopurs_runtime.TypeBool, gopurs_runtime.TypeInt, gopurs_runtime.TypeFloat, gopurs_runtime.TypeString, gopurs_runtime.TypeArray, gopurs_runtime.TypeIntArray, gopurs_runtime.TypeInt32Array, gopurs_runtime.TypeStringArray, gopurs_runtime.TypeFloatArray:
		return true
	case 0:
		return true
	case gopurs_runtime.TypeAny:
		return argoJsonIsNull(j)
	default:
		// Records, record dictionaries and every other constructor fall through
		// to the object branch, exactly like CaseJsonImpl.
		return false
	}
}

func _CaseJsonNull(d, f, j gopurs_runtime.Value) gopurs_runtime.Value {
	if argoJsonIsNull(j) {
		return gopurs_runtime.Apply(f, gopurs_runtime.Value{})
	}
	return d
}

func _CaseJsonBoolean(d, f, j gopurs_runtime.Value) gopurs_runtime.Value {
	if j.Type == gopurs_runtime.TypeBool {
		return gopurs_runtime.Apply(f, j)
	}
	return d
}

func _CaseJsonNumber(d, f, j gopurs_runtime.Value) gopurs_runtime.Value {
	if j.Type == gopurs_runtime.TypeInt || j.Type == gopurs_runtime.TypeFloat {
		return gopurs_runtime.Apply(f, j)
	}
	return d
}

func _CaseJsonString(d, f, j gopurs_runtime.Value) gopurs_runtime.Value {
	if j.Type == gopurs_runtime.TypeString {
		return gopurs_runtime.Apply(f, j)
	}
	return d
}

func _CaseJsonArray(d, f, j gopurs_runtime.Value) gopurs_runtime.Value {
	if j.Type == gopurs_runtime.TypeArray || j.Type == gopurs_runtime.TypeIntArray || j.Type == gopurs_runtime.TypeInt32Array || j.Type == gopurs_runtime.TypeStringArray || j.Type == gopurs_runtime.TypeFloatArray {
		return gopurs_runtime.Apply(f, j)
	}
	return d
}

func _CaseJsonObject(d, f, j gopurs_runtime.Value) gopurs_runtime.Value {
	if argoJsonIsScalarOrNull(j) {
		return d
	}
	return gopurs_runtime.Apply(f, j)
}
