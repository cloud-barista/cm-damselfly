package handler

import (
	"encoding/json"
	"reflect"
	"sort"
	"strings"
	"testing"
)

// jsonFieldNames returns the JSON field names of a struct type, flattening the embedded structs without a JSON name
// like encoding/json does.
func jsonFieldNames(t reflect.Type) map[string]bool {
	names := map[string]bool{}
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		tag := f.Tag.Get("json")
		if tag == "-" {
			continue
		}
		name := strings.Split(tag, ",")[0]
		if f.Anonymous && name == "" && f.Type.Kind() == reflect.Struct {
			for n := range jsonFieldNames(f.Type) {
				names[n] = true
			}
			continue
		}
		if name == "" {
			name = f.Name
		}
		names[name] = true
	}
	return names
}

func unionOf(sets ...map[string]bool) map[string]bool {
	u := map[string]bool{}
	for _, s := range sets {
		for k := range s {
			u[k] = true
		}
	}
	return u
}

func assertSameFields(t *testing.T, docName string, doc, want map[string]bool) {
	t.Helper()
	var missing, extra []string
	for k := range want {
		if !doc[k] {
			missing = append(missing, k)
		}
	}
	for k := range doc {
		if !want[k] {
			extra = append(extra, k)
		}
	}
	sort.Strings(missing)
	sort.Strings(extra)
	if len(missing) > 0 {
		t.Errorf("%s does not document the response fields %v", docName, missing)
	}
	if len(extra) > 0 {
		t.Errorf("%s documents the fields %v, which are not in the response", docName, extra)
	}
}

// fieldsAddedByDecorateModel are the fields that decorateModel() adds to a stored model in the responses.
var fieldsAddedByDecorateModel = map[string]bool{"category": true, "modelStage": true, "lineage": true}

// TestUserModelRespMatchesRecords checks that the response structs for the Swagger API documentation have the same
// JSON fields as the stored records plus the fields added by decorateModel().
func TestUserModelRespMatchesRecords(t *testing.T) {
	infraWant := unionOf(
		jsonFieldNames(reflect.TypeOf(onPremModelRecord{})),
		jsonFieldNames(reflect.TypeOf(cloudModelRecord{})),
		fieldsAddedByDecorateModel,
	)
	assertSameFields(t, "InfraModelResp", jsonFieldNames(reflect.TypeOf(InfraModelResp{})), infraWant)

	softwareWant := unionOf(
		jsonFieldNames(reflect.TypeOf(sourceSoftwareModelRecord{})),
		jsonFieldNames(reflect.TypeOf(targetSoftwareModelRecord{})),
		fieldsAddedByDecorateModel,
	)
	assertSameFields(t, "SoftwareModelResp", jsonFieldNames(reflect.TypeOf(SoftwareModelResp{})), softwareWant)

	assertSameFields(t, "InfraModelConvertResp", jsonFieldNames(reflect.TypeOf(InfraModelConvertResp{})),
		unionOf(infraWant, map[string]bool{"conversion": true}))
	assertSameFields(t, "SoftwareModelConvertResp", jsonFieldNames(reflect.TypeOf(SoftwareModelConvertResp{})),
		unionOf(softwareWant, map[string]bool{"conversion": true}))

	rdbmsWant := unionOf(
		jsonFieldNames(reflect.TypeOf(sourceRDBMSModelRecord{})),
		jsonFieldNames(reflect.TypeOf(targetRDBMSModelRecord{})),
		fieldsAddedByDecorateModel,
	)
	assertSameFields(t, "RDBMSModelResp", jsonFieldNames(reflect.TypeOf(RDBMSModelResp{})), rdbmsWant)
	assertSameFields(t, "RDBMSModelConvertResp", jsonFieldNames(reflect.TypeOf(RDBMSModelConvertResp{})),
		unionOf(rdbmsWant, map[string]bool{"conversion": true}))

	objectStorageWant := unionOf(
		jsonFieldNames(reflect.TypeOf(sourceObjectStorageModelRecord{})),
		jsonFieldNames(reflect.TypeOf(targetObjectStorageModelRecord{})),
		fieldsAddedByDecorateModel,
	)
	assertSameFields(t, "ObjectStorageModelResp", jsonFieldNames(reflect.TypeOf(ObjectStorageModelResp{})), objectStorageWant)
	assertSameFields(t, "ObjectStorageModelConvertResp", jsonFieldNames(reflect.TypeOf(ObjectStorageModelConvertResp{})),
		unionOf(objectStorageWant, map[string]bool{"conversion": true}))
}

// TestUserModelRespCoversDecoratedRecords checks that every field of a decorated record (as responded) is documented.
func TestUserModelRespCoversDecoratedRecords(t *testing.T) {
	cases := []struct {
		name   string
		record interface{}
		doc    interface{}
	}{
		{"onprem source", onPremModelRecord{ModelStage: StageSource, OnpremInfraModel: json.RawMessage(`{}`)}, InfraModelResp{}},
		{"cloud target", cloudModelRecord{cloudModelMeta: cloudModelMeta{IsCloudModel: true}, ModelStage: StageTarget, CloudInfraModel: json.RawMessage(`{}`)}, InfraModelResp{}},
		{"software source", sourceSoftwareModelRecord{softwareModelMeta: softwareModelMeta{IsSoftwareModel: true, ModelStage: StageSource}, SourceSoftwareModel: json.RawMessage(`{}`)}, SoftwareModelResp{}},
		{"software target", targetSoftwareModelRecord{softwareModelMeta: softwareModelMeta{IsSoftwareModel: true, ModelStage: StageTarget}, TargetSoftwareModel: json.RawMessage(`{}`)}, SoftwareModelResp{}},
		{"rdbms source", sourceRDBMSModelRecord{RDBMSModelRespInfo: RDBMSModelRespInfo{IsRDBMSModel: true, ModelStage: StageSource}, SourceRDBMSModel: json.RawMessage(`{}`)}, RDBMSModelResp{}},
		{"rdbms target", targetRDBMSModelRecord{RDBMSModelRespInfo: RDBMSModelRespInfo{IsRDBMSModel: true, ModelStage: StageTarget}, TargetRDBMSModel: json.RawMessage(`{}`)}, RDBMSModelResp{}},
		{"object storage source", sourceObjectStorageModelRecord{ObjectStorageModelRespInfo: ObjectStorageModelRespInfo{IsObjectStorageModel: true, ModelStage: StageSource}, SourceObjectStorageModel: json.RawMessage(`{}`)}, ObjectStorageModelResp{}},
		{"object storage target", targetObjectStorageModelRecord{ObjectStorageModelRespInfo: ObjectStorageModelRespInfo{IsObjectStorageModel: true, ModelStage: StageTarget}, TargetObjectStorageModel: json.RawMessage(`{}`)}, ObjectStorageModelResp{}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			decorated, err := decorateRecord(tc.record)
			if err != nil {
				t.Fatal(err)
			}
			documented := jsonFieldNames(reflect.TypeOf(tc.doc))
			for k := range decorated {
				if !documented[k] {
					t.Errorf("the response field '%s' is not documented in %T", k, tc.doc)
				}
			}
		})
	}
}
