//go:build linux

package szdiagnosticserver_test

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/senzing-garage/go-helpers/jsonutil"
	szconfigmanagerpb "github.com/senzing-garage/sz-sdk-proto/go/szconfigmanager"
	szpb "github.com/senzing-garage/sz-sdk-proto/go/szdiagnostic"
)

const AllLines = -1

// ----------------------------------------------------------------------------
// Interface methods - Examples for godoc documentation
// ----------------------------------------------------------------------------

func ExampleSzDiagnosticServer_CheckRepositoryPerformance() {
	// For more information,
	// visit https://github.com/senzing-garage/serve-grpc/blob/main/szdiagnosticserver/szdiagnosticserver_examples_test.go
	ctx := context.TODO()
	szDiagnosticServer := getSzDiagnosticServer(ctx)
	request := &szpb.CheckRepositoryPerformanceRequest{
		SecondsToRun: int32(1),
	}

	response, err := szDiagnosticServer.CheckRepositoryPerformance(ctx, request)
	if err != nil {
		fmt.Println(err)
	}

	redactKeys := []string{"numRecordsInserted"}
	fmt.Println(jsonutil.PrettyPrint(jsonutil.Truncate(response.GetResult(), AllLines, redactKeys...), jsonIndentation))
	// Output:
	// {
	//     "insertTime": 1000
	// }
}

func ExampleSzDiagnosticServer_GetRepositoryInfo() {
	// For more information,
	// visit https://github.com/senzing-garage/serve-grpc/blob/main/szdiagnosticserver/szdiagnosticserver_examples_test.go
	ctx := context.TODO()
	szDiagnosticServer := getSzDiagnosticServer(ctx)
	request := &szpb.GetRepositoryInfoRequest{}

	response, err := szDiagnosticServer.GetRepositoryInfo(ctx, request)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(jsonutil.PrettyPrint(response.GetResult(), jsonIndentation))
	// Output:
	// {
	//     "dataStores": [
	//         {
	//             "id": "CORE",
	//             "type": "sqlite3",
	//             "location": "nowhere"
	//         }
	//     ]
	// }
}

func ExampleSzDiagnosticServer_GetFeature() {
	// For more information,
	// visit https://github.com/senzing-garage/serve-grpc/blob/main/szdiagnosticserver/szdiagnosticserver_examples_test.go
	ctx := context.TODO()
	szDiagnosticServer := getSzDiagnosticServer(ctx)
	request := &szpb.GetFeatureRequest{
		FeatureId: int64(1),
	}

	response, err := szDiagnosticServer.GetFeature(ctx, request)
	if err != nil {
		fmt.Println(err)
	}

	// CULTURE is removed because its value differs between Senzing versions.
	// See https://github.com/senzing-garage/serve-grpc/issues/699
	fmt.Println(jsonutil.PrettyPrint(removeFeatureElement(response.GetResult(), "CULTURE"), jsonIndentation))
	// Output:
	// {
	//     "LIB_FEAT_ID": 1,
	//     "FTYPE_CODE": "NAME",
	//     "ELEMENTS": [
	//         {
	//             "FELEM_CODE": "FULL_NAME",
	//             "FELEM_VALUE": "Robert Smith"
	//         },
	//         {
	//             "FELEM_CODE": "SUR_NAME",
	//             "FELEM_VALUE": "Smith"
	//         },
	//         {
	//             "FELEM_CODE": "GIVEN_NAME",
	//             "FELEM_VALUE": "Robert"
	//         },
	//         {
	//             "FELEM_CODE": "CATEGORY",
	//             "FELEM_VALUE": "PERSON"
	//         },
	//         {
	//             "FELEM_CODE": "TOKENIZED_NM",
	//             "FELEM_VALUE": "ROBERT|SMITH"
	//         }
	//     ]
	// }
}

func ExampleSzDiagnosticServer_PurgeRepository() {
	// For more information,
	// visit https://github.com/senzing-garage/serve-grpc/blob/main/szdiagnosticserver/szdiagnosticserver_test.go
	ctx := context.TODO()
	szDiagnosticServer := getSzDiagnosticServer(ctx)
	request := &szpb.PurgeRepositoryRequest{}

	response, err := szDiagnosticServer.PurgeRepository(ctx, request)
	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(response)
	// Output:
}

func ExampleSzDiagnosticServer_Reinitialize() {
	// For more information,
	// visit https://github.com/senzing-garage/serve-grpc/blob/main/szdiagnosticserver/szdiagnosticserver_test.go
	ctx := context.TODO()
	szDiagnosticServer := getSzDiagnosticServer(ctx)
	szConfigManagerServer := getSzConfigManagerServer(ctx)
	getDefaultConfigIDRequest := &szconfigmanagerpb.GetDefaultConfigIdRequest{}

	getDefaultConfigIDResponse, err := szConfigManagerServer.GetDefaultConfigId(ctx, getDefaultConfigIDRequest)
	if err != nil {
		fmt.Println(err)
	}

	request := &szpb.ReinitializeRequest{
		ConfigId: getDefaultConfigIDResponse.GetResult(),
	}

	_, err = szDiagnosticServer.Reinitialize(ctx, request)
	if err != nil {
		fmt.Println(err)
	}
	// Output:
}

// ----------------------------------------------------------------------------
// Helper functions
// ----------------------------------------------------------------------------

type featureElement struct {
	FelemCode  string `json:"FELEM_CODE"`
	FelemValue string `json:"FELEM_VALUE"`
}

type feature struct {
	LibFeatID int64            `json:"LIB_FEAT_ID"`
	FtypeCode string           `json:"FTYPE_CODE"`
	Elements  []featureElement `json:"ELEMENTS"`
}

// removeFeatureElement returns the GetFeature JSON without the element whose FELEM_CODE is felemCode.
// If the JSON cannot be parsed, it is returned unchanged.
func removeFeatureElement(jsonText string, felemCode string) string {
	var parsed feature

	err := json.Unmarshal([]byte(jsonText), &parsed)
	if err != nil {
		return jsonText
	}

	elements := make([]featureElement, 0, len(parsed.Elements))

	for _, element := range parsed.Elements {
		if element.FelemCode != felemCode {
			elements = append(elements, element)
		}
	}

	parsed.Elements = elements

	result, err := json.Marshal(parsed)
	if err != nil {
		return jsonText
	}

	return string(result)
}
