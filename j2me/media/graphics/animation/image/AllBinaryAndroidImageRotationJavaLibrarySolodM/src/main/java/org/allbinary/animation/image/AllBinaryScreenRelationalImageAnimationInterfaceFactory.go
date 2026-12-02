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
// jclass AllBinaryScreenRelationalImageAnimationInterfaceFactory extends BaseImageAnimationFactory
// jfield AllBinaryScreenRelationalImageAnimationInterfaceFactory lastImage
var AllBinaryScreenRelationalImageAnimationInterfaceFactory__sinit int64 = 0
func AllBinaryScreenRelationalImageAnimationInterfaceFactory__clinit() int64 {
	if (AllBinaryScreenRelationalImageAnimationInterfaceFactory__sinit != 0) {
		return 0
	}
	AllBinaryScreenRelationalImageAnimationInterfaceFactory__sinit = 1
	BaseImageAnimationFactory__clinit()
	return 0
	return 0
}
func AllBinaryScreenRelationalImageAnimationInterfaceFactory__initFields(this int64) int64 {
	AllBinaryScreenRelationalImageAnimationInterfaceFactory__uset_lastImage(this, NullImage__sget_NULL_IMAGE())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AllBinaryScreenRelationalImageAnimationInterfaceFactory__init_2(this int64, p_image int64, p_animationBehaviorFactory int64) int64 {
	var l_image int64 = p_image
	_ = l_image
	var l_animationBehaviorFactory int64 = p_animationBehaviorFactory
	_ = l_animationBehaviorFactory
	BaseImageAnimationFactory__init_7(this, l_image, PrimitiveIntUtil__s_getArrayInstance_0(), 0, 0, 0, 0, l_animationBehaviorFactory)
	if (jexc != 0) {
		return 0
	}
	AllBinaryScreenRelationalImageAnimationInterfaceFactory__initFields(this)
	if jt(jb((AllBinaryScreenRelationalImageAnimationInterfaceFactory__uget_lastImage(this) != NullImage__sget_NULL_IMAGE()))) {
		var l_androidImageInterface int64 = AllBinaryScreenRelationalImageAnimationInterfaceFactory__uget_lastImage(this)
		_ = l_androidImageInterface
		jm_recycle_0(jm_getBitmap_0(l_androidImageInterface))
		if (jexc != 0) {
			return 0
		}
	}
	var l_scale int64 = jm_getScaleImage_1__hO(ScreenRelationalUtil__s_getInstance_0(), l_image)
	_ = l_scale
	if (jexc != 0) {
		return 0
	}
	AllBinaryScreenRelationalImageAnimationInterfaceFactory__uset_lastImage(this, jm_createImage_5__hUUDDZ(ImageScaleUtil__s_getInstance_0(), GameFeatureImageCacheFactory__s_getInstance_0(), jm_getImage_0(this), l_scale, l_scale, 0))
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func AllBinaryScreenRelationalImageAnimationInterfaceFactory__new_2(p_image int64, p_animationBehaviorFactory int64) int64 {
	AllBinaryScreenRelationalImageAnimationInterfaceFactory__clinit()
	var this int64 = jnew(jcid_AllBinaryScreenRelationalImageAnimationInterfaceFactory, jsize_AllBinaryScreenRelationalImageAnimationInterfaceFactory)
	_ = this
	AllBinaryScreenRelationalImageAnimationInterfaceFactory__init_2(this, p_image, p_animationBehaviorFactory)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func AllBinaryScreenRelationalImageAnimationInterfaceFactory__m_getInstance_1__pI(this int64, p_instanceId int64) int64 {
	var l_instanceId int64 = p_instanceId
	_ = l_instanceId
	return ImageAnimation__new_2(AllBinaryScreenRelationalImageAnimationInterfaceFactory__uget_lastImage(this), jm_getOrCreateInstance_0(AllBinaryScreenRelationalImageAnimationInterfaceFactory__uget_animationBehaviorFactory(this)))
	return 0
	return 0
}

