package hyperscript

import "regexp"

// binary joins two expressions with an operator.
func binary(left Expression, operator string, right Expression) Value {
	return compound(operand(left) + " " + operator + " " + operand(right))
}

// Property is a property of the value, read and written.
func (value Value) Property(name PropertyName) Place {
	return place(operand(value) + "." + string(name))
}

// At is the item at index, of an array, or the property it names, of an
// object.
func (value Value) At(index Expression) Place {
	return place(operand(value) + "[" + index.HyperscriptExpression() + "]")
}

// Method calls a method of the value with arguments, and is what it gives
// back.
func (value Value) Method(name MethodName, arguments ...Expression) Value {
	return plain(operand(value) + "." + string(name) + "(" + list(arguments) + ")")
}

// Plus adds other to the value, or joins text.
func (value Value) Plus(other Expression) Value { return binary(value, "+", other) }

// Minus takes other from the value.
func (value Value) Minus(other Expression) Value { return binary(value, "-", other) }

// Times multiplies the value by other.
func (value Value) Times(other Expression) Value { return binary(value, "*", other) }

// DividedBy divides the value by other.
func (value Value) DividedBy(other Expression) Value { return binary(value, "/", other) }

// Modulo is what is left over when the value is divided by other.
func (value Value) Modulo(other Expression) Value { return binary(value, "mod", other) }

// Equals is whether the value is other, comparing as == does.
func (value Value) Equals(other Expression) Value { return binary(value, "is", other) }

// NotEquals is whether the value is not other.
func (value Value) NotEquals(other Expression) Value { return binary(value, "is not", other) }

// StrictlyEquals is whether the value is other, comparing as === does.
func (value Value) StrictlyEquals(other Expression) Value {
	return binary(value, "is really", other)
}

// StrictlyNotEquals is whether the value is not other, comparing as !==
// does.
func (value Value) StrictlyNotEquals(other Expression) Value {
	return binary(value, "is not really", other)
}

// IsLessThan is whether the value is less than other.
func (value Value) IsLessThan(other Expression) Value { return binary(value, "<", other) }

// IsAtMost is whether the value is less than or equal to other.
func (value Value) IsAtMost(other Expression) Value { return binary(value, "<=", other) }

// IsGreaterThan is whether the value is greater than other.
func (value Value) IsGreaterThan(other Expression) Value { return binary(value, ">", other) }

// IsAtLeast is whether the value is greater than or equal to other.
func (value Value) IsAtLeast(other Expression) Value { return binary(value, ">=", other) }

// Matches is whether the value, an element, matches selector.
func (value Value) Matches(selector Selector) Value {
	return compound(operand(value) + " matches " + selector.query())
}

// DoesNotMatch is whether the value, an element, does not match selector.
func (value Value) DoesNotMatch(selector Selector) Value {
	return compound(operand(value) + " does not match " + selector.query())
}

// MatchesPattern is whether the value, text, matches pattern.
func (value Value) MatchesPattern(pattern *regexp.Regexp) Value {
	return compound(operand(value) + " matches " + quote(pattern.String()))
}

// Contains is whether the value holds other: an item of an array, text in
// text, or an element inside an element.
func (value Value) Contains(other Expression) Value { return binary(value, "contains", other) }

// DoesNotContain is whether the value does not hold other.
func (value Value) DoesNotContain(other Expression) Value {
	return binary(value, "does not contain", other)
}

// IsIn is whether collection holds the value.
func (value Value) IsIn(collection Expression) Value { return binary(value, "is in", collection) }

// IsNotIn is whether collection does not hold the value.
func (value Value) IsNotIn(collection Expression) Value {
	return binary(value, "is not in", collection)
}

// In is the value looked for inside container, such as the paragraphs in
// an element.
func (value Value) In(container Expression) Value { return binary(value, "in", container) }

// StartsWith is whether the value, text, starts with other.
func (value Value) StartsWith(other Expression) Value { return binary(value, "starts with", other) }

// EndsWith is whether the value, text, ends with other.
func (value Value) EndsWith(other Expression) Value { return binary(value, "ends with", other) }

// IsBetween is whether the value is from low to high, both included.
func (value Value) IsBetween(low Expression, high Expression) Value {
	return compound(operand(value) + " is between " + operand(low) + " and " + operand(high))
}

// Precedes is whether the value, an element, comes before other in the
// page.
func (value Value) Precedes(other Expression) Value { return binary(value, "precedes", other) }

// Follows is whether the value, an element, comes after other in the page.
func (value Value) Follows(other Expression) Value { return binary(value, "follows", other) }

// Exists is whether the value is there: not null, and for a collection,
// not empty.
func (value Value) Exists() Value { return compound(operand(value) + " exists") }

// IsEmpty is whether the value is empty: null, empty text or a collection
// with nothing in it.
func (value Value) IsEmpty() Value { return compound(operand(value) + " is empty") }

// IsNotEmpty is whether the value holds something.
func (value Value) IsNotEmpty() Value { return compound(operand(value) + " is not empty") }

// IgnoringCase makes the comparison before it treat capitals and small
// letters alike.
func (value Value) IgnoringCase() Value { return compound(value.source + " ignoring case") }

// And is whether both the value and other are true.
func (value Value) And(other Expression) Value { return binary(value, "and", other) }

// Or is whether the value or other is true. In When, it watches both.
func (value Value) Or(other Expression) Value { return binary(value, "or", other) }

// Not is whether expression is false.
func Not(expression Expression) Value { return compound("not " + operand(expression)) }

// No is whether expression is missing or empty.
func No(expression Expression) Value { return compound("no " + operand(expression)) }

// Some is whether expression is there and not empty.
func Some(expression Expression) Value { return compound("some " + operand(expression)) }

// As converts the value; a conversion after another is piped after it.
func (value Value) As(conversion Conversion) Value {
	if value.converted {
		return Value{source: value.source + " | " + string(conversion), compound: true, converted: true}
	}
	return Value{source: operand(value) + " as " + string(conversion), compound: true, converted: true}
}

// Asserts stops the script with an error unless the value has type.
func (value Value) Asserts(name TypeName) Value {
	return plain(operand(value) + ":" + string(name))
}

// AssertsPresent stops the script with an error unless the value has type
// and is not null.
func (value Value) AssertsPresent(name TypeName) Value {
	return plain(operand(value) + ":" + string(name) + "!")
}

// Where keeps the items of the value for which condition, reading It, is
// true.
func (value Value) Where(condition Expression) Value {
	return compound(operand(value) + " where " + condition.HyperscriptExpression())
}

// SortedBy sorts the items of the value by key, reading It.
func (value Value) SortedBy(key Expression) Value {
	return compound(operand(value) + " sorted by " + key.HyperscriptExpression())
}

// Descending reverses the order of a sort.
func (value Value) Descending() Value { return compound(value.source + " descending") }

// MappedTo turns each item of the value into what projection reads, with
// It as the item.
func (value Value) MappedTo(projection Expression) Value {
	return compound(operand(value) + " mapped to " + projection.HyperscriptExpression())
}

// SplitBy cuts the value, text, into a list at each separator.
func (value Value) SplitBy(separator Expression) Value {
	return binary(value, "split by", separator)
}

// JoinedBy joins the items of the value into text, with separator between.
func (value Value) JoinedBy(separator Expression) Value {
	return binary(value, "joined by", separator)
}

// Beeping logs the value to the console as it is read, and reads it.
func Beeping(expression Expression) Value { return compound("beep! " + operand(expression)) }
