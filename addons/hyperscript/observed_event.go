package hyperscript

import (
	"strings"

	"github.com/raitucarp/gomix/value"
)

// MutationKind is a kind of change Mutation watches for.
type MutationKind string

// The kinds of change an element can go through.
const (
	MutationChildren     MutationKind = "childList"
	MutationText         MutationKind = "characterData"
	MutationAttributes   MutationKind = "attributes"
	MutationEverythingIn MutationKind = "subtree"
)

// Mutation fires when the element changes: its children, its text or its
// attributes, or only the kinds and attributes Of names.
func Mutation() *MutationTrigger { return &MutationTrigger{} }

// MutationTrigger watches an element for changes.
type MutationTrigger struct {
	watched []string
}

// Of watches only these kinds of change.
func (mutation *MutationTrigger) Of(kinds ...MutationKind) *MutationTrigger {
	for _, kind := range kinds {
		mutation.watched = append(mutation.watched, string(kind))
	}
	return mutation
}

// OfAttributes watches only these attributes.
func (mutation *MutationTrigger) OfAttributes(attributes ...AttributeName) *MutationTrigger {
	for _, attribute := range attributes {
		mutation.watched = append(mutation.watched, "@"+string(attribute))
	}
	return mutation
}

// Name is how hyperscript names the watch.
func (mutation *MutationTrigger) Name() string {
	if len(mutation.watched) == 0 {
		return "mutation"
	}
	return "mutation of " + strings.Join(mutation.watched, " or ")
}

// HyperscriptHandler writes the watch alone as a handler.
func (mutation *MutationTrigger) HyperscriptHandler() string { return mutation.Name() }

// Intersection fires as the element comes into view and leaves it. Take
// PropertyIntersecting with Listener.Taking to know which.
func Intersection() *IntersectionTrigger { return &IntersectionTrigger{} }

// PropertyIntersecting is whether an intersection event found the element
// in view.
const PropertyIntersecting PropertyName = "intersecting"

// IntersectionTrigger watches whether an element is in view.
type IntersectionTrigger struct {
	threshold Expression
	margin    value.Value
}

// Threshold is how much of the element, from 0 to 1, must be in view.
func (intersection *IntersectionTrigger) Threshold(share float64) *IntersectionTrigger {
	intersection.threshold = Number(share)
	return intersection
}

// Margin grows or shrinks the view by a length before checking.
func (intersection *IntersectionTrigger) Margin(margin value.Value) *IntersectionTrigger {
	intersection.margin = margin
	return intersection
}

// Name is how hyperscript names the watch. The having clauses follow the
// arguments, so they are written by the listener through suffix.
func (intersection *IntersectionTrigger) Name() string { return "intersection" }

// suffix writes the having clauses that follow the trigger.
func (intersection *IntersectionTrigger) suffix() string {
	clauses := []string{}
	if intersection.margin != nil {
		clauses = append(clauses, "margin "+quote(intersection.margin.Value()))
	}
	if intersection.threshold != nil {
		clauses = append(clauses, "threshold "+intersection.threshold.HyperscriptExpression())
	}
	if len(clauses) == 0 {
		return ""
	}
	return " having " + strings.Join(clauses, " and ")
}

// HyperscriptHandler writes the watch alone as a handler.
func (intersection *IntersectionTrigger) HyperscriptHandler() string {
	return intersection.Name() + intersection.suffix()
}

// Properties a resize event carries: EventResize on an element fires
// whenever its size changes.
const (
	PropertyWidth       PropertyName = "width"
	PropertyHeight      PropertyName = "height"
	PropertyContentRect PropertyName = "contentRect"
)
