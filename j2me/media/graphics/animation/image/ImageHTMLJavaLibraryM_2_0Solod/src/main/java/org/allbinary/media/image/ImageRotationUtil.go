//
// *
// * AllBinary Open License Version 1
// * Copyright (c) 2011 AllBinary
// * 
// * By agreeing to this license you and any business entity you represent are
// * legally bound to the AllBinary Open License Version 1 legal agreement.
// * 
// * You may obtain the AllBinary Open License Version 1 legal agreement from
// * AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// * 
// * Created By: Travis Berthelot
// *  
// 
// Generated Code Do Not Modify
// jpackage org.allbinary.media.image
// jclass ImageRotationUtil extends Object
// jfield ImageRotationUtil playnUtil
var ImageRotationUtil__sinit int64 = 0
var ImageRotationUtil__sv_instance int64 = 0
func ImageRotationUtil__sget_instance() int64 {
	ImageRotationUtil__clinit()
	return ImageRotationUtil__sv_instance
	return 0
}
func ImageRotationUtil__sset_instance(v int64) int64 {
	ImageRotationUtil__clinit()
	ImageRotationUtil__sv_instance = v
	return v
	return 0
}
func ImageRotationUtil__clinit() int64 {
	if (ImageRotationUtil__sinit != 0) {
		return 0
	}
	ImageRotationUtil__sinit = 1
	Object__clinit()
	ImageRotationUtil__sv_instance = ImageRotationUtil__new_0()
	return 0
	return 0
}
func ImageRotationUtil__initFields(this int64) int64 {
	ImageRotationUtil__uset_playnUtil(this, HTMLPlaynUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageRotationUtil__s_getInstance_0() int64 {
	ImageRotationUtil__clinit()
	return ImageRotationUtil__sget_instance()
	return 0
	return 0
}
func ImageRotationUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageRotationUtil__initFields(this)
	return 0
	return 0
}
func ImageRotationUtil__new_0() int64 {
	ImageRotationUtil__clinit()
	var this int64 = jnew(jcid_ImageRotationUtil, jsize_ImageRotationUtil)
	_ = this
	ImageRotationUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageRotationUtil__m_rotateImage_3__pOOI(this int64, p_originalImage int64, p_image int64, p_totalAngle int64) int64 {
	var l_originalImage int64 = p_originalImage
	_ = l_originalImage
	var l_image int64 = p_image
	_ = l_image
	var l_totalAngle int64 = p_totalAngle
	_ = l_totalAngle
	if jt(jm_isMutable_0(l_image)) {
		var l_htmlImage int64 = l_image
		_ = l_htmlImage
		var l_canvasImage int64 = jm_getImage_0(l_htmlImage)
		_ = l_canvasImage
		if (jexc != 0) {
			return 0
		}
		var l_canvas int64 = jm_getCanvas_1__hO(ImageRotationUtil__uget_playnUtil(this), l_canvasImage)
		_ = l_canvas
		if (jexc != 0) {
			return 0
		}
		jm_save_0(l_canvas)
		if (jexc != 0) {
			return 0
		}
		jm_clear_0(l_canvas)
		if (jexc != 0) {
			return 0
		}
		jm_translate_2__hII(l_canvas, jidiv(jm_getWidth_0(l_originalImage), 2), jidiv(jm_getHeight_0(l_originalImage), 2))
		if (jexc != 0) {
			return 0
		}
		var l_image2 int64 = jm_rotateImageCanvasSurface_4__hOOOI(this, l_originalImage, l_image, l_canvas, l_totalAngle)
		_ = l_image2
		if (jexc != 0) {
			return 0
		}
		jm_drawImage_3__hOOO(this, l_originalImage, l_image, l_canvas)
		if (jexc != 0) {
			return 0
		}
		jm_restore_0(l_canvas)
		if (jexc != 0) {
			return 0
		}
		return l_image2
	} else {
		return 0
	}
	return 0
	return 0
}
func ImageRotationUtil__m_rotateImageCanvasSurfaceClear_4__pOOOI(this int64, p_originalImage int64, p_image int64, p_canvasSurface int64, p_totalAngle int64) int64 {
	var l_originalImage int64 = p_originalImage
	_ = l_originalImage
	var l_image int64 = p_image
	_ = l_image
	var l_canvasSurface int64 = p_canvasSurface
	_ = l_canvasSurface
	var l_totalAngle int64 = p_totalAngle
	_ = l_totalAngle
	if jt(jm_isMutable_0(l_image)) {
		jm_translate_2__hII(l_canvasSurface, jidiv(ji((0 - jm_getWidth_0(l_originalImage))), 2), jidiv(ji((0 - jm_getHeight_0(l_originalImage))), 2))
		if (jexc != 0) {
			return 0
		}
		jm_clear_0(l_canvasSurface)
		if (jexc != 0) {
			return 0
		}
		jm_translate_2__hII(l_canvasSurface, jidiv(jm_getWidth_0(l_originalImage), 2), jidiv(jm_getHeight_0(l_originalImage), 2))
		if (jexc != 0) {
			return 0
		}
		return jm_rotateImageCanvasSurface_4__hOOOI(this, l_originalImage, l_image, l_canvasSurface, l_totalAngle)
	} else {
		return 0
	}
	return 0
	return 0
}
func ImageRotationUtil__m_rotateImageCanvasSurface_4__pOOOI(this int64, p_originalImage int64, p_image int64, p_canvasSurface int64, p_totalAngle int64) int64 {
	var l_originalImage int64 = p_originalImage
	_ = l_originalImage
	var l_image int64 = p_image
	_ = l_image
	var l_canvasSurface int64 = p_canvasSurface
	_ = l_canvasSurface
	var l_totalAngle int64 = p_totalAngle
	_ = l_totalAngle
	if jt(jm_isMutable_0(l_image)) {
		jm_rotate_1__hD(l_canvasSurface, jd2f(Math__s_toRadians_1(jl2d(l_totalAngle))))
		if (jexc != 0) {
			return 0
		}
		return l_image
	} else {
		return 0
	}
	return 0
	return 0
}
func ImageRotationUtil__m_drawImage_3__pOOO(this int64, p_originalImage int64, p_image int64, p_canvasSurface int64) int64 {
	var l_originalImage int64 = p_originalImage
	_ = l_originalImage
	var l_image int64 = p_image
	_ = l_image
	var l_canvasSurface int64 = p_canvasSurface
	_ = l_canvasSurface
	var l_originalPlayNImage int64 = 0
	_ = l_originalPlayNImage
	if jt(jm_isMutable_0(l_originalImage)) {
		var l_originalHTMLImage int64 = l_originalImage
		_ = l_originalHTMLImage
		l_originalPlayNImage = jm_getImage_0(l_originalHTMLImage)
		if (jexc != 0) {
			return 0
		}
	} else {
		var l_originalHTMLImage int64 = l_originalImage
		_ = l_originalHTMLImage
		l_originalPlayNImage = jm_getImage_0(l_originalHTMLImage)
		if (jexc != 0) {
			return 0
		}
	}
	jm_draw_3__hOII(l_canvasSurface, l_originalPlayNImage, jidiv(ji((0 - jm_getWidth_0(l_originalImage))), 2), jidiv(ji((0 - jm_getHeight_0(l_originalImage))), 2))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func ImageRotationUtil__m_createRotatedImage_2__pOI(this int64, p_originalImage int64, p_rotationInDegrees int64) int64 {
	var l_originalImage int64 = p_originalImage
	_ = l_originalImage
	var l_rotationInDegrees int64 = p_rotationInDegrees
	_ = l_rotationInDegrees
	var l_image int64 = jm_createImageWH_2__hII(ImageCreationUtil__s_getInstance_0(), jm_getWidth_0(l_originalImage), jm_getHeight_0(l_originalImage))
	_ = l_image
	if (jexc != 0) {
		return 0
	}
	var l_rotatedImage int64 = jm_rotateImage_3__hOOI(this, l_originalImage, l_image, l_rotationInDegrees)
	_ = l_rotatedImage
	if (jexc != 0) {
		return 0
	}
	if jt(jb((l_rotatedImage == 0))) {
		jthrow(Exception__new_1(jr_literal(&jls_29d57fce40d7, "Not Mutable")))
		if (jexc != 0) {
			return 0
		}
	}
	return l_rotatedImage
	return 0
	return 0
}
var jls_29d57fce40d7 int64 = 0

