package freeipa

import (
	"encoding/json"
	"reflect"
	"testing"
)

func TestHost_ManagingHostUnmarshalJSON(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want []string
	}{
		{
			name: "absent",
			raw:  `{"result": {"fqdn": ["host.example.test"]}, "value": "host.example.test"}`,
		},
		{
			name: "single element",
			raw:  `{"result": {"fqdn": ["host.example.test"], "managing_host": ["host.example.test"]}, "value": "host.example.test"}`,
			want: []string{"host.example.test"},
		},
		{
			name: "multiple elements",
			raw:  `{"result": {"fqdn": ["host.example.test"], "managing_host": ["vip.example.test", "node01.example.test", "node02.example.test"]}, "value": "host.example.test"}`,
			want: []string{"vip.example.test", "node01.example.test", "node02.example.test"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var res HostShowResult
			if err := json.Unmarshal([]byte(tt.raw), &res); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res.Result.ManagingHost == nil {
				if tt.want != nil {
					t.Fatalf("ManagingHost is nil, want %v", tt.want)
				}
				return
			}
			if !reflect.DeepEqual(*res.Result.ManagingHost, tt.want) {
				t.Fatalf("ManagingHost = %v, want %v", *res.Result.ManagingHost, tt.want)
			}
		})
	}
}

func TestHost_ManagedbyHostUnmarshalJSON(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want []string
	}{
		{
			name: "absent",
			raw:  `{"result": {"fqdn": ["host.example.test"]}, "value": "host.example.test"}`,
		},
		{
			name: "single element",
			raw:  `{"result": {"fqdn": ["host.example.test"], "managedby_host": ["host.example.test"]}, "value": "host.example.test"}`,
			want: []string{"host.example.test"},
		},
		{
			name: "multiple elements",
			raw:  `{"result": {"fqdn": ["host.example.test"], "managedby_host": ["vip.example.test", "node01.example.test"]}, "value": "host.example.test"}`,
			want: []string{"vip.example.test", "node01.example.test"},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var res HostShowResult
			if err := json.Unmarshal([]byte(tt.raw), &res); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if res.Result.ManagedbyHost == nil {
				if tt.want != nil {
					t.Fatalf("ManagedbyHost is nil, want %v", tt.want)
				}
				return
			}
			if !reflect.DeepEqual(*res.Result.ManagedbyHost, tt.want) {
				t.Fatalf("ManagedbyHost = %v, want %v", *res.Result.ManagedbyHost, tt.want)
			}
		})
	}
}
