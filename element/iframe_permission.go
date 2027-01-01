package element

// Permission is a browser feature a frame may use, listed in its allow
// attribute: the permissions policy of the page inside it.
type Permission string

// The features pages most often let a frame use.
const (
	PermissionAccelerometer        Permission = "accelerometer"
	PermissionAutoplay             Permission = "autoplay"
	PermissionBluetooth            Permission = "bluetooth"
	PermissionCamera               Permission = "camera"
	PermissionClipboardRead        Permission = "clipboard-read"
	PermissionClipboardWrite       Permission = "clipboard-write"
	PermissionDisplayCapture       Permission = "display-capture"
	PermissionEncryptedMedia       Permission = "encrypted-media"
	PermissionFullscreen           Permission = "fullscreen"
	PermissionGamepad              Permission = "gamepad"
	PermissionGeolocation          Permission = "geolocation"
	PermissionGyroscope            Permission = "gyroscope"
	PermissionLocalFonts           Permission = "local-fonts"
	PermissionMagnetometer         Permission = "magnetometer"
	PermissionMicrophone           Permission = "microphone"
	PermissionMidi                 Permission = "midi"
	PermissionPayment              Permission = "payment"
	PermissionPictureInPicture     Permission = "picture-in-picture"
	PermissionPublicKeyCredentials Permission = "publickey-credentials-get"
	PermissionScreenWakeLock       Permission = "screen-wake-lock"
	PermissionSerial               Permission = "serial"
	PermissionStorageAccess        Permission = "storage-access"
	PermissionUsb                  Permission = "usb"
	PermissionWebShare             Permission = "web-share"
	PermissionWindowManagement     Permission = "window-management"
	PermissionXrSpatialTracking    Permission = "xr-spatial-tracking"
)

// Allow lets the page inside the frame use a feature, added to those it
// may use already, so calls chain: AllowCamera().AllowMicrophone().
func (i *iframe) Allow(permission Permission) *iframe {
	allowed := i.el.GetAttribute("allow")
	if allowed != "" {
		allowed += "; "
	}
	i.el.AddAttribute("allow", allowed+string(permission))
	return i
}
