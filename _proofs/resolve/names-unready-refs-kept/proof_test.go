//proof:target apis/internal/resolve

package resolve_test

import (
	"context"
	"fmt"
	"slices"
	"testing"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reference"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	crfake "sigs.k8s.io/controller-runtime/pkg/client/fake"

	iamv1alpha1 "github.com/genesary/provider-sonatype-nexus/apis/iam/v1alpha1"
	"github.com/genesary/provider-sonatype-nexus/apis/internal/resolve"
)

// unreadyRefsCase is one call of Names: targets t0..t(n-1), each Ready when
// its bit is set in ready, designated by references to the first refCount
// targets and, when withSelector, by a selector matching every target and,
// when selfMatched, the referencing resource.
type unreadyRefsCase struct {
	n, ready, refCount            int
	withSelector, selfMatched     bool
	refOptional, selectorOptional bool
	always                        bool
}

func TestProofUnreadyRefsKept(t *testing.T) {
	scheme := runtime.NewScheme()
	_ = iamv1alpha1.AddToScheme(scheme)

	optional, required := xpv2.ResolutionPolicyOptional, xpv2.ResolutionPolicyRequired
	always, ifNotPresent := xpv2.ResolvePolicyAlways, xpv2.ResolvePolicy("IfNotPresent")
	labels := map[string]string{"team": "a"}

	checked := 0

	for n := range 4 {
		for ready := range 1 << n {
			for refCount := range n + 1 {
				for _, withSelector := range []bool{false, true} {
					for _, selfMatched := range []bool{false, true} {
						for _, refOptional := range []bool{false, true} {
							for _, selectorOptional := range []bool{false, true} {
								for _, isAlways := range []bool{false, true} {
									c := unreadyRefsCase{n, ready, refCount, withSelector, selfMatched, refOptional, selectorOptional, isAlways}
									if (refCount == 0 && !withSelector) || (selfMatched && !withSelector) {
										continue
									}

									objects := []client.Object{}

									from := &iamv1alpha1.Role{ObjectMeta: metav1.ObjectMeta{Name: "from", Namespace: "ns"}}
									from.SetConditions(xpv2.Creating())

									if selfMatched {
										from.SetLabels(labels)
									}

									objects = append(objects, from)

									for i := range n {
										target := &iamv1alpha1.Role{ObjectMeta: metav1.ObjectMeta{Name: fmt.Sprintf("t%d", i), Namespace: "ns", Labels: labels}}
										meta.SetExternalName(target, fmt.Sprintf("ext-t%d", i))

										if ready&(1<<i) != 0 {
											target.SetConditions(xpv2.Available())
										} else {
											target.SetConditions(xpv2.Creating())
										}

										objects = append(objects, target)
									}

									kube := crfake.NewClientBuilder().WithScheme(scheme).WithObjects(objects...).Build()

									policy := func(isOptional bool) *xpv2.Policy {
										p := &xpv2.Policy{Resolution: &required, Resolve: &ifNotPresent}
										if isOptional {
											p.Resolution = &optional
										}

										if isAlways {
											p.Resolve = &always
										}

										return p
									}

									var refs []xpv2.Reference
									for i := range refCount {
										refs = append(refs, xpv2.Reference{Name: fmt.Sprintf("t%d", i), Policy: policy(refOptional)})
									}

									var selector *xpv2.Selector
									if withSelector {
										selector = &xpv2.Selector{MatchLabels: labels, Policy: policy(selectorOptional)}
									}

									var values []string

									err := resolve.Names(context.Background(), reference.NewAPIResolver(kube, from), "ns", "from", "spec.forProvider.roles",
										reference.To{Managed: &iamv1alpha1.Role{}, List: &iamv1alpha1.RoleList{}}, &values, &refs, selector)

									unreadyRefsCheck(t, c, values, refs, err)

									checked++
								}
							}
						}
					}
				}
			}
		}
	}

	t.Logf("%d calls checked", checked)
}

// unreadyRefsCheck checks U1 to U3, and that Ready targets resolve to their
// external names, for the call c that returned values, refs and err.
func unreadyRefsCheck(t *testing.T, c unreadyRefsCase, values []string, refs []xpv2.Reference, err error) {
	t.Helper()

	// The path the resolver takes, and the targets it designates.
	fromSelector := c.withSelector && (c.refCount == 0 || c.always)

	designated, isOptional := c.refCount, c.refOptional
	if fromSelector {
		designated, isOptional = c.n, c.selectorOptional
	}

	var wantValues, wantRefs []string

	unready := false

	for i := range designated {
		wantRefs = append(wantRefs, fmt.Sprintf("t%d", i))

		if c.ready&(1<<i) != 0 {
			wantValues = append(wantValues, fmt.Sprintf("ext-t%d", i))
		} else {
			unready = true
		}
	}

	// U3, and a selector matching nothing but the referencing resource.
	noMatch := fromSelector && c.n == 0 && !c.selfMatched
	if wantErr := (unready || noMatch) && !isOptional; (err != nil) != wantErr {
		t.Fatalf("%+v: error %v, want error %t", c, err, wantErr)
	}

	if err != nil || noMatch {
		return
	}

	gotRefs := make([]string, 0, len(refs))
	for _, ref := range refs {
		gotRefs = append(gotRefs, ref.Name)
	}

	slices.Sort(gotRefs)
	slices.Sort(values)

	// U1: every designated target keeps its reference; U2: only Ready ones
	// give a value, their external name.
	if !slices.Equal(gotRefs, wantRefs) || !slices.Equal(values, wantValues) {
		t.Fatalf("%+v: values %q refs %v, want values %q refs %v", c, values, gotRefs, wantValues, wantRefs)
	}
}
