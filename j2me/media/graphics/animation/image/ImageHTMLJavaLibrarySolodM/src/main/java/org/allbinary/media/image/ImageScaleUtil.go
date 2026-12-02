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
// jclass ImageScaleUtil extends Object
var ImageScaleUtil__sinit int64 = 0
var ImageScaleUtil__sv_instance int64 = 0
func ImageScaleUtil__sget_instance() int64 {
	ImageScaleUtil__clinit()
	return ImageScaleUtil__sv_instance
	return 0
}
func ImageScaleUtil__sset_instance(v int64) int64 {
	ImageScaleUtil__clinit()
	ImageScaleUtil__sv_instance = v
	return v
	return 0
}
func ImageScaleUtil__clinit() int64 {
	if (ImageScaleUtil__sinit != 0) {
		return 0
	}
	ImageScaleUtil__sinit = 1
	Object__clinit()
	ImageScaleUtil__sv_instance = ImageScaleUtil__new_0()
	return 0
	return 0
}
func ImageScaleUtil__initFields(this int64) int64 {
	return 0
	return 0
}
func ImageScaleUtil__s_getInstance_0() int64 {
	ImageScaleUtil__clinit()
	return ImageScaleUtil__sget_instance()
	return 0
	return 0
}
func ImageScaleUtil__init_0(this int64) int64 {
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	ImageScaleUtil__initFields(this)
	return 0
	return 0
}
func ImageScaleUtil__new_0() int64 {
	ImageScaleUtil__clinit()
	var this int64 = jnew(jcid_ImageScaleUtil, jsize_ImageScaleUtil)
	_ = this
	ImageScaleUtil__init_0(this)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func ImageScaleUtil__m_createImage2_7__pOODDDDZ(this int64, p_imageCache int64, p_originalImage int64, p_scaleNominatorX int64, p_scaleDenominatorX int64, p_scaleNominatorY int64, p_scaleDenominatorY int64, p_cached int64) int64 {
	var l_imageCache int64 = p_imageCache
	_ = l_imageCache
	var l_originalImage int64 = p_originalImage
	_ = l_originalImage
	var l_scaleNominatorX int64 = p_scaleNominatorX
	_ = l_scaleNominatorX
	var l_scaleDenominatorX int64 = p_scaleDenominatorX
	_ = l_scaleDenominatorX
	var l_scaleNominatorY int64 = p_scaleNominatorY
	_ = l_scaleNominatorY
	var l_scaleDenominatorY int64 = p_scaleDenominatorY
	_ = l_scaleDenominatorY
	var l_cached int64 = p_cached
	_ = l_cached
	return jm_createImage3_8__hOODDDDZZ(this, l_imageCache, l_originalImage, l_scaleNominatorX, l_scaleDenominatorX, l_scaleNominatorY, l_scaleDenominatorY, l_cached, 1)
	return 0
	return 0
}
func ImageScaleUtil__m_createImage3_8__pOODDDDZZ(this int64, p_imageCache int64, p_originalImage int64, p_scaleNominatorX int64, p_scaleDenominatorX int64, p_scaleNominatorY int64, p_scaleDenominatorY int64, p_cached int64, p_mutable int64) int64 {
	var l_imageCache int64 = p_imageCache
	_ = l_imageCache
	var l_originalImage int64 = p_originalImage
	_ = l_originalImage
	var l_scaleNominatorX int64 = p_scaleNominatorX
	_ = l_scaleNominatorX
	var l_scaleDenominatorX int64 = p_scaleDenominatorX
	_ = l_scaleDenominatorX
	var l_scaleNominatorY int64 = p_scaleNominatorY
	_ = l_scaleNominatorY
	var l_scaleDenominatorY int64 = p_scaleDenominatorY
	_ = l_scaleDenominatorY
	var l_cached int64 = p_cached
	_ = l_cached
	var l_mutable int64 = p_mutable
	_ = l_mutable
	var l_scaleX int64 = jd2f(jd((jf(l_scaleNominatorX) / jf(l_scaleDenominatorX))))
	_ = l_scaleX
	var l_scaleY int64 = jd2f(jd((jf(l_scaleNominatorY) / jf(l_scaleDenominatorY))))
	_ = l_scaleY
	return jm_createImage_5__hOODDZ(this, l_imageCache, l_originalImage, l_scaleX, l_scaleY, l_cached)
	return 0
	return 0
}
func ImageScaleUtil__m_createImage_5__pOODDZ(this int64, p_imageCache int64, p_originalImage int64, p_scaleX int64, p_scaleY int64, p_cached int64) int64 {
	var l_imageCache int64 = p_imageCache
	_ = l_imageCache
	var l_originalImage int64 = p_originalImage
	_ = l_originalImage
	var l_scaleX int64 = p_scaleX
	_ = l_scaleX
	var l_scaleY int64 = p_scaleY
	_ = l_scaleY
	var l_cached int64 = p_cached
	_ = l_cached
	return jm_createImageInternal_3__hODD(this, l_originalImage, l_scaleX, l_scaleY)
	return 0
	return 0
}
func ImageScaleUtil__m_createImageInternal_3__pODD(this int64, p_originalImage int64, p_scaleX int64, p_scaleY int64) int64 {
	var l_originalImage int64 = p_originalImage
	_ = l_originalImage
	var l_scaleX int64 = p_scaleX
	_ = l_scaleX
	var l_scaleY int64 = p_scaleY
	_ = l_scaleY
	var l_image int64 = jm_getInstance_2__hII(ImageCreationUtil__s_getInstance_0(), jr_d2i((jd2f(jd((jf(jd2f(jl2d(jm_getWidth_0(l_originalImage)))) * jf(l_scaleX)))))), jr_d2i((jd2f(jd((jf(jd2f(jl2d(jm_getHeight_0(l_originalImage)))) * jf(l_scaleY)))))))
	_ = l_image
	if (jexc != 0) {
		return 0
	}
	if jt(jm_isMutable_0(l_image)) {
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
		var l_htmlImage int64 = l_image
		_ = l_htmlImage
		var l_canvasImage int64 = jm_getImage_0(l_htmlImage)
		_ = l_canvasImage
		if (jexc != 0) {
			return 0
		}
		var l_canvasSurface int64 = jm_getCanvasSurface_1__hO(l_htmlImage, l_canvasImage)
		_ = l_canvasSurface
		if (jexc != 0) {
			return 0
		}
		jm_drawImage_9__hOIIIIIIUU(l_canvasSurface, l_originalPlayNImage, 0, 0, jm_getWidth_0(l_image), jm_getHeight_0(l_image), 0, 0, jm_width_0(l_originalPlayNImage), jm_height_0(l_originalPlayNImage))
		if (jexc != 0) {
			return 0
		}
		return l_image
	} else {
		jthrow(Exception__new_1(jr_literal(&jls_29d57fce40d7, "Not Mutable")))
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
var jls_29d57fce40d7 int64 = 0

