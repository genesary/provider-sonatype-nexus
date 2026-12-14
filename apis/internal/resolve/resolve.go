// Package resolve resolves the fields of managed resources that name other
// Nexus objects from the managed resources that manage those objects.
package resolve

import (
	"context"
	"strings"

	"github.com/crossplane/crossplane-runtime/v2/pkg/meta"
	"github.com/crossplane/crossplane-runtime/v2/pkg/reference"
	"github.com/crossplane/crossplane-runtime/v2/pkg/resource"
	xpv2 "github.com/crossplane/crossplane/apis/v2/core/v2"
	"github.com/pkg/errors"
	corev1 "k8s.io/api/core/v1"
)

// selfValue is what the referencing resource extracts to when a selector or a
// reference designates it. It is never a Nexus name, so it cannot collide with
// a target's, and it is dropped from the resolved values.
const selfValue = "\x00self"

// unreadyPrefix starts what a target that is not Ready extracts to in Names,
// followed by the target's name. It is never a Nexus name.
const unreadyPrefix = "\x00unready/"

// errNotReady is the error of a required reference to a target that is not
// Ready, as crossplane-runtime reports it.
const errNotReady = "referenced field was empty (referenced resource may not yet be ready)"

// readyExternalName extracts the external name of a target managed resource
// once it is Ready, meaning its controller has observed it in Nexus, and
// nothing before. The resolver treats an empty value as a target that is not
// ready yet: a required reference fails, so the referencing resource is
// retried rather than created against an object Nexus does not have yet.
//
// The managed resource named self, if any, extracts to selfValue instead, so
// that a selector matching the referencing resource does not wait on a
// resource that cannot become Ready before it resolves.
func readyExternalName(self string) reference.ExtractValueFn {
	return func(target resource.Managed) string {
		if self != "" && target.GetName() == self {
			return selfValue
		}

		if target.GetCondition(xpv2.TypeReady).Status != corev1.ConditionTrue {
			return ""
		}

		return meta.GetExternalName(target)
	}
}

// readyExternalNames is readyExternalName, except that a target other than
// self that is not Ready extracts to unreadyPrefix followed by its name, so
// that no two such targets extract to the same value.
func readyExternalNames(self string) reference.ExtractValueFn {
	extract := readyExternalName(self)

	return func(target resource.Managed) string {
		if (self == "" || target.GetName() != self) && target.GetCondition(xpv2.TypeReady).Status != corev1.ConditionTrue {
			return unreadyPrefix + target.GetName()
		}

		return extract(target)
	}
}

// Names resolves the names in values, the field at path, from the target
// managed resources that refs or selector designate in namespace, by their
// external name once they are Ready. A managed resource named self is left
// out, so that a selector matching the referencing resource does not make it
// contain itself; pass an empty self when the target is of another kind.
// A target an Optional policy skipped because it is not Ready is left out of
// values but kept in refs, so that the reference stays in the spec and joins
// values once it is Ready and resolved again, as its resolve policy allows.
//
// A field that none of values, refs and selector sets is left unset rather
// than resolved to an empty list: an unset field is not managed, while an
// empty one asks for no names at all.
func Names(
	ctx context.Context,
	resolver *reference.APIResolver,
	namespace, self, path string,
	target reference.To,
	values *[]string,
	refs *[]xpv2.Reference,
	selector *xpv2.Selector,
) error {
	if *values == nil && len(*refs) == 0 && selector == nil {
		return nil
	}

	rsp, err := resolver.ResolveMultiple(ctx, reference.MultiResolutionRequest{
		CurrentValues: *values,
		References:    *refs,
		Selector:      selector,
		To:            target,
		Extract:       readyExternalNames(self),
		Namespace:     namespace,
	})
	if err != nil {
		return errors.Wrap(err, path)
	}

	// The resolver takes the selector path when no reference is set, or when
	// the selector's resolve policy is Always, and the reference path
	// otherwise.
	fromSelector := selector != nil && (len(*refs) == 0 || selector.Policy.IsResolvePolicyAlways())

	err = requireReady(rsp.ResolvedValues, rsp.ResolvedReferences, fromSelector, selector)
	if err != nil {
		return errors.Wrap(err, path)
	}

	*values, *refs = withoutUnresolved(rsp.ResolvedValues, rsp.ResolvedReferences)

	return nil
}

// requireReady returns an error for the first value that names a target that
// is not Ready, unless the policy that applies to it is Optional: that of the
// selector when fromSelector, and that of the paired reference otherwise.
func requireReady(values []string, refs []xpv2.Reference, fromSelector bool, selector *xpv2.Selector) error {
	for idx, value := range values {
		if !strings.HasPrefix(value, unreadyPrefix) {
			continue
		}

		var policy *xpv2.Policy

		switch {
		case fromSelector:
			policy = selector.Policy
		case idx < len(refs):
			policy = refs[idx].Policy
		}

		if !policy.IsResolutionPolicyOptional() {
			return errors.New(errNotReady)
		}
	}

	return nil
}

// withoutUnresolved returns values and refs, which the resolver pairs up by
// index, without the entries that resolved to the referencing resource
// itself, and values without the entries that resolved to nothing or to a
// target that is not Ready: their refs are kept so that a target that is not
// Ready yet is not forgotten.
func withoutUnresolved(values []string, refs []xpv2.Reference) ([]string, []xpv2.Reference) {
	if len(values) != len(refs) {
		return values, refs
	}

	keptValues := make([]string, 0, len(values))
	keptRefs := make([]xpv2.Reference, 0, len(refs))

	for idx, value := range values {
		if value == selfValue {
			continue
		}

		keptRefs = append(keptRefs, refs[idx])

		if value != "" && !strings.HasPrefix(value, unreadyPrefix) {
			keptValues = append(keptValues, value)
		}
	}

	return keptValues, keptRefs
}

// Name resolves the name in value, the field at path, from the target managed
// resource that ref or selector designates in namespace, by its external name
// once it is Ready. A target an Optional policy skipped because it is not
// Ready leaves value empty.
func Name(
	ctx context.Context,
	resolver *reference.APIResolver,
	namespace, path string,
	target reference.To,
	value *string,
	ref **xpv2.Reference,
	selector *xpv2.Selector,
) error {
	rsp, err := resolver.Resolve(ctx, reference.ResolutionRequest{
		CurrentValue: *value,
		Reference:    *ref,
		Selector:     selector,
		To:           target,
		Extract:      readyExternalName(""),
		Namespace:    namespace,
	})
	if err != nil {
		return errors.Wrap(err, path)
	}

	*value = rsp.ResolvedValue
	*ref = rsp.ResolvedReference

	return nil
}

// OptionalName is Name for a field that is a pointer, and is nil when empty.
func OptionalName(
	ctx context.Context,
	resolver *reference.APIResolver,
	namespace, path string,
	target reference.To,
	value **string,
	ref **xpv2.Reference,
	selector *xpv2.Selector,
) error {
	resolved := reference.FromPtrValue(*value)

	err := Name(ctx, resolver, namespace, path, target, &resolved, ref, selector)
	if err != nil {
		return err
	}

	*value = reference.ToPtrValue(resolved)

	return nil
}
