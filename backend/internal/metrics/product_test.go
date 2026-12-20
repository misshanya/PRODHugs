package metrics

import (
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/prometheus/client_golang/prometheus"
)

func TestProductSnapshot(t *testing.T) {
	url := os.Getenv("TEST_POSTGRES_URL")
	if url == "" {
		t.Skip("requires TEST_POSTGRES_URL")
	}
	ctx := t.Context()
	db, err := pgx.Connect(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		if err := db.Close(ctx); err != nil {
			t.Error(err)
		}
	}()
	defer product.Store(nil)
	_, err = db.Exec(ctx, `
 CREATE TEMP TABLE users(id int, created_at timestamptz, hug_slots int, promoted_until timestamptz);
 CREATE TEMP TABLE balances(amount int);
 CREATE TEMP TABLE hugs(giver_id int,receiver_id int,created_at timestamptz,accepted_at timestamptz,status text);
 INSERT INTO users VALUES (1,now()-interval '60 hours',2,now()+interval '1 hour'),(2,now()-interval '205 hours',1,null),(3,now()-interval '750 hours',1,null),(4,now(),1,null),(5,null,1,null),(6,now()-interval '750 hours',1,null);
 INSERT INTO balances VALUES (15),(27);
 INSERT INTO hugs VALUES
 (1,4,now()-interval '50 hours',null,'declined'),
 (1,2,now()-interval '31 hours',now()-interval '20 hours','completed'),
 (2,3,now()-interval '2 hours',now()-interval '1 hour','completed'),
 (6,4,now()-interval '10 hours',null,'pending'),
 (5,4,now()-interval '10 days',null,'expired');`)
	if err != nil {
		t.Fatal(err)
	}
	if err = RefreshProduct(ctx, db); err != nil {
		t.Fatal(err)
	}
	s := product.Load()
	if s.Accounts != 6 || s.Registrations != 1 || s.Dau != 3 || s.Wau != 4 || s.Mau != 5 || s.Upgraded != 1 || s.Vip != 1 || s.Coins != 42 ||
		s.Base0 != 1 || s.Active0 != 1 || s.Base1 != 2 || s.Active1 != 1 || s.Base7 != 1 || s.Active7 != 1 || s.Base30 != 2 || s.Active30 != 1 ||
		s.Sent != 2 || s.Accepted != 2 || s.Pending != 1 || s.Mature != 2 || s.Converted != 1 || s.Median != 21600 {
		t.Fatalf("snapshot: %+v", s)
	}
}

func TestProductStaleness(t *testing.T) {
	defer product.Store(nil)
	reg := prometheus.NewRegistry()
	reg.MustRegister(productCollector{})
	for _, tc := range []struct {
		age      time.Duration
		families int
	}{{0, 2}, {13 * time.Minute, 1}} {
		product.Store(&productSample{at: time.Now().Add(-tc.age)})
		got, err := reg.Gather()
		if err != nil || len(got) != tc.families {
			t.Fatalf("age %v: %v %v", tc.age, got, err)
		}
	}
}
