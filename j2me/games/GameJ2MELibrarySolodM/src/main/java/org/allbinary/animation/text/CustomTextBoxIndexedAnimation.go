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

// jclass CustomTextBoxIndexedAnimation extends IndexedAnimation implements RawKeyEventListener UpdateMyFontInterface TextInterface
// jfield CustomTextBoxIndexedAnimation customTextBox lastText hasChanged textChangeListener
var CustomTextBoxIndexedAnimation__sinit int64 = 0
func CustomTextBoxIndexedAnimation__clinit() int64 {
    if (CustomTextBoxIndexedAnimation__sinit != 0) {
        return 0
    }
    CustomTextBoxIndexedAnimation__sinit = 1
    IndexedAnimation__clinit()
    return 0
    return 0
}
func CustomTextBoxIndexedAnimation__initFields(this int64) int64 {
    CustomTextBoxIndexedAnimation__uset_lastText(this, jgetf_INIT_STRING(StringUtil__s_getInstance_0()))
    if (jexc != 0) {
        return 0
    }
    CustomTextBoxIndexedAnimation__uset_hasChanged(this, 1)
    if (jexc != 0) {
        return 0
    }
    CustomTextBoxIndexedAnimation__uset_textChangeListener(this, TextChangeListener__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CustomTextBoxIndexedAnimation__init_1(this int64, p_customTextBox int64) int64 {
    var l_customTextBox int64 = p_customTextBox
    _ = l_customTextBox
        IndexedAnimation__init_1(this, AnimationBehavior__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
        CustomTextBoxIndexedAnimation__initFields(this)
        CustomTextBoxIndexedAnimation__uset_customTextBox(this, l_customTextBox)
    return 0
    return 0
}
func CustomTextBoxIndexedAnimation__new_1(p_customTextBox int64) int64 {
    CustomTextBoxIndexedAnimation__clinit()
    var this int64 = jnew(jcid_CustomTextBoxIndexedAnimation, jsize_CustomTextBoxIndexedAnimation)
    _ = this
    CustomTextBoxIndexedAnimation__init_1(this, p_customTextBox)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CustomTextBoxIndexedAnimation__m_setBasicColorP_1__pO(this int64, p_basicColor int64) int64 {
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
        jm_setForegroundBasicColorP_1__hO__xBasicColor(jm_getTextFieldItem_0(CustomTextBoxIndexedAnimation__uget_customTextBox(this)), l_basicColor)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CustomTextBoxIndexedAnimation__m_setBackgroundBasicColorP_1__pO(this int64, p_basicColor int64) int64 {
    var l_basicColor int64 = p_basicColor
    _ = l_basicColor
        jm_setBackgroundBasicColorP_1__hO__xBasicColor(jm_getTextFieldItem_0(CustomTextBoxIndexedAnimation__uget_customTextBox(this)), l_basicColor)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CustomTextBoxIndexedAnimation__m_setTextWithOnMeasure_2__pSO(this int64, p_text int64, p_textChangeListener int64) int64 {
    var l_text int64 = p_text
    _ = l_text
    var l_textChangeListener int64 = p_textChangeListener
    _ = l_textChangeListener
        jm_setText_1__hS(this, l_text)
        if (jexc != 0) {
    return 0
    }
        CustomTextBoxIndexedAnimation__uset_textChangeListener(this, l_textChangeListener)
    return 0
    return 0
}
func CustomTextBoxIndexedAnimation__m_updateMeasurement_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        var l_font int64 = jm_getFont_0(l_graphics)
        _ = l_font
        if (jexc != 0) {
    return 0
    }
        jm_onMeasure_0(CustomTextBoxIndexedAnimation__uget_textChangeListener(this))
        if (jexc != 0) {
    return 0
    }
        CustomTextBoxIndexedAnimation__uset_textChangeListener(this, TextChangeListener__s_getInstance_0())
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CustomTextBoxIndexedAnimation__m_setText_1__pS(this int64, p_text int64) int64 {
    var l_text int64 = p_text
    _ = l_text
        if jt(jb(CustomTextBoxIndexedAnimation__uget_lastText(this) != l_text)) {
            CustomTextBoxIndexedAnimation__uset_hasChanged(this, 1)
            CustomTextBoxIndexedAnimation__uset_lastText(this, l_text)
            jm_setString_1__hS(jm_getTextFieldItem_0(CustomTextBoxIndexedAnimation__uget_customTextBox(this)), l_text)
            if (jexc != 0) {
    return 0
    }
        }
    return 0
    return 0
}
func CustomTextBoxIndexedAnimation__m_getText_0(this int64) int64 {
        return jm_getString_0(jm_getTextFieldItem_0(CustomTextBoxIndexedAnimation__uget_customTextBox(this)))
    return 0
    return 0
}
func CustomTextBoxIndexedAnimation__m_onEventRaw_3__pIIZ(this int64, p_keyCode int64, p_deviceId int64, p_repeated int64) int64 {
    var l_keyCode int64 = p_keyCode
    _ = l_keyCode
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
    var l_repeated int64 = p_repeated
    _ = l_repeated
        jm_onEventRaw_3__hIIZ(CustomTextBoxIndexedAnimation__uget_customTextBox(this), l_keyCode, l_deviceId, l_repeated)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CustomTextBoxIndexedAnimation__m_getFontHeight_0(this int64) int64 {
        return jm_getFontHeight_0(jm_getTextFieldItem_0(CustomTextBoxIndexedAnimation__uget_customTextBox(this)))
    return 0
    return 0
}
func CustomTextBoxIndexedAnimation__m_paintXY_3__pOII(this int64, p_graphics int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_paintXY_3__hOII__xGraphics_int_int(CustomTextBoxIndexedAnimation__uget_customTextBox(this), l_graphics, l_x, l_y)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CustomTextBoxIndexedAnimation__m_paintThreedXYZ_4__pOIII(this int64, p_graphics int64, p_x int64, p_y int64, p_z int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
    var l_z int64 = p_z
    _ = l_z
    return 0
    return 0
}
func CustomTextBoxIndexedAnimation__m_getWidth_0(this int64) int64 {
        return IndexedAnimation__m_getWidth_0(this)
    return 0
    return 0
}

