//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2025 AllBinary 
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
// jclass AllBinaryPlatformImageRotationAnimationFactory extends AllBinaryAndroidImageRotationAnimationFactory
var AllBinaryPlatformImageRotationAnimationFactory__sinit int64 = 0
func AllBinaryPlatformImageRotationAnimationFactory__clinit() int64 {
	if (AllBinaryPlatformImageRotationAnimationFactory__sinit != 0) {
		return 0
	}
	AllBinaryPlatformImageRotationAnimationFactory__sinit = 1
	AllBinaryAndroidImageRotationAnimationFactory__clinit()
	return 0
	return 0
}
func AllBinaryPlatformImageRotationAnimationFactory__initFields(this int64) int64 {
	return 0
	return 0
}
func AllBinaryPlatformImageRotationAnimationFactory__init_6(this int64, p_image int64, p_width int64, p_height int64, p_angleIncrement int64, p_animationBehaviorFactory int64, p_resizeCanvasForRotation int64) int64 {
	var l_image int64 = p_image
	_ = l_image
	var l_width int64 = p_width
	_ = l_width
	var l_height int64 = p_height
	_ = l_height
	var l_angleIncrement int64 = p_angleIncrement
	_ = l_angleIncrement
	var l_animationBehaviorFactory int64 = p_animationBehaviorFactory
	_ = l_animationBehaviorFactory
	var l_resizeCanvasForRotation int64 = p_resizeCanvasForRotation
	_ = l_resizeCanvasForRotation
	AllBinaryAndroidImageRotationAnimationFactory__init_6(this, l_image, l_width, l_height, l_angleIncrement, l_animationBehaviorFactory, l_resizeCanvasForRotation)
	if (jexc != 0) {
		return 0
	}
	AllBinaryPlatformImageRotationAnimationFactory__initFields(this)
	return 0
	return 0
}
func AllBinaryPlatformImageRotationAnimationFactory__new_6(p_image int64, p_width int64, p_height int64, p_angleIncrement int64, p_animationBehaviorFactory int64, p_resizeCanvasForRotation int64) int64 {
	AllBinaryPlatformImageRotationAnimationFactory__clinit()
	var this int64 = jnew(jcid_AllBinaryPlatformImageRotationAnimationFactory, jsize_AllBinaryPlatformImageRotationAnimationFactory)
	_ = this
	AllBinaryPlatformImageRotationAnimationFactory__init_6(this, p_image, p_width, p_height, p_angleIncrement, p_animationBehaviorFactory, p_resizeCanvasForRotation)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}

