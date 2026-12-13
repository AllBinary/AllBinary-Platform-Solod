//
// AllBinary Open License Version 1
// Copyright (c) 2011 AllBinary
// 
// By agreeing to this license you and any business entity you represent are
// legally bound to the AllBinary Open License Version 1 legal agreement.
// 
// You may obtain the AllBinary Open License Version 1 legal agreement from
// AllBinary or the root directory of AllBinary's AllBinary Platform repository.
// 
// Created By: Travis Berthelot
//   
// Generated Code Do Not Modify
// jpackage org.allbinary.animation.compound

// jclass CompoundAnimationInterfaceFactory extends Object implements AnimationInterfaceFactoryInterface
// jfield CompoundAnimationInterfaceFactory basicAnimationInterfaceFactoryInterfaceArrayP animationBehaviorFactory
var CompoundAnimationInterfaceFactory__sinit int64 = 0
func CompoundAnimationInterfaceFactory__clinit() int64 {
    if (CompoundAnimationInterfaceFactory__sinit != 0) {
        return 0
    }
    CompoundAnimationInterfaceFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func CompoundAnimationInterfaceFactory__initFields(this int64) int64 {
    return 0
    return 0
}
func CompoundAnimationInterfaceFactory__init_2(this int64, p_basicAnimationInterfaceFactoryInterfaceArray int64, p_animationBehaviorFactory int64) int64 {
    var l_basicAnimationInterfaceFactoryInterfaceArray int64 = p_basicAnimationInterfaceFactoryInterfaceArray
    _ = l_basicAnimationInterfaceFactoryInterfaceArray
    var l_animationBehaviorFactory int64 = p_animationBehaviorFactory
    _ = l_animationBehaviorFactory
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    CompoundAnimationInterfaceFactory__initFields(this)
        CompoundAnimationInterfaceFactory__uset_basicAnimationInterfaceFactoryInterfaceArrayP(this, l_basicAnimationInterfaceFactoryInterfaceArray)
        CompoundAnimationInterfaceFactory__uset_animationBehaviorFactory(this, l_animationBehaviorFactory)
    return 0
    return 0
}
func CompoundAnimationInterfaceFactory__new_2(p_basicAnimationInterfaceFactoryInterfaceArray int64, p_animationBehaviorFactory int64) int64 {
    CompoundAnimationInterfaceFactory__clinit()
    var this int64 = jnew(jcid_CompoundAnimationInterfaceFactory, jsize_CompoundAnimationInterfaceFactory)
    _ = this
    CompoundAnimationInterfaceFactory__init_2(this, p_basicAnimationInterfaceFactoryInterfaceArray, p_animationBehaviorFactory)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CompoundAnimationInterfaceFactory__m_getInstance_1__pI(this int64, p_instanceId int64) int64 {
    var l_instanceId int64 = p_instanceId
    _ = l_instanceId
        var l_size int64 = jr_alen(CompoundAnimationInterfaceFactory__uget_basicAnimationInterfaceFactoryInterfaceArrayP(this))
        _ = l_size
        var l_animationInterfaceArray int64 = jm_createArray_1__hI(this, l_size)
        _ = l_animationInterfaceArray
        if (jexc != 0) {
    return 0
    }
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N67160 bool = true
_ = jfirst_N67160
            for {
                if (!jfirst_N67160) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N67160 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jr_aset(l_animationInterfaceArray, l_index, jm_getInstance_1__hI(jr_aget(CompoundAnimationInterfaceFactory__uget_basicAnimationInterfaceFactoryInterfaceArrayP(this), l_index), l_instanceId))
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
        return jm_createAnimation_1__hA(this, l_animationInterfaceArray)
    return 0
    return 0
}
func CompoundAnimationInterfaceFactory__m_createArray_1__pI(this int64, p_size int64) int64 {
    var l_size int64 = p_size
    _ = l_size
        return jgetf_EMPTY_ARRAY(NullAnimationFactory__s_getFactoryInstance_0())
    return 0
    return 0
}
func CompoundAnimationInterfaceFactory__m_createAnimation_1__pA(this int64, p_animationInterfaceArray int64) int64 {
    var l_animationInterfaceArray int64 = p_animationInterfaceArray
    _ = l_animationInterfaceArray
        return jm_getInstance_1__hI(NullAnimationFactory__s_getFactoryInstance_0(), 0)
    return 0
    return 0
}
func CompoundAnimationInterfaceFactory__m_getBasicAnimationInterfaceFactoryInterfaceArray_0(this int64) int64 {
        return CompoundAnimationInterfaceFactory__uget_basicAnimationInterfaceFactoryInterfaceArrayP(this)
    return 0
    return 0
}
func CompoundAnimationInterfaceFactory__m_setInitialScale_1__pO(this int64, p_scaleProperties int64) int64 {
    var l_scaleProperties int64 = p_scaleProperties
    _ = l_scaleProperties
        var l_size int64 = jr_alen(CompoundAnimationInterfaceFactory__uget_basicAnimationInterfaceFactoryInterfaceArrayP(this))
        _ = l_size
        {
            var l_index int64 = 0
        _ = l_index
            var jfirst_N67688 bool = true
_ = jfirst_N67688
            for {
                if (!jfirst_N67688) {
                    l_index = ji(l_index + 1)
                }
                jfirst_N67688 = false
                if (!jt(jb(l_index < l_size))) {
                    break
                }
            jm_setInitialScale_1__hO__xScaleProperties(jr_aget(CompoundAnimationInterfaceFactory__uget_basicAnimationInterfaceFactoryInterfaceArrayP(this), l_index), l_scaleProperties)
            if (jexc != 0) {
    break
    }
            }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

