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
// jpackage org.allbinary.graphics.form.item

// jclass CustomTextBox extends GameCommandCanvas implements RawKeyEventListener
// jfield CustomTextBox textFieldItem inputFactory
var CustomTextBox__sinit int64 = 0
func CustomTextBox__clinit() int64 {
    if (CustomTextBox__sinit != 0) {
        return 0
    }
    CustomTextBox__sinit = 1
    GameCommandCanvas__clinit()
    return 0
    return 0
}
func CustomTextBox__initFields(this int64) int64 {
    CustomTextBox__uset_inputFactory(this, InputFactory__s_getInstance_0())
    if (jexc != 0) {
        return 0
    }
    return 0
    return 0
}
func CustomTextBox__init_8(this int64, p_cmdListener int64, p_label int64, p_text int64, p_maxSize int64, p_constraints int64, p_font int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    var l_cmdListener int64 = p_cmdListener
    _ = l_cmdListener
    var l_label int64 = p_label
    _ = l_label
    var l_text int64 = p_text
    _ = l_text
    var l_maxSize int64 = p_maxSize
    _ = l_maxSize
    var l_constraints int64 = p_constraints
    _ = l_constraints
    var l_font int64 = p_font
    _ = l_font
    var l_backgroundBasicColor int64 = p_backgroundBasicColor
    _ = l_backgroundBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        GameCommandCanvas__init_4(this, l_cmdListener, l_label, l_backgroundBasicColor, l_foregroundBasicColor)
        if (jexc != 0) {
    return 0
    }
        CustomTextBox__initFields(this)
        var l_stringUtil int64 = StringUtil__s_getInstance_0()
        _ = l_stringUtil
        if (jexc != 0) {
    return 0
    }
        var l_textFieldItem int64 = ABTextFieldItem__new_10(this, TextItemVisitor__new_0(), jgetf_EMPTY_STRING(l_stringUtil), jgetf_EMPTY_STRING(l_stringUtil), l_maxSize, 0, jgetf_EMPTY_STRING(l_stringUtil), l_font, l_backgroundBasicColor, l_foregroundBasicColor)
        _ = l_textFieldItem
        if (jexc != 0) {
    return 0
    }
        jm_setString_1__hS(l_textFieldItem, l_text)
        if (jexc != 0) {
    return 0
    }
        CustomTextBox__uset_textFieldItem(this, l_textFieldItem)
        jm_setTitle_1__hS(this, l_label)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CustomTextBox__new_8(p_cmdListener int64, p_label int64, p_text int64, p_maxSize int64, p_constraints int64, p_font int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    CustomTextBox__clinit()
    var this int64 = jnew(jcid_CustomTextBox, jsize_CustomTextBox)
    _ = this
    CustomTextBox__init_8(this, p_cmdListener, p_label, p_text, p_maxSize, p_constraints, p_font, p_backgroundBasicColor, p_foregroundBasicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func CustomTextBox__m_submit_0(this int64) int64 {
    return 0
    return 0
}
func CustomTextBox__m_onEventRaw_3__pIIZ(this int64, p_keyCode int64, p_deviceId int64, p_repeated int64) int64 {
    var l_keyCode int64 = p_keyCode
    _ = l_keyCode
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
    var l_repeated int64 = p_repeated
    _ = l_repeated
        jm_putF_3__hSOS(CustomTextBox__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jgetf_START(CustomTextBox__uget_commonStrings(this))), l_keyCode)), this, jr_literal(&jls_ebfeabdf5722, "onEvent"))
        if (jexc != 0) {
    return 0
    }
        jm_keyPressedByDevice_2__hII(this, l_keyCode, l_deviceId)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CustomTextBox__m_keyPressed_1__pI(this int64, p_keyCode int64) int64 {
    var l_keyCode int64 = p_keyCode
    _ = l_keyCode
        jm_keyPressedByDevice_2__hII(this, l_keyCode, 0)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CustomTextBox__m_keyReleased_1__pI(this int64, p_keyCode int64) int64 {
    var l_keyCode int64 = p_keyCode
    _ = l_keyCode
        jm_keyReleasedByDevice_2__hII(this, l_keyCode, 0)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CustomTextBox__m_keyRepeated_1__pI(this int64, p_keyCode int64) int64 {
    var l_keyCode int64 = p_keyCode
    _ = l_keyCode
        jm_keyRepeatedByDevice_2__hII(this, l_keyCode, 0)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CustomTextBox__m_keyPressedByDevice_2__pII(this int64, p_keyCode int64, p_deviceId int64) int64 {
    var l_keyCode int64 = p_keyCode
    _ = l_keyCode
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
        for {
            jm_putF_3__hSOU(CustomTextBox__uget_logUtil(this), jm_toString_0(jm_appendint_1__hI(jm_append_1__hS(StringMaker__new_0(), jgetf_SPACE(CommonSeps__s_getInstance_0())), l_keyCode)), this, jgetf_KEY_PRESSED(CustomTextBox__uget_gameInputStrings(this)))
            if (jexc != 0) {
    break
    }
            var l_platformKeyFactory int64 = PlatformKeyFactory__s_getInstance_0()
            _ = l_platformKeyFactory
            if (jexc != 0) {
    break
    }
            var l_input int64 = jm_getInstanceById_1__hI(CustomTextBox__uget_inputFactory(this), l_keyCode)
            _ = l_input
            if (jexc != 0) {
    break
    }
            if jt(jm_isSubmission_1__hO__xInput(l_platformKeyFactory, l_input)) {
                jm_submit_0(this)
                if (jexc != 0) {
    break
    }
            } else {
                jm_keyPressed_1__hI(CustomTextBox__uget_textFieldItem(this), l_keyCode)
                if (jexc != 0) {
    break
    }
            }
            break
        }
        if (jexc != 0 && (jr_catch(jcid_Exception))) {
            var l_e int64 = jexc
_ = l_e
            jexc = 0
            jm_put_4__hSOUU(CustomTextBox__uget_logUtil(this), jgetf_EXCEPTION(CustomTextBox__uget_commonStrings(this)), this, jgetf_KEY_PRESSED(CustomTextBox__uget_gameInputStrings(this)), l_e)
            if (jexc != 0) {
    return 0
    }
        }
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CustomTextBox__m_keyReleasedByDevice_2__pII(this int64, p_keyCode int64, p_deviceId int64) int64 {
    var l_keyCode int64 = p_keyCode
    _ = l_keyCode
    var l_deviceId int64 = p_deviceId
    _ = l_deviceId
    return 0
    return 0
}
func CustomTextBox__m_paint_1__pO(this int64, p_graphics int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
        jm_setColor_1__hU(l_graphics, CustomTextBox__uget_backgroundColor(this))
        if (jexc != 0) {
    return 0
    }
        jm_fillRect_4__hIIII(l_graphics, 0, 0, jm_getLastWidth_0(CustomTextBox__uget_displayInfo(this)), jm_getLastHeight_0(CustomTextBox__uget_displayInfo(this)))
        if (jexc != 0) {
    return 0
    }
        jm_setColor_1__hU(l_graphics, CustomTextBox__uget_foregroundColor(this))
        if (jexc != 0) {
    return 0
    }
        if jt(jnot(J2MEUtil__s_isJ2ME_0())) {
            jm_drawString_4__hUIII(l_graphics, jm_getTitle_0(this), 8, 1, 0)
            if (jexc != 0) {
    return 0
    }
        }
        jm_paintXY_3__hOII__xGraphics_int_int(this, l_graphics, 8, ji(jm_getHeight_0(jm_getFont_0(l_graphics)) + 2))
        if (jexc != 0) {
    return 0
    }
        GameCommandCanvas__m_paint_1__hO__xGraphics(this, l_graphics)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CustomTextBox__m_paintXY_3__pOII(this int64, p_graphics int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_paintXY_3__hOII__xGraphics_int_int(CustomTextBox__uget_textFieldItem(this), l_graphics, l_x, l_y)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}
func CustomTextBox__m_getTextFieldItem_0(this int64) int64 {
        return CustomTextBox__uget_textFieldItem(this)
    return 0
    return 0
}
var jls_ebfeabdf5722 int64 = 0

