package cobracmd

import (
	"bytes"
	jsonv1 "encoding/json"
	"errors"
	"reflect"
	"testing"

	"github.com/strongo/buildinfo"
)

func TestVersionJSONPreservesLegacyOutputAndWriterContract(t *testing.T) {
	writeError := errors.New("output unavailable")
	for _, data := range []struct {
		name string
		info buildinfo.Info
	}{
		{name: "empty"},
		{name: "normal", info: newTestInfo()},
		{name: "escaping", info: buildinfo.Info{
			Name: "<cli>&\u2028\u2029", Version: "\"quoted\"", Commit: "invalid\xff",
			Date: "line\nfeed", DateSource: "tab\tvalue",
		}},
	} {
		for _, output := range []struct {
			name  string
			limit int
			err   error
		}{
			{name: "success", limit: -1},
			{name: "failure", limit: 0, err: writeError},
			{name: "partial failure", limit: 3, err: writeError},
			{name: "short write without error", limit: 3},
		} {
			t.Run(data.name+"/"+output.name, func(t *testing.T) {
				legacy := &versionJSONWriter{limit: output.limit, err: output.err}
				encoder := jsonv1.NewEncoder(legacy)
				encoder.SetEscapeHTML(false)
				wantErr := encoder.Encode(data.info.JSON())

				got := &versionJSONWriter{limit: output.limit, err: output.err}
				cmd := VersionCommand(data.info)
				cmd.SetOut(got)
				if err := cmd.Flags().Set("json", "true"); err != nil {
					t.Fatal(err)
				}
				gotErr := cmd.RunE(cmd, nil)
				if gotErr != wantErr {
					t.Fatalf("writer error = %v, want identical legacy error %v", gotErr, wantErr)
				}
				if !reflect.DeepEqual(got.calls, legacy.calls) || !bytes.Equal(got.accepted.Bytes(), legacy.accepted.Bytes()) {
					t.Fatalf("writer calls = %q, accepted = %q; legacy calls = %q, accepted = %q",
						got.calls, got.accepted.Bytes(), legacy.calls, legacy.accepted.Bytes())
				}
			})
		}
	}
}

type versionJSONWriter struct {
	calls    []string
	accepted bytes.Buffer
	limit    int
	err      error
}

func (w *versionJSONWriter) Write(data []byte) (int, error) {
	w.calls = append(w.calls, string(data))
	n := len(data)
	if w.limit >= 0 && n > w.limit {
		n = w.limit
	}
	_, _ = w.accepted.Write(data[:n])
	return n, w.err
}
