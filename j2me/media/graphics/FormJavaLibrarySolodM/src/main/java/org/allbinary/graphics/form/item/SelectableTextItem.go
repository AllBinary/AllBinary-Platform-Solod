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

// jclass SelectableTextItem extends ABTextItem
var SelectableTextItem__sinit int64 = 0
func SelectableTextItem__clinit() int64 {
    if (SelectableTextItem__sinit != 0) {
        return 0
    }
    SelectableTextItem__sinit = 1
    ABTextItem__clinit()
    return 0
    return 0
}
func SelectableTextItem__initFields(this int64) int64 {
    return 0
    return 0
}
func SelectableTextItem__init_5(this int64, p_label int64, p_layout int64, p_altText int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    var l_label int64 = p_label
    _ = l_label
    var l_layout int64 = p_layout
    _ = l_layout
    var l_altText int64 = p_altText
    _ = l_altText
    var l_backgroundBasicColor int64 = p_backgroundBasicColor
    _ = l_backgroundBasicColor
    var l_foregroundBasicColor int64 = p_foregroundBasicColor
    _ = l_foregroundBasicColor
        ABTextItem__init_5(this, l_label, l_layout, l_altText, l_backgroundBasicColor, l_foregroundBasicColor)
        if (jexc != 0) {
    return 0
    }
        SelectableTextItem__initFields(this)
    return 0
    return 0
}
func SelectableTextItem__new_5(p_label int64, p_layout int64, p_altText int64, p_backgroundBasicColor int64, p_foregroundBasicColor int64) int64 {
    SelectableTextItem__clinit()
    var this int64 = jnew(jcid_SelectableTextItem, jsize_SelectableTextItem)
    _ = this
    SelectableTextItem__init_5(this, p_label, p_layout, p_altText, p_backgroundBasicColor, p_foregroundBasicColor)
    if (jexc != 0) {
        return 0
    }
    return this
    return 0
}
func SelectableTextItem__m_isFocusable_0(this int64) int64 {
        return 1
    return 0
    return 0
}
func SelectableTextItem__m_paintXY_3__pOII(this int64, p_graphics int64, p_x int64, p_y int64) int64 {
    var l_graphics int64 = p_graphics
    _ = l_graphics
    var l_x int64 = p_x
    _ = l_x
    var l_y int64 = p_y
    _ = l_y
        jm_process_1__hO__xGraphics(SelectableTextItem__uget_myFontProcessor(this), l_graphics)
        if (jexc != 0) {
    return 0
    }
        var l_stringComponent int64 = jm_getLabelStringComponent_0(this)
        _ = l_stringComponent
        if (jexc != 0) {
    return 0
    }
        if jt(jb(l_stringComponent != 0)) {
            jm_setColor_1__hI(l_graphics, jm_intValue_0(jm_getForegroundBasicColor_0(l_stringComponent)))
            if (jexc != 0) {
    return 0
    }
        }
        jm_drawString_4__hUIII(l_graphics, jm_getLabel_0(this), ji(l_x + 2), l_y, 0)
        if (jexc != 0) {
    return 0
    }
    return 0
    return 0
}

