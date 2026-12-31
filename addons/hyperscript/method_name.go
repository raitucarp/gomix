package hyperscript

// MethodName is the name of a method of an element or another object of
// the browser, called with Value.Method. A method of your own is
// MethodName("refresh"), written once where it is declared.
type MethodName string

// Methods of elements, strings, arrays and dialogs.
const (
	MethodAppend          MethodName = "append"
	MethodBlur            MethodName = "blur"
	MethodClick           MethodName = "click"
	MethodClose           MethodName = "close"
	MethodClosest         MethodName = "closest"
	MethodConcat          MethodName = "concat"
	MethodEvery           MethodName = "every"
	MethodFilter          MethodName = "filter"
	MethodFind            MethodName = "find"
	MethodFocus           MethodName = "focus"
	MethodIncludes        MethodName = "includes"
	MethodIndexOf         MethodName = "indexOf"
	MethodMap             MethodName = "map"
	MethodPop             MethodName = "pop"
	MethodPreventDefault  MethodName = "preventDefault"
	MethodPush            MethodName = "push"
	MethodQuerySelector   MethodName = "querySelector"
	MethodRemove          MethodName = "remove"
	MethodReplace         MethodName = "replace"
	MethodReportValidity  MethodName = "reportValidity"
	MethodRequestSubmit   MethodName = "requestSubmit"
	MethodReset           MethodName = "reset"
	MethodScrollIntoView  MethodName = "scrollIntoView"
	MethodShift           MethodName = "shift"
	MethodShowModal       MethodName = "showModal"
	MethodShowPopover     MethodName = "showPopover"
	MethodSlice           MethodName = "slice"
	MethodSome            MethodName = "some"
	MethodSort            MethodName = "sort"
	MethodSplice          MethodName = "splice"
	MethodStopPropagation MethodName = "stopPropagation"
	MethodSubmit          MethodName = "submit"
	MethodToLowerCase     MethodName = "toLowerCase"
	MethodToUpperCase     MethodName = "toUpperCase"
	MethodTogglePopover   MethodName = "togglePopover"
	MethodTrim            MethodName = "trim"
	MethodUnshift         MethodName = "unshift"
)
