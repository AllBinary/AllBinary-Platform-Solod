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
// jfield ImageRotationUtil imageJ2SERotationUtil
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
	ImageRotationUtil__uset_imageJ2SERotationUtil(this, ImageJ2SERotationUtil__s_getInstance_0())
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
		var l_j2seImage int64 = l_image
		_ = l_j2seImage
		var l_newBufferedImage int64 = jm_getImage_0(l_j2seImage)
		_ = l_newBufferedImage
		if (jexc != 0) {
			return 0
		}
		var l_originalAwtImage int64 = 0
		_ = l_originalAwtImage
		if jt(jm_isMutable_0(l_originalImage)) {
			var l_originalJ2SEImage int64 = l_originalImage
			_ = l_originalJ2SEImage
			l_originalAwtImage = jm_getImage_0(l_originalJ2SEImage)
			if (jexc != 0) {
				return 0
			}
		} else {
			var l_originalJ2SEImage int64 = l_originalImage
			_ = l_originalJ2SEImage
			l_originalAwtImage = jm_getImage_0(l_originalJ2SEImage)
			if (jexc != 0) {
				return 0
			}
		}
		jm_rotateImage_3__hOOI(ImageRotationUtil__uget_imageJ2SERotationUtil(this), l_originalAwtImage, l_newBufferedImage, l_totalAngle)
		if (jexc != 0) {
			return 0
		}
	} else {
		PreLogUtil__s_putOE_4__hSOSO(jr_literal(&jls_29d57fce40d7, "Not Mutable"), this, jr_literal(&jls_5a928a7e4e9a, "getRotatedImage"), Exception__new_0())
		if (jexc != 0) {
			return 0
		}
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
	if jt(jm_isMutable_0(l_image)) {
		var l_originalAwtImage int64 = 0
		_ = l_originalAwtImage
		if jt(jm_isMutable_0(l_originalImage)) {
			var l_originalJ2SEImage int64 = l_originalImage
			_ = l_originalJ2SEImage
			l_originalAwtImage = jm_getImage_0(l_originalJ2SEImage)
			if (jexc != 0) {
				return 0
			}
		} else {
			var l_originalJ2SEImage int64 = l_originalImage
			_ = l_originalJ2SEImage
			l_originalAwtImage = jm_getImage_0(l_originalJ2SEImage)
			if (jexc != 0) {
				return 0
			}
		}
		var l_j2seImage int64 = l_image
		_ = l_j2seImage
		var l_newBufferedImage int64 = jm_getImage_0(l_j2seImage)
		_ = l_newBufferedImage
		if (jexc != 0) {
			return 0
		}
		var l_bufferedImage int64 = jm_createRotatedImage_3__hOOI(ImageRotationUtil__uget_imageJ2SERotationUtil(this), l_originalAwtImage, l_newBufferedImage, l_rotationInDegrees)
		_ = l_bufferedImage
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
var jls_5a928a7e4e9a int64 = 0

