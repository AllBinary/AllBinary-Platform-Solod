// Generated Code Do Not Modify
// jpackage org.allbinary.graphics
// jclass OpenGLBitmap extends PlatformBitmapBase
// jfield OpenGLBitmap image
var OpenGLBitmap__sinit int64 = 0
func OpenGLBitmap__clinit() int64 {
	if (OpenGLBitmap__sinit != 0) {
		return 0
	}
	OpenGLBitmap__sinit = 1
	PlatformBitmapBase__clinit()
	return 0
	return 0
}
func OpenGLBitmap__initFields(this int64) int64 {
	return 0
	return 0
}
func OpenGLBitmap__init_1(this int64, p_bitmap int64) int64 {
	var l_bitmap int64 = p_bitmap
	_ = l_bitmap
	PlatformBitmapBase__init_0(this)
	if (jexc != 0) {
		return 0
	}
	OpenGLBitmap__initFields(this)
	OpenGLBitmap__uset_image(this, l_bitmap)
	return 0
	return 0
}
func OpenGLBitmap__new_1(p_bitmap int64) int64 {
	OpenGLBitmap__clinit()
	var this int64 = jnew(jcid_OpenGLBitmap, jsize_OpenGLBitmap)
	_ = this
	OpenGLBitmap__init_1(this, p_bitmap)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func OpenGLBitmap__m_getImage_0(this int64) int64 {
	return OpenGLBitmap__uget_image(this)
	return 0
	return 0
}
func OpenGLBitmap__m_getDepth_0(this int64) int64 {
	if jt(jm_isMutable_0(OpenGLBitmap__uget_image(this))) {
		var l_mutableImage int64 = OpenGLBitmap__uget_image(this)
		_ = l_mutableImage
		return jm_getDepth_0(l_mutableImage)
	} else {
		var l_immutableImage int64 = OpenGLBitmap__uget_image(this)
		_ = l_immutableImage
		return jm_getDepth_0(l_immutableImage)
	}
	return 0
	return 0
}
func OpenGLBitmap__m_getPixels_7__pAIIIIII(this int64, p_pixels int64, p_offset int64, p_stride int64, p_x int64, p_y int64, p_width int64, p_height int64) int64 {
	var l_pixels int64 = p_pixels
	_ = l_pixels
	var l_offset int64 = p_offset
	_ = l_offset
	var l_stride int64 = p_stride
	_ = l_stride
	var l_x int64 = p_x
	_ = l_x
	var l_y int64 = p_y
	_ = l_y
	var l_width int64 = p_width
	_ = l_width
	var l_height int64 = p_height
	_ = l_height
	if jt(jm_isMutable_0(OpenGLBitmap__uget_image(this))) {
		var l_mutableImage int64 = OpenGLBitmap__uget_image(this)
		_ = l_mutableImage
		jm_getRGB_7__hAIIIIII(l_mutableImage, l_pixels, l_offset, l_stride, l_x, l_y, l_width, l_height)
		if (jexc != 0) {
			return 0
		}
	} else {
		var l_immutableImage int64 = OpenGLBitmap__uget_image(this)
		_ = l_immutableImage
		jm_getRGB_7__hAIIIIII(l_immutableImage, l_pixels, l_offset, l_stride, l_x, l_y, l_width, l_height)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func OpenGLBitmap__m_setPixels_7__pAIIIIII(this int64, p_pixels int64, p_offset int64, p_stride int64, p_x int64, p_y int64, p_width int64, p_height int64) int64 {
	var l_pixels int64 = p_pixels
	_ = l_pixels
	var l_offset int64 = p_offset
	_ = l_offset
	var l_stride int64 = p_stride
	_ = l_stride
	var l_x int64 = p_x
	_ = l_x
	var l_y int64 = p_y
	_ = l_y
	var l_width int64 = p_width
	_ = l_width
	var l_height int64 = p_height
	_ = l_height
	jm_setRGB2_7__hAIIIIII(OpenGLBitmap__uget_image(this), l_pixels, l_offset, l_height, l_x, l_y, l_width, l_height)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func OpenGLBitmap__m_getWidth_0(this int64) int64 {
	return jm_getWidth_0(OpenGLBitmap__uget_image(this))
	return 0
	return 0
}
func OpenGLBitmap__m_getHeight_0(this int64) int64 {
	return jm_getHeight_0(OpenGLBitmap__uget_image(this))
	return 0
	return 0
}
func OpenGLBitmap__m_recycle_0(this int64) int64 {
	jm_disposeImage_1__hO(DisposalUtil__s_getInstance_0(), OpenGLBitmap__uget_image(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

