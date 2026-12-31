package three

// sceneDescription is what the browser builds a scene from, written into
// the page as JSON: data, not code.
type sceneDescription struct {
	Camera     cameraDescription  `json:"camera"`
	Background string             `json:"background,omitempty"`
	Fog        *fogDescription    `json:"fog,omitempty"`
	Controls   *controls          `json:"controls,omitempty"`
	Shadows    bool               `json:"shadows,omitempty"`
	Children   []*nodeDescription `json:"children"`
}

type cameraDescription struct {
	FieldOfView float64    `json:"fieldOfView"`
	Position    [3]float64 `json:"position"`
	Target      [3]float64 `json:"target"`
}

type fogDescription struct {
	Color string  `json:"color"`
	Near  float64 `json:"near"`
	Far   float64 `json:"far"`
}

type controls struct {
	AutoRotate float64 `json:"autoRotate,omitempty"`
	Zoom       bool    `json:"zoom"`
}

// nodeDescription is one object of a scene: a mesh, a group, a light,
// particles or a model.
type nodeDescription struct {
	Kind          string               `json:"kind"`
	Position      *[3]float64          `json:"position,omitempty"`
	Rotation      *[3]float64          `json:"rotation,omitempty"`
	Scale         *[3]float64          `json:"scale,omitempty"`
	Spin          *[3]float64          `json:"spin,omitempty"`
	Float         *floatDescription    `json:"float,omitempty"`
	CastShadow    bool                 `json:"castShadow,omitempty"`
	ReceiveShadow bool                 `json:"receiveShadow,omitempty"`
	Geometry      *geometryDescription `json:"geometry,omitempty"`
	Material      *materialDescription `json:"material,omitempty"`
	Color         *colorDescription    `json:"color,omitempty"`
	GroundColor   *colorDescription    `json:"groundColor,omitempty"`
	Intensity     *float64             `json:"intensity,omitempty"`
	Count         int                  `json:"count,omitempty"`
	Radius        float64              `json:"radius,omitempty"`
	Size          float64              `json:"size,omitempty"`
	Address       string               `json:"address,omitempty"`
	Children      []*nodeDescription   `json:"children,omitempty"`
}

type floatDescription struct {
	Height float64 `json:"height"`
	Speed  float64 `json:"speed"`
}

// colorDescription is a colour written as CSS hex, or a palette hue the
// browser looks up for the reader's colour scheme.
type colorDescription struct {
	Hex string `json:"hex,omitempty"`
	Hue Hue    `json:"hue,omitempty"`
}

type geometryDescription struct {
	Kind      string    `json:"kind"`
	Arguments []float64 `json:"arguments"`
}

type materialDescription struct {
	Kind        string            `json:"kind"`
	Color       *colorDescription `json:"color,omitempty"`
	Emissive    *colorDescription `json:"emissive,omitempty"`
	Metalness   *float64          `json:"metalness,omitempty"`
	Roughness   *float64          `json:"roughness,omitempty"`
	Opacity     *float64          `json:"opacity,omitempty"`
	Wireframe   bool              `json:"wireframe,omitempty"`
	FlatShading bool              `json:"flatShading,omitempty"`
}
