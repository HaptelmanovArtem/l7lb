package endpoints

import "testing"

func TestParseServiceHost(t *testing.T) {
	const defaultNamespace = "my-app"

	tests := []struct {
		name          string
		rawURL        string
		wantService   string
		wantNamespace string
		port          string
		wantErr       bool
	}{
		{
			name:          "full name with port",
			rawURL:        "http://echo-service.l7lb.svc.cluster.local:8080",
			wantService:   "echo-service",
			port:          "8080",
			wantNamespace: "l7lb",
		},
		{
			name:          "full name without port",
			rawURL:        "http://cms-api.services.svc.cluster.local",
			wantService:   "cms-api",
			port:          "80",
			wantNamespace: "services",
		},
		{
			name:          "service called svc",
			rawURL:        "http://svc.l7lb.svc.cluster.local",
			wantService:   "svc",
			port:          "80",
			wantNamespace: "l7lb",
		},
		{
			name:    "external host",
			rawURL:  "http://db.example.com",
			wantErr: true,
		},
		{
			name:    "empty host",
			rawURL:  "http://",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service, namespace, _, err := parseK8sServiceHost(tt.rawURL)

			if tt.wantErr {
				if err == nil {
					t.Fatalf("%q: expected an error, got service %q and namespace %q", tt.rawURL, service, namespace)
				}
				return
			}

			if err != nil {
				t.Fatalf("%q: unexpected error: %v", tt.rawURL, err)
			}
			if service != tt.wantService {
				t.Errorf("%q: expected service %q, got %q", tt.rawURL, tt.wantService, service)
			}
			if namespace != tt.wantNamespace {
				t.Errorf("%q: expected namespace %q, got %q", tt.rawURL, tt.wantNamespace, namespace)
			}
		})
	}
}
