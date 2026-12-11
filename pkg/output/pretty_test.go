package output

import (
	"bytes"
	"fmt"
	"testing"

	"github.com/yannh/kubeconform/pkg/resource"
	"github.com/yannh/kubeconform/pkg/validator"
)

func TestPrettyTextWrite(t *testing.T) {
	for _, testCase := range []struct {
		name        string
		withSummary bool
		isStdin     bool
		verbose     bool
		results     []validator.Result
		expect      string
	}{
		{
			"a single deployment, no summary, no verbose",
			false,
			false,
			false,
			[]validator.Result{},
			"",
		},
		{
			"a single deployment, summary, no verbose",
			true,
			false,
			false,
			[]validator.Result{
				{
					Resource: resource.Resource{
						Path: "deployment.yml",
						Bytes: []byte(`apiVersion: apps/v1
kind: Deployment
metadata:
  name: "my-app"
`),
					},
					Status: validator.Valid,
					Err:    nil,
				},
			},
			"Summary: 1 resource found in 1 file - Valid: 1, Invalid: 0, Errors: 0, Skipped: 0\n",
		},
		{
			"a single deployment, verbose, with summary",
			true,
			false,
			true,
			[]validator.Result{
				{
					Resource: resource.Resource{
						Path: "deployment.yml",
						Bytes: []byte(`apiVersion: apps/v1
kind: Deployment
metadata:
  name: "my-app"
`),
					},
					Status: validator.Valid,
					Err:    nil,
				},
			},
			"\033[32m✔\033[0m deployment.yml: \033[32mDeployment my-app is valid\033[0m\n" +
				"Summary: 1 resource found in 1 file - Valid: 1, Invalid: 0, Errors: 0, Skipped: 0\n",
		},
		{
			"a deployment that failed validation",
			false,
			false,
			false,
			[]validator.Result{
				{
					Resource: resource.Resource{
						Path: "deployment.yml",
						Bytes: []byte(`apiVersion: apps/v1
kind: Deployment
metadata:
  name: "my-app"
`),
					},
					Status: validator.Error,
					Err:    fmt.Errorf("could not find schema for Deployment"),
				},
			},
			"\033[31m✖\033[0m deployment.yml: \033[31mDeployment my-app failed validation: could not find schema for Deployment\033[0m\n",
		},
		{
			"a resource without a name that failed validation",
			false,
			false,
			false,
			[]validator.Result{
				{
					Resource: resource.Resource{
						Path:  "deployment.yml",
						Bytes: []byte(`kind: Deployment`),
					},
					Status: validator.Error,
					Err:    fmt.Errorf("error while parsing: missing 'apiVersion' key"),
				},
			},
			"\033[31m✖\033[0m deployment.yml: \033[31mfailed validation: error while parsing: missing 'apiVersion' key\033[0m\n",
		},
	} {
		w := new(bytes.Buffer)
		o := prettyOutput(w, testCase.withSummary, testCase.isStdin, testCase.verbose)

		for _, res := range testCase.results {
			o.Write(res)
		}
		o.Flush()

		if w.String() != testCase.expect {
			t.Errorf("%s - expected, but got:\n%s\n%s\n", testCase.name, testCase.expect, w)
		}
	}
}
