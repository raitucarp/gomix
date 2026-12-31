package hyperscript

// LocalStorage is the browser's storage for the site, which keeps text
// between visits. Read and write it with Method and the storage methods:
//
//	LocalStorage().Method(MethodSetItem, Words("theme"), Words("dark"))
func LocalStorage() Value { return plain("localStorage") }

// SessionStorage is the browser's storage for the site in this tab,
// emptied when the tab closes.
func SessionStorage() Value { return plain("sessionStorage") }

// Methods of LocalStorage and SessionStorage.
const (
	MethodGetItem    MethodName = "getItem"
	MethodSetItem    MethodName = "setItem"
	MethodRemoveItem MethodName = "removeItem"
)

// Properties of the event EventStorage names, which a page gets when
// another tab of the site changes LocalStorage. PropertyKey is the key it
// changed.
const (
	PropertyNewValue    PropertyName = "newValue"
	PropertyOldValue    PropertyName = "oldValue"
	PropertyStorageArea PropertyName = "storageArea"
)
