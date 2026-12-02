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
// jpackage org.allbinary.animation.image
// jclass AllBinaryNoFlickerAndroidImageRotationAnimation extends ImageBaseRotationAnimation
// jfield AllBinaryNoFlickerAndroidImageRotationAnimation imageModifierUtil androidImageUtil matrix halfWidth halfHeight increment originalImage twoImages imageToShow bufferedImageIndex
var AllBinaryNoFlickerAndroidImageRotationAnimation__sinit int64 = 0
func AllBinaryNoFlickerAndroidImageRotationAnimation__clinit() int64 {
	if (AllBinaryNoFlickerAndroidImageRotationAnimation__sinit != 0) {
		return 0
	}
	AllBinaryNoFlickerAndroidImageRotationAnimation__sinit = 1
	ImageBaseRotationAnimation__clinit()
	return 0
	return 0
}
func AllBinaryNoFlickerAndroidImageRotationAnimation__initFields(this int64) int64 {
	AllBinaryNoFlickerAndroidImageRotationAnimation__uset_imageModifierUtil(this, ImageModifierUtil__s_getInstanceOrCreate_0())
	if (jexc != 0) {
		return 0
	}
	AllBinaryNoFlickerAndroidImageRotationAnimation__uset_androidImageUtil(this, AndroidImageUtil__s_getInstance_0())
	if (jexc != 0) {
		return 0
	}
	AllBinaryNoFlickerAndroidImageRotationAnimation__uset_matrix(this, Matrix__new_0())
	if (jexc != 0) {
		return 0
	}
	AllBinaryNoFlickerAndroidImageRotationAnimation__uset_twoImages(this, jr_newArray(2))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AllBinaryNoFlickerAndroidImageRotationAnimation__init_5(this int64, p_originalImage int64, p_image int64, p_angleInfo int64, p_totalAngle int64, p_animationBehavior int64) int64 {
	var l_originalImage int64 = p_originalImage
	_ = l_originalImage
	var l_image int64 = p_image
	_ = l_image
	var l_angleInfo int64 = p_angleInfo
	_ = l_angleInfo
	var l_totalAngle int64 = p_totalAngle
	_ = l_totalAngle
	var l_animationBehavior int64 = p_animationBehavior
	_ = l_animationBehavior
	ImageBaseRotationAnimation__init_4(this, l_image, l_angleInfo, l_totalAngle, l_animationBehavior)
	if (jexc != 0) {
		return 0
	}
	AllBinaryNoFlickerAndroidImageRotationAnimation__initFields(this)
	AllBinaryNoFlickerAndroidImageRotationAnimation__uset_originalImage(this, l_originalImage)
	AllBinaryNoFlickerAndroidImageRotationAnimation__uset_halfWidth(this, (jishr(jm_getWidth_0(l_image), 1)))
	if (jexc != 0) {
		return 0
	}
	AllBinaryNoFlickerAndroidImageRotationAnimation__uset_halfHeight(this, (jishr(jm_getHeight_0(l_image), 1)))
	if (jexc != 0) {
		return 0
	}
	AllBinaryNoFlickerAndroidImageRotationAnimation__uset_increment(this, (jm_getAngleIncrement_0(jm_getAngleIncrementInfo_0(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_angleInfo(this)))))
	if (jexc != 0) {
		return 0
	}
	AllBinaryNoFlickerAndroidImageRotationAnimation__uset_imageToShow(this, l_image)
	jr_aset(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_twoImages(this), 0, l_image)
	if (jexc != 0) {
		return 0
	}
	jr_aset(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_twoImages(this), 1, jm_createImage_1__hO(ImageCopyUtil__s_getInstance_0(), l_image))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AllBinaryNoFlickerAndroidImageRotationAnimation__new_5(p_originalImage int64, p_image int64, p_angleInfo int64, p_totalAngle int64, p_animationBehavior int64) int64 {
	AllBinaryNoFlickerAndroidImageRotationAnimation__clinit()
	var this int64 = jnew(jcid_AllBinaryNoFlickerAndroidImageRotationAnimation, jsize_AllBinaryNoFlickerAndroidImageRotationAnimation)
	_ = this
	AllBinaryNoFlickerAndroidImageRotationAnimation__init_5(this, p_originalImage, p_image, p_angleInfo, p_totalAngle, p_animationBehavior)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AllBinaryNoFlickerAndroidImageRotationAnimation__m_setBasicColorP_1__pO(this int64, p_basicColor int64) int64 {
	var l_basicColor int64 = p_basicColor
	_ = l_basicColor
	var l_changed int64 = 0
	_ = l_changed
	if jt(jb((jt(jb((jm_getBasicColorP_0(this) == 0))) || jt(jb((jm_intValue_0(jm_getBasicColorP_0(this)) != jm_intValue_0(l_basicColor))))))) {
		jm_setColor_4__hOOIO(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_imageModifierUtil(this), AllBinaryNoFlickerAndroidImageRotationAnimation__uget_originalImage(this), AllBinaryNoFlickerAndroidImageRotationAnimation__uget_imageToShow(this), 0, l_basicColor)
		if (jexc != 0) {
			return 0
		}
		l_changed = 1
	}
	ImageBaseRotationAnimation__m_setBasicColorP_1__hO(this, l_basicColor)
	if (jexc != 0) {
		return 0
	}
	if jt(l_changed) {
		jm_setRotate_3__hDDD(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_matrix(this), jd(0.0), jd2f(jl2d(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_halfWidth(this))), jd2f(jl2d(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_halfHeight(this))))
		if (jexc != 0) {
			return 0
		}
		jm_updateImage_0(this)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func AllBinaryNoFlickerAndroidImageRotationAnimation__m_changeBasicColor_1__pO(this int64, p_basicColor int64) int64 {
	var l_basicColor int64 = p_basicColor
	_ = l_basicColor
	jm_setBasicColorP_1__hO(this, l_basicColor)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AllBinaryNoFlickerAndroidImageRotationAnimation__m_setAlpha_1__pI(this int64, p_alpha int64) int64 {
	var l_alpha int64 = p_alpha
	_ = l_alpha
	var l_changed int64 = 0
	_ = l_changed
	if jt(jb((AllBinaryNoFlickerAndroidImageRotationAnimation__uget_alphaP(this) != l_alpha))) {
		l_changed = 1
	}
	ImageBaseRotationAnimation__m_setAlpha_1__hI(this, l_alpha)
	if (jexc != 0) {
		return 0
	}
	jm_setAlpha_4__hOOIU(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_imageModifierUtil(this), AllBinaryNoFlickerAndroidImageRotationAnimation__uget_originalImage(this), AllBinaryNoFlickerAndroidImageRotationAnimation__uget_imageToShow(this), 0, AllBinaryNoFlickerAndroidImageRotationAnimation__uget_alphaP(this))
	if (jexc != 0) {
		return 0
	}
	if jt(l_changed) {
		jm_setRotate_3__hDDD(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_matrix(this), jd(0.0), jd2f(jl2d(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_halfWidth(this))), jd2f(jl2d(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_halfHeight(this))))
		if (jexc != 0) {
			return 0
		}
		jm_updateImage_0(this)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func AllBinaryNoFlickerAndroidImageRotationAnimation__m_nextRotation_0(this int64) int64 {
	ImageBaseRotationAnimation__m_nextRotation_0(this)
	if (jexc != 0) {
		return 0
	}
	jm_setRotate_3__hDDD(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_matrix(this), jd2f(jl2d(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_increment(this))), jd2f(jl2d(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_halfWidth(this))), jd2f(jl2d(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_halfHeight(this))))
	if (jexc != 0) {
		return 0
	}
	jm_updateImage_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AllBinaryNoFlickerAndroidImageRotationAnimation__m_previousRotation_0(this int64) int64 {
	ImageBaseRotationAnimation__m_previousRotation_0(this)
	if (jexc != 0) {
		return 0
	}
	jm_setRotate_3__hDDD(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_matrix(this), jd2f(jl2d(ji((0 - AllBinaryNoFlickerAndroidImageRotationAnimation__uget_increment(this))))), jd2f(jl2d(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_halfWidth(this))), jd2f(jl2d(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_halfHeight(this))))
	if (jexc != 0) {
		return 0
	}
	jm_updateImage_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AllBinaryNoFlickerAndroidImageRotationAnimation__m_updateImage_0(this int64) int64 {
	jm_rotate_4__hOOOU(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_androidImageUtil(this), jr_aget(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_twoImages(this), AllBinaryNoFlickerAndroidImageRotationAnimation__uget_bufferedImageIndex(this)), AllBinaryNoFlickerAndroidImageRotationAnimation__uget_originalImage(this), AllBinaryNoFlickerAndroidImageRotationAnimation__uget_matrix(this), jgetf_paint(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_imageModifierUtil(this)))
	if (jexc != 0) {
		return 0
	}
	jm_swap_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AllBinaryNoFlickerAndroidImageRotationAnimation__m_setFrame_1__pI(this int64, p_index int64) int64 {
	var l_index int64 = p_index
	_ = l_index
	var l_currentFrame int64 = jm_getIndex_0(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_circularIndexUtil(this))
	_ = l_currentFrame
	if (jexc != 0) {
		return 0
	}
	jm_setIndex_1__hI(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_circularIndexUtil(this), l_index)
	if (jexc != 0) {
		return 0
	}
	var l_newFrame int64 = jm_getIndex_0(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_circularIndexUtil(this))
	_ = l_newFrame
	if (jexc != 0) {
		return 0
	}
	jm_adjustAngle_1__hI(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_angleInfo(this), l_newFrame)
	if (jexc != 0) {
		return 0
	}
	jm_setRotate_3__hDDD(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_matrix(this), jd2f(jd((jf(jd2f(jl2d((ji((l_newFrame - l_currentFrame)))))) * jf(jd2f(jl2d(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_increment(this))))))), jd2f(jl2d(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_halfWidth(this))), jd2f(jl2d(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_halfHeight(this))))
	if (jexc != 0) {
		return 0
	}
	jm_updateImage_0(this)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AllBinaryNoFlickerAndroidImageRotationAnimation__m_swap_0(this int64) int64 {
	AllBinaryNoFlickerAndroidImageRotationAnimation__uset_imageToShow(this, jr_aget(AllBinaryNoFlickerAndroidImageRotationAnimation__uget_twoImages(this), AllBinaryNoFlickerAndroidImageRotationAnimation__uget_bufferedImageIndex(this)))
	if (jexc != 0) {
		return 0
	}
	if jt(jb((AllBinaryNoFlickerAndroidImageRotationAnimation__uget_bufferedImageIndex(this) == 0))) {
		AllBinaryNoFlickerAndroidImageRotationAnimation__uset_bufferedImageIndex(this, 1)
	} else {
		AllBinaryNoFlickerAndroidImageRotationAnimation__uset_bufferedImageIndex(this, 0)
	}
	return 0
	return 0
}
func AllBinaryNoFlickerAndroidImageRotationAnimation__m_paintXY_3__pOII(this int64, p_graphics int64, p_x int64, p_y int64) int64 {
	var l_graphics int64 = p_graphics
	_ = l_graphics
	var l_x int64 = p_x
	_ = l_x
	var l_y int64 = p_y
	_ = l_y
	jm_drawImage_4__hOIIU(l_graphics, AllBinaryNoFlickerAndroidImageRotationAnimation__uget_imageToShow(this), l_x, l_y, AllBinaryNoFlickerAndroidImageRotationAnimation__uget_anchor(this))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

