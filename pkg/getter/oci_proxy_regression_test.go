/*
Copyright The Helm Authors.
Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package getter

import (
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestOCIGetterHonorsProxyEnvironment(t *testing.T) {
	if os.Getenv("HELM_OCI_PROXY_HELPER") == "1" {
		getter, err := NewOCIGetter(WithTimeout(2 * time.Second))
		if err != nil {
			t.Fatal(err)
		}
		if _, err := getter.Get("oci://oci-proxy-target.invalid/example/chart:1.0.0"); err == nil {
			t.Fatal("expected the synthetic registry request to fail")
		}
		return
	}

	hits := make(chan struct{}, 1)
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		select {
		case hits <- struct{}{}:
		default:
		}
		http.Error(w, "synthetic proxy rejection", http.StatusBadGateway)
	}))
	defer proxy.Close()

	cmd := exec.Command(os.Args[0], "-test.run=^TestOCIGetterHonorsProxyEnvironment$", "-test.count=1")
	env := make([]string, 0, len(os.Environ())+5)
	for _, entry := range os.Environ() {
		key := strings.ToUpper(strings.SplitN(entry, "=", 2)[0])
		switch key {
		case "HTTP_PROXY", "HTTPS_PROXY", "ALL_PROXY", "NO_PROXY", "HELM_OCI_PROXY_HELPER":
			continue
		}
		env = append(env, entry)
	}
	cmd.Env = append(env,
		"HELM_OCI_PROXY_HELPER=1",
		"HTTP_PROXY="+proxy.URL,
		"HTTPS_PROXY="+proxy.URL,
		"NO_PROXY=",
		"no_proxy=",
	)
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("helper process failed: %v\n%s", err, output)
	}

	select {
	case <-hits:
	default:
		t.Fatal("OCI registry request did not pass through the configured proxy")
	}
}
