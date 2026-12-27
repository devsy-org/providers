package digitalocean

import (
	"testing"

	"github.com/devsy-org/providers/lib/machine"
	"github.com/digitalocean/godo"
)

const testMachine = "devsy-a"

func TestDeleteByMark(t *testing.T) {
	const mine = "mine"
	tests := map[string]struct {
		volumeMark string
		droplet    bool
		wantLeft   int
		wantError  bool
	}{
		"own volume and a droplet an older version started": {volumeMark: mine, droplet: true},
		"volume marked by another create": {
			volumeMark: "theirs", droplet: true, wantLeft: 2, wantError: true,
		},
		"nothing left": {},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			api := newFakeAPI()
			driver := &Driver{API: api, Name: testMachine, Region: testRegion}
			if tc.volumeMark != "" {
				volume, err := api.CreateVolume(t.Context(), &godo.VolumeCreateRequest{
					Name: driver.Name, Tags: tagsFor(tc.volumeMark),
				})
				if err != nil {
					t.Fatal(err)
				}
				if tc.droplet {
					err = api.CreateDroplet(t.Context(), &godo.DropletCreateRequest{
						Name:    driver.Name,
						Volumes: []godo.DropletCreateVolume{{ID: volume.ID}},
					})
				}
				if err != nil {
					t.Fatal(err)
				}
			}

			err := driver.Delete(t.Context(), machine.Instance{ID: "volume:x", Attempt: mine})

			if (err != nil) != tc.wantError {
				t.Fatalf("delete error = %v, want error %v", err, tc.wantError)
			}
			if left := api.billable(); len(left) != tc.wantLeft {
				t.Fatalf("left %v, want %d", left, tc.wantLeft)
			}
		})
	}
}

func TestStartKeepsTheMark(t *testing.T) {
	api := newFakeAPI()
	driver := &Driver{
		API:    api,
		Name:   testMachine,
		Region: testRegion,
		Request: func() (*godo.DropletCreateRequest, error) {
			return &godo.DropletCreateRequest{Name: testMachine}, nil
		},
	}

	instance := machine.Instance{ID: "volume:v", Attempt: "a"}
	if err := driver.Start(t.Context(), instance); err != nil {
		t.Fatal(err)
	}

	if got := attemptOf(api.droplets[0].Tags); got != "a" {
		t.Fatalf("droplet mark = %q, want a", got)
	}
}
