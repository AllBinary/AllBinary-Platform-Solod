//
// * 
// * AllBinary Open License Version 1 
// * Copyright (c) 2022 AllBinary 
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
// jclass LazyImageRotationAnimationFactory extends Object implements AnimationInterfaceFactoryInterface
// jfield LazyImageRotationAnimationFactory layoutIndex animationInterfaceFactoryInterface scaleProperties
var LazyImageRotationAnimationFactory__sinit int64 = 0
func LazyImageRotationAnimationFactory__clinit() int64 {
	if (LazyImageRotationAnimationFactory__sinit != 0) {
		return 0
	}
	LazyImageRotationAnimationFactory__sinit = 1
	Object__clinit()
	return 0
	return 0
}
func LazyImageRotationAnimationFactory__initFields(this int64) int64 {
	LazyImageRotationAnimationFactory__uset_scaleProperties(this, ScaleProperties__sget_instance())
	if (jexc != 0) {
		return 0
	}
	return 0
	return 0
}
func LazyImageRotationAnimationFactory__init_3(this int64, p_layoutIndex int64, p_associatedLazyAnimationId int64, p_animationInterfaceFactoryInterface int64) int64 {
	var l_layoutIndex int64 = p_layoutIndex
	_ = l_layoutIndex
	var l_associatedLazyAnimationId int64 = p_associatedLazyAnimationId
	_ = l_associatedLazyAnimationId
	var l_animationInterfaceFactoryInterface int64 = p_animationInterfaceFactoryInterface
	_ = l_animationInterfaceFactoryInterface
	Object__init_0(this)
	if (jexc != 0) {
		return 0
	}
	LazyImageRotationAnimationFactory__initFields(this)
	LazyImageRotationAnimationFactory__uset_layoutIndex(this, l_layoutIndex)
	LazyImageRotationAnimationFactory__uset_animationInterfaceFactoryInterface(this, l_animationInterfaceFactoryInterface)
	jsetf_hasAnyLazyAnimationFactories(ImageCacheFactory__s_getInstance_0(), 1)
	if (jexc != 0) {
		return 0
	}
	if jt(jb((jgetf_animationBehaviorFactory(LazyImageRotationAnimationFactory__uget_animationInterfaceFactoryInterface(this)) == AnimationBehaviorFactory__s_getInstance_0()))) {
		ForcedLogUtil__s_log_2__hSO(jr_literal(&jls_affa74b385b7, "Using default AnimationBehaviorFactory with IndexedAnimationFactory"), this)
		if (jexc != 0) {
			return 0
		}
	}
	return 0
	return 0
}
func LazyImageRotationAnimationFactory__new_3(p_layoutIndex int64, p_associatedLazyAnimationId int64, p_animationInterfaceFactoryInterface int64) int64 {
	LazyImageRotationAnimationFactory__clinit()
	var this int64 = jnew(jcid_LazyImageRotationAnimationFactory, jsize_LazyImageRotationAnimationFactory)
	_ = this
	LazyImageRotationAnimationFactory__init_3(this, p_layoutIndex, p_associatedLazyAnimationId, p_animationInterfaceFactoryInterface)
	if (jexc != 0) {
		return 0
	}
	return this
	return 0
}
func LazyImageRotationAnimationFactory__m_getInstance_1__pI(this int64, p_instanceId int64) int64 {
	var l_instanceId int64 = p_instanceId
	_ = l_instanceId
	if jt(jm_isReady_0(jm_getImage_0(LazyImageRotationAnimationFactory__uget_animationInterfaceFactoryInterface(this)))) {
		jm_setInitialScale_1__hO(LazyImageRotationAnimationFactory__uget_animationInterfaceFactoryInterface(this), LazyImageRotationAnimationFactory__uget_scaleProperties(this))
		if (jexc != 0) {
			return 0
		}
		return jm_getInstance_1__hI(LazyImageRotationAnimationFactory__uget_animationInterfaceFactoryInterface(this), l_instanceId)
	} else {
		return LazyImageRotationAnimation__new_5(LazyImageRotationAnimationFactory__uget_layoutIndex(this), l_instanceId, LazyImageRotationAnimationFactory__uget_scaleProperties(this), LazyImageRotationAnimationFactory__uget_animationInterfaceFactoryInterface(this), jm_getOrCreateInstance_0(jgetf_animationBehaviorFactory(LazyImageRotationAnimationFactory__uget_animationInterfaceFactoryInterface(this))))
	}
	return 0
	return 0
}
func LazyImageRotationAnimationFactory__m_setInitialScale_1__pO(this int64, p_scaleProperties int64) int64 {
	var l_scaleProperties int64 = p_scaleProperties
	_ = l_scaleProperties
	LazyImageRotationAnimationFactory__uset_scaleProperties(this, l_scaleProperties)
	return 0
	return 0
}
var jls_affa74b385b7 int64 = 0

