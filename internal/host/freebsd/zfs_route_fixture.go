//go:build horvium_native_fixture

// SPDX-License-Identifier: BSD-3-Clause
package freebsd

import (
	"context"
	"fmt"
	"os/exec"
	"slices"
	"strconv"
	"sync"
)

const zfsRouteCandidate = "/root/work/.tools/tuple-candidate/freebsd-version"

// One original inspection has two domain windows around the two policy groups.
// Each letter denotes one fresh version command, including both collector passes.
const zfsRouteOrder = "BBBBSSBBBBSSPPRRSSBBBBPPRRSSBBBBBBBBSSBBBBSS"

type zfsRouteKey struct{}
type zfsRouteMarkKey struct{}
type zfsRouteTicketKey struct{}

type zfsRouteProof struct {
	sync.Mutex
	arm                           string
	counts, collections           [4]int
	selected, launched, completed int
	err                           string
	sealed                        bool
}

type zfsRouteMark struct {
	kind, collection, pass int
	request                bool
}

type zfsRouteTicket struct {
	proof                         *zfsRouteProof
	index                         int
	path                          string
	args                          []string
	prepared, launched, completed bool
}

func withZFSRoute(ctx context.Context, arm string) context.Context {
	p := &zfsRouteProof{arm: arm}
	if arm != "reference" && arm != "candidate" {
		p.arm = "invalid"
		p.err = "arm"
	}
	return context.WithValue(ctx, zfsRouteKey{}, p)
}

func (p *zfsRouteProof) fail(reason string) {
	if p.err == "" {
		p.err = reason
	}
}

func zfsRouteKind(name string) int {
	switch name {
	case "backing":
		return 0
	case "system":
		return 1
	case "property":
		return 2
	case "provider":
		return 3
	}
	return -1
}

func zfsRouteCollection(ctx context.Context, name string) context.Context {
	p, _ := ctx.Value(zfsRouteKey{}).(*zfsRouteProof)
	if p == nil {
		return ctx
	}
	p.Lock()
	defer p.Unlock()
	if p.sealed {
		return ctx
	}
	kind := zfsRouteKind(name)
	mark := zfsRouteMark{kind: kind, pass: -1}
	if kind < 0 {
		p.fail("collector")
	} else {
		if p.collections[kind] >= [4]int{48, 24, 8, 8}[kind] {
			p.fail("collection_overflow")
		} else {
			p.collections[kind]++
		}
		mark.collection = p.collections[kind]
	}
	return context.WithValue(ctx, zfsRouteMarkKey{}, mark)
}

func zfsRoutePass(ctx context.Context, pass int) context.Context {
	mark, ok := ctx.Value(zfsRouteMarkKey{}).(zfsRouteMark)
	if !ok {
		return ctx
	}
	mark.pass = pass
	return context.WithValue(ctx, zfsRouteMarkKey{}, mark)
}

func zfsRouteRequest(ctx context.Context, version bool) context.Context {
	mark, ok := ctx.Value(zfsRouteMarkKey{}).(zfsRouteMark)
	if !ok {
		return ctx
	}
	mark.request = version
	return context.WithValue(ctx, zfsRouteMarkKey{}, mark)
}

// Dispatch accepts only the original fixed command. It never interprets paths,
// shell text or arguments from the fixture environment or from a request.
func selectZFSRoute(ctx context.Context, path string, args []string) (context.Context, string, []string, error) {
	p, _ := ctx.Value(zfsRouteKey{}).(*zfsRouteProof)
	if p == nil {
		return ctx, path, args, nil
	}
	mark, marked := ctx.Value(zfsRouteMarkKey{}).(zfsRouteMark)
	if path != "/bin/freebsd-version" && (!marked || !mark.request) {
		return ctx, path, args, nil
	}
	p.Lock()
	defer p.Unlock()
	if p.sealed {
		return ctx, "", nil, ErrUnavailable
	}
	if ctx.Err() != nil {
		p.fail("select_cancelled")
		return ctx, "", nil, ctx.Err()
	}
	if path != "/bin/freebsd-version" || !slices.Equal(args, []string{"-kru"}) {
		p.fail("request")
	}
	if !marked || !mark.request || mark.kind < 0 || mark.kind >= 4 {
		p.fail("unmarked")
	}
	if p.err == "" {
		if p.selected >= 176 || p.selected != p.completed || p.launched != p.completed {
			p.fail("selection_order")
		} else {
			kind := mark.kind
			if "BSPR"[kind] != zfsRouteOrder[p.selected%len(zfsRouteOrder)] || mark.collection != p.counts[kind]/2+1 || mark.pass != p.counts[kind]%2 {
				p.fail(fmt.Sprintf("collector_order_%d_%d_%d", mark.kind, mark.collection, mark.pass))
			}
		}
	}
	if p.err != "" {
		return ctx, "", nil, ErrUnavailable
	}
	p.counts[mark.kind]++
	p.selected++
	if p.arm == "candidate" {
		path, args = "/bin/sh", []string{"-o", "pipefail", zfsRouteCandidate, "-kru"}
	}
	ticket := &zfsRouteTicket{proof: p, index: p.selected, path: path, args: slices.Clone(args)}
	return context.WithValue(ctx, zfsRouteTicketKey{}, ticket), path, args, nil
}

func prepareZFSRoute(ctx context.Context, cmd *exec.Cmd) error {
	t, _ := ctx.Value(zfsRouteTicketKey{}).(*zfsRouteTicket)
	if t == nil {
		return nil
	}
	p := t.proof
	p.Lock()
	defer p.Unlock()
	if p.sealed {
		return ErrUnavailable
	}
	valid := cmd != nil && cmd.Path == "/usr/bin/timeout" && len(cmd.Args) == 5+len(t.args) && slices.Equal(cmd.Args[:3], []string{"/usr/bin/timeout", "-s", "KILL"})
	if valid {
		seconds, err := strconv.ParseFloat(cmd.Args[3], 64)
		valid = err == nil && seconds > 0 && seconds <= 10 && cmd.Args[4] == t.path && slices.Equal(cmd.Args[5:], t.args)
	}
	if ctx.Err() != nil {
		p.fail("prepare_cancelled")
	} else if !valid || t.prepared || t.index != p.selected {
		p.fail("guard")
	}
	if p.err != "" {
		return ErrUnavailable
	}
	t.prepared = true
	return nil
}

func launchZFSRoute(ctx context.Context) {
	t, _ := ctx.Value(zfsRouteTicketKey{}).(*zfsRouteTicket)
	if t == nil {
		return
	}
	p := t.proof
	p.Lock()
	defer p.Unlock()
	if p.sealed {
		return
	}
	if !t.prepared || t.launched || t.index != p.launched+1 {
		p.fail("launch_order")
		return
	}
	t.launched = true
	p.launched++
}

// The caller invokes this only after its sole owner has joined Wait, stream
// drainage and guard proof. A late owner never mutates this proof record.
func finishZFSRoute(ctx context.Context, err error) {
	t, _ := ctx.Value(zfsRouteTicketKey{}).(*zfsRouteTicket)
	if t == nil {
		return
	}
	p := t.proof
	p.Lock()
	defer p.Unlock()
	if p.sealed {
		return
	}
	if ctx.Err() != nil {
		p.fail("wait_cancelled")
		return
	}
	if err != nil {
		if t.launched {
			p.fail("wait")
		} else {
			p.fail("launch")
		}
		return
	}
	if !t.launched || t.completed || t.index != p.completed+1 {
		p.fail("completion_order")
		return
	}
	t.completed = true
	p.completed++
}

func zfsRouteResult(ctx context.Context) (string, bool) {
	p, _ := ctx.Value(zfsRouteKey{}).(*zfsRouteProof)
	if p == nil {
		return "", false
	}
	p.Lock()
	defer p.Unlock()
	if !p.sealed && ctx.Err() != nil {
		p.fail("result_cancelled")
	}
	p.sealed = true
	complete := p.err == "" && p.selected == 176 && p.launched == 176 && p.completed == 176 && p.counts == [4]int{96, 48, 16, 16} && p.collections == [4]int{48, 24, 8, 8}
	err := p.err
	if err == "" {
		err = "none"
		if p.selected != p.completed {
			if p.selected != p.launched {
				err = "launch_incomplete"
			} else {
				err = "wait_incomplete"
			}
		} else if !complete {
			err = "prefix"
		}
	}
	return fmt.Sprintf("arm=%s;complete=%d;counts=%d,%d,%d,%d;selected=%d;launched=%d;completed=%d;error=%s", p.arm, boolInt(complete), p.counts[0], p.counts[1], p.counts[2], p.counts[3], p.selected, p.launched, p.completed, err), complete
}

func boolInt(value bool) int {
	if value {
		return 1
	}
	return 0
}
