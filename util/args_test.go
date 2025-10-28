package util

import "testing"

func TestFormDomains(t *testing.T) {
	type args struct {
		machineRoot string
		cnameRoot   string
		overallRoot string
	}
	tests := []struct {
		name   string
		args   args
		mroot  string
		cnroot string
	}{
		{
			name:  "Non-default",
			args:  args{machineRoot: "example.systems", cnameRoot: "example.net"},
			mroot: "example.systems", cnroot: "example.net",
		},
		{
			name:  "Autoform",
			args:  args{machineRoot: "", cnameRoot: "", overallRoot: "example.com"},
			mroot: "ts.example.com", cnroot: "example.com",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, got1 := FormDomains(tt.args.machineRoot, tt.args.cnameRoot, tt.args.overallRoot)
			if got != tt.mroot {
				t.Errorf("FormDomains() got = %v, mroot %v", got, tt.mroot)
			}
			if got1 != tt.cnroot {
				t.Errorf("FormDomains() got1 = %v, mroot %v", got1, tt.cnroot)
			}
		})
	}
}
