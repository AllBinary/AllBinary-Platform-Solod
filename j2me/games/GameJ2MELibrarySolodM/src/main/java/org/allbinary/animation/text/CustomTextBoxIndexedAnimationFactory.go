// 
// AllBinary Open License Version 1 
// Copyright (c) 2022 AllBinary 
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
// jpackage org.allbinary.animation.text

// jclass CustomTextBoxIndexedAnimationFactory extends Object implements AnimationInterfaceFactoryInterface
// jfield CustomTextBoxIndexedAnimationFactory logUtil scaleProperties maxLength
var CustomTextBoxIndexedAnimationFactory__sinit int64 = 0
func CustomTextBoxIndexedAnimationFactory__clinit() int64 {
    if (CustomTextBoxIndexedAnimationFactory__sinit != 0) {
        return 0
    }
    CustomTextBoxIndexedAnimationFactory__sinit = 1
    Object__clinit()
    return 0
    return 0
}
func CustomTextBoxIndexedAnimationFactory__initFields(this int64) int64 {
    CustomTextBoxIndexedAnimationFactory__uset_logUtil(this, LogUtil__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CustomTextBoxIndexedAnimationFactory__init_2(this int64, p_fontSize int64, p_maxLength int64) int64 {
    var l_fontSize int64 = p_fontSize
    _ = l_fontSize
    var l_maxLength int64 = p_maxLength
    _ = l_maxLength
    Object__init_0(this)
    if (jexc != 0) {
        return 0
    }
    CustomTextBoxIndexedAnimationFactory__initFields(this)
        CustomTextBoxIndexedAnimationFactory__uset_scaleProperties(this, ScaleProperties__new_0())
        if (jexc != 0) {
    return 0
    }
        jsetf_scaleHeight(CustomTextBoxIndexedAnimationFactory__uget_scaleProperties(this), l_fontSize)
        CustomTextBoxIndexedAnimationFactory__uset_maxLength(this, l_maxLength)
    return 0
    return 0
}
func CustomTextBoxIndexedAnimationFactory__new_2(p_fontSize int64, p_maxLength int64) int64 {
    CustomTextBoxIndexedAnimationFactory__clinit()
    var this int64 = jnew(jcid_CustomTextBoxIndexedAnimationFactory, jsize_CustomTextBoxIndexedAnimationFactory)
    _ = this
    CustomTextBoxIndexedAnimationFactory__init_2(this, p_fontSize, p_maxLength)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CustomTextBoxIndexedAnimationFactory__m_getInstance_1__pI(this int64, p_instanceId int64) int64 {
    var l_instanceId int64 = p_instanceId
    _ = l_instanceId
        var l_abToGBUtil int64 = ABToGBUtil__s_getInstance_0()
        _ = l_abToGBUtil
        if (jexc != 0) {
    return 0
    }
        var l_abCanvas int64 = jgetf_abCanvas(l_abToGBUtil)
        _ = l_abCanvas
        var l_font int64 = Font__s_getFont_3__hIII(Font__sget_FACE_SYSTEM(), Font__sget_STYLE_PLAIN(), jgetf_scaleHeight(CustomTextBoxIndexedAnimationFactory__uget_scaleProperties(this)))
        _ = l_font
        if (jexc != 0) {
    return 0
    }
        var l_customTextBox int64 = CustomTextBox2__new_8(jm_getCustomCommandListener_0(l_abCanvas), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), jgetf_EMPTY_STRING(StringUtil__s_getInstance_0()), CustomTextBoxIndexedAnimationFactory__uget_maxLength(this), TextField__sget_ANY(), l_font, jm_getBackgroundBasicColor_0(jm_getLayerManager_0(l_abCanvas)), jm_getForegroundBasicColor_0(jm_getLayerManager_0(l_abCanvas)))
        _ = l_customTextBox
        if (jexc != 0) {
    return 0
    }
        return CustomTextBoxIndexedAnimation__new_1(l_customTextBox)
    return 0
    return 0
}
func CustomTextBoxIndexedAnimationFactory__m_setInitialScale_1__pO(this int64, p_scaleProperties int64) int64 {
    var l_scaleProperties int64 = p_scaleProperties
    _ = l_scaleProperties
        var l_fontSize int64 = jgetf_scaleHeight(CustomTextBoxIndexedAnimationFactory__uget_scaleProperties(this))
        _ = l_fontSize
        CustomTextBoxIndexedAnimationFactory__uset_scaleProperties(this, l_scaleProperties)
        if jt(jb(jgetf_scaleHeight(CustomTextBoxIndexedAnimationFactory__uget_scaleProperties(this)) < 6)) {
            jsetf_scaleHeight(CustomTextBoxIndexedAnimationFactory__uget_scaleProperties(this), l_fontSize)
        }
    return 0
    return 0
}

