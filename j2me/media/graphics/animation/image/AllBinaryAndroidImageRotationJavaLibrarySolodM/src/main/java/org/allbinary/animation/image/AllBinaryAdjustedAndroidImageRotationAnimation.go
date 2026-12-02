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
// jclass AllBinaryAdjustedAndroidImageRotationAnimation extends AllBinaryFlickerAndroidImageRotationAnimation
// jfield AllBinaryAdjustedAndroidImageRotationAnimation dx dy
var AllBinaryAdjustedAndroidImageRotationAnimation__sinit int64 = 0
func AllBinaryAdjustedAndroidImageRotationAnimation__clinit() int64 {
	if (AllBinaryAdjustedAndroidImageRotationAnimation__sinit != 0) {
		return 0
	}
	AllBinaryAdjustedAndroidImageRotationAnimation__sinit = 1
	AllBinaryFlickerAndroidImageRotationAnimation__clinit()
	return 0
	return 0
}
func AllBinaryAdjustedAndroidImageRotationAnimation__initFields(this int64) int64 {
	return 0
	return 0
}
func AllBinaryAdjustedAndroidImageRotationAnimation__init_7(this int64, p_originalImage int64, p_image int64, p_angleInfo int64, p_totalAngle int64, p_dx int64, p_dy int64, p_animationBehavior int64) int64 {
	var l_originalImage int64 = p_originalImage
	_ = l_originalImage
	var l_image int64 = p_image
	_ = l_image
	var l_angleInfo int64 = p_angleInfo
	_ = l_angleInfo
	var l_totalAngle int64 = p_totalAngle
	_ = l_totalAngle
	var l_dx int64 = p_dx
	_ = l_dx
	var l_dy int64 = p_dy
	_ = l_dy
	var l_animationBehavior int64 = p_animationBehavior
	_ = l_animationBehavior
	AllBinaryFlickerAndroidImageRotationAnimation__init_5(this, l_originalImage, l_image, l_angleInfo, l_totalAngle, l_animationBehavior)
	if (jexc != 0) {
		return 0
	}
	AllBinaryAdjustedAndroidImageRotationAnimation__initFields(this)
	jm_init_2__hII(this, l_dx, l_dy)
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AllBinaryAdjustedAndroidImageRotationAnimation__new_7(p_originalImage int64, p_image int64, p_angleInfo int64, p_totalAngle int64, p_dx int64, p_dy int64, p_animationBehavior int64) int64 {
	AllBinaryAdjustedAndroidImageRotationAnimation__clinit()
	var this int64 = jnew(jcid_AllBinaryAdjustedAndroidImageRotationAnimation, jsize_AllBinaryAdjustedAndroidImageRotationAnimation)
	_ = this
	AllBinaryAdjustedAndroidImageRotationAnimation__init_7(this, p_originalImage, p_image, p_angleInfo, p_totalAngle, p_dx, p_dy, p_animationBehavior)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AllBinaryAdjustedAndroidImageRotationAnimation__m_init_2__pII(this int64, p_dx int64, p_dy int64) int64 {
	var l_dx int64 = p_dx
	_ = l_dx
	var l_dy int64 = p_dy
	_ = l_dy
	AllBinaryAdjustedAndroidImageRotationAnimation__uset_dx(this, l_dx)
	AllBinaryAdjustedAndroidImageRotationAnimation__uset_dy(this, l_dy)
	return 0
	return 0
}
func AllBinaryAdjustedAndroidImageRotationAnimation__m_setDx_1__pI(this int64, p_dx int64) int64 {
	var l_dx int64 = p_dx
	_ = l_dx
	AllBinaryAdjustedAndroidImageRotationAnimation__uset_dx(this, l_dx)
	return 0
	return 0
}
func AllBinaryAdjustedAndroidImageRotationAnimation__m_getDx_0(this int64) int64 {
	return AllBinaryAdjustedAndroidImageRotationAnimation__uget_dx(this)
	return 0
	return 0
}
func AllBinaryAdjustedAndroidImageRotationAnimation__m_setDy_1__pI(this int64, p_dy int64) int64 {
	var l_dy int64 = p_dy
	_ = l_dy
	AllBinaryAdjustedAndroidImageRotationAnimation__uset_dy(this, l_dy)
	return 0
	return 0
}
func AllBinaryAdjustedAndroidImageRotationAnimation__m_getDy_0(this int64) int64 {
	return AllBinaryAdjustedAndroidImageRotationAnimation__uget_dy(this)
	return 0
	return 0
}
func AllBinaryAdjustedAndroidImageRotationAnimation__m_paintXY_3__pOII(this int64, p_graphics int64, p_x int64, p_y int64) int64 {
	var l_graphics int64 = p_graphics
	_ = l_graphics
	var l_x int64 = p_x
	_ = l_x
	var l_y int64 = p_y
	_ = l_y
	AllBinaryFlickerAndroidImageRotationAnimation__m_paintXY_3__hOII(this, l_graphics, ji((l_x + AllBinaryAdjustedAndroidImageRotationAnimation__uget_dx(this))), ji((l_y + AllBinaryAdjustedAndroidImageRotationAnimation__uget_dy(this))))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}

