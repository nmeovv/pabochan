package web

import (
	"fmt"
	"testing"
	"testing/synctest"
	"time"
)

func reply(actor, subnet string) *attempt {
	return &attempt{actor: actor, subnet: subnet, poster: "cookie of " + actor}
}

func TestPanicNeedsManyNetworksAndEnds(t *testing.T) {
	for name, send := range map[string]func(k *risk, n int, subnet string){
		"threads": func(k *risk, n int, subnet string) {
			a := reply(fmt.Sprint(n), subnet)
			a.thread = true
			k.admit(a, nil, 0)
		},
		"challenges": func(k *risk, n int, subnet string) { k.admit(reply(fmt.Sprint(n), subnet), nil, riskLimit) },
		"newcomers": func(k *risk, n int, subnet string) {
			a := reply(fmt.Sprint(n), subnet)
			a.newcomer = true
			k.admit(a, nil, 0)
		},
	} {
		t.Run(name, func(t *testing.T) {
			synctest.Test(t, func(t *testing.T) {
				k := newRisk()
				for n := range panicNewcomers {
					send(k, n, "one network")
				}
				if _, on := k.state(&visitor{}); on {
					t.Fatal("one network turned the captcha on for everybody")
				}
				time.Sleep(panicWindow)
				for n := range panicNewcomers {
					send(k, 100+n, fmt.Sprint("slow", n))
					time.Sleep(panicWindow / 5)
				}
				if _, on := k.state(&visitor{}); on {
					t.Fatal("slow traffic turned the captcha on for everybody")
				}
				for n := range panicNewcomers {
					send(k, 200+n, fmt.Sprint("fast", n))
				}
				if k.admit(reply("reader", "home"), nil, 0) {
					t.Error("no captcha during the attack")
				}
				withPass := reply("regular", "home")
				withPass.pass = true
				if !k.admit(withPass, nil, 0) {
					t.Error("a pass must work during the attack")
				}
				time.Sleep(panicTime)
				if !k.admit(reply("reader", "home"), nil, 0) {
					t.Error("the captcha stayed after the attack")
				}
			})
		})
	}
}

func TestBurst(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		k := newRisk()
		for n := range actorBurst {
			if !k.admit(reply("a", "net"), nil, 0) {
				t.Fatalf("reply %d", n+1)
			}
		}
		failed := reply("b", "net")
		for range actorBurst + 1 {
			if !k.admit(failed, nil, 0) {
				t.Fatal("posts that failed count as sent")
			}
			k.forget(failed)
		}
		if k.admit(reply("a", "net"), nil, 0) {
			t.Error("one address floods")
		}
		allowed := 0
		for n := range subnetBurst {
			if k.admit(reply(fmt.Sprint(n), "net"), nil, 0) {
				allowed++
			}
		}
		if allowed != subnetBurst-actorBurst {
			t.Errorf("one network sent %d more replies", allowed)
		}
		time.Sleep(challengeTime)
		if !k.admit(reply("a", "net"), nil, 0) {
			t.Error("the challenge has no end")
		}
	})
}

func TestLimiterCapacity(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		l := newLimiter(time.Second, 2)
		for i := range maxBuckets {
			if !l.allow([]byte(fmt.Sprint(i))) {
				t.Fatal(i)
			}
		}
		if l.allow([]byte("next")) || !l.allow([]byte("0")) || l.allow([]byte("0")) {
			t.Fatal("capacity changed an existing limit")
		}
		time.Sleep(2 * time.Second)
		if !l.allow([]byte("next")) || len(l.buckets) != 1 {
			t.Fatal("full buckets were not released")
		}
	})
}
