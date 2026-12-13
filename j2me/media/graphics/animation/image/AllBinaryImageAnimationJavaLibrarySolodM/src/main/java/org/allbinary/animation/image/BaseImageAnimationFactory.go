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
// jpackage org.allbinary.animation.image

// jclass BaseImageAnimationFactory extends Object implements AnimationInterfaceFactoryInterface
// jfield BaseImageAnimationFactory animationFactoryImageScaleUtil image animationBehaviorFactory sequenceArray animationFactoryInitializationVisitor scaleProperties
var BaseImageAnimationFactory__sinit int64 = 0
func BaseImageAnimationFactory__clinit() int64 {
    if (BaseImageAnimationFactory__sinit != 0) {
        return 0
    }
    BaseImageAnimationFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func BaseImageAnimationFactory__initFields(this int64) int64 {
    BaseImageAnimationFactory__uset_animationFactoryImageScaleUtil(this, AnimationFactoryImageScaleUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    BaseImageAnimationFactory__uset_scaleProperties(this, ScaleProperties__sget_instance())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func BaseImageAnimationFactory__s_createFactoryBase_5__pOAIIO(p_image int64, p_sequenceArray int64, p_width int64, p_height int64, p_animationBehaviorFactory int64) int64 {
    BaseImageAnimationFactory__clinit()
    var l_image int64 = p_image
    _ = l_image
    var l_sequenceArray int64 = p_sequenceArray
    _ = l_sequenceArray
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
    var l_animationBehaviorFactory int64 = p_animationBehaviorFactory
    _ = l_animationBehaviorFactory
        return BaseImageAnimationFactory__new_7(l_image, l_sequenceArray, l_width, l_height, 0, 0, l_animationBehaviorFactory)
    return 0
    return 0
}
func BaseImageAnimationFactory__init_7(this int64, p_image int64, p_sequenceArray int64, p_width int64, p_height int64, p_dx int64, p_dy int64, p_animationBehaviorFactory int64) int64 {
    var l_image int64 = p_image
    _ = l_image
    var l_sequenceArray int64 = p_sequenceArray
    _ = l_sequenceArray
    var l_width int64 = p_width
    _ = l_width
    var l_height int64 = p_height
    _ = l_height
    var l_dx int64 = p_dx
    _ = l_dx
    var l_dy int64 = p_dy
    _ = l_dy
    var l_animationBehaviorFactory int64 = p_animationBehaviorFactory
    _ = l_animationBehaviorFactory
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    BaseImageAnimationFactory__initFields(this)
        BaseImageAnimationFactory__uset_animationFactoryInitializationVisitor(this, AnimationFactoryInitializationVisitor__new_0())
        if (jexc != 0) {
    return 0
    }
        BaseImageAnimationFactory__uset_image(this, l_image)
        jsetf_width(BaseImageAnimationFactory__uget_animationFactoryInitializationVisitor(this), l_width)
        jsetf_height(BaseImageAnimationFactory__uget_animationFactoryInitializationVisitor(this), l_height)
        BaseImageAnimationFactory__uset_animationBehaviorFactory(this, l_animationBehaviorFactory)
        BaseImageAnimationFactory__uset_sequenceArray(this, l_sequenceArray)
        jsetf_dx(BaseImageAnimationFactory__uget_animationFactoryInitializationVisitor(this), l_dx)
        jsetf_dy(BaseImageAnimationFactory__uget_animationFactoryInitializationVisitor(this), l_dy)
    return 0
    return 0
}
func BaseImageAnimationFactory__new_7(p_image int64, p_sequenceArray int64, p_width int64, p_height int64, p_dx int64, p_dy int64, p_animationBehaviorFactory int64) int64 {
    BaseImageAnimationFactory__clinit()
    var this int64 = jnew(jcid_BaseImageAnimationFactory, jsize_BaseImageAnimationFactory)
    _ = this
    BaseImageAnimationFactory__init_7(this, p_image, p_sequenceArray, p_width, p_height, p_dx, p_dy, p_animationBehaviorFactory)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func BaseImageAnimationFactory__m_getInstance_1__pI(this int64, p_instanceId int64) int64 {
    var l_instanceId int64 = p_instanceId
    _ = l_instanceId
        return jm_getInstance_1__hI(NullAnimationFactory__s_getFactoryInstance_0(), l_instanceId)
    return 0
    return 0
}
func BaseImageAnimationFactory__m_getImage_0(this int64) int64 {
        return BaseImageAnimationFactory__uget_image(this)
    return 0
    return 0
}
func BaseImageAnimationFactory__m_getSequenceArray_0(this int64) int64 {
        return BaseImageAnimationFactory__uget_sequenceArray(this)
    return 0
    return 0
}
func BaseImageAnimationFactory__m_setInitialScale_1__pO(this int64, p_scaleProperties int64) int64 {
    var l_scaleProperties int64 = p_scaleProperties
    _ = l_scaleProperties
        BaseImageAnimationFactory__uset_scaleProperties(this, l_scaleProperties)
        if jt(jgetf_shouldScale(BaseImageAnimationFactory__uget_scaleProperties(this))) {
            jsetf_scaleWidth(BaseImageAnimationFactory__uget_scaleProperties(this), jr_d2i((jd2f(jd(jf(jd2f(jl2d(jgetf_width(BaseImageAnimationFactory__uget_animationFactoryInitializationVisitor(this))))) * jf(jgetf_scaleX(BaseImageAnimationFactory__uget_scaleProperties(this))))))))
            jsetf_scaleHeight(BaseImageAnimationFactory__uget_scaleProperties(this), jr_d2i((jd2f(jd(jf(jd2f(jl2d(jgetf_height(BaseImageAnimationFactory__uget_animationFactoryInitializationVisitor(this))))) * jf(jgetf_scaleY(BaseImageAnimationFactory__uget_scaleProperties(this))))))))
        } else {
        }
    return 0
    return 0
}
func BaseImageAnimationFactory__m_getAnimationFactoryInitializationVisitorP_0(this int64) int64 {
        return BaseImageAnimationFactory__uget_animationFactoryInitializationVisitor(this)
    return 0
    return 0
}
func BaseImageAnimationFactory__m_getScalePropertiesP_0(this int64) int64 {
        return BaseImageAnimationFactory__uget_scaleProperties(this)
    return 0
    return 0
}
func BaseImageAnimationFactory__m_toString_0(this int64) int64 {
        var l_commonSeps int64 = CommonSeps__s_getInstance_0()
        _ = l_commonSeps
        if (jexc != 0) {
    return 0
    }
        var l_commonLabels int64 = CommonLabels__s_getInstance_0()
        _ = l_commonLabels
        if (jexc != 0) {
    return 0
    }
        var l_stringBuffer int64 = StringMaker__new_0()
        _ = l_stringBuffer
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, Object__m_toString_0(this))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_HEIGHT_LABEL(l_commonLabels))
        if (jexc != 0) {
    return 0
    }
        jm_appendint_1__hI(l_stringBuffer, jm_getHeight_0(BaseImageAnimationFactory__uget_image(this)))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jgetf_SPACE(l_commonSeps))
        if (jexc != 0) {
    return 0
    }
        jm_append_1__hS(l_stringBuffer, jm_toString_0(BaseImageAnimationFactory__uget_animationFactoryInitializationVisitor(this)))
        if (jexc != 0) {
    return 0
    }
        return jm_toString_0(l_stringBuffer)
    return 0
    return 0
}

