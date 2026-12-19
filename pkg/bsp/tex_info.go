package bsp

func newTexInfo(flags int32, material string) TexInfo {
	return TexInfo{Flags: flags, Material: material}
}

// TexInfo keeps the surface flags of a texinfo_t and its resolved, lower-cased
// material name.
type TexInfo struct {
	Flags    int32
	Material string
}

// Sky reports whether the surface shows the 2D or 3D sky.
func (t TexInfo) Sky() bool { return t.Flags&(SurfSky|SurfSky2D) != 0 }
