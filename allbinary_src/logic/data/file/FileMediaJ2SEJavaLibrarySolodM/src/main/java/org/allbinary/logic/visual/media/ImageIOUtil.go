// Generated Code Do Not Modify
// jpackage org.allbinary.logic.visual.media
// jclass ImageIOUtil extends Object
var ImageIOUtil__sinit int64 = 0
func ImageIOUtil__clinit() int64 {
	if (ImageIOUtil__sinit != 0) {
		return 0
	}
	ImageIOUtil__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func ImageIOUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func ImageIOUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return ImageIOUtil__initFields(this)
	return 0
}
func ImageIOUtil__new_0() int64 {
	ImageIOUtil__clinit()
	var this int64 = jnew(jcid_ImageIOUtil, jsize_ImageIOUtil)
	_ = this
	ImageIOUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageIOUtil__s_read_1__pO(p_file int64) int64 {
	ImageIOUtil__clinit()
	var l_file int64 = p_file
	_ = l_file
	return ImageIO__s_read_1__hU(AbFileNativeUtil__s_get_1__hO(l_file))
	return 0
	return 0
}
func ImageIOUtil__s_write_3__pOSO(p_renderedImage int64, p_name int64, p_file int64) int64 {
	ImageIOUtil__clinit()
	var l_renderedImage int64 = p_renderedImage
	_ = l_renderedImage
	var l_name int64 = p_name
	_ = l_name
	var l_file int64 = p_file
	_ = l_file
	return ImageIO__s_write_3__hOSU(l_renderedImage, l_name, AbFileNativeUtil__s_get_1__hO(l_file))
	return 0
	return 0
}

