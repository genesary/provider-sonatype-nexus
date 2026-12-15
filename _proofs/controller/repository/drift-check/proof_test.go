//proof:target internal/controller/content/repository

package repository

import (
	"encoding/json"
	"math/rand/v2"
	"strconv"
	"testing"
)

// driftKeys are the object keys the generator draws from, including managed,
// unmanaged, unreported and meaningful-empty paths.
var driftKeys = []string{"name", "online", "storage", "aptSigning", "httpClient", "authentication", "component", "pypi", "indexPath", "group", "memberNames"}

// driftValue returns a random JSON value, as encoding/json decodes one.
func driftValue(depth int) any {
	kind := rand.IntN(7)
	if depth <= 0 {
		kind = rand.IntN(4)
	}

	switch kind {
	case 0:
		return nil
	case 1:
		return rand.IntN(2) == 0
	case 2:
		return float64(rand.IntN(5))
	case 3:
		return []string{"", "a", "b", "/simple"}[rand.IntN(4)]
	case 4:
		strings := make([]any, rand.IntN(4))
		for i := range strings {
			strings[i] = []string{"a", "b", "c"}[rand.IntN(3)]
		}

		return strings
	case 5:
		mixed := make([]any, rand.IntN(3))
		for i := range mixed {
			mixed[i] = driftValue(depth - 1)
		}

		return mixed
	default:
		object := map[string]any{}
		for range rand.IntN(4) {
			object[driftKeys[rand.IntN(len(driftKeys))]] = driftValue(depth - 1)
		}

		return object
	}
}

// driftClone deep-copies a JSON value.
func driftClone(v any) any {
	encoded, _ := json.Marshal(v)

	var out any
	_ = json.Unmarshal(encoded, &out)

	return out
}

// driftExtend adds keys absent from desired to the objects of observed that
// correspond to objects of desired.
func driftExtend(desired, observed any) {
	want, wantObject := desired.(map[string]any)
	got, gotObject := observed.(map[string]any)

	if !wantObject || !gotObject {
		return
	}

	for i := range rand.IntN(3) {
		key := "extra" + strconv.Itoa(i)
		if _, taken := want[key]; !taken {
			got[key] = driftValue(2)
		}
	}

	for key := range want {
		driftExtend(want[key], got[key])
	}
}

// driftStripNoIntent removes the nil and non-meaningful empty string fields
// of desired, at any depth.
func driftStripNoIntent(v any, path string) {
	object, isObject := v.(map[string]any)
	if !isObject {
		return
	}

	for key, value := range object {
		fieldPath := joinPath(path, key)
		_, meaningful := meaningfulEmptyPaths[fieldPath]

		if value == nil || (value == "" && !meaningful) {
			delete(object, key)

			continue
		}

		driftStripNoIntent(value, fieldPath)
	}
}

func TestProofDriftCheck(t *testing.T) {
	for range 200000 {
		value := driftValue(4)
		desired, isObject := value.(map[string]any)

		if !valueMatches(value, driftClone(value), "") {
			t.Fatalf("Q1: %v does not match itself", value)
		}

		if !isObject {
			continue
		}

		observed := driftClone(desired)
		driftExtend(desired, observed)

		if !fieldsMatch(desired, observed.(map[string]any), "") {
			t.Fatalf("Q2: extending %v to %v broke the match", desired, observed)
		}

		other := driftValue(3)
		otherObject, _ := other.(map[string]any)
		stripped := driftClone(desired).(map[string]any)
		driftStripNoIntent(stripped, "")

		if fieldsMatch(desired, otherObject, "") != fieldsMatch(stripped, otherObject, "") {
			t.Fatalf("Q3: stripping no-intent fields of %v changed the match against %v", desired, other)
		}
	}

	for range 10000 {
		strings := make([]any, rand.IntN(5))
		for i := range strings {
			strings[i] = []string{"a", "b", "c"}[rand.IntN(3)]
		}

		permuted := driftClone(strings).([]any)
		rand.Shuffle(len(permuted), func(i, j int) { permuted[i], permuted[j] = permuted[j], permuted[i] })

		if !arrayMatches(strings, permuted, "") {
			t.Fatalf("Q4: %v does not match its permutation %v", strings, permuted)
		}
	}
}
